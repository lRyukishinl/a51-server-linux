package main

import (
	"bytes"
	"image"
	"testing"
)

func TestCachedTextMatchesDirect(t *testing.T) {
	defer clearTextCache()
	for _, s := range []string{"CPU", "RAM disponível", "78.4%", "TEMPERATURA • 4.15 V", "São Gabriel", "↑ TX 0.00 Mbps", "AV", "A51 SERVER"} {
		for _, kind := range []string{"m", "b", "r"} {
			a, b := image.NewRGBA(image.Rect(0, 0, 800, 100)), image.NewRGBA(image.Rect(0, 0, 800, 100))
			rect(a, 0, 0, 800, 100, dark)
			rect(b, 0, 0, 800, 100, dark)
			textDirect(a, 40, 60, s, 23, kind, neon)
			text(b, 40, 60, s, 23, kind, neon)
			// Glyph masks can differ by one level in RGB rounding only.
			for j := range a.Pix {
				v := int(a.Pix[j]) - int(b.Pix[j])
				if v > 1 || v < -1 {
					t.Fatalf("text differs %q %s byte %d %d", s, kind, j, v)
				}
			}
		}
	}
}
func TestFrameReuseMatchesAllocated(t *testing.T) {
	defer clearTextCache()
	f := frame{}
	for _, portrait := range []bool{false, false, true, true, false} {
		p := prefsData{Portrait: portrait}
		m := metrics{CPU: 1, Used: 400 << 20, Total: 3500 << 20, DiskTotal: 109 << 30, Battery: 100, BatteryVoltage: 4.2}
		im := f.nextFrame(portrait)
		prior := f.last
		got := renderHubInto(im, m, state{}, p, locationConfig{}, weatherState{}, netHistory{}, true)
		want := renderHub(m, state{}, p, locationConfig{}, weatherState{}, netHistory{}, true)
		if got == prior || !bytes.Equal(got.Pix, want.Pix) {
			t.Fatal("reused frame differs from allocated")
		}
		f.last, f.spare = got, prior
	}
}
func BenchmarkHUDReused(b *testing.B) {
	m := metrics{CPU: 0.7, Used: 385 << 20, Total: 3572 << 20, DiskTotal: 109 << 30, Battery: 100, BatteryVoltage: 4.2}
	for j := 0; j < 64; j++ {
		m.History = append(m.History, 0.5)
		m.RAMHistory = append(m.RAMHistory, 11)
	}
	f := frame{}
	b.ReportAllocs()
	b.ResetTimer()
	for j := 0; j < b.N; j++ {
		im := f.nextFrame(false)
		prior := f.last
		m.CPU = float64(j%5)/10 + 0.5
		renderHubInto(im, m, state{}, prefsData{}, locationConfig{}, weatherState{}, netHistory{}, true)
		f.last, f.spare = im, prior
	}
}
