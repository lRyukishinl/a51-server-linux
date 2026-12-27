package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
)

// Portrait is a native logical 540x1200 canvas, not a rotated landscape.
func cycleOrientation(p *prefsData) {
	clearClockGlyph()
	if p.Portrait {
		p.Portrait = false
		p.Flip = false
		return
	}
	if p.Flip {
		p.Flip = false
		p.Portrait = true
		return
	}
	p.Flip = true
}
func portraitControlTap(t tap, confirming bool) tap {
	x, y := H-1-t.y, t.x
	result := tap{x: -1, y: -1}
	if confirming {
		if y >= 660 && y < 728 {
			if x >= 32 && x < 260 {
				result.x, result.y = 450, 315
			}
			if x >= 280 && x < 508 {
				result.x, result.y = 750, 315
			}
		}
		return result
	}
	if y >= 108 && y < 146 && x >= 20 && x < 520 {
		j := (x - 20) / 125
		if x < 20+j*125+120 {
			return tap{x: 22 + j*198 + 90, y: 98}
		}
	}
	if y >= 157 && y < 198 {
		if x >= 20 && x < 83 {
			return tap{x: 845, y: 98}
		}
		if x >= 243 && x < 306 {
			return tap{x: 1036, y: 98}
		}
	}
	if y >= 1065 && y < 1119 {
		if x >= 20 && x < 264 {
			return tap{x: 165, y: 505}
		}
		if x >= 276 && x < 520 {
			return tap{x: 450, y: 505}
		}
	}
	if y >= 1130 && y < 1184 {
		if x >= 20 && x < 264 {
			return tap{x: 730, y: 505}
		}
		if x >= 276 && x < 520 {
			return tap{x: 1030, y: 505}
		}
	}
	return result
}
func (b *frame) paintPortraitRegion(im *image.RGBA, r image.Rectangle) {
	v := b.v
	pw, ph := int(v.Xres), int(v.Yres)
	pages := max(1, min(2, int(v.Yvirt)/ph))
	px0, px1 := divCeil(r.Min.X*pw, H), divCeil(r.Max.X*pw, H)
	py0, py1 := divCeil(r.Min.Y*ph, W), divCeil(r.Max.Y*ph, W)
	alpha := uint32(0)
	if v.Transp.Length > 0 {
		alpha = 255 << v.Transp.Offset
	}
	if px1 <= px0 || py1 <= py0 {
		return
	}
	row := b.rowBuffer((px1 - px0) * 4)
	for py := py0; py < py1; py++ {
		y := py * W / ph
		for px := px0; px < px1; px++ {
			x := px * H / pw
			p := im.PixOffset(x, y)
			value := uint32(im.Pix[p])<<v.Red.Offset | uint32(im.Pix[p+1])<<v.Green.Offset | uint32(im.Pix[p+2])<<v.Blue.Offset | alpha
			binary.LittleEndian.PutUint32(row[(px-px0)*4:], value)
		}
		b.writeRow(row, py, px0, pages, ph)
	}
}
func batteryVolts(m metrics) string {
	if m.BatteryVoltage <= 0 {
		return "-- V"
	}
	return fmt.Sprintf("%.2f V", m.BatteryVoltage)
}
func batteryAmps(m metrics) string {
	if !m.BatteryCurrentValid {
		return "-- mA"
	}
	return fmt.Sprintf("%+.0f mA", m.BatteryCurrent)
}
func batteryWarning(m metrics) string {
	if m.PowerKnown && !m.ExternalPower && m.BatteryVoltage >= 2.5 && m.BatteryVoltage < 3.65 {
		return " • TENSÃO BAIXA"
	}
	return ""
}
func batteryColor(m metrics) color.RGBA {
	if batteryWarning(m) != "" || (m.PowerKnown && !m.ExternalPower && m.Battery >= 0 && m.Battery <= 20) {
		return warn
	}
	return neon
}
func batteryPercent(m metrics) string {
	if m.Battery < 0 {
		return "--"
	}
	return fmt.Sprintf("%.0f%%", m.Battery)
}
func tempText(v float64) string {
	if v < 0 {
		return "--"
	}
	return fmt.Sprintf("%.0f°C", v)
}
func portraitBackground(i *image.RGBA) {
	rect(i, 0, 0, H, W, dark)
	for x := 0; x < H; x += 25 {
		line(i, x, 0, x, W-1, hex(0x09291c))
	}
	for y := 0; y < W; y += 25 {
		line(i, 0, y, H-1, y, hex(0x09291c))
	}
}
func pbutton(i *image.RGBA, x, y, w, h int, s string, c color.RGBA, active bool, size float64) {
	pill(i, x, y, w, h, c, active)
	tc := c
	if active {
		tc = dark
	}
	center(i, x+w/2, y+h/2+int(size*.34), s, size, "b", tc)
}
func portraitHeader(i *image.RGBA, m metrics, p prefsData, c locationConfig) {
	rect(i, 16, 20, 508, 182, dark)
	text(i, 24, 52, "A51 SERVER", 33, "b", neon)
	tag := netStatus(m)
	col := netColor(m)
	right(i, 514, 51, tag, 17, "b", col)
	text(i, 24, 81, "LINUX // ALPINE • "+m.Up, 17, "m", label)
	right(i, 514, 81, localClock(c).Format("15:04"), 20, "m", white)
	line(i, 20, 95, 520, 95, neon)
	for j, name := range hubNames {
		active := p.Hub == j
		col := panelBorder
		if active {
			col = neon
		}
		pbutton(i, 20+j*125, 108, 120, 38, name, col, active, 16)
	}
	maxb := m.MaxBrightness
	if maxb < 1 {
		maxb = 365
	}
	b := p.Brightness
	if b < 1 {
		b = 128
	}
	pbutton(i, 20, 157, 63, 41, "−", neon, false, 23)
	center(i, 163, 182, fmt.Sprintf("BRILHO %d%%", b*100/maxb), 18, "b", white)
	pbutton(i, 243, 157, 63, 41, "+", neon, false, 23)
	right(i, 514, 182, "RETRATO", 16, "m", cool)
}
func portraitFooter(i *image.RGBA) {
	line(i, 20, 1056, 520, 1056, neon)
	pbutton(i, 20, 1065, 244, 54, "ORIENTAÇÃO", neon, true, 20)
	pbutton(i, 276, 1065, 244, 54, "ECONÔMICO", neon, false, 20)
	pbutton(i, 20, 1130, 244, 54, "REINICIAR", warn, false, 20)
	pbutton(i, 276, 1130, 244, 54, "DESLIGAR", red, false, 20)
}
func portraitGraph(i *image.RGBA, m metrics, y int, ram bool) {
	col := neon
	name := "CPU"
	kind := "cpu"
	value := m.CPU
	hist := m.History
	sub := fmt.Sprintf("%d NÚCLEOS • TEMP. %s", m.Cores, tempText(m.Temp))
	if ram {
		col = cyan
		name = "RAM"
		kind = "ram"
		value = pct(m.Used, m.Total)
		hist = m.RAMHistory
		sub = fmt.Sprintf("%.0f MiB / %s • DISP. %s", m.Used/1048576, gb(m.Total), gb(availableRAM(m)))
	}
	card2(i, 20, y, 500, 205)
	icon(i, kind, 35, y+12, col)
	text(i, 88, y+40, name, 28, "b", white)
	right(i, 503, y+44, fmt.Sprintf("%.1f%%", value), 37, "b", col)
	text(i, 35, y+66, sub, 15, "m", label)
	if ram {
		right(i, 504, y+190, "5 MIN", 13, "m", cool)
		for j, t := range []string{"100%", "75%", "50%", "25%", "0%"} {
			text(i, 36, y+84+j*22, t, 11, "m", label)
		}
		chart(i, 78, y+80, 423, 92, hist, 100, col)
		text(i, 35, y+190, fmt.Sprintf("ZRAM %.0f MiB / %s", m.SwapUsed/1048576, gb(m.SwapTotal)), 14, "m", cool)
	} else {
		for j, t := range []string{"100%", "50%", "0%"} {
			text(i, 36, y+86+j*27, t, 11, "m", label)
		}
		chart(i, 78, y+80, 423, 54, hist, 100, col)
		line(i, 35, y+146, 504, y+146, panelBorder)
		text(i, 35, y+162, "CLOCK GHz  •  ATUAL / LIMITE", 13, "m", cool)
		right(i, 504, y+162, "5 MIN", 13, "m", cool)
		text(i, 35, y+189, "LITTLE  "+clockPair(m.LittleClock), 17, "m", neon)
		right(i, 504, y+189, "BIG  "+clockPair(m.BigClock), 17, "m", cyan)
	}
}
func portraitMonitor(i *image.RGBA, m metrics, ssh bool) {
	portraitGraph(i, m, 210, false)
	portraitGraph(i, m, 426, true)
	card2(i, 20, 642, 500, 120)
	icon(i, "disk", 35, 653, neon)
	text(i, 88, 681, "DISCO", 24, "b", white)
	right(i, 504, 680, gb(m.DiskAvailable)+" livres", 21, "b", neon)
	gauge(i, 35, 698, 470, 15, pct(m.DiskUsed, m.DiskTotal), neon)
	text(i, 35, 741, fmt.Sprintf("%.1f%% usado • %s / %s", pct(m.DiskUsed, m.DiskTotal), gb(m.DiskUsed), gb(m.DiskTotal)), 17, "m", label)
	card2(i, 20, 773, 500, 125)
	icon(i, netIcon(m), 35, 784, netColor(m))
	text(i, 90, 812, netLabel(m), 23, "b", netColor(m))
	right(i, 505, 812, m.IP, 20, "m", white)
	text(i, 35, 850, "↓ "+mbps(m.RX), 22, "m", neon)
	right(i, 505, 850, "↑ "+mbps(m.TX), 22, "m", cyan)
	text(i, 35, 879, netDetail(m), 15, "m", cool)
	card2(i, 20, 909, 306, 133)
	icon(i, "battery", 35, 920, neon)
	text(i, 87, 948, "BATERIA", 20, "b", white)
	text(i, 35, 991, batteryPercent(m), 36, "b", batteryColor(m))
	right(i, 310, 991, batteryVolts(m), 21, "m", white)
	text(i, 35, 1023, shortText(batteryState(m)+batteryWarning(m), 30), 14, "m", batteryColor(m))
	card2(i, 337, 909, 183, 133)
	icon(i, "terminal", 350, 920, neon)
	text(i, 401, 949, "SSH", 20, "b", white)
	st, cc := "INATIVO", warn
	if ssh {
		st, cc = "ATIVO", neon
	}
	center(i, 428, 1004, st, 25, "b", cc)
}
func portraitClock(i *image.RGBA, m metrics, c locationConfig, w weatherState, ssh, controls bool) {
	rect(i, 0, 0, H, W, hex(0x020605))
	now := localClock(c)
	title := "SERVIDOR LOCAL"
	if c.City != "" {
		title = strings.ToUpper(shortText(c.City, 28))
	}
	center(i, H/2, 260, title, 24, "m", cool)
	if c.Region != "" {
		center(i, H/2, 294, strings.ToUpper(shortText(c.Region, 30)), 17, "m", label)
	}
	key := "portrait/" + now.Format("15:04")
	if clockGlyph.img == nil || clockGlyph.key != key {
		area := image.Rect(0, 310, H, 482)
		cache := image.NewRGBA(area)
		rect(cache, 0, 310, H, 172, hex(0x020605))
		center(cache, H/2, 454, now.Format("15:04"), 137, "b", white)
		clockGlyph.key, clockGlyph.img = key, cache
	}
	draw.Draw(i, clockGlyph.img.Bounds(), clockGlyph.img, clockGlyph.img.Bounds().Min, draw.Src)
	days := []string{"DOMINGO", "SEGUNDA", "TERÇA", "QUARTA", "QUINTA", "SEXTA", "SÁBADO"}
	months := []string{"JAN", "FEV", "MAR", "ABR", "MAI", "JUN", "JUL", "AGO", "SET", "OUT", "NOV", "DEZ"}
	center(i, H/2, 503, fmt.Sprintf("%s, %02d %s %d", days[now.Weekday()], now.Day(), months[now.Month()-1], now.Year()), 24, "b", white)
	if w.Valid && w.Location == locationKey(c) {
		center(i, H/2, 618, fmt.Sprintf("%.0f°", w.Temp), 92, "b", neon)
		center(i, H/2, 661, describeWeather(w.Code), 23, "m", white)
		center(i, H/2, 697, fmt.Sprintf("MÍN %.0f°   MÁX %.0f°", w.Min, w.Max), 19, "m", cool)
	} else {
		center(i, H/2, 640, "PREVISÃO INDISPONÍVEL", 22, "m", label)
	}
	line(i, 64, 753, H-64, 753, hex(0x17382d))
	center(i, H/2, 812, fmt.Sprintf("CPU %.1f%%  •  RAM %.0f MiB", m.CPU, m.Used/1048576), 23, "m", white)
	center(i, H/2, 859, fmt.Sprintf("DISCO %s LIVRES", gb(m.DiskAvailable)), 20, "m", label)
	center(i, H/2, 902, fmt.Sprintf("BATERIA %s  •  %s", batteryPercent(m), batteryVolts(m)), 20, "m", batteryColor(m))
	tag := "SSH OFF"
	if ssh {
		tag = "SSH ATIVO"
	}
	center(i, H/2, 938, netLabel(m)+" • "+m.IP, 19, "m", cool)
	center(i, H/2, 969, netDetail(m), 17, "m", cool)
	center(i, H/2, 1000, tag, 18, "m", cool)
	if !controls {
		center(i, H/2, 1138, "TOQUE PARA CONTROLES", 15, "m", hex(0x426354))
	}
}
func portraitNetwork(i *image.RGBA, m metrics, n netHistory, ssh bool) {
	card2(i, 20, 210, 500, 437)
	icon(i, netIcon(m), 35, 225, netColor(m))
	text(i, 90, 255, "RADAR DE TRÁFEGO", 26, "b", white)
	text(i, 35, 305, "↓ RX "+mbps(m.RX), 24, "m", neon)
	text(i, 35, 337, "↑ TX "+mbps(m.TX), 24, "m", cyan)
	mx := 1000.0
	for _, a := range n.RX {
		mx = math.Max(mx, a)
	}
	for _, a := range n.TX {
		mx = math.Max(mx, a)
	}
	chart(i, 43, 360, 452, 232, n.RX, mx, neon)
	for j := 1; j < len(n.TX); j++ {
		x0 := 43 + int(float64(64-len(n.TX)+j-1)*452/63)
		x1 := 43 + int(float64(64-len(n.TX)+j)*452/63)
		line(i, x0, 592-int(n.TX[j-1]*232/mx), x1, 592-int(n.TX[j]*232/mx), cyan)
	}
	text(i, 35, 627, "ESCALA "+mbps(mx)+" • 5 MIN", 17, "m", cool)
	card2(i, 20, 660, 500, 175)
	text(i, 38, 696, "INTERFACE • "+netLabel(m), 20, "m", netColor(m))
	text(i, 38, 745, m.IP, 34, "b", netColor(m))
	text(i, 38, 782, netDetail(m), 17, "m", white)
	text(i, 38, 814, netSignal(m), 19, "m", label)
	card2(i, 20, 848, 500, 194)
	text(i, 38, 885, "TOTAL DA INTERFACE", 18, "m", label)
	text(i, 38, 930, "↓ "+formatBytes(m.RXTotal), 28, "b", neon)
	text(i, 38, 969, "↑ "+formatBytes(m.TXTotal), 28, "b", cyan)
	st := "SSH INATIVO"
	if ssh {
		st = "SSH ATIVO • PORTA 22"
	}
	text(i, 38, 1017, st, 19, "m", white)
}
func portraitHealth(i *image.RGBA, m metrics, ssh bool) {
	card2(i, 20, 210, 500, 236)
	icon(i, "temp", 35, 224, neon)
	text(i, 90, 255, "TÉRMICA", 28, "b", white)
	tc := neon
	if m.Temp >= 65 {
		tc = warn
	}
	text(i, 38, 338, tempText(m.Temp), 63, "b", tc)
	gauge(i, 38, 361, 464, 18, m.Temp, tc)
	text(i, 38, 420, fmt.Sprintf("CPU %.1f%% • %d NÚCLEOS • ARM64", m.CPU, m.Cores), 19, "m", cool)
	card2(i, 20, 457, 500, 306)
	icon(i, "battery", 35, 472, neon)
	text(i, 90, 503, "ENERGIA", 28, "b", white)
	text(i, 38, 588, batteryPercent(m), 63, "b", batteryColor(m))
	right(i, 502, 580, batteryVolts(m), 26, "m", batteryColor(m))
	gauge(i, 38, 601, 464, 17, m.Battery, batteryColor(m))
	text(i, 38, 646, "SOC REPORTADO PELO DRIVER", 15, "m", cool)
	bt, limit := "--", "--"
	if m.BatteryTemp >= 0 {
		bt = fmt.Sprintf("%.1f°C", m.BatteryTemp)
	}
	if m.ChargeLimit > 0 {
		limit = fmt.Sprintf("%.0f%%", m.ChargeLimit)
	}
	text(i, 38, 683, "BATERIA "+bt+"   LIMITE "+limit, 18, "m", white)
	text(i, 38, 714, "CORRENTE "+batteryAmps(m), 20, "m", white)
	text(i, 38, 747, shortText(batteryState(m)+batteryWarning(m), 42), 16, "m", batteryColor(m))
	card2(i, 20, 775, 500, 267)
	icon(i, "terminal", 35, 789, neon)
	text(i, 90, 823, "SISTEMA", 28, "b", white)
	text(i, 38, 870, "RAM DISPONÍVEL", 17, "m", cool)
	right(i, 502, 873, gb(availableRAM(m)), 24, "b", neon)
	text(i, 38, 919, "ZRAM DISPONÍVEL", 17, "m", cool)
	right(i, 502, 922, gb(m.SwapTotal-m.SwapUsed), 24, "b", white)
	text(i, 38, 965, "TEMPO LIGADO", 17, "m", cool)
	right(i, 502, 968, m.Up, 20, "m", white)
	st := "SSH INATIVO"
	if ssh {
		st = "SSH ATIVO • PORTA 22"
	}
	text(i, 38, 1013, st, 18, "m", neon)
}
func renderPortraitInto(i *image.RGBA, m metrics, s state, p prefsData, c locationConfig, w weatherState, n netHistory, ssh bool) *image.RGBA {
	if p.Hub == 1 {
		portraitClock(i, m, c, w, ssh, p.ClockControls)
		if p.ClockControls {
			portraitHeader(i, m, p, c)
			portraitFooter(i)
		}
	} else {
		clearClockGlyph()
		portraitBackground(i)
		portraitHeader(i, m, p, c)
		switch p.Hub {
		case 2:
			portraitNetwork(i, m, n, ssh)
		case 3:
			portraitHealth(i, m, ssh)
		default:
			portraitMonitor(i, m, ssh)
		}
		portraitFooter(i)
	}
	if s.confirm != "" {
		card2(i, 20, 515, 500, 235)
		center(i, H/2, 566, "CONFIRMAR "+strings.ToUpper(s.confirm)+"?", 27, "b", white)
		center(i, H/2, 618, "O servidor será encerrado.", 20, "r", label)
		pbutton(i, 32, 660, 228, 68, "CANCELAR", neon, false, 20)
		pbutton(i, 280, 660, 228, 68, "CONFIRMAR", red, true, 20)
	}
	return i
}
