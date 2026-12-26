package main

import (
	"bytes"
	"image"
	"testing"
	"time"
)

func TestCPUUsage(t *testing.T) {
	tests := []struct {
		a, b cpuSample
		want float64
	}{
		{cpuSample{100, 90}, cpuSample{200, 188}, 2},
		{cpuSample{}, cpuSample{100, 90}, 0},
		{cpuSample{100, 90}, cpuSample{90, 80}, 0},
		{cpuSample{100, 90}, cpuSample{200, 80}, 0},
		{cpuSample{100, 90}, cpuSample{150, 150}, 0},
	}
	for _, v := range tests {
		if got := cpuUsage(v.a, v.b); got != v.want {
			t.Fatalf("got %v want %v", got, v.want)
		}
	}
}
func TestTouchTracker(t *testing.T) {
	a := absInfo{Min: 0, Max: 4095}
	var s touchTracker
	event := func(typ, code uint16, v int32) (tap, bool) { return s.event(typ, code, v, a, a) }
	event(3, 57, 1)
	event(3, 53, 1000)
	event(3, 54, 2000)
	event(3, 47, 1)
	event(3, 57, 2)
	event(3, 53, 4000)
	event(3, 54, 4000)
	if _, ok := event(3, 57, -1); ok {
		t.Fatal("secondary finger triggered tap")
	}
	event(3, 47, 0)
	first, ok := event(3, 57, -1)
	if !ok || first.x != mapAbs(2000, a, W) || first.y != H-1-mapAbs(1000, a, H) {
		t.Fatal("primary tap incorrect")
	}
	event(3, 57, 3)
	second, ok := event(3, 57, -1)
	if !ok || first != second {
		t.Fatal("unchanged coordinate tap lost")
	}
	event(3, 57, 4)
	event(0, 3, 0)
	if _, ok := event(3, 57, -1); ok {
		t.Fatal("overflow produced a tap")
	}
	if mapAbs(-123, absInfo{}, W) != 0 || mapAbs(99999, absInfo{}, W) != W-1 {
		t.Fatal("fallback range not clamped")
	}
}

func TestFastAxisLines(t *testing.T) {
	for _, v := range [][4]int{{0, 0, 12, 0}, {12, 2, 0, 2}, {3, 12, 3, 0}, {3, 0, 3, 12}, {-3, 1, 5, 1}, {14, 14, 14, 14}} {
		a := image.NewRGBA(image.Rect(0, 0, 16, 16))
		b := image.NewRGBA(a.Bounds())
		line(a, v[0], v[1], v[2], v[3], neon)
		if v[0] == v[2] {
			for y := min(v[1], v[3]); y <= max(v[1], v[3]); y++ {
				rect(b, v[0], y, 2, 2, neon)
			}
		} else {
			for x := min(v[0], v[2]); x <= max(v[0], v[2]); x++ {
				rect(b, x, v[1], 2, 2, neon)
			}
		}
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatalf("line differs: %v", v)
		}
	}
}

func TestClockGlyphCache(t *testing.T) {
	defer clearClockGlyph()
	now := time.Date(2026, 1, 1, 10, 23, 0, 0, time.UTC)
	for _, controls := range []bool{false, true} {
		a := image.NewRGBA(image.Rect(0, 0, W, H))
		b := image.NewRGBA(a.Bounds())
		rect(a, 0, 0, W, H, hex(0x020605))
		rect(b, 0, 0, W, H, hex(0x020605))
		size := 172.0
		if controls {
			size = 140
		}
		center(a, W/2, 255, now.Format("15:04"), size, "b", white)
		drawClockTime(b, now, controls)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Fatal("cached clock differs")
		}
		prior := clockGlyph.img
		drawClockTime(b, now.Add(time.Second), controls)
		if clockGlyph.img != prior {
			t.Fatal("same minute rendered again")
		}
		drawClockTime(b, now.Add(time.Minute), controls)
		if clockGlyph.img == prior {
			t.Fatal("new minute did not render")
		}
	}
}
