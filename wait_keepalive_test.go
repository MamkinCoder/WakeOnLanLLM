package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWaitingResponseKeepsConnectionAlive(t *testing.T) {
	previous := heartbeatInterval
	heartbeatInterval = 10 * time.Millisecond
	defer func() { heartbeatInterval = previous }()
	for _, stream := range []bool{false, true} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health" {
				return
			}
			if stream {
				w.Header().Set("Content-Type", "text/event-stream")
				w.(http.Flusher).Flush()
				time.Sleep(65 * time.Millisecond)
				fmt.Fprint(w, "data: [DONE]\n\n")
			} else {
				w.Header().Set("Content-Type", "application/json")
				time.Sleep(50 * time.Millisecond)
				fmt.Fprint(w, `{"choices":[],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
			}
		}))
		g := testGateway(t, upstream)
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(fmt.Sprintf(`{"stream":%t}`, stream)))
		r.Header.Set("Authorization", "Bearer sk-wake-test")
		w := httptest.NewRecorder()
		g.proxy(w, r)
		upstream.Close()
		if w.Code != 200 {
			t.Fatalf("stream=%t: status %d", stream, w.Code)
		}
		if stream {
			if strings.Count(w.Body.String(), ": waiting for model\n\n") < 2 || !strings.Contains(w.Body.String(), "data: [DONE]") {
				t.Fatalf("stream response: %q", w.Body.String())
			}
		} else if !strings.HasPrefix(w.Body.String(), " \n") || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("JSON response: %q", w.Body.String())
		}
	}
}

func TestWaitingErrorRemainsValidJSON(t *testing.T) {
	previous := heartbeatInterval
	heartbeatInterval = 10 * time.Millisecond
	defer func() { heartbeatInterval = previous }()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			return
		}
		time.Sleep(50 * time.Millisecond)
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer sk-wake-test")
	w := httptest.NewRecorder()
	g.proxy(w, r)
	if !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), `"code":503`) {
		t.Fatalf("waiting error: %q", w.Body.String())
	}
}
