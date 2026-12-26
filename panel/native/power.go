package main

import (
	"strconv"
	"strings"
	"time"
)

type powerReading struct{ known, external bool }

// USB or AC can power the system even when a charge cap pauses the battery.
// Never use battery/online or battery percentage as the external power signal:
// Samsung uses a driver-specific enum for battery/online.
func readPowerSupply(r func(string) string) powerReading {
	known := false
	for _, name := range []string{"ac", "usb", "wireless"} {
		if v, err := strconv.Atoi(strings.TrimSpace(r("/sys/class/power_supply/" + name + "/online"))); err == nil && v >= 0 {
			known = true
			if v > 0 {
				return powerReading{true, true}
			}
		}
	}
	if known {
		return powerReading{true, false}
	}
	switch strings.ToLower(strings.TrimSpace(r("/sys/class/power_supply/battery/status"))) {
	case "charging":
		return powerReading{true, true}
	case "discharging":
		return powerReading{true, false}
	}
	return powerReading{}
}

const batteryPreviewDuration = 30 * time.Second

type displayPower struct {
	current, pending powerReading
	count            int
	wakeUntil        time.Time
}

func (d *displayPower) onBattery() bool { return d.current.known && !d.current.external }
func (d *displayPower) observe(r powerReading) {
	// A transient unreadable sensor should not undo a confirmed power state.
	if !r.known {
		d.count = 0
		return
	}
	if r == d.current {
		d.count = 0
		return
	}
	if r != d.pending {
		d.pending = r
		d.count = 1
		return
	}
	d.count++
	if d.count >= 2 {
		d.current = r
		d.count = 0
		d.wakeUntil = time.Time{}
	}
}
func (d *displayPower) shouldOn(manualEco bool, now time.Time) bool {
	if d.onBattery() {
		return !d.wakeUntil.IsZero() && now.Before(d.wakeUntil)
	}
	return !manualEco
}
func (d *displayPower) request(on bool, manualEco *bool, now time.Time) {
	if d.onBattery() {
		if on {
			d.wakeUntil = now.Add(batteryPreviewDuration)
		} else {
			d.wakeUntil = time.Time{}
		}
		return // Do not save a temporary battery preview as the AC preference.
	}
	*manualEco = !on
}
