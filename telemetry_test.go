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
		if r.URL.Path == "/strata/stats" {
			fmt.Fprint(w, `{"live":{"state":"reading"},"engine":{"expert_slots":123,"private":"secret"},"requests":[{"prompt":"secret"}]}`)
			return
		}
		if r.URL.Path != "/stats" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"gpu_busy":12,"vram_total":20,"private":"secret"}`)
	}))
	t.Setenv("PC_STATS_URL", upstream.URL+"/stats")
	g := testGateway(t, upstream)
	g.db.People[0].Requests = 3
	g.db.People[0].Active = 1
	g.db.People[0].BiggestPrompt = 120001
	w := httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	if !strings.Contains(w.Body.String(), `"online":true`) || !strings.Contains(w.Body.String(), `"expert_slots":123`) || !strings.Contains(w.Body.String(), `"active":1`) || !strings.Contains(w.Body.String(), `"requests":3`) || !strings.Contains(w.Body.String(), `"biggest_prompt":120001`) || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("bad response: %s", w.Body.String())
	}
	upstream.Close()
	w = httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	if !strings.Contains(w.Body.String(), `"online":false`) || !strings.Contains(w.Body.String(), `"requests":3`) {
		t.Fatalf("offline response: %s", w.Body.String())
	}
}

func TestStrataAssets(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /lab/strata/{file}", monitorAsset)
	for _, file := range []string{"monitor.html", "monitor.js", "experts.js", "monitor.css", "sprite.svg", "LICENSE.txt", "settings", "app.js"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/lab/strata/"+file, nil))
		if file == "settings" || file == "app.js" {
			if w.Code != 404 {
				t.Fatal(file, w.Code)
			}
			continue
		}
		if w.Code != 200 || w.Body.Len() == 0 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'self'") {
			t.Fatal(file, w.Code)
		}
	}
}
