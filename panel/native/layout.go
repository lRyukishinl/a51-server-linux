package main

import (
	"fmt"
	"golang.org/x/image/font"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"time"
)

func center(i *image.RGBA, cx, y int, s string, size float64, kind string, c color.RGBA) {
	w := font.MeasureString(face(kind, size), s).Ceil()
	text(i, cx-w/2, y, s, size, kind, c)
}
func right(i *image.RGBA, x, y int, s string, size float64, kind string, c color.RGBA) {
	w := font.MeasureString(face(kind, size), s).Ceil()
	text(i, x-w, y, s, size, kind, c)
}
func shortText(s string, max int) string {
	r := []rune(s)
	if len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return s
}
func monitorRevised(i *image.RGBA, m metrics, ssh bool) {
	// Equal-size CPU and RAM cards; CPU reserves space for the two clock readings.
	card2(i, 20, 126, 373, 328)
	icon(i, "cpu", 35, 138, neon)
	text(i, 88, 166, "CPU", 28, "b", white)
	right(i, 374, 170, fmt.Sprintf("%.1f%%", m.CPU), 43, "b", neon)
	text(i, 36, 192, fmt.Sprintf("%d NÚCLEOS", m.Cores), 15, "m", label)
	right(i, 375, 192, "HISTÓRICO 5 MIN", 13, "m", cool)
	for j, v := range []string{"100%", "75%", "50%", "25%", "0%"} {
		text(i, 35, 221+j*29, v, 12, "m", label)
	}
	chart(i, 78, 213, 298, 116, m.History, 100, neon)
	line(i, 34, 340, 380, 340, panelBorder)
	text(i, 36, 355, "CLOCK GHz  •  ATUAL / LIMITE", 13, "m", cool)
	text(i, 36, 377, "LITTLE", 15, "m", label)
	right(i, 375, 377, clockPair(m.LittleClock), 18, "m", neon)
	text(i, 36, 398, "BIG", 15, "m", label)
	right(i, 375, 398, clockPair(m.BigClock), 18, "m", cyan)
	line(i, 34, 408, 380, 408, panelBorder)
	text(i, 36, 435, "TEMP. CPU", 14, "m", cool)
	ts := "--"
	if m.Temp >= 0 {
		ts = fmt.Sprintf("%.0f°C", m.Temp)
	}
	right(i, 375, 438, ts, 24, "b", neon)
	card2(i, 405, 126, 373, 328)
	icon(i, "ram", 420, 138, cyan)
	text(i, 474, 166, "RAM", 28, "b", white)
	right(i, 759, 170, fmt.Sprintf("%.1f%%", pct(m.Used, m.Total)), 43, "b", cyan)
	text(i, 420, 192, fmt.Sprintf("%.0f MiB / %.2f GiB", m.Used/1048576, m.Total/1073741824), 15, "m", label)
	right(i, 760, 192, "5 MIN", 13, "m", cool)
	for j, v := range []string{"100%", "75%", "50%", "25%", "0%"} {
		text(i, 420, 222+j*43, v, 12, "m", label)
	}
	chart(i, 464, 214, 297, 172, m.RAMHistory, 100, cyan)
	line(i, 419, 408, 764, 408, panelBorder)
	text(i, 421, 429, "DISPONÍVEL", 12, "m", cool)
	text(i, 421, 446, gb(availableRAM(m)), 16, "b", white)
	right(i, 759, 429, "ZRAM", 12, "m", cool)
	right(i, 759, 446, fmt.Sprintf("%.0f MiB / %.1f GiB", m.SwapUsed/1048576, m.SwapTotal/1073741824), 15, "m", white)
	// Compact operational data in the right column.
	card2(i, 790, 126, 388, 101)
	icon(i, "disk", 803, 137, neon)
	text(i, 855, 157, "DISCO", 21, "b", white)
	right(i, 1162, 159, gb(m.DiskAvailable)+" livres", 20, "b", neon)
	gauge(i, 804, 181, 359, 12, pct(m.DiskUsed, m.DiskTotal), neon)
	right(i, 1162, 215, fmt.Sprintf("%.1f%%   •   %s de %s", pct(m.DiskUsed, m.DiskTotal), gb(m.DiskUsed), gb(m.DiskTotal)), 14, "m", label)
	card2(i, 790, 237, 388, 105)
	icon(i, netIcon(m), 804, 246, netColor(m))
	text(i, 853, 265, netLabel(m), 19, "b", netColor(m))
	right(i, 1162, 265, m.IP, 20, "m", white)
	line(i, 802, 280, 1166, 280, panelBorder)
	text(i, 805, 306, "↓ "+mbps(m.RX), 18, "m", neon)
	right(i, 1162, 306, "↑ "+mbps(m.TX), 18, "m", cyan)
	text(i, 805, 329, netDetail(m), 13, "m", cool)
	card2(i, 790, 352, 188, 102)
	icon(i, "battery", 802, 363, neon)
	text(i, 851, 383, "BATERIA", 14, "m", label)
	bs := "--"
	if m.Battery >= 0 {
		bs = fmt.Sprintf("%.0f%%", m.Battery)
	}
	text(i, 804, 426, bs, 33, "b", neon)
	right(i, 967, 445, batteryState(m), 11, "m", cool)
	card2(i, 989, 352, 189, 102)
	icon(i, "terminal", 1001, 363, neon)
	text(i, 1050, 383, "SSH", 16, "b", label)
	st, cc := "INATIVO", warn
	if ssh {
		st, cc = "ATIVO", neon
	}
	center(i, 1084, 426, st, 29, "b", cc)
}

// Cache the large HH:MM glyph raster independently of the 5-second metrics.
// The cache is cleared when the panel sleeps or leaves the clock.
var clockGlyph struct {
	key string
	img *image.RGBA
}

func clearClockGlyph() { clockGlyph.key = ""; clockGlyph.img = nil }
func drawClockTime(i *image.RGBA, now time.Time, controls bool) {
	key := fmt.Sprintf("%s/%t", now.Format("15:04"), controls)
	if clockGlyph.img == nil || clockGlyph.key != key {
		area := image.Rect(0, 90, W, 275)
		cache := image.NewRGBA(area)
		rect(cache, 0, 90, W, 185, hex(0x020605))
		size := 172.0
		if controls {
			size = 140
		}
		center(cache, W/2, 255, now.Format("15:04"), size, "b", white)
		clockGlyph.key, clockGlyph.img = key, cache
	}
	draw.Draw(i, clockGlyph.img.Bounds(), clockGlyph.img, clockGlyph.img.Bounds().Min, draw.Src)
}
func clockFull(i *image.RGBA, m metrics, c locationConfig, w weatherState, ssh bool, controls bool) {
	// Full-screen desk clock: dark canvas, a single restrained accent, no grid/cards.
	rect(i, 0, 0, W, H, hex(0x020605))
	now := localClock(c)
	title := "SERVIDOR LOCAL"
	if c.City != "" {
		title = strings.ToUpper(shortText(c.City, 32))
		if c.Region != "" {
			title += "  •  " + strings.ToUpper(shortText(c.Region, 28))
		}
	}
	if !controls {
		center(i, W/2, 62, title, 22, "m", hex(0x91b3a7))
	}
	drawClockTime(i, now, controls)
	days := []string{"DOMINGO", "SEGUNDA-FEIRA", "TERÇA-FEIRA", "QUARTA-FEIRA", "QUINTA-FEIRA", "SEXTA-FEIRA", "SÁBADO"}
	months := []string{"JANEIRO", "FEVEREIRO", "MARÇO", "ABRIL", "MAIO", "JUNHO", "JULHO", "AGOSTO", "SETEMBRO", "OUTUBRO", "NOVEMBRO", "DEZEMBRO"}
	center(i, W/2, 330, fmt.Sprintf("%s, %02d DE %s DE %d", days[now.Weekday()], now.Day(), months[now.Month()-1], now.Year()), 23, "r", white)
	if w.Valid && w.Location == locationKey(c) {
		center(i, 435, 389, fmt.Sprintf("%.0f°", w.Temp), 54, "b", neon)
		center(i, 655, 374, describeWeather(w.Code), 18, "m", white)
		center(i, 655, 399, fmt.Sprintf("MÍN %.0f°   MÁX %.0f°", w.Min, w.Max), 17, "m", hex(0x91b3a7))
	} else {
		display := "PREVISÃO INDISPONÍVEL"
		if c.City == "" {
			display = "CONFIGURE SUA CIDADE"
		}
		center(i, W/2, 390, display, 22, "m", label)
	}
	if !controls {
		line(i, 162, 425, 1038, 425, hex(0x17382d))
		b := "--"
		if m.Battery >= 0 {
			b = fmt.Sprintf("%.0f%%", m.Battery)
		}
		center(i, W/2, 460, fmt.Sprintf("CPU %.1f%%    RAM %.0f MiB    DISCO %s LIVRES    BATERIA %s", m.CPU, m.Used/1048576, gb(m.DiskAvailable), b), 19, "m", white)
		tag := "SSH OFF"
		if ssh {
			tag = "SSH ATIVO"
		}
		center(i, W/2, 492, fmt.Sprintf("%s   •   %s   •   %s", netCaption(m), m.IP, tag), 16, "m", hex(0x91b3a7))
		center(i, W/2, 524, "TOQUE PARA CONTROLES", 12, "m", hex(0x426354))
	} else {
		center(i, W/2, 443, fmt.Sprintf("CPU %.1f%%  •  RAM %.0f MiB  •  %s  •  %s", m.CPU, m.Used/1048576, netLabel(m), m.IP), 16, "m", label)
		center(i, W/2, 461, netDetail(m), 13, "m", cool)
	}
	// Indicate cached forecast without cluttering the clock.
	if w.Valid && time.Since(w.At) > time.Hour && !controls {
		right(i, 1176, 63, "CLIMA EM CACHE", 12, "m", cool)
	}
}
