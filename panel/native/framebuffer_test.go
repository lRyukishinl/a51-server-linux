package main

import (
	"bytes"
	"image"
	"testing"
)

func TestDirtyRegions(t *testing.T) {
	old := image.NewRGBA(image.Rect(0, 0, W, H))
	cur := image.NewRGBA(old.Bounds())
	rect(old, 0, 0, W, H, bg)
	rect(cur, 0, 0, W, H, bg)
	rect(cur, 57, 28, 9, 7, neon)
	rect(cur, W-9, H-7, 9, 7, white)
	if len(renderRegions(old, old)) != 0 {
		t.Fatal("unchanged frame marked dirty")
	}
	regions := renderRegions(old, cur)
	if len(regions) != 5 {
		t.Fatalf("expected 5 changed tiles; got %d", len(regions))
	}
	for _, flip := range []bool{false, true} {
		for _, size := range [][2]uint32{{1080, 2400}, {107, 231}} {
			v := fbinfo{Xres: size[0], Yres: size[1], Xvirt: size[0], Yvirt: size[1] * 2, BPP: 32, Red: bitfield{16, 8, 0}, Green: bitfield{8, 8, 0}, Blue: bitfield{0, 8, 0}, Transp: bitfield{24, 8, 0}}
			stride := int(v.Xres)*4 + 16
			a := frame{v: v, stride: stride, mem: make([]byte, stride*int(v.Yvirt))}
			b := frame{v: v, stride: stride, mem: make([]byte, stride*int(v.Yvirt))}
			a.paintRegion(old, flip, old.Bounds())
			for _, r := range regions {
				a.paintRegion(cur, flip, r)
			}
			b.paintRegion(cur, flip, cur.Bounds())
			if !bytes.Equal(a.mem, b.mem) {
				t.Fatalf("partial differs from full: flip=%v size=%v", flip, size)
			}
		}
	}
}

func TestOverwrittenFramebuffer(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, W, H))
	rect(im, 0, 0, W, H, bg)
	rect(im, 0, 0, 700, 90, neon)
	v := fbinfo{Xres: 100, Yres: 240, Xvirt: 100, Yvirt: 480, BPP: 32, Red: bitfield{16, 8, 0}, Green: bitfield{8, 8, 0}, Blue: bitfield{0, 8, 0}, Transp: bitfield{24, 8, 0}}
	for _, flip := range []bool{false, true} {
		stride := int(v.Xres) * 4
		b := frame{v: v, stride: stride, mem: make([]byte, stride*int(v.Yvirt))}
		b.paintRegion(im, flip, im.Bounds())
		if !b.framebufferMatches(im, flip) {
			t.Fatal("intact frame detected as overwritten")
		}
		// Simulate getty clearing one page after the last complete draw.
		clear(b.mem[:stride*int(v.Yres)])
		if b.framebufferMatches(im, flip) {
			t.Fatal("missed overwritten page")
		}
		b.paintRegion(im, flip, im.Bounds())
		if !b.framebufferMatches(im, flip) {
			t.Fatal("repaint did not restore frame")
		}
	}
}
