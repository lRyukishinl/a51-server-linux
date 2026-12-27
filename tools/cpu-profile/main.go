package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Clock struct {
	Little int
	Big    int
}

// Only frequencies reported by the original A51 cpufreq policies.
var clocks = []Clock{{806000, 936000}, {1053000, 1144000}, {1118000, 1248000}, {1222000, 1352000}, {1326000, 1508000}, {1456000, 1664000}, {1638000, 1768000}, {1742000, 1898000}, {1742000, 1976000}, {1742000, 2080000}, {1742000, 2184000}, {1742000, 2314000}}

const little = "/sys/devices/system/cpu/cpufreq/policy0/"
const big = "/sys/devices/system/cpu/cpufreq/policy4/"

var zones = map[string]string{}
var coolPaths []string

type observation struct {
	valid                                            bool
	chip, battery, little, big, load, maxCore, slope float64
	cooling                                          int
	coolFor, age, idleFor                            time.Duration
}

func lower(level, steps int) int { return max(0, level-steps) }
func threshold(level int) float64 {
	if level < 5 {
		return 53
	}
	return 49
}
func next(level int, o observation) (int, string) {
	if !o.valid {
		return 0, "sensor-invalid"
	}
	if o.cooling > 0 {
		return 0, "native-thermal-cooling"
	}
	if o.chip >= 65 || o.battery >= 39 {
		return 0, "temperature-guard"
	}
	if o.chip >= 63 {
		return lower(level, 2), "chip-hot"
	}
	if o.battery >= 37.5 {
		return min(level, 1), "battery-warm"
	}
	if level >= 5 && (o.chip >= 57 || (o.chip >= 52 && o.slope >= 4)) {
		return lower(level, 1), "heat-rise"
	}
	if level >= 3 && o.chip >= 57 && o.slope >= 4 {
		return lower(level, 1), "fast-heat-rise"
	}
	if (o.chip >= 60 && o.age >= 2*time.Second) || (o.chip >= 59 && o.slope >= 2 && o.age >= time.Second) {
		return lower(level, 1), "chip-target"
	}
	demand := o.load >= 35 || o.maxCore >= 85
	if !demand {
		if level > 2 && o.idleFor >= 5*time.Second {
			return level - 1, "idle"
		}
		if level < 2 && o.chip <= 50 && o.battery < 36.5 && o.age >= 8*time.Second && o.coolFor >= 8*time.Second {
			return level + 1, "cool-recovery"
		}
		return level, "idle-hold"
	}
	if o.chip <= threshold(level) && o.battery < 36.5 && o.slope <= 0.5 && o.coolFor >= 10*time.Second && o.age >= 10*time.Second && level < len(clocks)-1 {
		return level + 1, "cool-demand-boost"
	}
	return level, "balanced-hold"
}
func number(p string) (int, error) {
	b, e := os.ReadFile(p)
	if e != nil {
		return 0, e
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}
func discover() error {
	all, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	for _, p := range all {
		b, e := os.ReadFile(p + "/type")
		if e == nil {
			zones[strings.TrimSpace(string(b))] = p + "/temp"
		}
	}
	for _, k := range []string{"BIG", "LITTLE", "G3D", "ISP", "battery"} {
		if zones[k] == "" {
			return fmt.Errorf("missing thermal sensor %s", k)
		}
	}
	all, _ = filepath.Glob("/sys/class/thermal/cooling_device*")
	for _, p := range all {
		b, e := os.ReadFile(p + "/type")
		if e == nil && strings.HasPrefix(strings.TrimSpace(string(b)), "thermal-cpufreq") {
			coolPaths = append(coolPaths, p+"/cur_state")
		}
	}
	if len(coolPaths) < 2 {
		return fmt.Errorf("native cpu cooling controls missing")
	}
	for _, p := range []string{little, big} {
		if _, e := number(p + "scaling_max_freq"); e != nil {
			return e
		}
	}
	return nil
}
func thermal() (o observation) {
	o.valid = true
	for _, k := range []string{"BIG", "LITTLE", "G3D", "ISP", "battery"} {
		n, e := number(zones[k])
		if e != nil || n < 5000 || n > 120000 {
			o.valid = false
			continue
		}
		t := float64(n) / 1000
		if k == "battery" {
			o.battery = t
		} else if t > o.chip {
			o.chip = t
		}
		if k == "BIG" {
			o.big = t
		}
		if k == "LITTLE" {
			o.little = t
		}
	}
	if n, e := number("/sys/class/power_supply/battery/temp"); e == nil && n >= 50 && n <= 1200 {
		o.battery = max(o.battery, float64(n)/10)
	}
	for _, p := range coolPaths {
		n, e := number(p)
		if e != nil || n < 0 {
			o.valid = false
			continue
		}
		o.cooling = max(o.cooling, n)
	}
	return
}

type counters struct{ total, idle uint64 }

func countersNow() (map[string]counters, error) {
	f, e := os.Open("/proc/stat")
	if e != nil {
		return nil, e
	}
	defer f.Close()
	r := map[string]counters{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		v := strings.Fields(s.Text())
		if len(v) < 9 || !strings.HasPrefix(v[0], "cpu") {
			break
		}
		if v[0] != "cpu" && !strings.HasPrefix(v[0], "cpu") {
			continue
		}
		var a counters
		for i := 1; i <= 8; i++ {
			n, e := strconv.ParseUint(v[i], 10, 64)
			if e != nil {
				return nil, e
			}
			a.total += n
			if i == 4 || i == 5 {
				a.idle += n
			}
		}
		r[v[0]] = a
	}
	if e := s.Err(); e != nil {
		return nil, e
	}
	if len(r) < 9 {
		return nil, fmt.Errorf("8-core counters missing")
	}
	return r, nil
}
func loads(old, new map[string]counters) (float64, float64) {
	total, maxcore := 0., 0.
	for k, n := range new {
		p, ok := old[k]
		if !ok || n.total <= p.total || n.idle < p.idle {
			continue
		}
		dt := n.total - p.total
		di := n.idle - p.idle
		if di > dt {
			continue
		}
		v := 100 * float64(dt-di) / float64(dt)
		if k == "cpu" {
			total = v
		} else if v > maxcore {
			maxcore = v
		}
	}
	return total, maxcore
}
func writeCap(path string, n int) error {
	f, e := os.OpenFile(path, os.O_WRONLY, 0)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(f, "%d\n", n)
	e2 := f.Close()
	if e != nil {
		return e
	}
	return e2
}
func actual() (int, int) {
	l, _ := number(little + "scaling_max_freq")
	b, _ := number(big + "scaling_max_freq")
	return l, b
}
func setCaps(target Clock, allowUp bool) error {
	l, le := number(little + "scaling_max_freq")
	b, be := number(big + "scaling_max_freq")
	readableL := le == nil && l > 0
	readableB := be == nil && b > 0
	// If either cap is unreadable, never increase the other one. The kernel
	// remains in control and the caller can retain known-safe downward caps.
	allowUp = allowUp && readableL && readableB
	// Drop big-core limits first. Never force an increase when the kernel is cooling.
	if readableB && (b > target.Big || (b < target.Big && allowUp)) {
		if e := writeCap(big+"scaling_max_freq", target.Big); e != nil {
			return e
		}
	}
	if readableL && (l > target.Little || (l < target.Little && allowUp)) {
		if e := writeCap(little+"scaling_max_freq", target.Little); e != nil {
			return e
		}
	}
	if !readableL || !readableB {
		return fmt.Errorf("current CPU cap unavailable")
	}
	return nil
}

type status struct {
	Level         int     `json:"level"`
	Reason        string  `json:"reason"`
	CPU           float64 `json:"cpu_percent"`
	PeakCore      float64 `json:"peak_core_percent"`
	Chip          float64 `json:"chip_c"`
	Battery       float64 `json:"battery_c"`
	NativeCooling int     `json:"native_cooling"`
	LittleCap     int     `json:"little_cap_khz"`
	BigCap        int     `json:"big_cap_khz"`
	ActualLittle  int     `json:"actual_little_khz"`
	ActualBig     int     `json:"actual_big_khz"`
	Updated       string  `json:"updated"`
	Valid         bool    `json:"sensors_valid"`
}

func saveStatus(level int, reason string, o observation, p string) {
	l, b := actual()
	c := clocks[level]
	v := status{level, reason, o.load, o.maxCore, o.chip, o.battery, o.cooling, c.Little, c.Big, l, b, time.Now().Format(time.RFC3339), o.valid}
	raw, _ := json.Marshal(v)
	_ = os.MkdirAll(filepath.Dir(p), 0755)
	tmp := p + ".tmp"
	if os.WriteFile(tmp, raw, 0644) == nil {
		_ = os.Rename(tmp, p)
	}
}
func main() {
	check := flag.Bool("check", false, "verify supported hardware and sensor availability without changing clocks")
	verbose := flag.Bool("verbose", false, "log transitions")
	duration := flag.Duration("duration", 0, "bounded test duration")
	restore := flag.Bool("restore-on-exit", false, "restore original limits only after safe cooling")
	statePath := flag.String("status", "/run/a51-cpu-profile/status.json", "status file")
	flag.Parse()
	if e := checkHardware(os.ReadFile); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if *check {
		if e := discover(); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		o := thermal()
		if !o.valid {
			fmt.Fprintln(os.Stderr, "thermal telemetry unavailable or invalid")
			os.Exit(1)
		}
		fmt.Printf("Compatible A51 frequency policies and sensors found. chip=%.1f C battery=%.1f C; no clock changes.\n", o.chip, o.battery)
		return
	}
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "run as root (or use --check for read-only validation)")
		os.Exit(1)
	}
	lock, e := acquireLock()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	defer lock.Close()
	if e := discover(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		_ = setCaps(clocks[0], false)
		os.Exit(1)
	}
	originalL, originalB := actual()
	o := thermal()
	level := 2
	if !o.valid || o.chip >= 55 || o.battery >= 37.5 || o.cooling > 0 {
		level = 0
	}
	if e := setCaps(clocks[level], o.valid && o.cooling == 0 && o.chip < 48 && o.battery < 36.5); e != nil {
		fmt.Fprintln(os.Stderr, e)
		_ = setCaps(clocks[0], false)
		os.Exit(1)
	}
	if *verbose {
		fmt.Printf("START level=%d caps=%v chip=%.1f battery=%.1f\n", level, clocks[level], o.chip, o.battery)
	}
	defer func() {
		o := thermal()
		if *restore && o.valid && o.chip < 45 && o.battery < 36.5 && o.cooling == 0 && originalL > 0 && originalB > 0 {
			_ = setCaps(Clock{originalL, originalB}, true)
			fmt.Println("ORIGINAL_RESTORED")
		} else {
			_ = setCaps(clocks[0], false)
			fmt.Println("SAFE_CAP_RETAINED")
		}
	}()
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sig)
	var timer <-chan time.Time
	if *duration > 0 {
		timer = time.After(*duration)
	}
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	prev, err := countersNow()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	lastChange, lastSample := time.Now(), time.Now()
	lastTemp := o.chip
	coolSince, idleSince := time.Time{}, time.Time{}
	lastSaved := time.Time{}
	for {
		select {
		case <-sig:
			return
		case <-timer:
			return
		case <-tick.C:
			now := time.Now()
			o = thermal()
			cs, e := countersNow()
			if e != nil {
				o.valid = false
			} else {
				o.load, o.maxCore = loads(prev, cs)
				prev = cs
			}
			o.slope = (o.chip - lastTemp) / max(0.1, now.Sub(lastSample).Seconds())
			lastTemp = o.chip
			lastSample = now
			if o.valid && o.chip <= threshold(level) && o.battery < 36.5 && o.cooling == 0 {
				if coolSince.IsZero() {
					coolSince = now
				}
			} else {
				coolSince = time.Time{}
			}
			if o.load < 35 && o.maxCore < 85 {
				if idleSince.IsZero() {
					idleSince = now
				}
			} else {
				idleSince = time.Time{}
			}
			if !coolSince.IsZero() {
				o.coolFor = now.Sub(coolSince)
			}
			if !idleSince.IsZero() {
				o.idleFor = now.Sub(idleSince)
			}
			o.age = now.Sub(lastChange)
			n, reason := next(level, o)
			if n != level {
				up := n > level && o.valid && o.cooling == 0 && o.chip <= threshold(level) && o.battery < 36.5
				if e := setCaps(clocks[n], up); e != nil {
					fmt.Fprintln(os.Stderr, "cap error", e)
					_ = setCaps(clocks[0], false)
					n = 0
					reason = "write-error"
				}
				level = n
				lastChange = now
				if *verbose {
					fmt.Printf("LEVEL %d %s CPU=%.0f chip=%.1f battery=%.1f caps=%v\n", level, reason, o.load, o.chip, o.battery, clocks[level])
				}
			} else if e := setCaps(clocks[level], false); e != nil {
				_ = setCaps(clocks[0], false)
				if level != 0 {
					fmt.Fprintln(os.Stderr, "cap error", e)
				}
				level = 0
				lastChange = now
				reason = "write-error"
			}
			if now.Sub(lastSaved) >= 5*time.Second {
				saveStatus(level, reason, o, *statePath)
				lastSaved = now
			}
		}
	}
}
