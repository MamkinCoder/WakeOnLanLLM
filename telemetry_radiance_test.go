package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MamkinCoder/WakeOnLanLLM/internal/radiance"
)

func TestRadianceLabStats(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stats":
			fmt.Fprint(w, `{"model":"qwen4-35b-a3b","version":"2.12.0","uptime_s":600,"running":1,"waiting":0,"prefill_tps":316.7,"decode_tps":123.4,"draft_accept":0.43,"total_requests":15,"kv_tokens_used":1024,"kv_tokens_total":262216,"kv_tokens_max":262216,"prefix_hit_rate":0.8,"experts":{"n_units":10240,"tiers":[{"name":"vram","units":8842}]},"requests":[{"tps":123.4,"ttft_s":1.2},{"tps":99.0,"ttft_s":0.5}]}`)
		case "/models":
			fmt.Fprint(w, `[{"id":"fast","gib":36.1,"ready":true,"progress":1,"loaded":true},{"id":"quality","gib":39.4,"ready":false,"progress":0.4,"loaded":false}]`)
		case "/pcstats":
			fmt.Fprint(w, `{"gpu_busy":1,"cpu_temp_c":45.6}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	t.Setenv("PC_STATS_URL", upstream.URL+"/pcstats")
	w := httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	body := w.Body.String()
	for _, want := range []string{`"version":"2.12.0"`, `"decode_tps":123.4`, `"prefill_tps":316.7`, `"kv_tokens_max":262216`, `"total_requests":15`, `"ttft_s":1.2`, `"cpu_temp_c":45.6`, `"id":"quality"`, `"progress":0.4`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `"tps":99`) {
		t.Fatal("old requests leaked into stats")
	}
}

func TestRadianceSnapshotKeepsOnlyFirstRequest(t *testing.T) {
	s, ok := radiance.Read(strings.NewReader(`{"requests":[{"tps":1},{"tps":2},{"tps":3}]}`))
	if !ok || len(s.Requests) != 1 {
		t.Fatalf("requests not trimmed: %v", s)
	}
	if _, ok := radiance.Read(strings.NewReader(`not json`)); ok {
		t.Fatal("garbage accepted")
	}
	if units, ok := s.VRAMExperts(); ok || units != 0 {
		t.Fatal("experts missing")
	}
}