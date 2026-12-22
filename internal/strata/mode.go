package strata

import "time"

func Atomic(s string) bool { return s == "atomic" }

func ValidMode(s string) bool {
	return Atomic(s) || s == "compact" || s == "balanced" || s == "ultra" || s == "nemochonk" || s == "muse"
}

func SwitchTimeout(mode string) time.Duration {
	if Atomic(mode) {
		return 15 * time.Minute
	}
	if mode == "muse" {
		return 7 * time.Minute
	}
	return 150 * time.Second
}
