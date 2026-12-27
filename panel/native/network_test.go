package main

import (
	"bytes"
	"image"
	"os"
	"testing"
)

func TestSSIDDecodeAndFallback(t *testing.T) {
	if v := decodeSSID([]byte("Example-SSID\x00"), 13, 1); v != "Example-SSID" {
		t.Fatalf("SSID not decoded: %q", v)
	}
	if decodeSSID([]byte("Old"), 3, 0) != "" {
		t.Fatal("inactive SSID retained")
	}
	if decodeSSID([]byte("short"), 20, 1) != "" {
		t.Fatal("out-of-range SSID accepted")
	}
	if v := decodeSSID([]byte{'a', 10, 255}, 3, 1); v != "a��" {
		t.Fatal("unsafe octets not sanitized")
	}
}
func TestNetworkLabels(t *testing.T) {
	for _, x := range []struct {
		m                    metrics
		status, detail, icon string
	}{
		{metrics{Online: true, If: "wlan0", SSID: "Example"}, "WI-FI ATIVO", "SSID: Example", "wifi"},
		{metrics{Online: true, If: "wlan0"}, "WI-FI ATIVO", "SSID: INDISPONÍVEL", "wifi"},
		{metrics{Online: true, If: "usb0", SSID: "Old"}, "USB ATIVO", "INTERFACE: USB0", "network"},
		{metrics{Online: true, If: "eth0"}, "ETHERNET ATIVA", "INTERFACE: ETH0", "network"},
		{metrics{If: "wlan0", SSID: "Old"}, "OFFLINE", "SEM CONEXÃO LOCAL", "network"},
	} {
		if netStatus(x.m) != x.status || netDetail(x.m) != x.detail || netIcon(x.m) != x.icon {
			t.Fatalf("wrong network labels: %+v", x)
		}
	}
}
func imagesEqualRegion(a, b *image.RGBA, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		ia, ib := a.PixOffset(r.Min.X, y), b.PixOffset(r.Min.X, y)
		if !bytes.Equal(a.Pix[ia:ia+r.Dx()*4], b.Pix[ib:ib+r.Dx()*4]) {
			return false
		}
	}
	return true
}
func TestSSIDChangesRelevantHUDs(t *testing.T) {
	a := metrics{Online: true, If: "wlan0", IP: "192.0.2.10", SSID: "Example-One"}
	b := a
	b.SSID = "Example-Two"
	for _, mode := range []struct {
		portrait bool
		hub      int
		r        image.Rectangle
	}{
		{false, 0, image.Rect(800, 314, 1170, 337)},
		{false, 1, image.Rect(0, 471, W, 511)},
		{false, 2, image.Rect(812, 213, 1169, 244)},
		{true, 0, image.Rect(30, 859, 510, 887)},
		{true, 1, image.Rect(20, 945, 520, 983)},
		{true, 2, image.Rect(30, 761, 510, 793)},
	} {
		p := prefsData{Portrait: mode.portrait, Hub: mode.hub}
		base := renderHub(a, state{}, p, locationConfig{}, weatherState{}, netHistory{}, false)
		changed := renderHub(b, state{}, p, locationConfig{}, weatherState{}, netHistory{}, false)
		if imagesEqualRegion(base, changed, mode.r) {
			t.Fatalf("SSID change invisible in hub %d portrait=%t", mode.hub, mode.portrait)
		}
	}
}

// Opt-in on the A51 only. Do not print selected SSID, IP or credentials.
func TestLiveWiFiProbe(t *testing.T) {
	if os.Getenv("A51_HUD_LIVE_WIFI") != "1" {
		t.Skip("opt-in real device only")
	}
	c := collector{}
	m := c.sample()
	if m.If != "wlan0" || !m.Online || m.SSID == "" || m.SSID != queryWiFiSSID("wlan0") || netStatus(m) != "WI-FI ATIVO" {
		t.Fatal("Wi-Fi active SSID not confirmed")
	}
}
