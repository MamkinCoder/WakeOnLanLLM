package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLabStatsAndOffline(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/stats":
			fmt.Fprint(w, `{"gpu_busy":12,"vram_total":20,"cpu_temp_c":45.6,"private":"secret"}`)
		case "/models":
			fmt.Fprint(w, `[{"id":"fast","ready":true},{"id":"quality","ready":false}]`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Setenv("PC_STATS_URL", upstream.URL+"/stats")
	g := testGateway(t, upstream)
	g.db.People[0].Requests = 3
	g.db.People[0].Active = 1
	g.db.People[0].BiggestPrompt = 120001
	w := httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	if !strings.Contains(w.Body.String(), `"online":true`) || !strings.Contains(w.Body.String(), `"cpu_temp_c":45.6`) || !strings.Contains(w.Body.String(), `"active":1`) || !strings.Contains(w.Body.String(), `"requests":3`) || !strings.Contains(w.Body.String(), `"biggest_prompt":120001`) || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("bad response: %s", w.Body.String())
	}
	upstream.Close()
	w = httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	if !strings.Contains(w.Body.String(), `"online":false`) || !strings.Contains(w.Body.String(), `"requests":3`) {
		t.Fatalf("offline response: %s", w.Body.String())
	}
}
