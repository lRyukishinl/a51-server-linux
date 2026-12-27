package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFourHubs(t *testing.T) {
	m := metrics{CPU: 12, Used: 400 << 20, Total: 3500 << 20, DiskUsed: 512 << 20, DiskTotal: 109 << 30, SwapTotal: 5 << 30, Temp: 38, Battery: 80, IP: "192.168.1.50", If: "wlan0", Up: "00d 00h 01m", Cores: 8, Online: true, History: []float64{2, 5, 12}}
	c := locationConfig{City: "Example", Timezone: "UTC", Latitude: 1, Longitude: 2}
	w := weatherState{Temp: 24, Min: 18, Max: 27, Code: 2, At: time.Now(), Valid: true, Location: locationKey(c)}
	for h := 0; h < 4; h++ {
		im := renderHub(m, state{}, prefsData{Hub: h, Brightness: 128, ClockControls: true}, c, w, netHistory{[]float64{20, 30}, []float64{7, 9}}, true)
		if im.Bounds() != image.Rect(0, 0, W, H) {
			t.Fatalf("hub %d: bad bounds", h)
		}
		if im.RGBAAt(22+h*198+8, 95) != neon {
			t.Fatalf("hub %d: selected tab not highlighted", h)
		}
	}
}
func TestTouchRange(t *testing.T) {
	a := absInfo{Min: 0, Max: 4095}
	if mapAbs(0, a, W) != 0 || mapAbs(4095, a, W) != W-1 {
		t.Fatal("touch coordinates not clamped")
	}
	if mapAbs(-10, a, H) != 0 || mapAbs(8000, a, H) != H-1 {
		t.Fatal("out-of-range touch")
	}
}
func TestWeatherCodes(t *testing.T) {
	if describeWeather(1) != "CÉU QUASE LIMPO" || describeWeather(2) != "PARCIALMENTE NUBLADO" {
		t.Fatal("clear and partly cloudy weather must be distinct")
	}
	if describeWeather(0) != "CÉU LIMPO" || describeWeather(3) != "NUBLADO" || describeWeather(95) != "TROVOADAS" {
		t.Fatal("incorrect weather map")
	}
}
func TestSettingsPersistence(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "state.json")
	want := prefsData{Hub: 3, Flip: true, Eco: true, Brightness: 200}
	if e := jsonWrite(p, want); e != nil {
		t.Fatal(e)
	}
	var got prefsData
	jsonRead(p, &got)
	if got != want {
		t.Fatalf("got %+v", got)
	}
	if _, e := os.Stat(p + ".tmp"); !os.IsNotExist(e) {
		t.Fatal("temporary file leaked")
	}
}

func TestClockFullscreen(t *testing.T) {
	im := renderHub(metrics{}, state{}, prefsData{Hub: 1}, locationConfig{}, weatherState{}, netHistory{}, false)
	if im.RGBAAt(22+198+8, 95) != hex(0x020605) {
		t.Fatal("fullscreen clock should hide tabs")
	}
}
