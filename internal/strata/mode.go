package strata

import "time"

func ValidMode(s string) bool {
	return s == "compact" || s == "balanced" || s == "ultra" || s == "nemochonk" || s == "muse"
}

func SwitchTimeout(mode string) time.Duration {
	if mode == "muse" {
		return 7 * time.Minute
	}
	return 150 * time.Second
}
