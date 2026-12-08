package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLabStatsAndOffline(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/tide/stats" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"vram_resident_experts":12,"total_experts":20,"private":"secret"}`)
	}))
	g := testGateway(t, upstream)
	g.db.People[0].Requests = 3
	g.db.People[0].Active = 1
	w := httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	if !strings.Contains(w.Body.String(), `"online":true`) || !strings.Contains(w.Body.String(), `"active":1`) || !strings.Contains(w.Body.String(), `"requests":3`) || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("bad response: %s", w.Body.String())
	}
	upstream.Close()
	w = httptest.NewRecorder()
	g.labStats(w, httptest.NewRequest("GET", "/lab/stats", nil))
	if !strings.Contains(w.Body.String(), `"online":false`) || !strings.Contains(w.Body.String(), `"requests":3`) {
		t.Fatalf("offline response: %s", w.Body.String())
	}
}

func TestExpertMapStripsTokens(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/expert-map" || r.URL.RawQuery != "since=3" {
			t.Errorf("bad upstream request: %s", r.URL.String())
		}
		fmt.Fprint(w, `{"tokens_shown":true,"routes":[{"seq":1,"token":"private text"}],"states":[[1]]}`)
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	w := httptest.NewRecorder()
	g.expertMapData(w, httptest.NewRequest("GET", "/v1/expert-map?since=3", nil))
	var data map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || strings.Contains(w.Body.String(), "private text") || data["tokens_shown"] != false || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("unsafe map: %s", w.Body.String())
	}
}
