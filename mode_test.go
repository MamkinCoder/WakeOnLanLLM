package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestModeSelection(t *testing.T) {
	var status atomic.Int32
	status.Store(409)
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			return
		}
		if r.URL.Path != "/strata/mode" || r.Method != "POST" || r.Header.Get("X-Lab-Mode") != "balanced" {
			t.Error("unexpected switch")
		}
		w.WriteHeader(int(status.Load()))
	}))
	defer u.Close()
	g := testGateway(t, u)
	choose := func(mode, site string) int {
		r := httptest.NewRequest("POST", "/lab/mode", nil)
		r.Header.Set("X-Lab-Mode", mode)
		r.Header.Set("Sec-Fetch-Site", site)
		w := httptest.NewRecorder()
		g.selectMode(w, r)
		return w.Code
	}
	if choose("inkling", "") != 400 || choose("../ultra", "") != 400 || choose("balanced", "cross-site") != 400 || choose("balanced", "same-origin") != 200 || choose("muse", "") != 429 {
		t.Fatal("validation or cooldown")
	}
	g2 := &gateway{dataPath: g.dataPath}
	if g2.load() != nil || g2.choice().Current != "compact" || g2.choice().Selected != "balanced" {
		t.Fatal("lost pending choice")
	}
	status.Store(204)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := g.waitMode(ctx); err != nil {
		t.Fatal(err)
	}
	if g2.load() != nil || g2.choice().Current != "balanced" {
		t.Fatal("did not commit switch")
	}
}

func TestModeErrorReverts(t *testing.T) {
	u := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			w.WriteHeader(503)
		}
	}))
	defer u.Close()
	g := testGateway(t, u)
	g.db.Mode = modelChoice{Selected: "ultra", Current: "compact"}
	g.syncMode()
	if !g.modeError || g.choice().Selected != "compact" {
		t.Fatal("failed mode still selected")
	}
}
