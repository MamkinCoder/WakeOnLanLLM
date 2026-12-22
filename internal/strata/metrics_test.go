package strata

import (
	"strings"
	"testing"
)

func TestEngineImageSupport(t *testing.T) {
	for raw, want := range map[string]bool{"0": false, "1": true, "true": true, "false": false} {
		m, ok := Read(strings.NewReader(`{"engine":{"images":` + raw + `},"live":{"state":"idle"}}`))
		if !ok || m.Engine.Images == nil || bool(*m.Engine.Images) != want {
			t.Errorf("images %s", raw)
		}
	}
}
