package strata

import "time"

func ValidMode(s string) bool {
	return s == "compact" || s == "balanced" || s == "ultra" || s == "nemochonk" || s == "muse" || s == "radiance"
}

func SwitchTimeout(mode string) time.Duration {
	switch mode {
	case "muse":
		return 7 * time.Minute
	case "radiance":
		return 6 * time.Minute
	default:
		return 150 * time.Second
	}
}
