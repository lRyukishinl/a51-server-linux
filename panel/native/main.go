// A51 Server Linux: directly rendered local framebuffer dashboard.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"image"
	"image/color"
	"image/draw"
	"io"
	"math"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const W, H = 1200, 540

var bg = hex(0x08110f)
var card = hex(0x101f1a)
var border = hex(0x28503d)
var green = hex(0x54f5a3)
var mint = hex(0xa8e9cc)
var dim = hex(0x7b9f90)
var white = hex(0xe9f8f0)
var warn = hex(0xffbe73)
var red = hex(0xff737a)

func hex(x uint32) color.RGBA { return color.RGBA{uint8(x >> 16), uint8(x >> 8), uint8(x), 255} }

var faces = map[string]font.Face{}

func face(kind string, size float64) font.Face {
	k := fmt.Sprintf("%s%.0f", kind, size)
	if f, ok := faces[k]; ok {
		return f
	}
	data := goregular.TTF
	if kind == "b" {
		data = gobold.TTF
	}
	if kind == "m" {
		data = gomono.TTF
	}
	t, e := opentype.Parse(data)
	if e != nil {
		panic(e)
	}
	f, e := opentype.NewFace(t, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if e != nil {
		panic(e)
	}
	faces[k] = f
	return f
}
func rect(i *image.RGBA, x, y, w, h int, c color.RGBA) {
	draw.Draw(i, image.Rect(x, y, x+w, y+h), &image.Uniform{c}, image.Point{}, draw.Src)
}
func textDirect(i *image.RGBA, x, y int, s string, size float64, k string, c color.RGBA) {
	d := font.Drawer{Dst: i, Src: &image.Uniform{c}, Face: face(k, size), Dot: fixed.P(x, y)}
	d.DrawString(s)
}

type glyphKey struct {
	s, kind string
	size    float64
}
type glyphEntry struct {
	mask *image.Alpha
	rel  image.Rectangle
}

var textCache = map[glyphKey]glyphEntry{}
var textCacheOrder []glyphKey
var textCacheBytes int

const textCacheLimit = 2 << 20

func clearTextCache() {
	textCache = map[glyphKey]glyphEntry{}
	textCacheOrder = nil
	textCacheBytes = 0
}
func text(i *image.RGBA, x, y int, s string, size float64, k string, c color.RGBA) {
	// Static labels are unchanged on most samples. Cache their alpha raster, not
	// the frame or color. The large desk-clock glyph has its own separate cache.
	if size > 100 || s == "" {
		textDirect(i, x, y, s, size, k, c)
		return
	}
	key := glyphKey{s, k, size}
	entry, ok := textCache[key]
	if !ok {
		f := face(k, size)
		bound, _ := font.BoundString(f, s)
		r := image.Rect(bound.Min.X.Floor(), bound.Min.Y.Floor(), bound.Max.X.Ceil(), bound.Max.Y.Ceil())
		if r.Empty() {
			return
		}
		cost := r.Dx() * r.Dy()
		if cost > textCacheLimit/4 {
			textDirect(i, x, y, s, size, k, c)
			return
		}
		for len(textCacheOrder) > 0 && (len(textCacheOrder) >= 384 || textCacheBytes+cost > textCacheLimit) {
			oldest := textCacheOrder[0]
			textCacheOrder[0] = glyphKey{}
			textCacheOrder = textCacheOrder[1:]
			old := textCache[oldest]
			textCacheBytes -= len(old.mask.Pix)
			delete(textCache, oldest)
		}
		mask := image.NewAlpha(image.Rect(0, 0, r.Dx(), r.Dy()))
		d := font.Drawer{Dst: mask, Src: image.White, Face: f, Dot: fixed.P(-r.Min.X, -r.Min.Y)}
		d.DrawString(s)
		entry = glyphEntry{mask, r}
		textCache[key] = entry
		textCacheOrder = append(textCacheOrder, key)
		textCacheBytes += len(mask.Pix)
	}
	draw.DrawMask(i, entry.rel.Add(image.Pt(x, y)), &image.Uniform{c}, image.Point{}, entry.mask, image.Point{}, draw.Over)
}
func line(i *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	// The dashboard draws thousands of axis-aligned grid pixels. One contiguous
	// rectangle is identical to all overlapping 2x2 Bresenham points.
	if x0 == x1 {
		rect(i, x0, min(y0, y1), 2, max(y0, y1)-min(y0, y1)+2, c)
		return
	}
	if y0 == y1 {
		rect(i, min(x0, x1), y0, max(x0, x1)-min(x0, x1)+2, 2, c)
		return
	}

	dx := int(math.Abs(float64(x1 - x0)))
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -int(math.Abs(float64(y1 - y0)))
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		rect(i, x0, y0, 2, 2, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e := 2 * err
		if e >= dy {
			err += dy
			x0 += sx
		}
		if e <= dx {
			err += dx
			y0 += sy
		}
	}
}
func box(i *image.RGBA, x, y, w, h int) {
	rect(i, x, y, w, h, border)
	rect(i, x+1, y+1, w-2, h-2, card)
	rect(i, x+1, y+1, 3, 29, green)
}
func bar(i *image.RGBA, x, y, w, h int, p float64, c color.RGBA) {
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	rect(i, x, y, w, h, hex(0x243d32))
	rect(i, x, y, int(float64(w)*p/100), h, c)
}
func read(p string) string {
	b, e := os.ReadFile(p)
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func num(p string) float64 { v, _ := strconv.ParseFloat(read(p), 64); return v }
func pct(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return 100 * a / b
}
func gb(x float64) string { return fmt.Sprintf("%.1f GiB", x/1073741824) }
func rate(b float64) string {
	if b >= 1e6 {
		return fmt.Sprintf("%.1f MB/s", b/1e6)
	}
	return fmt.Sprintf("%.1f KB/s", b/1e3)
}

type cpuSample struct{ total, idle uint64 }

func cpu() cpuSample {
	f := strings.Fields(strings.Split(read("/proc/stat"), "\n")[0])
	var c cpuSample
	for n, s := range f {
		if n == 0 || n > 8 { // guest fields are already included in user/nice
			continue
		}
		v, _ := strconv.ParseUint(s, 10, 64)
		c.total += v
		if n == 4 || n == 5 {
			c.idle += v
		}
	}
	return c
}

func cpuUsage(previous, current cpuSample) float64 {
	if previous.total == 0 || current.total <= previous.total || current.idle < previous.idle {
		return 0
	}
	total, idle := current.total-previous.total, current.idle-previous.idle
	if idle >= total {
		return 0
	}
	return pct(float64(total-idle), float64(total))
}

type cpuClock struct{ Current, Limit int64 }

type metrics struct {
	CPU, Used, Total, DiskUsed, DiskTotal, SwapUsed, SwapTotal, Temp, Battery, RX, TX float64
	Available, Cache, DiskAvailable, BatteryTemp, ChargeLimit                         float64
	RXTotal, TXTotal                                                                  float64
	BatteryState, Signal, SSID                                                        string
	PowerKnown, ExternalPower                                                         bool
	BatteryVoltage, BatteryCurrent                                                    float64
	BatteryCurrentValid                                                               bool
	MaxBrightness                                                                     int
	IP, If, Up                                                                        string
	Cores                                                                             int
	LittleClock, BigClock                                                             cpuClock
	Online                                                                            bool

	History, RAMHistory []float64
}
type collector struct {
	last     cpuSample
	rx, tx   float64
	lastTime time.Time

	hist, ramHist []float64
	iface         string
}

func (c *collector) sample() metrics {
	m := metrics{Cores: runtime.NumCPU(), Temp: -1, Battery: -1, BatteryTemp: -1, ChargeLimit: -1, BatteryVoltage: -1, Signal: "--", MaxBrightness: int(num("/sys/class/backlight/panel/max_brightness"))}
	now := time.Now()
	if !c.lastTime.IsZero() && now.Sub(c.lastTime) > 12*time.Second {
		c.hist, c.ramHist = nil, nil
		c.last = cpuSample{}
		c.iface = ""
	}
	cs := cpu()
	m.CPU = cpuUsage(c.last, cs)
	m.LittleClock = readCPUClock(read, "policy0")
	m.BigClock = readCPUClock(read, "policy4")
	c.last = cs
	c.hist = append(c.hist, m.CPU)
	if len(c.hist) > 64 {
		c.hist = c.hist[len(c.hist)-64:]
	}
	m.History = c.hist
	vals := map[string]float64{}
	for _, l := range strings.Split(read("/proc/meminfo"), "\n") {
		f := strings.Fields(l)
		if len(f) > 1 {
			v, _ := strconv.ParseFloat(f[1], 64)
			vals[strings.TrimSuffix(f[0], ":")] = v * 1024
		}
	}
	m.Total = vals["MemTotal"]
	m.Available = vals["MemAvailable"]
	m.Cache = math.Max(0, vals["Buffers"]+vals["Cached"]+vals["SReclaimable"])
	m.Used = math.Max(0, m.Total-vals["MemFree"]-m.Cache)
	c.ramHist = append(c.ramHist, pct(m.Used, m.Total))
	if len(c.ramHist) > 64 {
		c.ramHist = c.ramHist[len(c.ramHist)-64:]
	}
	m.RAMHistory = c.ramHist
	if _, ok := vals["MemAvailable"]; !ok {
		m.Available = math.Max(0, m.Total-m.Used)
	}
	m.SwapTotal = vals["SwapTotal"]
	m.SwapUsed = math.Max(0, m.SwapTotal-vals["SwapFree"])
	var fs syscall.Statfs_t
	if syscall.Statfs("/", &fs) == nil {
		m.DiskTotal = float64(fs.Blocks) * float64(fs.Bsize)
		m.DiskUsed = m.DiskTotal - float64(fs.Bfree)*float64(fs.Bsize)
		m.DiskAvailable = float64(fs.Bavail) * float64(fs.Bsize)
	}
	for _, dev := range []string{"wlan0", "usb0", "eth0"} {
		a, e := net.InterfaceByName(dev)
		if e != nil || a.Flags&net.FlagUp == 0 || read("/sys/class/net/"+dev+"/carrier") == "0" {
			continue
		}
		addrs, _ := a.Addrs()
		for _, addr := range addrs {
			ip, _, _ := net.ParseCIDR(addr.String())
			if ip != nil && ip.To4() != nil {
				m.IP = ip.String()
				m.If = dev
				break
			}
		}
		if m.IP != "" {
			break
		}
	}
	m.Online = m.IP != ""
	var rx, tx float64
	if m.Online {
		rx = num("/sys/class/net/" + m.If + "/statistics/rx_bytes")
		tx = num("/sys/class/net/" + m.If + "/statistics/tx_bytes")
	} else {
		m.IP = "--"
	}
	m.RXTotal, m.TXTotal = rx, tx
	if m.Online && m.If == "wlan0" {
		m.Signal = signalInfo()
		m.SSID = queryWiFiSSID(m.If)
	}
	if m.Online && c.iface == m.If && !c.lastTime.IsZero() {
		sec := now.Sub(c.lastTime).Seconds()
		if sec > 0 {
			m.RX = math.Max(0, (rx-c.rx)/sec)
			m.TX = math.Max(0, (tx-c.tx)/sec)
		}
	}
	c.rx, c.tx, c.lastTime, c.iface = rx, tx, now, m.If
	for j := 0; j < 32; j++ {
		base := fmt.Sprintf("/sys/class/thermal/thermal_zone%d/", j)
		kind := strings.ToLower(read(base + "type"))
		if kind != "big" && kind != "little" && !strings.Contains(kind, "cpu") && !strings.Contains(kind, "soc") {
			continue
		}
		if t, e := strconv.ParseFloat(read(base+"temp"), 64); e == nil && t/1000 > m.Temp && t/1000 < 130 {
			m.Temp = t / 1000
		}
	}
	battery := "/sys/class/power_supply/battery/"
	m.BatteryState = batteryStatus()
	supply := readPowerSupply(read)
	m.PowerKnown, m.ExternalPower = supply.known, supply.external
	if v, e := strconv.ParseFloat(read(battery+"capacity"), 64); e == nil && v >= 0 && v <= 100 {
		m.Battery = v
	}
	if v, e := strconv.ParseFloat(read(battery+"voltage_now"), 64); e == nil && v >= 2500000 && v <= 5000000 {
		m.BatteryVoltage = v / 1000000
	}
	if v, e := strconv.ParseFloat(read(battery+"batt_current_ua_avg"), 64); e == nil && v >= -10000000 && v <= 10000000 {
		m.BatteryCurrent = v / 1000
		m.BatteryCurrentValid = true
	}
	if v, e := strconv.ParseFloat(read(battery+"temp"), 64); e == nil && v >= -300 && v <= 1000 {
		m.BatteryTemp = v / 10
	}
	if v, e := strconv.ParseFloat(read(battery+"batt_full_capacity"), 64); e == nil && v > 0 && v <= 100 {
		m.ChargeLimit = v
	}
	f := strings.Fields(read("/proc/uptime"))
	if len(f) > 0 {
		v, _ := strconv.ParseFloat(f[0], 64)
		sec := int(v)
		m.Up = fmt.Sprintf("%02dd %02dh %02dm", sec/86400, sec/3600%24, sec/60%60)
	}
	return m
}

type state struct {
	confirm string
	until   time.Time
}

func drawPanel(m metrics, s state) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, W, H))
	rect(i, 0, 0, W, H, bg)
	for y := 0; y < H; y += 30 {
		line(i, 0, y, W-1, y, hex(0x0b1914))
	}
	text(i, 26, 42, "A51  /  SERVER LINUX", 31, "b", white)
	text(i, 28, 66, "NATIVE ARM64   •   SYSTEM MONITOR", 14, "m", dim)
	status := "●  " + netStatus(m)
	col := netColor(m)
	text(i, 790, 34, status, 18, "b", col)
	text(i, 790, 58, "UP  "+m.Up, 15, "m", mint)
	text(i, 1061, 34, time.Now().Format("15:04:05"), 20, "m", white)
	text(i, 1061, 58, time.Now().Format("02/01/2006"), 14, "m", dim)
	box(i, 24, 86, 378, 212)
	text(i, 42, 114, "PROCESSADOR", 16, "m", mint)
	text(i, 42, 160, fmt.Sprintf("%.1f%%", m.CPU), 42, "b", green)
	text(i, 236, 159, fmt.Sprintf("%d NÚCLEOS", m.Cores), 16, "m", dim)
	for y := 182; y < 277; y += 23 {
		line(i, 42, y, 384, y, hex(0x21392d))
	}
	if len(m.History) > 1 {
		for j := 1; j < len(m.History); j++ {
			a := int(float64(j-1) * 340 / 63)
			b := int(float64(j) * 340 / 63)
			line(i, 42+a, 275-int(m.History[j-1]*.88), 42+b, 275-int(m.History[j]*.88), green)
		}
	}
	box(i, 414, 86, 376, 212)
	text(i, 432, 114, "MEMÓRIA RAM", 16, "m", mint)
	text(i, 432, 160, fmt.Sprintf("%.0f MB", m.Used/1048576), 37, "b", green)
	text(i, 432, 184, "de "+gb(m.Total)+"  •  "+fmt.Sprintf("%.0f%%", pct(m.Used, m.Total)), 16, "m", dim)
	bar(i, 432, 200, 340, 12, pct(m.Used, m.Total), green)
	text(i, 432, 245, "ZRAM", 17, "m", mint)
	text(i, 522, 246, fmt.Sprintf("%.0f MB / %s", m.SwapUsed/1048576, gb(m.SwapTotal)), 16, "m", white)
	bar(i, 432, 259, 340, 9, pct(m.SwapUsed, m.SwapTotal), hex(0x5fb9e8))
	box(i, 802, 86, 374, 212)
	text(i, 820, 114, "ARMAZENAMENTO", 16, "m", mint)
	text(i, 820, 158, gb(m.DiskAvailable), 37, "b", green)
	text(i, 820, 184, "livres de "+gb(m.DiskTotal), 16, "m", dim)
	bar(i, 820, 202, 340, 12, pct(m.DiskUsed, m.DiskTotal), green)
	text(i, 820, 252, "USADO  "+gb(m.DiskUsed), 16, "m", white)
	box(i, 24, 310, 562, 142)
	text(i, 42, 337, "REDE LOCAL  /  "+strings.ToUpper(m.If), 17, "m", mint)
	text(i, 42, 375, m.IP, 29, "b", white)
	text(i, 42, 420, "▼ RX  "+rate(m.RX), 20, "m", green)
	text(i, 302, 420, "▲ TX  "+rate(m.TX), 20, "m", hex(0x78c4ff))
	box(i, 598, 310, 578, 142)
	text(i, 616, 337, "TEMPERATURA", 16, "m", mint)
	ts := "--"
	if m.Temp >= 0 {
		ts = fmt.Sprintf("%.0f °C", m.Temp)
	}
	tc := green
	if m.Temp >= 65 {
		tc = warn
	}
	text(i, 616, 391, ts, 42, "b", tc)
	text(i, 892, 337, "BATERIA", 16, "m", mint)
	bs := "--"
	if m.Battery >= 0 {
		bs = fmt.Sprintf("%.0f%%", m.Battery)
	}
	text(i, 892, 391, bs, 38, "b", white)
	bar(i, 892, 407, 258, 10, m.Battery, green)
	rect(i, 24, 466, 1152, 1, border)
	buttons := []struct {
		x, w int
		s    string
		c    color.RGBA
	}{{24, 300, "●  TELA SEMPRE ATIVA", green}, {336, 272, "⏾  ECONOMIZAR", mint}, {620, 266, "↻  REINICIAR", warn}, {898, 278, "⏻  DESLIGAR", red}}
	for _, b := range buttons {
		box(i, b.x, 479, b.w, 47)
		text(i, b.x+17, 508, b.s, 17, "b", b.c)
	}
	if s.confirm != "" {
		rect(i, 286, 182, 628, 190, border)
		rect(i, 288, 184, 624, 186, hex(0x10221b))
		text(i, 314, 232, "Confirmar "+s.confirm+"?", 28, "b", white)
		text(i, 314, 265, "O servidor será encerrado de forma segura.", 18, "r", mint)
		rect(i, 314, 291, 276, 54, hex(0x28513b))
		rect(i, 610, 291, 276, 54, hex(0x582f31))
		text(i, 342, 325, "CANCELAR", 20, "b", white)
		text(i, 638, 325, "CONFIRMAR", 20, "b", red)
	}
	return i
}

type bitfield struct{ Offset, Length, MSBRight uint32 }
type fbinfo struct {
	Xres, Yres, Xvirt, Yvirt, Xoffset, Yoffset, BPP, Grayscale uint32
	Red, Green, Blue, Transp                                   bitfield
	Rest                                                       [80]byte
}
type frame struct {
	f        *os.File
	mem      []byte
	v        fbinfo
	stride   int
	tty      *os.File
	last     *image.RGBA
	spare    *image.RGBA
	row      []byte
	lastFlip bool
	forceAt  time.Time
}

func ioctlPtr(fd, req uintptr, arg unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg))
	runtime.KeepAlive(arg)
	if e != 0 {
		return e
	}
	return nil
}
func ioctl(fd uintptr, req uintptr, arg uintptr) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, arg)
	if e != 0 {
		return e
	}
	return nil
}
func openFrame() (*frame, error) {
	f, e := os.OpenFile("/dev/fb0", os.O_RDWR, 0)
	if e != nil {
		return nil, e
	}
	b := &frame{f: f, forceAt: time.Now().Add(2 * time.Second)}
	if e = ioctlPtr(f.Fd(), 0x4600, unsafe.Pointer(&b.v)); e != nil {
		f.Close()
		return nil, e
	}
	b.stride = int(num("/sys/class/graphics/fb0/stride"))
	if b.stride == 0 {
		b.stride = int(b.v.Xvirt) * int(b.v.BPP) / 8
	}
	if b.v.BPP != 32 || b.v.Xres < 1 || b.v.Yres < 1 {
		f.Close()
		return nil, fmt.Errorf("unsupported framebuffer: %dx%d/%d", b.v.Xres, b.v.Yres, b.v.BPP)
	}
	b.mem, e = syscall.Mmap(int(f.Fd()), 0, b.stride*int(b.v.Yvirt), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if e != nil {
		f.Close()
		return nil, e
	}
	if t, e := os.OpenFile("/dev/tty1", os.O_RDWR, 0); e == nil {
		b.tty = t
		_ = ioctl(t.Fd(), 0x4b3a, 1)
	}
	return b, nil
}
func (b *frame) close() {
	if b == nil {
		return
	}
	if b.tty != nil {
		_ = ioctl(b.tty.Fd(), 0x4b3a, 0)
		b.tty.Close()
	}
	syscall.Munmap(b.mem)
	b.f.Close()
}

// renderRegions returns logical tiles whose pixels actually changed.
func renderRegions(previous, current *image.RGBA) []image.Rectangle {
	if previous == nil || previous.Bounds() != current.Bounds() {
		return []image.Rectangle{current.Bounds()}
	}
	var regions []image.Rectangle
	bounds := current.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 30 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 60 {
			r := image.Rect(x, y, min(x+60, bounds.Max.X), min(y+30, bounds.Max.Y))
			for row := r.Min.Y; row < r.Max.Y; row++ {
				a, b := previous.PixOffset(r.Min.X, row), current.PixOffset(r.Min.X, row)
				width := r.Dx() * 4
				if !bytes.Equal(previous.Pix[a:a+width], current.Pix[b:b+width]) {
					regions = append(regions, r)
					break
				}
			}
		}
	}
	return regions
}
func divCeil(a, b int) int { return (a + b - 1) / b }
func (b *frame) rowBuffer(n int) []byte {
	if cap(b.row) < n {
		b.row = make([]byte, n)
	}
	return b.row[:n]
}
func (b *frame) writeRow(row []byte, py, px0, pages, ph int) {
	for page := 0; page < pages; page++ {
		off := (py+page*ph)*b.stride + px0*4
		if off >= 0 && off+len(row) <= len(b.mem) {
			copy(b.mem[off:off+len(row)], row)
		}
	}
}
func (b *frame) paintRegion(im *image.RGBA, flip bool, r image.Rectangle) {
	if im.Bounds().Dx() == H && im.Bounds().Dy() == W {
		b.paintPortraitRegion(im, r)
		return
	}
	v := b.v
	pw, ph := int(v.Xres), int(v.Yres)
	pages := max(1, min(2, int(v.Yvirt)/ph))
	x0, x1, y0, y1 := r.Min.X, r.Max.X, r.Min.Y, r.Max.Y
	if flip {
		x0, x1 = W-x1, W-x0
		y0, y1 = H-y1, H-y0
	}
	py0, py1 := divCeil(x0*ph, W), divCeil(x1*ph, W)
	px0, px1 := pw-divCeil(y1*pw, H), pw-divCeil(y0*pw, H)
	alpha := uint32(0)
	if v.Transp.Length > 0 {
		alpha = 255 << v.Transp.Offset
	}
	if px1 <= px0 || py1 <= py0 {
		return
	}
	row := b.rowBuffer((px1 - px0) * 4)
	for py := py0; py < py1; py++ {
		x := py * W / ph
		if flip {
			x = W - 1 - x
		}
		for px := px0; px < px1; px++ {
			y := (pw - 1 - px) * H / pw
			if flip {
				y = H - 1 - y
			}
			p := im.PixOffset(x, y)
			value := uint32(im.Pix[p])<<v.Red.Offset | uint32(im.Pix[p+1])<<v.Green.Offset | uint32(im.Pix[p+2])<<v.Blue.Offset | alpha
			binary.LittleEndian.PutUint32(row[(px-px0)*4:], value)
		}
		b.writeRow(row, py, px0, pages, ph)
	}
}

// A getty can start after OpenRC's services and reset the foreground console.
// Reacquire graphics mode and repaint if another writer changed the framebuffer.
func (b *frame) ensureGraphics() bool {
	if b.tty == nil {
		return false
	}
	var mode int32
	if ioctlPtr(b.tty.Fd(), 0x4b3b, unsafe.Pointer(&mode)) != nil || mode == 1 {
		return false
	}
	if ioctl(b.tty.Fd(), 0x4b3a, 1) != nil {
		return false
	}
	return true
}
func (b *frame) framebufferMatches(im *image.RGBA, flip bool) bool {
	if im == nil {
		return false
	}
	v := b.v
	pw, ph := int(v.Xres), int(v.Yres)
	if pw < 1 || ph < 1 {
		return false
	}
	pages := max(1, min(2, int(v.Yvirt)/ph))
	mask := uint32(255)<<v.Red.Offset | uint32(255)<<v.Green.Offset | uint32(255)<<v.Blue.Offset
	// A sparse grid detects console clears at negligible cost; use a smaller
	// stride on simulated framebuffers to retain coverage in tests.
	sy, sx := max(1, ph/40), max(1, pw/24)
	portrait := im.Bounds().Dx() == H && im.Bounds().Dy() == W
	for py := 0; py < ph; py += sy {
		for px := 0; px < pw; px += sx {
			x, y := py*W/ph, (pw-1-px)*H/pw
			if portrait {
				x, y = px*H/pw, py*W/ph
			} else if flip {
				x, y = W-1-x, H-1-y
			}
			p := im.PixOffset(x, y)
			want := uint32(im.Pix[p])<<v.Red.Offset | uint32(im.Pix[p+1])<<v.Green.Offset | uint32(im.Pix[p+2])<<v.Blue.Offset
			for page := 0; page < pages; page++ {
				off := (py+page*ph)*b.stride + px*4
				if off+4 > len(b.mem) || binary.LittleEndian.Uint32(b.mem[off:off+4])&mask != want {
					return false
				}
			}
		}
	}
	return true
}

// Keep two logical frames; do not allocate a full canvas every five seconds.
func (b *frame) nextFrame(portrait bool) *image.RGBA {
	w, h := W, H
	if portrait {
		w, h = H, W
	}
	bounds := image.Rect(0, 0, w, h)
	im := b.spare
	b.spare = nil
	if im == nil || im == b.last || im.Bounds() != bounds {
		im = image.NewRGBA(bounds)
	}
	return im
}
func (b *frame) show(im *image.RGBA, flip bool) bool {
	started := time.Now()
	old := b.last
	prev := old
	if b.ensureGraphics() {
		prev = nil
	}
	if flip != b.lastFlip {
		prev = nil
	}
	if prev != nil && !b.framebufferMatches(prev, b.lastFlip) {
		fmt.Fprintln(os.Stderr, "display: recovering overwritten framebuffer")
		prev = nil
	}
	// One delayed full image after startup covers console initialization.
	if !b.forceAt.IsZero() && !time.Now().Before(b.forceAt) {
		prev = nil
		b.forceAt = time.Time{}
	}
	regions := renderRegions(prev, im)
	beforePaint := time.Now()
	for _, r := range regions {
		b.paintRegion(im, flip, r)
	}
	afterPaint := time.Now()
	b.last, b.lastFlip = im, flip
	if old != nil && old != im {
		b.spare = old
	}
	// A no-change sample need not wake the display driver.
	if len(regions) == 0 {
		if profileRender {
			fmt.Fprintf(os.Stderr, "frame no-change compare=%s\n", beforePaint.Sub(started))
		}
		return true
	}
	v := b.v
	if err := ioctlPtr(b.f.Fd(), 0x4606, unsafe.Pointer(&v)); err != nil {
		b.last = nil // retry full frame on fallback
		return false
	}
	if profileRender {
		fmt.Fprintf(os.Stderr, "frame regions=%d compare=%s paint=%s pan=%s full=%t\n", len(regions), beforePaint.Sub(started), afterPaint.Sub(beforePaint), time.Since(afterPaint), prev == nil)
	}
	return true
}

type tap struct {
	x, y         int
	power        bool
	rotate, next bool
}
type absInfo struct{ Value, Min, Max, Fuzz, Flat, Resolution int32 }

func absRange(f *os.File, code int) absInfo {
	var a absInfo
	_ = ioctlPtr(f.Fd(), uintptr(0x80184540+code), unsafe.Pointer(&a))
	return a
}
func mapAbs(v int32, a absInfo, max int) int {
	if max <= 0 {
		return 0
	}
	if a.Max <= a.Min {
		a.Min, a.Max = 0, 2400
	}
	r := int(float64(v-a.Min) * float64(max) / float64(a.Max-a.Min))
	if r < 0 {
		r = 0
	}
	if r >= max {
		r = max - 1
	}
	return r
}
func input(name string, power bool, out chan<- tap) {
	for {
		path := devByName(name)
		if path != "" {
			readInput(path, power, out)
		}
		// Device discovery may be late at boot or briefly disappear.
		time.Sleep(2 * time.Second)
	}
}

// Track only the primary multitouch slot. Reuse unchanged axis values across
// contacts (evdev can suppress duplicate coordinates), but discard them on overflow.
type touchTracker struct {
	x, y, slot         int32
	down, haveX, haveY bool
}

func (t *touchTracker) event(typ, code uint16, v int32, ax, ay absInfo) (tap, bool) {
	if typ == 0 && code == 3 {
		*t = touchTracker{}
		return tap{}, false
	}
	if typ != 3 {
		return tap{}, false
	}
	if code == 47 {
		t.slot = v
		return tap{}, false
	}
	if t.slot != 0 {
		return tap{}, false
	}
	switch code {
	case 53:
		t.x = v
		t.haveX = true
	case 54:
		t.y = v
		t.haveY = true
	case 57:
		if v >= 0 {
			t.down = true
		} else if t.down {
			t.down = false
			if t.haveX && t.haveY {
				return tap{x: mapAbs(t.y, ay, W), y: H - 1 - mapAbs(t.x, ax, H)}, true
			}
		}
	}
	return tap{}, false
}
func readInput(path string, power bool, out chan<- tap) {
	f, e := os.Open(path)
	if e != nil {
		return
	}
	defer f.Close()
	ax, ay := absRange(f, 53), absRange(f, 54)
	if !power {
		fmt.Fprintf(os.Stderr, "touch %s x=%d..%d y=%d..%d\n", path, ax.Min, ax.Max, ay.Min, ay.Max)
	}
	tt := touchTracker{}
	for {
		var b [24]byte
		_, e := io.ReadFull(f, b[:])
		if e != nil {
			return
		}
		typ := binary.LittleEndian.Uint16(b[16:])
		code := binary.LittleEndian.Uint16(b[18:])
		v := int32(binary.LittleEndian.Uint32(b[20:]))
		if power {
			if typ == 1 && code == 114 && v == 1 {
				out <- tap{rotate: true}
			}
			if typ == 1 && code == 115 && v == 1 {
				out <- tap{next: true}
			}
			if typ == 1 && code == 116 && v == 1 {
				out <- tap{power: true}
			}
			continue
		}
		if t, ok := tt.event(typ, code, v, ax, ay); ok {
			out <- t
		}
	}
}
func devByName(name string) string {
	for _, p := range strings.Split(read("/proc/bus/input/devices"), "\n\n") {
		if strings.Contains(p, "Name=\""+name+"\"") {
			for _, v := range strings.Fields(p) {
				v = strings.TrimPrefix(v, "Handlers=")
				if strings.HasPrefix(v, "event") {
					return "/dev/input/" + v
				}
			}
		}
	}
	return ""
}
func brightness(n int) {
	_ = os.WriteFile("/sys/class/backlight/panel/brightness", []byte(strconv.Itoa(n)), 0644)
}
