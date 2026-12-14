package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClaimWake(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name   string
		wake   time.Time
		boot   time.Time
		secret string
		want   bool
		code   int
	}{
		{"recent wake", now.Add(-time.Minute), now.Add(-30 * time.Second), "secret", true, 200},
		{"already running", now.Add(-time.Minute), now.Add(-2 * time.Minute), "secret", false, 200},
		{"ambiguous boot", now.Add(-time.Minute), now.Add(-59 * time.Second), "secret", false, 200},
		{"expired wake", now.Add(-9 * time.Minute), now.Add(-8 * time.Minute), "secret", false, 200},
		{"future boot", now.Add(-time.Minute), now.Add(time.Minute), "secret", false, 200},
		{"no wake", time.Time{}, now.Add(-time.Minute), "secret", false, 200},
		{"wrong secret", now.Add(-time.Minute), now.Add(-30 * time.Second), "wrong", false, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := &gateway{stateSecret: "secret", pendingWake: tc.wake}
			body, _ := json.Marshal(map[string]time.Time{"boot_time": tc.boot})
			request := func() *httptest.ResponseRecorder {
				r := httptest.NewRequest("POST", "/internal/wake-intent", strings.NewReader(string(body)))
				r.Header.Set("X-Gateway-Secret", tc.secret)
				w := httptest.NewRecorder()
				g.claimWake(w, r)
				return w
			}
			w := request()
			if w.Code != tc.code || (tc.code == 200 && strings.Contains(w.Body.String(), `"boot_arch":true`) != tc.want) {
				t.Fatalf("response %d %s", w.Code, w.Body.String())
			}
			if tc.want && strings.Contains(request().Body.String(), `"boot_arch":true`) {
				t.Fatal("wake intent was consumed twice")
			}
		})
	}
}
