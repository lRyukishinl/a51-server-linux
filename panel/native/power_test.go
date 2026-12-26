package main

import (
	"testing"
	"time"
)

func TestSupplyReading(t *testing.T) {
	cases := []struct {
		values map[string]string
		want   powerReading
	}{
		{map[string]string{"usb/online": "1", "ac/online": "0", "battery/status": "Not charging", "battery/online": "4"}, powerReading{true, true}},
		{map[string]string{"usb/online": "0", "ac/online": "0", "wireless/online": "0", "battery/online": "4"}, powerReading{true, false}},
		{map[string]string{"ac/online": "1", "usb/online": "0"}, powerReading{true, true}},
		{map[string]string{"battery/status": "Charging"}, powerReading{true, true}},
		{map[string]string{"battery/status": "Discharging"}, powerReading{true, false}},
		{map[string]string{"battery/status": "Not charging"}, powerReading{}},
	}
	for _, c := range cases {
		got := readPowerSupply(func(k string) string { return c.values[k[len("/sys/class/power_supply/"):]] })
		if got != c.want {
			t.Fatalf("power reading %v != %v", got, c.want)
		}
	}
}
func TestPowerOutageRestoresPreference(t *testing.T) {
	now := time.Unix(1, 0)
	on, off := powerReading{true, true}, powerReading{true, false}
	for _, initialEco := range []bool{false, true} {
		eco := initialEco
		d := displayPower{current: on}
		if d.shouldOn(eco, now) == eco {
			t.Fatal("incorrect initial state")
		}
		d.observe(off)
		if d.onBattery() {
			t.Fatal("single sample lost power")
		}
		d.observe(on)
		d.observe(off)
		d.observe(off)
		if d.shouldOn(eco, now) {
			t.Fatal("screen stays on during outage")
		}
		d.request(true, &eco, now)
		if !d.shouldOn(eco, now.Add(29*time.Second)) || d.shouldOn(eco, now.Add(30*time.Second)) {
			t.Fatal("preview duration wrong")
		}
		if eco != initialEco {
			t.Fatal("battery preview changed AC preference")
		}
		d.observe(on)
		d.observe(on)
		if d.shouldOn(eco, now.Add(time.Minute)) == initialEco {
			t.Fatal("did not restore original screen state")
		}
	}
}
func TestPowerUnknownAndCancelPreview(t *testing.T) {
	now := time.Unix(1, 0)
	eco := false
	d := displayPower{current: powerReading{true, false}}
	d.observe(powerReading{})
	if !d.onBattery() || d.shouldOn(eco, now) {
		t.Fatal("unknown sample changed stable state")
	}
	d.request(true, &eco, now)
	d.request(false, &eco, now.Add(time.Second))
	if d.shouldOn(eco, now.Add(2*time.Second)) || eco {
		t.Fatal("preview cancellation did not preserve AC preference")
	}
}
