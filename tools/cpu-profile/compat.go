// Hardware preflight is deliberately independent of the thermal policy.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

const modelPath = "/proc/device-tree/model"
const lockDir = "/run/a51-cpu-profile"

// Before any cpufreq write, confirm the exact tested SoC/model class and all
// frequency steps. A compatible-looking ARM64 kernel alone is not enough.
func checkHardware(read func(string) ([]byte, error)) error {
	model, err := read(modelPath)
	if err != nil {
		return fmt.Errorf("unsupported hardware: cannot read device-tree model: %w", err)
	}
	normalized := strings.ToLower(strings.TrimSpace(strings.TrimRight(string(model), "\x00")))
	// Example: Samsung A51 EUR OPEN REV01 based on Exynos9611.
	if !strings.Contains(normalized, "samsung a51 ") || !strings.Contains(normalized, "exynos9611") {
		return errors.New("unsupported hardware: expected Galaxy A51 4G Exynos 9611 device-tree model")
	}
	for _, group := range []struct {
		path, cores string
		high        int
		isBig       bool
	}{
		{little, "0 1 2 3", 1742000, false}, {big, "4 5 6 7", 2314000, true},
	} {
		cpuSet, e := read(group.path + "related_cpus")
		if e != nil || strings.Join(strings.Fields(string(cpuSet)), " ") != group.cores {
			return fmt.Errorf("unsupported CPU topology: %s", group.path)
		}
		maxRaw, e := read(group.path + "cpuinfo_max_freq")
		f, e2 := strconv.Atoi(strings.TrimSpace(string(maxRaw)))
		if e != nil || e2 != nil || f != group.high {
			return fmt.Errorf("unexpected hardware frequency limit: %s", group.path)
		}
		floorRaw, e := read(group.path + "scaling_min_freq")
		floor, e2 := strconv.Atoi(strings.TrimSpace(string(floorRaw)))
		low := clocks[0].Little
		if group.isBig {
			low = clocks[0].Big
		}
		if e != nil || e2 != nil || floor <= 0 || floor > low {
			return fmt.Errorf("current minimum clock prevents safe caps: %s", group.path)
		}
		raw, e := read(group.path + "scaling_available_frequencies")
		if e != nil {
			return fmt.Errorf("available frequencies unreadable: %s", group.path)
		}
		available := map[int]bool{}
		for _, s := range strings.Fields(string(raw)) {
			v, e := strconv.Atoi(s)
			if e != nil {
				return fmt.Errorf("invalid frequency table: %s", group.path)
			}
			available[v] = true
		}
		for _, level := range clocks {
			v := level.Little
			if group.isBig {
				v = level.Big
			}
			if !available[v] {
				return fmt.Errorf("missing tested frequency %d: %s", v, group.path)
			}
		}
	}
	return nil
}

func acquireLock() (*os.File, error) {
	if e := os.MkdirAll(lockDir, 0755); e != nil {
		return nil, e
	}
	f, e := os.OpenFile(lockDir+"/controller.lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, fmt.Errorf("cannot acquire exclusive controller lock: %w", e)
	}
	return f, nil
}
