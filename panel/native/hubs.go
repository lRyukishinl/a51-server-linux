package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

var neon = hex(0x00ff83)
var cyan = hex(0x38cbff)
var dark = hex(0x020d08)
var panelFill = hex(0x03130d)
var panelBorder = hex(0x24785a)
var label = hex(0xbbe5d5)
var shadow = hex(0x063822)
var cool = hex(0x72bdb0)
var hubNames = []string{"MONITOR", "RELÓGIO", "REDE", "SAÚDE"}

type prefsData struct {
	Hub      int  `json:"hub"`
	Flip     bool `json:"flip"`
	Portrait bool `json:"portrait,omitempty"`
	Eco      bool `json:"eco"`

	Brightness    int  `json:"brightness"`
	ClockControls bool `json:"-"`
}
type locationConfig struct {
	City      string  `json:"city"`
	Region    string  `json:"region"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}
type weatherData struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		Code        int     `json:"weather_code"`
	} `json:"current"`
	Daily struct {
		Min []float64 `json:"temperature_2m_min"`
		Max []float64 `json:"temperature_2m_max"`
	} `json:"daily"`
}
type weatherState struct {
	Temp, Min, Max float64
	Code           int
	At             time.Time
	Valid          bool
	Location       string
}
type netHistory struct{ RX, TX []float64 }

const prefsPath = "/var/lib/a51-panel/state.json"
const weatherPath = "/var/lib/a51-panel/weather.json"
const locationPath = "/etc/a51-panel/config.json"

func jsonRead(path string, v any) {
	b, e := os.ReadFile(path)
	if e == nil {
		_ = json.Unmarshal(b, v)
	}
}
func jsonWrite(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	tmp := path + ".tmp"
	if e = os.WriteFile(tmp, b, 0644); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}
func loadPrefs() prefsData {
	var p prefsData
	jsonRead(prefsPath, &p)
	if p.Hub < 0 || p.Hub >= len(hubNames) {
		p.Hub = 0
	}
	return p
}
func loadLocation() locationConfig        { var c locationConfig; jsonRead(locationPath, &c); return c }
func locationKey(c locationConfig) string { return fmt.Sprintf("%.4f,%.4f", c.Latitude, c.Longitude) }
func localClock(c locationConfig) time.Time {
	if c.Timezone != "" {
		if z, e := time.LoadLocation(c.Timezone); e == nil {
			return time.Now().In(z)
		}
	}
	return time.Now()
}
func getJSON(endpoint string, v any) error {
	client := http.Client{Timeout: 8 * time.Second}
	rsp, e := client.Get(endpoint)
	if e != nil {
		return e
	}
	defer rsp.Body.Close()
	if rsp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", rsp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(rsp.Body, 128*1024)).Decode(v)
}
func fetchWeather(c locationConfig) (weatherState, error) {
	if c.City == "" {
		return weatherState{}, fmt.Errorf("cidade não configurada")
	}
	q := url.Values{"latitude": {fmt.Sprintf("%.4f", c.Latitude)}, "longitude": {fmt.Sprintf("%.4f", c.Longitude)}, "current": {"temperature_2m,weather_code"}, "daily": {"temperature_2m_max,temperature_2m_min"}, "timezone": {"auto"}, "forecast_days": {"1"}}
	var d weatherData
	e := getJSON("https://api.open-meteo.com/v1/forecast?"+q.Encode(), &d)
	if e != nil {
		return weatherState{}, e
	}
	if len(d.Daily.Min) == 0 || len(d.Daily.Max) == 0 {
		return weatherState{}, fmt.Errorf("previsão sem temperaturas diárias")
	}
	return weatherState{d.Current.Temperature, d.Daily.Min[0], d.Daily.Max[0], d.Current.Code, time.Now(), true, locationKey(c)}, nil
}
func describeWeather(code int) string {
	switch {
	case code == 0:
		return "CÉU LIMPO"
	case code == 1:
		return "CÉU QUASE LIMPO"
	case code == 2:
		return "PARCIALMENTE NUBLADO"
	case code == 3:
		return "NUBLADO"
	case code <= 48:
		return "NEBLINA"
	case code <= 57:
		return "GAROA"
	case code <= 67:
		return "CHUVA"
	case code <= 77:
		return "NEVE"
	case code <= 82:
		return "PANCADAS"
	case code >= 95:
		return "TROVOADAS"
	default:
		return "PRECIPITAÇÃO"
	}
}
func configureCity() error {
	fmt.Print("Digite o nome da cidade: ")
	scan := bufio.NewScanner(os.Stdin)
	if !scan.Scan() {
		return fmt.Errorf("nenhuma cidade informada")
	}
	name := strings.TrimSpace(scan.Text())
	if name == "" {
		return fmt.Errorf("cidade vazia")
	}
	type result struct {
		Name      string  `json:"name"`
		Admin1    string  `json:"admin1"`
		Country   string  `json:"country"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Timezone  string  `json:"timezone"`
	}
	var out struct {
		Results []result `json:"results"`
	}
	q := url.Values{"name": {name}, "count": {"10"}, "language": {"pt"}, "format": {"json"}}
	if e := getJSON("https://geocoding-api.open-meteo.com/v1/search?"+q.Encode(), &out); e != nil {
		return e
	}
	if len(out.Results) == 0 {
		return fmt.Errorf("cidade não encontrada; tente outro nome")
	}
	for i, r := range out.Results {
		fmt.Printf("%d. %s, %s, %s (%s)\n", i+1, r.Name, r.Admin1, r.Country, r.Timezone)
	}
	fmt.Print("Escolha o número: ")
	if !scan.Scan() {
		return fmt.Errorf("cancelado")
	}
	n, e := strconv.Atoi(strings.TrimSpace(scan.Text()))
	if e != nil || n < 1 || n > len(out.Results) {
		return fmt.Errorf("opção inválida")
	}
	r := out.Results[n-1]
	if e = jsonWrite(locationPath, locationConfig{r.Name, r.Admin1, r.Country, r.Latitude, r.Longitude, r.Timezone}); e != nil {
		return e
	}
	fmt.Println("Cidade configurada. Reinicie apenas o painel com: sudo rc-service a51-panel restart")
	return nil
}

// Raster primitives: rounded contours, carefully restrained neon accents and a visible data grid.
func round(i *image.RGBA, x, y, w, h, r int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	if r <= 0 {
		rect(i, x, y, w, h, c)
		return
	}
	// All non-rounded middle rows are one contiguous fill.
	if h >= 2*r {
		rect(i, x, y+r, w, h-2*r, c)
	}
	for j := 0; j < h; j++ {
		if j >= r && j < h-r {
			j = h - r - 1
			continue
		}

		off := 0
		dy := 0
		if j < r {
			dy = r - j
		} else if j >= h-r {
			dy = j - (h - r - 1)
		}
		if dy > 0 {
			off = r - int(math.Sqrt(float64(r*r-dy*dy)))
		}
		rect(i, x+off, y+j, w-2*off, 1, c)
	}
}
func card2(i *image.RGBA, x, y, w, h int) {
	round(i, x, y, w, h, 15, panelBorder)
	round(i, x+1, y+1, w-2, h-2, 14, panelFill)
}
func pill(i *image.RGBA, x, y, w, h int, c color.RGBA, active bool) {
	round(i, x, y, w, h, 11, c)
	if !active {
		round(i, x+2, y+2, w-4, h-4, 9, dark)
	}
}

func sshListening() bool {
	for _, p := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		for _, l := range strings.Split(read(p), "\n") {
			v := strings.Fields(l)
			if len(v) > 3 && strings.HasSuffix(v[1], ":0016") && v[3] == "0A" {
				return true
			}
		}
	}
	return false
}
func mbps(v float64) string { return fmt.Sprintf("%.2f Mbps", v*8/1000000) }
func gauge(i *image.RGBA, x, y, w, h int, p float64, c color.RGBA) {
	round(i, x, y, w, h, h/2, panelBorder)
	round(i, x+1, y+1, w-2, h-2, h/2-1, hex(0x0a2e20))
	p = math.Max(0, math.Min(p, 100))
	n := int(float64(w-4) * p / 100)
	if n > 0 {
		if n < h {
			rect(i, x+2, y+2, n, h-4, c)
		} else {
			round(i, x+2, y+2, n, h-4, (h-4)/2, c)
		}
	}
}
func gridBackground(i *image.RGBA) {
	rect(i, 0, 0, W, H, dark)
	for x := 0; x < W; x += 25 {
		line(i, x, 0, x, H-1, hex(0x09291c))
	}
	for y := 0; y < H; y += 25 {
		line(i, 0, y, W-1, y, hex(0x09291c))
	}
}
func icon(i *image.RGBA, kind string, x, y int, c color.RGBA) {
	switch kind {
	case "cpu":
		rect(i, x+7, y+7, 28, 26, c)
		rect(i, x+11, y+11, 20, 18, panelFill)
		for k := 0; k < 4; k++ {
			rect(i, x+9+k*7, y, 3, 7, c)
			rect(i, x+9+k*7, y+33, 3, 7, c)
			rect(i, x, y+9+k*6, 7, 3, c)
			rect(i, x+35, y+9+k*6, 7, 3, c)
		}
	case "ram":
		round(i, x, y+8, 43, 25, 4, c)
		rect(i, x+4, y+12, 35, 15, panelFill)
		for k := 0; k < 4; k++ {
			rect(i, x+7+k*9, y+15, 5, 9, c)
			rect(i, x+7+k*9, y+33, 4, 5, c)
		}
	case "disk":
		round(i, x+3, y+2, 37, 35, 13, c)
		round(i, x+6, y+5, 31, 29, 10, panelFill)
		for k := 0; k < 3; k++ {
			line(i, x+6, y+10+k*9, x+37, y+10+k*9, c)
		}
	case "wifi":
		for k := 0; k < 3; k++ {
			r := 19 - k*6
			for deg := -55; deg <= 55; deg += 3 {
				a := float64(deg) * math.Pi / 180
				px := x + 21 + int(float64(r)*math.Sin(a))
				py := y + 32 - int(float64(r)*math.Cos(a))
				rect(i, px, py, 3, 3, c)
			}
		}
		round(i, x+19, y+30, 5, 5, 2, c)
	case "network":
		round(i, x+1, y+10, 14, 18, 3, c)
		round(i, x+29, y+10, 14, 18, 3, c)
		line(i, x+15, y+19, x+29, y+19, c)
		rect(i, x+5, y+14, 6, 10, panelFill)
		rect(i, x+33, y+14, 6, 10, panelFill)
	case "battery":
		round(i, x+1, y+8, 36, 24, 4, c)
		rect(i, x+5, y+12, 28, 16, panelFill)
		rect(i, x+8, y+15, 19, 10, c)
		rect(i, x+37, y+15, 5, 10, c)
	case "temp":
		round(i, x+16, y+1, 11, 29, 5, c)
		round(i, x+19, y+4, 5, 23, 2, panelFill)
		round(i, x+11, y+25, 21, 15, 7, c)
		round(i, x+15, y+29, 13, 7, 3, panelFill)
		rect(i, x+20, y+15, 3, 17, c)
	case "terminal":
		line(i, x+6, y+8, x+20, y+20, c)
		line(i, x+20, y+20, x+6, y+32, c)
		line(i, x+24, y+32, x+40, y+32, c)
	}
}
func header(i *image.RGBA, m metrics, p prefsData, c locationConfig) {
	rect(i, 16, 13, 1168, 61, dark)
	line(i, 26, 19, 50, 19, neon)
	line(i, 26, 19, 26, 43, neon)
	text(i, 43, 58, "A51 SERVER", 39, "b", neon)
	text(i, 346, 37, "UPTIME", 14, "m", cool)
	text(i, 346, 58, m.Up, 19, "m", white)
	text(i, 564, 37, "LINUX  //  ALPINE", 16, "m", label)
	text(i, 564, 58, "ARM64   •   "+fmt.Sprintf("%d CORES", m.Cores), 15, "m", cool)
	col := netColor(m)
	pill(i, 1012, 22, 158, 44, col, false)
	center(i, 1091, 50, "● "+netStatus(m), 17, "b", col)
	line(i, 20, 74, 1180, 74, neon)
	for j, name := range hubNames {
		x := 22 + j*198
		sel := p.Hub == j
		col := panelBorder
		if sel {
			col = neon
		}
		pill(i, x, 82, 188, 33, col, sel)
		tc := label
		if sel {
			tc = dark
		}
		text(i, x+17, 105, fmt.Sprintf("%02d  %s", j+1, name), 16, "b", tc)
	}
	pill(i, 825, 82, 42, 33, neon, false)
	text(i, 839, 106, "-", 22, "b", neon)
	maxb := m.MaxBrightness
	if maxb < 1 {
		maxb = 365
	}
	b := p.Brightness
	if b < 1 {
		b = 128
	}
	text(i, 880, 105, fmt.Sprintf("BRILHO %d%%", b*100/maxb), 16, "b", white)
	pill(i, 1016, 82, 42, 33, neon, false)
	text(i, 1030, 106, "+", 22, "b", neon)
	text(i, 1080, 105, localClock(c).Format("15:04"), 19, "m", white)
}
func footer(i *image.RGBA, p prefsData) {
	line(i, 20, 469, 1180, 469, neon)
	pill(i, 22, 481, 287, 46, neon, true)
	text(i, 48, 510, "ORIENTAÇÃO DA TELA", 18, "b", dark)
	pill(i, 320, 481, 266, 46, neon, false)
	text(i, 346, 510, "MODO ECONÔMICO", 18, "b", white)
	pill(i, 597, 481, 277, 46, warn, false)
	text(i, 674, 510, "REINICIAR", 18, "b", warn)
	pill(i, 886, 481, 292, 46, red, false)
	text(i, 965, 510, "DESLIGAR", 18, "b", red)
}
func chart(i *image.RGBA, x, y, w, h int, a []float64, max float64, c color.RGBA) {
	if max <= 0 {
		max = 1
	}
	for j := 0; j <= 4; j++ {
		yy := y + j*h/4
		line(i, x, yy, x+w, yy, hex(0x194f3b))
	}
	for j := 0; j <= 10; j++ {
		xx := x + j*w/10
		line(i, xx, y, xx, y+h, hex(0x194f3b))
	}
	if len(a) < 2 {
		return
	}
	scale := float64(w) / 63
	start := 64 - len(a)
	for j := 0; j < len(a); j++ {
		xx := x + int(float64(start+j)*scale)
		v := math.Max(0, math.Min(max, a[j]))
		yy := y + h - int(v*float64(h)/max)
		fill := hex(0x064221)
		if c == cyan {
			fill = hex(0x062b40)
		}
		rect(i, xx, yy, 3, y+h-yy, fill)
		if j > 0 {
			prev := math.Max(0, math.Min(max, a[j-1]))
			line(i, x+int(float64(start+j-1)*scale), y+h-int(prev*float64(h)/max), xx, yy, c)
		}
	}
}
func monitorHub(i *image.RGBA, m metrics, ssh bool) {
	card2(i, 20, 126, 459, 328)
	icon(i, "cpu", 37, 140, neon)
	text(i, 91, 169, "CPU", 28, "b", white)
	text(i, 288, 172, fmt.Sprintf("%.1f%%", m.CPU), 44, "b", neon)
	text(i, 37, 196, fmt.Sprintf("%d NÚCLEOS  •  HISTÓRICO 5 MIN", m.Cores), 15, "m", cool)
	for j, v := range []string{"100%", "75%", "50%", "25%", "0%"} {
		text(i, 36, 220+j*53, v, 14, "m", label)
	}
	chart(i, 88, 214, 371, 212, m.History, 100, neon)
	card2(i, 491, 126, 350, 154)
	icon(i, "ram", 507, 137, neon)
	text(i, 561, 161, "RAM", 25, "b", white)
	text(i, 514, 200, fmt.Sprintf("%.2f / %.2f GB", m.Used/1073741824, m.Total/1073741824), 25, "m", white)
	gauge(i, 511, 212, 310, 17, pct(m.Used, m.Total), neon)
	text(i, 514, 259, fmt.Sprintf("%.1f%%  DISP %.1fG  ZRAM %.1fG", pct(m.Used, m.Total), availableRAM(m)/1073741824, m.SwapTotal/1073741824), 15, "m", label)
	card2(i, 491, 291, 350, 163)
	icon(i, "disk", 507, 302, neon)
	text(i, 561, 330, "DISCO", 25, "b", white)
	text(i, 514, 368, fmt.Sprintf("%.2f / %.1f GB", m.DiskUsed/1073741824, m.DiskTotal/1073741824), 23, "m", white)
	gauge(i, 511, 381, 310, 17, pct(m.DiskUsed, m.DiskTotal), neon)
	text(i, 514, 430, fmt.Sprintf("%.1f%%  •  %s livres", pct(m.DiskUsed, m.DiskTotal), gb(m.DiskAvailable)), 15, "m", label)
	card2(i, 853, 126, 325, 123)
	icon(i, "wifi", 866, 137, neon)
	text(i, 915, 160, "REDE  •  "+netLabel(m), 20, "b", neon)
	line(i, 866, 174, 1164, 174, panelBorder)
	text(i, 868, 199, "↓ "+mbps(m.RX), 17, "m", white)
	text(i, 1019, 199, "↑ "+mbps(m.TX), 17, "m", white)
	text(i, 868, 230, m.IP, 20, "m", label)
	card2(i, 853, 260, 158, 112)
	icon(i, "battery", 863, 271, neon)
	text(i, 908, 294, "BATERIA", 13, "m", white)
	s := "--"
	if m.Battery >= 0 {
		s = fmt.Sprintf("%.0f%%", m.Battery)
	}
	text(i, 874, 344, s, 32, "b", neon)
	text(i, 866, 365, batteryState(m), 11, "m", label)
	card2(i, 1022, 260, 156, 112)
	icon(i, "temp", 1025, 271, neon)
	text(i, 1072, 294, "TEMP.", 14, "m", white)
	ts := "--"
	if m.Temp >= 0 {
		ts = fmt.Sprintf("%.0f°C", m.Temp)
	}
	tc := neon
	if m.Temp >= 65 {
		tc = warn
	}
	text(i, 1042, 348, ts, 33, "b", tc)
	card2(i, 853, 383, 325, 71)
	icon(i, "terminal", 869, 396, neon)
	text(i, 924, 428, "SSH", 22, "b", white)
	st := "INATIVO"
	cc := warn
	if ssh {
		st = "ATIVO"
		cc = neon
	}
	text(i, 1032, 428, st, 27, "b", cc)
}
func clockHub(i *image.RGBA, m metrics, c locationConfig, w weatherState, ssh bool) {
	card2(i, 20, 126, 760, 328)
	now := localClock(c)
	text(i, 50, 164, "HORÁRIO LOCAL  /  "+strings.ToUpper(c.Timezone), 16, "m", cool)
	text(i, 58, 308, now.Format("15:04"), 142, "b", neon)
	text(i, 495, 308, now.Format(":05"), 47, "m", label)
	days := []string{"DOMINGO", "SEGUNDA", "TERÇA", "QUARTA", "QUINTA", "SEXTA", "SÁBADO"}
	months := []string{"JANEIRO", "FEVEREIRO", "MARÇO", "ABRIL", "MAIO", "JUNHO", "JULHO", "AGOSTO", "SETEMBRO", "OUTUBRO", "NOVEMBRO", "DEZEMBRO"}
	text(i, 62, 359, fmt.Sprintf("%s, %02d DE %s DE %d", days[now.Weekday()], now.Day(), months[now.Month()-1], now.Year()), 22, "m", white)
	line(i, 48, 384, 752, 384, panelBorder)
	text(i, 59, 421, fmt.Sprintf("CPU %.1f%%     RAM %.0f MB     IP %s", m.CPU, m.Used/1048576, m.IP), 19, "m", label)
	card2(i, 793, 126, 385, 328)
	text(i, 817, 160, "PREVISÃO LOCAL", 16, "m", cool)
	city := c.City
	if city == "" {
		city = "CONFIGURAR CIDADE"
	}
	text(i, 817, 200, strings.ToUpper(city), 25, "b", white)
	if c.City != "" {
		text(i, 817, 225, c.Region+" / "+c.Country, 14, "m", label)
	}
	if w.Valid && w.Location == locationKey(c) {
		text(i, 829, 308, fmt.Sprintf("%.0f °C", w.Temp), 69, "b", neon)
		text(i, 817, 341, describeWeather(w.Code), 17, "m", white)
		text(i, 817, 372, fmt.Sprintf("MÍN %.0f°C   MÁX %.0f°C", w.Min, w.Max), 19, "m", label)
		age := time.Since(w.At)
		tag := "Atual. " + w.At.In(now.Location()).Format("15:04")
		if age > time.Hour {
			tag += "  •  CACHE"
		}
		text(i, 817, 402, tag, 14, "m", cool)
		text(i, 817, 426, "Dados: Open-Meteo", 12, "r", cool)
	} else {
		text(i, 817, 290, "-- °C", 64, "b", label)
		text(i, 817, 332, "Aguardando previsão", 17, "m", cool)
		if c.City == "" {
			text(i, 817, 371, "a51-panel --configure-city", 14, "m", white)
		}
	}
}
func signalInfo() string {
	for _, l := range strings.Split(read("/proc/net/wireless"), "\n") {
		f := strings.Fields(l)
		if len(f) > 3 && strings.HasPrefix(f[0], "wlan0") {
			return strings.TrimSuffix(f[3], ".") + " dBm"
		}
	}
	return "--"
}
func networkHub(i *image.RGBA, m metrics, n netHistory, ssh bool) {
	card2(i, 20, 126, 764, 328)
	icon(i, netIcon(m), 39, 142, netColor(m))
	text(i, 91, 166, "RADAR DE TRÁFEGO", 30, "b", white)
	text(i, 41, 207, "↓ RX  "+mbps(m.RX), 28, "m", neon)
	text(i, 410, 207, "↑ TX  "+mbps(m.TX), 28, "m", cyan)
	max := 1000.0
	for _, v := range append(append([]float64{}, n.RX...), n.TX...) {
		max = math.Max(max, v)
	}
	chart(i, 43, 238, 715, 180, n.RX, max, neon)
	if len(n.TX) > 1 {
		for j := 1; j < len(n.TX); j++ {
			x0 := 43 + int(float64(64-len(n.TX)+j-1)*715/63)
			x1 := 43 + int(float64(64-len(n.TX)+j)*715/63)
			line(i, x0, 418-int(n.TX[j-1]*180/max), x1, 418-int(n.TX[j]*180/max), cyan)
		}
	}
	text(i, 44, 444, "ESCALA  "+mbps(max)+"  /  HISTÓRICO 5 MIN", 14, "m", cool)
	card2(i, 797, 126, 381, 154)
	text(i, 818, 159, "INTERFACE  /  "+netLabel(m), 17, "m", netColor(m))
	text(i, 818, 201, m.IP, 32, "b", netColor(m))
	text(i, 818, 235, netDetail(m), 14, "m", white)
	text(i, 818, 263, netSignal(m), 16, "m", label)
	card2(i, 797, 291, 381, 163)
	text(i, 818, 325, "TOTAL DA INTERFACE", 16, "m", label)
	text(i, 818, 366, "↓ "+formatBytes(m.RXTotal), 26, "b", neon)
	text(i, 818, 405, "↑ "+formatBytes(m.TXTotal), 26, "b", cyan)
	tag := "SSH INATIVO"
	if ssh {
		tag = "SSH ATIVO  •  PORTA 22"
	}
	text(i, 818, 436, tag, 15, "m", label)
}
func healthHub(i *image.RGBA, m metrics, ssh bool) {
	card2(i, 20, 126, 383, 328)
	icon(i, "temp", 38, 143, neon)
	text(i, 92, 172, "TÉRMICA", 27, "b", white)
	tc := neon
	st := "OPERAÇÃO NORMAL"
	if m.Temp >= 65 {
		tc = warn
		st = "ATENÇÃO À TEMPERATURA"
	}
	if m.Temp < 0 {
		st = "SEM SENSOR"
	}
	temp := "--"
	if m.Temp >= 0 {
		temp = fmt.Sprintf("%.0f °C", m.Temp)
	}
	text(i, 50, 262, temp, 63, "b", tc)
	gauge(i, 42, 280, 337, 19, m.Temp, tc)
	text(i, 43, 328, st, 17, "m", label)
	line(i, 42, 349, 381, 349, panelBorder)
	text(i, 43, 384, "KERNEL 4.14  /  ARM64", 19, "m", white)
	text(i, 43, 423, fmt.Sprintf("CPU %.1f%%   CORES %d", m.CPU, m.Cores), 18, "m", cool)
	card2(i, 416, 126, 362, 328)
	icon(i, "battery", 430, 143, neon)
	text(i, 484, 172, "ENERGIA", 27, "b", white)
	bat := "--"
	if m.Battery >= 0 {
		bat = fmt.Sprintf("%.0f%%", m.Battery)
	}
	text(i, 446, 262, bat, 63, "b", neon)
	gauge(i, 437, 280, 318, 19, m.Battery, neon)
	text(i, 437, 322, "LIMITE DE CARGA", 14, "m", cool)
	limit := "--"
	if m.ChargeLimit > 0 {
		limit = fmt.Sprintf("%.0f%%", m.ChargeLimit)
	}
	text(i, 437, 352, limit, 28, "b", white)
	text(i, 601, 322, "TENSÃO", 14, "m", cool)
	text(i, 601, 352, batteryVolts(m), 24, "b", batteryColor(m))
	text(i, 437, 378, "TEMPERATURA BATERIA", 14, "m", cool)
	bt, bc := "--", neon
	if m.BatteryTemp >= 0 {
		bt = fmt.Sprintf("%.1f °C", m.BatteryTemp)
		if m.BatteryTemp >= 40 {
			bc = warn
		}
		if m.BatteryTemp >= 45 {
			bc = red
		}
	}
	text(i, 437, 402, bt, 24, "b", bc)
	text(i, 601, 378, "CORRENTE", 14, "m", cool)
	text(i, 601, 402, batteryAmps(m), 20, "b", white)
	text(i, 437, 435, batteryState(m)+batteryWarning(m), 14, "m", batteryColor(m))
	card2(i, 791, 126, 387, 328)
	icon(i, "terminal", 808, 143, neon)
	text(i, 861, 172, "SISTEMA", 27, "b", white)
	text(i, 812, 215, "RAM DISPONÍVEL", 16, "m", cool)
	text(i, 812, 249, gb(availableRAM(m)), 32, "b", neon)
	text(i, 812, 287, "ZRAM DISPONÍVEL", 16, "m", cool)
	text(i, 812, 320, gb(m.SwapTotal-m.SwapUsed), 29, "b", white)
	text(i, 812, 357, "TEMPO LIGADO", 16, "m", cool)
	text(i, 812, 390, m.Up, 24, "m", label)
	s := "SSH INATIVO"
	if ssh {
		s = "SSH ATIVO  /  PORTA 22"
	}
	text(i, 812, 433, s, 15, "m", neon)
}
func renderHub(m metrics, s state, p prefsData, c locationConfig, w weatherState, n netHistory, ssh bool) *image.RGBA {
	width, height := W, H
	if p.Portrait {
		width, height = H, W
	}
	return renderHubInto(image.NewRGBA(image.Rect(0, 0, width, height)), m, s, p, c, w, n, ssh)
}
func renderHubInto(i *image.RGBA, m metrics, s state, p prefsData, c locationConfig, w weatherState, n netHistory, ssh bool) *image.RGBA {
	if p.Portrait {
		return renderPortraitInto(i, m, s, p, c, w, n, ssh)
	}
	if p.Hub == 1 {
		clockFull(i, m, c, w, ssh, p.ClockControls)
		if p.ClockControls {
			header(i, m, p, c)
			footer(i, p)
		}
	} else {
		clearClockGlyph()
		gridBackground(i)
		header(i, m, p, c)
		switch p.Hub {
		case 2:
			networkHub(i, m, n, ssh)
		case 3:
			healthHub(i, m, ssh)
		default:
			monitorRevised(i, m, ssh)
		}
		footer(i, p)
	}
	if s.confirm != "" {
		card2(i, 286, 182, 628, 190)
		text(i, 314, 232, "CONFIRMAR "+strings.ToUpper(s.confirm)+"?", 28, "b", white)
		text(i, 314, 265, "O servidor será encerrado de forma segura.", 18, "r", label)
		pill(i, 314, 291, 276, 54, neon, false)
		pill(i, 610, 291, 276, 54, red, true)
		text(i, 377, 325, "CANCELAR", 20, "b", white)
		text(i, 664, 325, "CONFIRMAR", 20, "b", dark)
	}
	return i
}

func batteryStatus() string {
	switch strings.ToLower(read("/sys/class/power_supply/battery/status")) {
	case "charging":
		return "CARREGANDO"
	case "discharging":
		return "DESCARREGANDO"
	case "not charging":
		return "PAUSADA"
	case "full":
		return "CHEIA"
	default:
		return "SEM DADOS"
	}
}

func batteryState(m metrics) string {
	if m.BatteryState == "" {
		return "SEM DADOS"
	}
	if m.PowerKnown && m.ExternalPower {
		return "EXT. " + m.BatteryState
	}
	return m.BatteryState
}
func formatBytes(v float64) string {
	if v >= 1<<30 {
		return gb(v)
	}
	if v >= 1<<20 {
		return fmt.Sprintf("%.1f MiB", v/(1<<20))
	}
	if v >= 1<<10 {
		return fmt.Sprintf("%.1f KiB", v/(1<<10))
	}
	return fmt.Sprintf("%.0f B", v)
}
func availableRAM(m metrics) float64 { return math.Max(0, m.Available) }
