package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/strata"
)

func TestRadianceLabStats(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/strata/stats":
			fmt.Fprint(w, `{"live":{"state":"idle"}}`)
		case "/radiance/stats":
			fmt.Fprint(w, `{"model":"qwen4-35b-a3b","version":"2.12.0","uptime_s":600,"running":1,"waiting":0,"prefill_tps":316.7,"decode_tps":123.4,"draft_accept":0.43,"total_requests":15,"kv_tokens_used":1024,"kv_tokens_total":262216,"kv_tokens_max":262216,"prefix_hit_rate":0.8,"requests":[{"tps":123.4,"ttft_s":1.2},{"tps":99.0,"ttft_s":0.5}]}`)
		default:
			fmt.Fprint(w, `{"gpu_busy":1}`)
		}
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	g.db.Mode.Selected = "radiance"
	g.db.Mode.Current = "radiance"
	t.Setenv("PC_STATS_URL", upstream.URL+"/stats")
	w := httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	body := w.Body.String()
	for _, want := range []string{`"version":"2.12.0"`, `"decode_tps":123.4`, `"prefill_tps":316.7`, `"kv_tokens_max":262216`, `"total_requests":15`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}

func TestRadianceSnapshotKeepsOnlyFirstRequest(t *testing.T) {
	s, ok := strata.ReadRadiance(strings.NewReader(`{"requests":[{"tps":1},{"tps":2},{"tps":3}]}`))
	if !ok || len(s.Requests) != 1 {
		t.Fatalf("requests not trimmed: %v", s)
	}
	if _, ok := strata.ReadRadiance(strings.NewReader(`not json`)); ok {
		t.Fatal("garbage accepted")
	}
}