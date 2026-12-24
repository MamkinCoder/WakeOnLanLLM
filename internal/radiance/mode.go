package radiance

import "time"

func ValidMode(s string) bool {
	return s == "fast" || s == "quality" || s == "turbo"
}

func SwitchTimeout(string) time.Duration {
	return 6 * time.Minute
}