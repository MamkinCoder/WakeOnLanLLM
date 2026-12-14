package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestIdleWaitsForRequestsAndStartsAgain(t *testing.T) {
	var starts, stops atomic.Int32
	c := &controller{last: time.Now().Add(-time.Hour)}
	c.start = func(context.Context) error { starts.Add(1); return nil }
	c.stop = func() error { stops.Add(1); return nil }
	if err := c.begin(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := c.unload(time.Now(), 20*time.Minute); err != nil {
		t.Fatal(err)
	}
	if stops.Load() != 0 {
		t.Fatal("unloaded during request")
	}
	c.end()
	if err := c.unload(time.Now().Add(19*time.Minute), 20*time.Minute); err != nil {
		t.Fatal(err)
	}
	if stops.Load() != 0 {
		t.Fatal("unloaded too early")
	}
	if err := c.unload(time.Now().Add(21*time.Minute), 20*time.Minute); err != nil {
		t.Fatal(err)
	}
	if stops.Load() != 1 {
		t.Fatal("idle model was not unloaded")
	}
	if err := c.begin(context.Background()); err != nil {
		t.Fatal(err)
	}
	c.end()
	if starts.Load() != 2 {
		t.Fatal("next request did not trigger a start")
	}
}

func TestHealthDoesNotWakeModelAndStreamsPassThrough(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer upstream.Close()
	u, _ := url.Parse(upstream.URL)
	var starts atomic.Int32
	c := &controller{last: time.Now(), start: func(context.Context) error { starts.Add(1); return nil }}
	h := handler(c, u)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 || starts.Load() != 0 {
		t.Fatal("health check woke model")
	}
	for _, path := range []string{"/v1/tide/stats", "/expert-map", "/v1/expert-map"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || starts.Load() != 0 {
			t.Fatalf("%s woke model", path)
		}
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`)))
	if w.Code != 200 || starts.Load() != 1 || !strings.Contains(w.Body.String(), "data: [DONE]") {
		t.Fatalf("stream failed: %d %q", w.Code, w.Body.String())
	}
}

func TestFailedStartupDoesNotBlockIdle(t *testing.T) {
	c := &controller{last: time.Now(), start: func(context.Context) error { return context.DeadlineExceeded }}
	if err := c.begin(context.Background()); err == nil {
		t.Fatal("expected startup error")
	}
	if c.active != 0 {
		t.Fatal("failed startup left a request active")
	}
}

func TestShutdownWaitsForRequestsAndDesktop(t *testing.T) {
	now := time.Now()
	var shutdowns int
	allowed := true
	c := &controller{
		last:        now.Add(-41 * time.Minute),
		stop:        func() error { return nil },
		poweroff:    func() error { shutdowns++; return nil },
		canPoweroff: func(time.Time, time.Duration) (bool, error) { return allowed, nil },
	}
	if err := c.unload(now, 20*time.Minute); err != nil {
		t.Fatal(err)
	}
	c.active = 1
	if err := c.shutdownIfIdle(now, 40*time.Minute); err != nil || shutdowns != 0 {
		t.Fatal("shutdown during inference")
	}
	c.active = 0
	allowed = false
	if err := c.shutdownIfIdle(now, 40*time.Minute); err != nil || shutdowns != 0 {
		t.Fatal("shutdown during desktop activity")
	}
	allowed = true
	if err := c.shutdownIfIdle(now, 40*time.Minute); err != nil || shutdowns != 1 {
		t.Fatal("idle shutdown did not run after model unload")
	}
	c.last = now.Add(-39 * time.Minute)
	if err := c.shutdownIfIdle(now, 40*time.Minute); err != nil || shutdowns != 1 {
		t.Fatal("shutdown before 40 minutes")
	}
}
