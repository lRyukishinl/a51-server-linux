package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func validHardware() map[string]string {
	m := map[string]string{
		modelPath:               "Samsung A51 EUR OPEN REV01 based on Exynos9611\x00",
		little + "related_cpus": "0 1 2 3", big + "related_cpus": "4 5 6 7",
		little + "cpuinfo_max_freq": "1742000", big + "cpuinfo_max_freq": "2314000",
		little + "scaling_min_freq": "403000", big + "scaling_min_freq": "936000",
	}
	var l, b strings.Builder
	for _, c := range clocks {
		fmt.Fprintf(&l, "%d ", c.Little)
		fmt.Fprintf(&b, "%d ", c.Big)
	}
	m[little+"scaling_available_frequencies"] = l.String()
	m[big+"scaling_available_frequencies"] = b.String()
	return m
}
func fakeRead(m map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		v, ok := m[p]
		if !ok {
			return nil, os.ErrNotExist
		}
		return []byte(v), nil
	}
}
func TestSupportedHardware(t *testing.T) {
	if err := checkHardware(fakeRead(validHardware())); err != nil {
		t.Fatal(err)
	}
}
func TestUnsupportedHardware(t *testing.T) {
	for _, v := range []struct{ path, value string }{
		{modelPath, "Samsung Galaxy A51 5G Exynos980"},
		{modelPath, "Unknown ARM64 Exynos9611"},
		{little + "related_cpus", "0 1"},
		{big + "cpuinfo_max_freq", "2500000"},
		{big + "scaling_min_freq", "1040000"},
		{big + "scaling_available_frequencies", "936000 1248000"},
	} {
		m := validHardware()
		m[v.path] = v.value
		if err := checkHardware(fakeRead(m)); err == nil {
			t.Fatalf("preflight accepted %s=%q", v.path, v.value)
		}
	}
	for _, p := range []string{modelPath, big + "related_cpus", little + "scaling_available_frequencies"} {
		m := validHardware()
		delete(m, p)
		if err := checkHardware(fakeRead(m)); err == nil {
			t.Fatalf("preflight accepted missing %s", p)
		}
	}
}
