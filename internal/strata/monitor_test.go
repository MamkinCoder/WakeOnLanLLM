package strata

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMonitorPrivacy(t *testing.T) {
	m, ok := Monitor(strings.NewReader(`{"engine":{"model":"secret","drafting":"mtp"},"live":{"state":"reading","prompt_tokens":42,"phase":"secret"},"history":{"cpu":[null,4,"secret"]},"requests":[{"id":"secret","finish":"secret","prompt":"secret","reused":1}],"totals":{"drafts_accepted":8},"hardware":{"cpu":"secret"}}`))
	b, _ := json.Marshal(m)
	if !ok || strings.Contains(string(b), "secret") || !strings.Contains(string(b), `"drafts_accepted":8`) || !strings.Contains(string(b), `"prompt_tokens":42`) {
		t.Fatal(string(b))
	}
	if _, ok := ReadHeat(strings.NewReader(`{"rank":[0]}`)); ok {
		t.Fatal("invalid grid")
	}
}
