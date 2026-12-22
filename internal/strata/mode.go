package strata

func ValidMode(s string) bool {
	return s == "compact" || s == "balanced" || s == "ultra" || s == "nemochonk" || s == "inkling"
}
