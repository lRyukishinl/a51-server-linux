package main

import (
	"bytes"
	"image"
	"testing"
)

func TestCPUClockReadAndFormat(t *testing.T) {
	base := "/sys/devices/system/cpu/cpufreq/policy0/"
	data := map[string]string{base + "scaling_cur_freq": "1118000\n", base + "scaling_max_freq": "1456000"}
	read := func(path string) string { return data[path] }
	got := readCPUClock(read, "policy0")
	if got.Current != 1118000 || got.Limit != 1456000 || clockPair(got) != "1.118 / 1.456" {
		t.Fatalf("bad group: %+v %s", got, clockPair(got))
	}
	if clockPair(readCPUClock(read, "policy4")) != "-- / --" {
		t.Fatal("missing clocks misreported")
	}
	data[base+"scaling_max_freq"] = "10000001"
	data[base+"scaling_cur_freq"] = "-1"
	if clockPair(readCPUClock(read, "policy0")) != "-- / --" {
		t.Fatal("invalid clocks misreported")
	}
}

func TestCPUClockBothLayoutsUpdate(t *testing.T) {
	m := metrics{CPU: 42, Cores: 8, Temp: 50, LittleClock: cpuClock{1118000, 1456000}, BigClock: cpuClock{1352000, 1768000}}
	for _, portrait := range []bool{false, true} {
		p := prefsData{Portrait: portrait}
		a := renderHub(m, state{}, p, locationConfig{}, weatherState{}, netHistory{}, false)
		changed := m
		changed.BigClock.Current = 1508000
		b := renderHub(changed, state{}, p, locationConfig{}, weatherState{}, netHistory{}, false)
		r := image.Rect(31, 346, 379, 405)
		if portrait {
			r = image.Rect(33, 370, 506, 413)
		}
		if bytes.Equal(a.SubImage(r).(*image.RGBA).Pix, b.SubImage(r).(*image.RGBA).Pix) {
			t.Fatalf("clock display did not change (portrait=%t)", portrait)
		}
	}
}
