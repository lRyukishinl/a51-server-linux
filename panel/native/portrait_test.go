package main

import (
	"bytes"
	"image"
	"testing"
)

func TestPortraitHubsAndOrientation(t *testing.T) {
	p := prefsData{}
	cycleOrientation(&p)
	if !p.Flip || p.Portrait {
		t.Fatal("second paysage")
	}
	cycleOrientation(&p)
	if p.Flip || !p.Portrait {
		t.Fatal("portrait mode")
	}
	for h := 0; h < 4; h++ {
		p.Hub = h
		p.ClockControls = true
		im := renderHub(metrics{Battery: 100, BatteryVoltage: 4.21}, state{}, p, locationConfig{}, weatherState{}, netHistory{}, true)
		if im.Bounds() != image.Rect(0, 0, H, W) {
			t.Fatalf("portrait bounds %v", im.Bounds())
		}
		if im.RGBAAt(20+h*125+8, 127) != neon {
			t.Fatalf("tab %d not highlighted", h)
		}
	}
	cycleOrientation(&p)
	if p.Flip || p.Portrait {
		t.Fatal("return to first landscape")
	}
}
func TestPortraitControls(t *testing.T) {
	at := func(x, y int, confirm bool) tap { return portraitControlTap(tap{x: y, y: H - 1 - x}, confirm) }
	for j := 0; j < 4; j++ {
		v := at(80+j*125, 125, false)
		if v.x != 22+j*198+90 || v.y != 98 {
			t.Fatalf("tab %d wrong: %v", j, v)
		}
	}
	for _, a := range []struct {
		x, y, wx, wy int
		modal        bool
	}{
		{50, 177, 845, 98, false}, {275, 177, 1036, 98, false},
		{140, 1093, 165, 505, false}, {400, 1093, 450, 505, false},
		{140, 1156, 730, 505, false}, {400, 1156, 1030, 505, false},
		{140, 694, 450, 315, true}, {400, 694, 750, 315, true},
		{400, 1156, -1, -1, true}, {400, 694, -1, -1, false},
		{270, 1093, -1, -1, false}, {25, 400, -1, -1, false},
	} {
		v := at(a.x, a.y, a.modal)
		if v.x != a.wx || v.y != a.wy {
			t.Fatalf("mapping %+v -> %+v", a, v)
		}
	}
}
func TestPortraitPartialFramebuffer(t *testing.T) {
	old := image.NewRGBA(image.Rect(0, 0, H, W))
	cur := image.NewRGBA(old.Bounds())
	rect(old, 0, 0, H, W, bg)
	rect(cur, 0, 0, H, W, bg)
	rect(cur, 57, 28, 9, 7, neon)
	rect(cur, H-9, W-7, 9, 7, white)
	regs := renderRegions(old, cur)
	if len(regs) != 5 {
		t.Fatalf("changed tile count %d", len(regs))
	}
	for _, size := range [][2]uint32{{1080, 2400}, {107, 231}} {
		v := fbinfo{Xres: size[0], Yres: size[1], Xvirt: size[0], Yvirt: size[1] * 2, BPP: 32, Red: bitfield{16, 8, 0}, Green: bitfield{8, 8, 0}, Blue: bitfield{0, 8, 0}, Transp: bitfield{24, 8, 0}}
		stride := int(v.Xres)*4 + 16
		a := frame{v: v, stride: stride, mem: make([]byte, stride*int(v.Yvirt))}
		b := frame{v: v, stride: stride, mem: make([]byte, stride*int(v.Yvirt))}
		a.paintRegion(old, false, old.Bounds())
		for _, r := range regs {
			a.paintRegion(cur, false, r)
		}
		b.paintRegion(cur, false, cur.Bounds())
		if !bytes.Equal(a.mem, b.mem) || !a.framebufferMatches(cur, false) {
			t.Fatal("portrait repaint mismatch")
		}
		clear(a.mem[:stride*int(v.Yres)])
		if a.framebufferMatches(cur, false) {
			t.Fatal("missed corrupted portrait page")
		}
	}
}
func TestBatteryVoltageWarning(t *testing.T) {
	m := metrics{Battery: 100, PowerKnown: true, BatteryVoltage: 3.55}
	if batteryWarning(m) == "" {
		t.Fatal("low voltage must be flagged despite 100%")
	}
	m.ExternalPower = true
	if batteryWarning(m) != "" {
		t.Fatal("false positive externally powered")
	}
	m.ExternalPower = false
	m.BatteryVoltage = -1
	if batteryWarning(m) != "" {
		t.Fatal("unavailable voltage flagged low")
	}
}
