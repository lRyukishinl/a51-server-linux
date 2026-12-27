package main

import (
	"flag"
	"fmt"
	"image/png"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"
)

var profileRender bool

func main() {
	flag.BoolVar(&profileRender, "profile-render", false, "print optional framebuffer timing diagnostics")
	preview := flag.String("preview", "", "render sample PNG")
	portraitPreview := flag.Bool("portrait", false, "render portrait preview")
	previewHub := flag.Int("hub", 0, "preview hub: 0 monitor, 1 clock, 2 network, 3 health")
	configure := flag.Bool("configure-city", false, "choose city and timezone")
	flag.Parse()
	if *configure {
		if e := configureCity(); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	if *preview != "" {
		m := metrics{CPU: 12.4, LittleClock: cpuClock{Current: 1118000, Limit: 1456000}, BigClock: cpuClock{Current: 1352000, Limit: 1768000}, Used: 418 * 1048576, Total: 3572 * 1048576, DiskUsed: 520 * 1048576, DiskTotal: 109 * 1073741824, DiskAvailable: 102 * 1073741824, BatteryTemp: 36.1, BatteryVoltage: 4.1, BatteryCurrent: -120, BatteryCurrentValid: true, ChargeLimit: 80, BatteryState: "PAUSADA", PowerKnown: true, ExternalPower: true, Signal: "-62 dBm", SSID: "WiFi-Exemplo", RXTotal: 230 << 20, TXTotal: 35 << 20, Available: 2890 << 20, MaxBrightness: 365, SwapTotal: 5.3 * 1073741824, Temp: 40, Battery: 80, IP: "192.0.2.10", If: "wlan0", Up: "00d 00h 23m", Cores: 8, Online: true, RX: 240000, TX: 127000}
		n := netHistory{}
		for j := 0; j < 64; j++ {
			m.History = append(m.History, 12+7*math.Sin(float64(j)*.4)+9*math.Sin(float64(j)*.13))
			m.RAMHistory = append(m.RAMHistory, 11+1.4*math.Sin(float64(j)*.18))
			n.RX = append(n.RX, 240000+200000*math.Sin(float64(j)*.2))
			n.TX = append(n.TX, 127000+100000*math.Sin(float64(j)*.4))
		}
		loc := locationConfig{City: "Cidade exemplo", Region: "Estado", Country: "Brasil", Latitude: 0, Longitude: 0, Timezone: "America/Sao_Paulo"}
		w := weatherState{Temp: 28, Min: 18, Max: 30, Code: 2, At: time.Now(), Valid: true, Location: locationKey(loc)}
		f, e := os.Create(*preview)
		if e != nil {
			panic(e)
		}
		defer f.Close()
		if e = png.Encode(f, renderHub(m, state{}, prefsData{Hub: *previewHub, Portrait: *portraitPreview}, loc, w, n, true)); e != nil {
			panic(e)
		}
		return
	}
	p := loadPrefs()
	var menuUntil time.Time
	loc := loadLocation()
	var w weatherState
	jsonRead(weatherPath, &w)
	if w.Location != locationKey(loc) {
		w = weatherState{}
	}
	var lastTry time.Time
	fetching := false
	weatherCh := make(chan weatherState, 1)
	refreshWeather := func() {
		if p.Hub != 1 || loc.City == "" || fetching {
			return
		}
		if w.Valid && time.Since(w.At) < 30*time.Minute {
			return
		}
		if time.Since(lastTry) < 10*time.Minute {
			return
		}
		lastTry = time.Now()
		fetching = true
		go func() {
			a, e := fetchWeather(loc)
			if e != nil {
				fmt.Fprintln(os.Stderr, "weather:", e)
				weatherCh <- weatherState{}
				return
			}
			weatherCh <- a
		}()
	}
	var fb *frame
	maxb := int(num("/sys/class/backlight/panel/max_brightness"))
	if maxb < 1 {
		maxb = 365
	}
	saved := p.Brightness
	if saved < 1 {
		saved = int(num("/sys/class/backlight/panel/brightness"))
	}
	if saved < 1 {
		saved = 128
	}
	if saved > maxb {
		saved = maxb
	}
	p.Brightness = saved
	policy := displayPower{current: readPowerSupply(read)}
	active := policy.shouldOn(p.Eco, time.Now())
	if active {
		var e error
		fb, e = openFrame()
		if e != nil {
			panic(e)
		}
		brightness(saved)
	} else {
		brightness(0)
	}
	defer func() {
		if fb != nil {
			fb.close()
		}
	}()
	taps := make(chan tap, 8)
	go input("sec_touchscreen", false, taps)
	go input("gpio_keys", true, taps)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGUSR2)
	c := collector{}
	s := state{}
	m := c.sample()
	n := netHistory{}
	lastSample := time.Now()
	ssh := sshListening()
	sample := func() {
		if time.Since(lastSample) > 12*time.Second {
			n = netHistory{}
		}
		previousIf := m.If
		m = c.sample()
		if previousIf != m.If {
			n = netHistory{}
		}
		n.RX = append(n.RX, m.RX)
		n.TX = append(n.TX, m.TX)
		if len(n.RX) > 64 {
			n.RX = n.RX[len(n.RX)-64:]
			n.TX = n.TX[len(n.TX)-64:]
		}
		lastSample = time.Now()
		ssh = sshListening()
	}
	save := func() {
		if e := jsonWrite(prefsPath, p); e != nil {
			fmt.Fprintln(os.Stderr, e)
		}
	}
	legacyRefresher := true
	refreshChecked := false
	legacyControl := func(on bool) {
		cmd := "stop"
		if on {
			cmd = "start"
		}
		if e := exec.Command("/sbin/rc-service", "msm-fb-refresher", cmd).Run(); e != nil {
			fmt.Fprintln(os.Stderr, "display refresher", cmd, e)
		}
		legacyRefresher = on
		refreshChecked = true
	}
	lastClockMinute := int64(-1)
	redraw := func() {
		if fb != nil {
			begin := time.Now()
			var r0, r1 syscall.Rusage
			if profileRender {
				_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r0)
			}
			im := renderHubInto(fb.nextFrame(p.Portrait), m, s, p, loc, w, n, ssh)
			rendered := time.Now()
			panOK := fb.show(im, p.Flip)
			if profileRender {
				_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r1)
				u := r1.Utime.Nano() - r0.Utime.Nano()
				s := r1.Stime.Nano() - r0.Stime.Nano()
				fmt.Fprintf(os.Stderr, "redraw render=%s total=%s user=%s sys=%s hub=%d portrait=%t\n", rendered.Sub(begin), time.Since(begin), time.Duration(u), time.Duration(s), p.Hub, p.Portrait)
			}
			lastClockMinute = time.Now().Unix() / 60
			if panOK && (!refreshChecked || legacyRefresher) {
				legacyControl(false)
				fmt.Fprintln(os.Stderr, "display: on-demand refresh enabled")
			}
			if !panOK && (!refreshChecked || !legacyRefresher) {
				legacyControl(true)
				fmt.Fprintln(os.Stderr, "display: legacy refresher fallback")
			}
			refreshWeather()
		}
	}
	switchScreen := func(on bool) {
		if on == active {
			return
		}
		s = state{} // never carry a destructive confirmation across sleep
		p.ClockControls = false
		if on {
			var e error
			fb, e = openFrame()
			if e != nil {
				fmt.Fprintln(os.Stderr, e)
				return
			}
			active = true
			brightness(saved)
			sample()
			redraw()
		} else {
			active = false
			if fb != nil {
				fb.close()
				fb = nil
			}
			brightness(0)
			legacyControl(false)
			refreshChecked = false
			clearClockGlyph()
			clearTextCache()
			debug.FreeOSMemory()
		}
	}
	requestScreen := func(on bool) {
		prior := p.Eco
		policy.request(on, &p.Eco, time.Now())
		if prior != p.Eco {
			save()
		}
		switchScreen(policy.shouldOn(p.Eco, time.Now()))
	}
	lastPowerCheck := time.Now()
	if !active {
		legacyControl(false)
		refreshChecked = false
	}
	redraw()
	for {
		select {
		case ev := <-sig:
			if ev == syscall.SIGUSR1 {
				requestScreen(!active)
				continue
			}
			if ev == syscall.SIGUSR2 {
				requestScreen(true)
				continue
			}
			if policy.onBattery() || p.Eco {
				brightness(0)
				legacyControl(false)
			} else {
				brightness(saved)
				legacyControl(true)
			}
			return
		case a := <-weatherCh:
			fetching = false
			if a.Valid {
				w = a
				_ = jsonWrite(weatherPath, w)
			}
			if active && p.Hub == 1 {
				redraw()
			}
		case <-tick.C:
			now := time.Now()
			if now.Sub(lastPowerCheck) >= 2*time.Second {
				policy.observe(readPowerSupply(read))
				lastPowerCheck = now
			}
			switchScreen(policy.shouldOn(p.Eco, now))
			if active {
				dirty := false
				// Reacquire tty1 promptly if getty resets KD_GRAPHICS at boot.
				if fb != nil && fb.ensureGraphics() {
					fb.last = nil
					dirty = true
				}
				if p.Hub == 1 && p.ClockControls && s.confirm == "" && time.Now().After(menuUntil) {
					p.ClockControls = false
					dirty = true
				}
				if time.Since(lastSample) >= 5*time.Second {
					sample()
					dirty = true
				}
				if s.confirm != "" && time.Now().After(s.until) {
					s = state{}
					dirty = true
				}
				if dirty || (p.Hub == 1 && time.Now().Unix()/60 != lastClockMinute) {
					redraw()
				}
			}
		case t := <-taps:
			if t.power {
				requestScreen(!active)
				continue
			}
			if !active {
				continue
			}
			if t.rotate {
				s = state{}
				cycleOrientation(&p)
				save()
				redraw()
				continue
			}
			if t.next {
				s = state{}
				p.Hub = (p.Hub + 1) % len(hubNames)
				p.ClockControls = false
				save()
				redraw()
				continue
			}
			if p.Portrait {
				t = portraitControlTap(t, s.confirm != "")
			} else if p.Flip {
				t.x = W - 1 - t.x
				t.y = H - 1 - t.y
			}
			if p.Hub == 1 && s.confirm == "" {
				if !p.ClockControls {
					p.ClockControls = true
					menuUntil = time.Now().Add(10 * time.Second)
					redraw()
					continue
				}
				menuUntil = time.Now().Add(10 * time.Second)
			}
			if s.confirm != "" {
				if time.Now().After(s.until) {
					s = state{}
					redraw()
					continue
				}
				if t.y >= 291 && t.y < 345 && t.x >= 314 && t.x < 590 {
					s = state{}
					redraw()
					continue
				}
				if t.y >= 291 && t.y < 345 && t.x >= 610 && t.x < 886 {
					act := s.confirm
					s = state{}
					if act == "reiniciar" {
						if e := exec.Command("/sbin/reboot").Start(); e != nil {
							fmt.Fprintln(os.Stderr, "reboot:", e)
						}
					} else if act == "desligar" {
						if e := exec.Command("/sbin/poweroff").Start(); e != nil {
							fmt.Fprintln(os.Stderr, "poweroff:", e)
						}
					}
					redraw()
					continue
				}
				continue
			}
			if t.y >= 82 && t.y < 115 && ((t.x >= 825 && t.x < 867) || (t.x >= 1016 && t.x < 1058)) {
				step := maxb / 10
				if step < 1 {
					step = 1
				}
				if t.x < 900 {
					saved -= step
				} else {
					saved += step
				}
				if saved < 10 {
					saved = 10
				}
				if saved > maxb {
					saved = maxb
				}
				p.Brightness = saved
				brightness(saved)
				save()
				redraw()
				continue
			}
			if t.y >= 82 && t.y < 115 && t.x >= 22 && t.x < 814 {
				h := (t.x - 22) / 198
				if h >= 0 && h < 4 && t.x < 22+h*198+188 {
					p.Hub = h
					p.ClockControls = false
					save()
					redraw()
				}
				continue
			}
			if t.y < 481 || t.y > 527 {
				continue
			}
			if t.x >= 22 && t.x < 309 {
				cycleOrientation(&p)
				save()
				redraw()
				continue
			}
			if t.x >= 320 && t.x < 586 {
				requestScreen(false)
				continue
			}
			if t.x >= 597 && t.x < 874 {
				s = state{"reiniciar", time.Now().Add(15 * time.Second)}
				redraw()
				continue
			}
			if t.x >= 886 && t.x < 1178 {
				s = state{"desligar", time.Now().Add(15 * time.Second)}
				redraw()
			}
		}
	}
}
