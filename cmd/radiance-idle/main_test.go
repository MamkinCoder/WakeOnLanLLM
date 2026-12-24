package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUnloadedModelAcceptsGeneration(t *testing.T) {
	var requests atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			io.WriteString(w, `{"status":"ok"}`)
		case "/v1/chat/completions":
			requests.Add(1)
			io.WriteString(w, `{"choices":[]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer upstream.Close()
	radTargetURL = upstream.URL
	c := &controller{start: func(ctx context.Context) error {
		return waitReady(ctx, upstream.Client())
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`)).WithContext(ctx)
	handler(c).ServeHTTP(w, r)
	if w.Code != 200 || requests.Load() != 1 || c.active != 0 || c.last.IsZero() {
		t.Fatal("generation did not reach the model or reset the shutdown timer")
	}
}

func TestHealthDoesNotWakeModelAndStreamsPassThrough(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stats" {
			io.WriteString(w, `{"model":"qwen4-35b-a3b","version":"2.12.0"}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer upstream.Close()
	radTargetURL = upstream.URL
	var starts atomic.Int32
	c := &controller{last: time.Now(), start: func(context.Context) error { starts.Add(1); return nil }}
	h := handler(c)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 || starts.Load() != 0 || !strings.Contains(w.Body.String(), `"loaded"`) {
		t.Fatal("health check woke model")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/stats", nil))
	if w.Code != 200 || starts.Load() != 0 || !strings.Contains(w.Body.String(), `"version":"2.12.0"`) {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if w.Code != 404 || starts.Load() != 0 {
		t.Fatal("unexpected proxy access")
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
		poweroff:    func() error { shutdowns++; return nil },
		canPoweroff: func(time.Time, time.Duration) (bool, error) { return allowed, nil },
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
		t.Fatal("idle shutdown did not run")
	}
	c.last = now.Add(-39 * time.Minute)
	if err := c.shutdownIfIdle(now, 40*time.Minute); err != nil || shutdowns != 1 {
		t.Fatal("shutdown before 40 minutes")
	}
}

func TestModelSwitchUnloadsPrevious(t *testing.T) {
	dir := t.TempDir()
	configLink = filepath.Join(dir, "radiance.yaml")
	modelMarker = filepath.Join(dir, "model")
	modelDir = dir
	os.WriteFile(filepath.Join(dir, "radiance-fast.yaml"), []byte("fast"), 0o644)
	os.WriteFile(filepath.Join(dir, "radiance-quality.yaml"), []byte("quality"), 0o644)
	os.WriteFile(modelMarker, []byte("fast"), 0o644)
	var calls []string
	startStop = func(ctx context.Context, action, unit string) error {
		calls = append(calls, action+":"+unit)
		return nil
	}
	radTargetURL = "http://radiance.test"
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"ok"}`))}, nil
	})}
	if code := changeModel(context.Background(), client, "quality"); code != 204 {
		t.Fatalf("switch code: %d (%v)", code, calls)
	}
	want := []string{"is-active:radiance.service", "stop:radiance.service", "start:radiance.service"}
	joined := strings.Join(calls, ",")
	for _, step := range want {
		if !strings.Contains(joined, step) {
			t.Fatalf("switch sequence missing %s: %v", step, calls)
		}
	}
	if b, err := os.ReadFile(modelMarker); err != nil || string(b) != "quality" {
		t.Fatalf("model marker: %q %v", b, err)
	}
	if link, err := os.Readlink(configLink); err != nil || link != "radiance-quality.yaml" {
		t.Fatalf("config link: %q %v", link, err)
	}
	if code := changeModel(context.Background(), client, "quality"); code != 204 || len(calls) != 3 {
		t.Fatalf("no-op switch: %d %v", code, calls)
	}
	if code := changeModel(context.Background(), client, "unknown"); code != 400 {
		t.Fatalf("invalid mode: %d", code)
	}
}

func TestModelSwitchRestoresPreviousOnFailure(t *testing.T) {
	dir := t.TempDir()
	configLink = filepath.Join(dir, "radiance.yaml")
	modelMarker = filepath.Join(dir, "model")
	modelDir = dir
	os.WriteFile(filepath.Join(dir, "radiance-fast.yaml"), []byte("fast"), 0o644)
	os.WriteFile(filepath.Join(dir, "radiance-quality.yaml"), []byte("quality"), 0o644)
	os.WriteFile(modelMarker, []byte("fast"), 0o644)
	os.Symlink("radiance-fast.yaml", configLink)
	startStop = func(ctx context.Context, action, unit string) error { return nil }
	radTargetURL = "http://radiance.test"
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/health" {
			return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader(``))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"ok"}`))}, nil
	})}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if code := changeModel(ctx, client, "quality"); code != 503 {
		t.Fatalf("switch code: %d", code)
	}
	if b, err := os.ReadFile(modelMarker); err != nil || string(b) != "fast" {
		t.Fatalf("marker not restored: %q %v", b, err)
	}
	if link, err := os.Readlink(configLink); err != nil || link != "radiance-fast.yaml" {
		t.Fatalf("config not restored: %q %v", link, err)
	}
}

func TestModelListAvailability(t *testing.T) {
	dir := t.TempDir()
	modelDir = dir
	modelMarker = filepath.Join(dir, "model")
	os.WriteFile(modelMarker, []byte("fast"), 0o644)
	fast, _ := os.Create(filepath.Join(dir, "qwen4-35b-a3b-uncensored-iq3r-v4-df2.rad"))
	fast.Truncate(models["fast"].bytes)
	fast.Close()
	quality, _ := os.Create(filepath.Join(dir, "swift-qwen4-heretic-iq4r-v4-df2.rad"))
	quality.Truncate(models["quality"].bytes / 2)
	ctrl, _ := os.Create(dir + "/swift-qwen4-heretic-iq4r-v4-df2.rad.aria2")
	ctrl.Close()
	turbo, _ := os.Create(filepath.Join(dir, "inkling-2-mini-abliterated-iq4r-v4.rad"))
	turbo.Truncate(models["turbo"].bytes / 2)
	turboCtrl, _ := os.Create(dir + "/inkling-2-mini-abliterated-iq4r-v4.rad.aria2")
	turboCtrl.Close()
	list := modelList()
	ready := map[string]bool{}
	for _, entry := range list {
		ready[entry["id"].(string)] = entry["ready"].(bool)
		if entry["id"] == "fast" && entry["loaded"] != true {
			t.Fatal("fast should be loaded")
		}
	}
	if len(list) != 3 || !ready["fast"] || ready["quality"] || ready["turbo"] {
		t.Fatalf("availability: %v", ready)
	}
}

func TestSelectModelGuards(t *testing.T) {
	c := &controller{active: 1}
	for mode, code := range map[string]int{"fast": 409, "quality": 409, "balanced": 400, "muse": 400, "../../bad": 400} {
		r := httptest.NewRequest("POST", "/mode", nil)
		r.Header.Set("X-Lab-Mode", mode)
		w := httptest.NewRecorder()
		c.selectModel(w, r, nil)
		if w.Code != code {
			t.Error(mode, w.Code)
		}
	}
	c.active = 0
	r := httptest.NewRequest("POST", "/mode", nil)
	r.Header.Set("X-Lab-Mode", "balanced")
	w := httptest.NewRecorder()
	c.selectModel(w, r, nil)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}

func TestRestartWhileBusy(t *testing.T) {
	calls := 0
	c := &controller{active: 1, restart: func(context.Context) error { calls++; return nil }}
	h := handler(c)
	send := func(addr, confirm string) int {
		r := httptest.NewRequest("POST", "/restart", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-Lab-Restart", confirm)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	const pi = "10.77.0.1:2345"
	if send("10.77.0.3:1234", "confirm") != 403 || send(pi, "") != 403 || send(pi, "confirm") != 204 || send(pi, "confirm") != 429 || c.active != 1 || calls != 1 {
		t.Fatal("restart guards or active count")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }