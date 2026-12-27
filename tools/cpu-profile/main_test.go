package main

import (
	"testing"
	"time"
)

func cool() observation {
	return observation{valid: true, chip: 40, battery: 32, load: 90, maxCore: 100, coolFor: 12 * time.Second, age: 12 * time.Second}
}
func TestPolicy(t *testing.T) {
	for _, c := range []struct {
		level, want int
		obs         observation
	}{
		{1, 2, cool()}, {11, 11, cool()},
		{5, 0, observation{valid: false}},
		{5, 0, observation{valid: true, chip: 65, battery: 32}},
		{5, 0, observation{valid: true, chip: 44, battery: 39}},
		{5, 0, observation{valid: true, chip: 44, battery: 32, cooling: 1}},
		{5, 4, observation{valid: true, chip: 57, battery: 32}},
		{4, 2, observation{valid: true, chip: 63, battery: 32, age: 2 * time.Second}},
		{3, 3, observation{valid: true, chip: 54, battery: 32, load: 85}},
		{2, 2, observation{valid: true, chip: 52, battery: 32, slope: 4, load: 100}},
		{2, 1, observation{valid: true, chip: 60, battery: 32, age: 4 * time.Second, load: 100}},
		{1, 2, observation{valid: true, chip: 52, battery: 32, age: 12 * time.Second, coolFor: 12 * time.Second, load: 100}},
		{5, 4, observation{valid: true, chip: 44, battery: 32, idleFor: 8 * time.Second}},
	} {
		got, _ := next(c.level, c.obs)
		if got != c.want {
			t.Errorf("level %d got %d want %d", c.level, got, c.want)
		}
	}
}

func TestSafetyAllLevels(t *testing.T) {
	for level, c := range clocks {
		if c.Big > 2314000 || c.Little > 1742000 {
			t.Fatal("overclock level", level)
		}
		if level > 0 && (c.Big < clocks[level-1].Big || c.Little < clocks[level-1].Little) {
			t.Fatal("non-monotonic levels", level)
		}
		for _, obs := range []observation{
			{valid: false},
			{valid: true, chip: 65, battery: 32},
			{valid: true, chip: 44, battery: 39},
			{valid: true, chip: 44, battery: 32, cooling: 1},
		} {
			if got, _ := next(level, obs); got != 0 {
				t.Fatalf("safety guard failed at level %d: %d", level, got)
			}
		}
	}
}
