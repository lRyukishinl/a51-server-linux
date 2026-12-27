package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Exynos 9611 policy0 represents the four little cores; policy4 the big cluster.
// Values from scaling_cur_freq are the kernel-reported clock, not independently
// measured silicon frequency. scaling_max_freq is the current allowed ceiling.
// A missing/unreadable value is reported as unavailable rather than zero GHz.
func readCPUClock(read func(string) string, policy string) cpuClock {
	base := "/sys/devices/system/cpu/cpufreq/" + policy + "/"
	parse := func(name string) int64 {
		v, err := strconv.ParseInt(strings.TrimSpace(read(base+name)), 10, 64)
		if err != nil || v <= 0 || v > 10000000 {
			return 0
		}
		return v
	}
	return cpuClock{Current: parse("scaling_cur_freq"), Limit: parse("scaling_max_freq")}
}
func clockGHz(khz int64) string {
	if khz <= 0 || khz > 10000000 {
		return "--"
	}
	return fmt.Sprintf("%.3f", float64(khz)/1000000)
}
func clockPair(c cpuClock) string {
	return clockGHz(c.Current) + " / " + clockGHz(c.Limit)
}
