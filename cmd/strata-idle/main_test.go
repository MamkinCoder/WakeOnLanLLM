package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestUnloadedStrataAcceptsGeneration(t *testing.T) {
	var requests atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			io.WriteString(w, `{"status":"ok","loaded":false}`)
		case "/v1/chat/completions":
			requests.Add(1)
			io.WriteString(w, `{"choices":[]}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer upstream.Close()
	u, _ := url.Parse(upstream.URL)
	c := &controller{start: func(ctx context.Context) error {
		return waitReady(ctx, upstream.Client(), upstream.URL)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`)).WithContext(ctx)
	handler(c, u).ServeHTTP(w, r)
	if w.Code != 200 || requests.Load() != 1 || c.active != 0 || c.last.IsZero() {
		t.Fatal("generation did not reach unloaded Strata or reset the shutdown timer")
	}
}

func TestHealthDoesNotWakeModelAndStreamsPassThrough(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != r.Context().Value(http.LocalAddrContextKey).(net.Addr).String() || r.Header.Get("Authorization") != "" {
			t.Error("wrong upstream identity")
		}
		if r.URL.Path == "/metrics" {
			io.WriteString(w, `{"live":{"state":"idle"},"requests":[{"prompt":"private","decode_tok_s":47},{"decode_tok_s":99}]}`)
			return
		}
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
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/strata/stats", nil))
	if w.Code != 200 || starts.Load() != 0 || strings.Contains(w.Body.String(), "private") || strings.Contains(w.Body.String(), "99") || !strings.Contains(w.Body.String(), "47") {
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

func TestSwitchSafety(t *testing.T) {
	for _, tc := range []struct {
		body string
		idle bool
	}{
		{`{}`, false},
		{`{"live":{"state":"idle","queued":0}}`, false},
		{`{"engine":{"arch":"muse-glimmer"},"live":{"state":"idle","queued":0}}`, true},
		{`{"engine":{"arch":"muse-glimmer"},"live":{"state":"reading","queued":0}}`, false},
		{`{"engine":{"arch":"muse-glimmer"},"live":{"state":"generating","running":1,"queued":0}}`, false},
		{`{"engine":{"arch":"nemochonk"},"live":{"state":"idle","queued":0}}`, true},
		{`{"live":{"state":"unloaded","queued":0}}`, true},
		{`{"live":{"state":"unloaded","queued":1}}`, false},
		{`{"live":{"state":"unloaded","queued":0,"running":1}}`, false},
		{`{"engine":{"arch":"nemochonk"},"live":{"state":"generating","queued":0}}`, false},
		{`{"engine":{"arch":"nemochonk"},"live":{"state":"idle","queued":1}}`, false},
		{`{"engine":{"arch":"nemochonk"},"live":{"state":"idle","queued":0,"running":1}}`, false},
		{`{"live":{"running":1,"outside_slots":1,"queued":0,"waiting":0,"admitting":0}}`, false},
		{`{"live":{"running":0,"queued":0,"waiting":0,"admitting":0}}`, true},
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, tc.body) }))
		if engineIdle(s.Client(), s.URL) != tc.idle {
			t.Error(tc.body)
		}
		s.Close()
	}
	c := &controller{active: 1}
	for mode, code := range map[string]int{"balanced": 409, "nemochonk": 409, "muse": 409, "inkling": 400, "../../bad": 400} {
		r := httptest.NewRequest("POST", "/strata/mode", nil)
		r.Header.Set("X-Lab-Mode", mode)
		w := httptest.NewRecorder()
		c.selectMode(w, r, nil, mustURL())
		if w.Code != code {
			t.Error(w.Code)
		}
	}
}

func TestRestartWhileBusy(t *testing.T) {
	calls := 0
	c := &controller{active: 1, restart: func(context.Context) error { calls++; return nil }}
	target, _ := url.Parse("http://localhost:8083")
	h := handler(c, target)
	send := func(addr, confirm string) int {
		r := httptest.NewRequest("POST", "/strata/restart", nil)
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

func mustURL() *url.URL {
	u, err := url.Parse("http://127.0.0.1:8083")
	if err != nil {
		panic(err)
	}
	return u
}

func TestRadianceRoutingAndStats(t *testing.T) {
	marker := t.TempDir() + "/engine"
	engineMarker = marker
	var strataCalls int
	strataServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		strataCalls++
		if r.URL.Path == "/health" {
			io.WriteString(w, `{"status":"ok"}`)
			return
		}
		io.WriteString(w, `{"from":"strata"}`)
	}))
	defer strataServer.Close()
	radServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			io.WriteString(w, `{"status":"ok"}`)
		case "/stats":
			io.WriteString(w, `{"model":"qwen4-35b-a3b","version":"2.12.0"}`)
		default:
			io.WriteString(w, `{"from":"radiance"}`)
		}
	}))
	defer radServer.Close()
	radTargetURL = radServer.URL
	strataTarget, _ := url.Parse(strataServer.URL)

	os.WriteFile(marker, []byte("strata"), 0o644)
	c := &controller{start: func(ctx context.Context) error { return nil }}
	h := handler(c, strataTarget)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`)))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "strata") {
		t.Fatalf("strata routing: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/radiance/stats", nil))
	if w.Code != 404 {
		t.Fatalf("radiance stats under strata engine: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if !strings.Contains(w.Body.String(), `"engine":"strata"`) {
		t.Fatalf("health engine: %s", w.Body.String())
	}

	os.WriteFile(marker, []byte("radiance"), 0o644)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`)))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "radiance") {
		t.Fatalf("radiance routing: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/radiance/stats", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"version":"2.12.0"`) {
		t.Fatalf("radiance stats: %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if !strings.Contains(w.Body.String(), `"engine":"radiance"`) {
		t.Fatalf("health engine: %s", w.Body.String())
	}
}

func TestRadianceModeSwitchStopsPreviousEngine(t *testing.T) {
	marker := t.TempDir() + "/engine"
	engineMarker = marker
	os.WriteFile(marker, []byte("strata"), 0o644)
	dir := t.TempDir()
	configLink = dir + "/current.json"
	var calls []string
	startStop = func(ctx context.Context, action, unit string) error {
		calls = append(calls, action+":"+unit)
		return nil
	}
	strataPath := dir + "/compact.json"
	os.WriteFile(strataPath, []byte(`{}`), 0o644)
	os.Symlink(strataPath, configLink)
	strataTarget, _ := url.Parse("http://127.0.0.1:8083")
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/metrics" {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"engine":{"arch":"qwen4exp"},"live":{"state":"unloaded","running":0,"queued":0,"waiting":0,"admitting":0,"outside_slots":0}}`))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"status":"ok"}`))}, nil
	})}
	code := changeMode(client, strataTarget, "radiance")
	if code != 204 {
		t.Fatalf("switch code: %d (%v)", code, calls)
	}
	want := []string{"is-active:strata-qwen4.service", "stop:strata-qwen4.service", "start:" + radianceService}
	joined := strings.Join(calls, ",")
	for _, step := range want {
		if !strings.Contains(joined, step) {
			t.Fatalf("switch sequence missing %s: %v", step, calls)
		}
	}
	if b, err := os.ReadFile(marker); err != nil || string(b) != "radiance" {
		t.Fatalf("engine marker: %v %s", err, marker)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
