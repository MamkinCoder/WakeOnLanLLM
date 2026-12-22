package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPageTemplateReloadKeepsLastValidVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	store := pageTemplateStore{path: path}
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string) {
		t.Helper()
		tmpl, err := store.load()
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := tmpl.Execute(&out, nil); err != nil {
			t.Fatal(err)
		}
		if out.String() != want {
			t.Fatalf("got %q, want %q", out.String(), want)
		}
	}
	write("first")
	check("first")
	write("second")
	check("second")
	write("{{invalid")
	check("second")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check("second")
}

func TestCompactTokens(t *testing.T) {
	for _, tt := range []struct {
		value int64
		want  string
	}{
		{0, "0"},
		{999, "999"},
		{1_000, "1 тыс."},
		{99_286, "99,29 тыс."},
		{999_995, "1 млн"},
		{1_731_567, "1,73 млн"},
		{1_250_000_000, "1,25 млрд"},
		{1_000_000_000_000, "1 трлн"},
	} {
		if got := compactTokens(tt.value); got != tt.want {
			t.Errorf("compactTokens(%d) = %q, want %q", tt.value, got, tt.want)
		}
	}
}

func testGateway(t *testing.T, upstream *httptest.Server) *gateway {
	t.Helper()
	u, _ := url.Parse(upstream.URL)
	key := "sk-wake-test"
	h := sha256.Sum256([]byte(key))
	return &gateway{db: database{People: []*person{{Name: "Ada", Avatar: "🦊", KeyHash: hex.EncodeToString(h[:])}}},
		dataPath: filepath.Join(t.TempDir(), "db.json"), password: "a-long-shared-passcode", stateSecret: "another-long-secret",
		upstream: u, client: upstream.Client(), probe: &http.Client{Timeout: time.Second}, slots: make(chan struct{}, 2), museSlot: make(chan struct{}, 1),
		failed: make(map[string][]time.Time)}
}

func TestTerminalScriptAllowed(t *testing.T) {
	w := httptest.NewRecorder()
	page(w, struct {
		People         []person
		Avatars        []string
		State          string
		Queued         int64
		WakeConfigured bool
		Key            string
		Endpoint       string
	}{Avatars: avatars, State: "off"})
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatal("terminal script blocked by content security policy")
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "img-src 'self'") {
		t.Fatal("local images blocked by content security policy")
	}
	if !strings.Contains(w.Body.String(), "<script src=\"/assets/terminal.js\" defer></script>") {
		t.Fatal("terminal script missing from home page")
	}
	if !strings.Contains(w.Body.String(), "<script src=\"/assets/status.js?v=wake-2\" defer></script>") {
		t.Fatal("status script missing from home page")
	}
	if !strings.Contains(w.Body.String(), "<script src=\"/assets/lab.js?v=muse-slot-1\" defer></script>") {
		t.Fatal("versioned lab script missing from home page")
	}
	if !strings.Contains(w.Body.String(), `data-mode="nemochonk"`) {
		t.Fatal("missing NemoChonk mode")
	}
	if !strings.Contains(w.Body.String(), `data-mode="muse"`) {
		t.Fatal("missing Muse Glimmer mode")
	}
	groups := strings.Split(w.Body.String(), `<section class="price-group">`)
	if len(groups) != 4 {
		t.Fatal("expected three pricing groups")
	}
	for _, group := range groups[1:] {
		section, _, _ := strings.Cut(group, "</section>")
		if strings.Count(section, `class="price-row"`) != 4 {
			t.Fatal("expected four models per pricing group")
		}
	}
}

func TestActiveRequestStatus(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	r := httptest.NewRequest("GET", "http://example.test/status", nil)
	w := httptest.NewRecorder()
	g.status(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"ready"`) {
		t.Fatalf("idle status: %d %s", w.Code, w.Body.String())
	}
	g.db.People[0].Active = 1
	w = httptest.NewRecorder()
	g.status(w, r)
	if !strings.Contains(w.Body.String(), `"state":"coding"`) || !strings.Contains(w.Body.String(), `"active":[{"name":"Ada","avatar":"/assets/avatars/av01.png"}]`) {
		t.Fatalf("active status: %s", w.Body.String())
	}
	g.db.People = append(g.db.People, &person{Name: "Bea", Avatar: "av03", Active: 1})
	w = httptest.NewRecorder()
	g.status(w, r)
	if !strings.Contains(w.Body.String(), `{"name":"Bea","avatar":"/assets/avatars/av03.png"}`) {
		t.Fatalf("two active users: %s", w.Body.String())
	}
	g.gamingUntil = time.Now().Add(time.Minute)
	w = httptest.NewRecorder()
	g.status(w, r)
	if !strings.Contains(w.Body.String(), `"state":"gaming"`) {
		t.Fatalf("gaming status: %s", w.Body.String())
	}
}

func TestStartingStatusWhileWaitingForWake(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	g.waking.Add(1)
	w := httptest.NewRecorder()
	g.status(w, httptest.NewRequest("GET", "/status", nil))
	if !strings.Contains(w.Body.String(), `"state":"starting"`) {
		t.Fatalf("starting status: %s", w.Body.String())
	}
}

func TestAvatarArtworkAndLegacyAccounts(t *testing.T) {
	if avatarIndex("av24") != 23 || avatarIndex("🐸") != 1 {
		t.Fatal("avatar mapping changed")
	}
	w := httptest.NewRecorder()
	page(w, struct {
		People         []person
		Avatars        []string
		State          string
		Queued         int64
		WakeConfigured bool
		Key            string
		Endpoint       string
	}{People: []person{{Name: "Ada", Avatar: "🐸", PromptTokens: 123, CompletionTokens: 45, BiggestPrompt: 100}}, Avatars: avatars, State: "off"})
	if !strings.Contains(w.Body.String(), `src="/assets/avatars/av02.png"`) || !strings.Contains(w.Body.String(), `src="/assets/avatars/av24.png"`) || !strings.Contains(w.Body.String(), `aria-label="Монитор"`) || strings.Contains(w.Body.String(), `>🐸</span>`) {
		t.Fatal("avatar art missing or legacy emoji shown")
	}
	if !strings.Contains(w.Body.String(), `data-person-name="Ada" data-prompt="123" data-completion="45" data-biggest="100"`) {
		t.Fatal("person cost input missing from leaderboard")
	}
}

func TestRegistrationAndUsage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.Write([]byte("ok"))
			return
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload["reasoning_effort"] != "high" {
			t.Errorf("upstream reasoning effort: %v, error: %v", payload["reasoning_effort"], err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hi\"}}]}\n\ndata: {\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":4,\"prompt_tokens_details\":{\"cached_tokens\":5}}}\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	r := httptest.NewRequest("POST", "http://example.test/register", strings.NewReader("name=Grace&password=a-long-shared-passcode&avatar=av02"))
	r.Header.Set("Origin", "http://example.test")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	g.register(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "sk-wake-") {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
	if len(g.db.People) != 2 {
		t.Fatal("account missing")
	}
	if _, err := os.Stat(g.dataPath); err != nil {
		t.Fatal(err)
	}
	r = httptest.NewRequest("POST", "http://example.test/v1/chat/completions", strings.NewReader(`{"model":"qwen4-35b-a3b","messages":[],"stream":true,"reasoning_effort":"medium"}`))
	r.Header.Set("Authorization", "Bearer sk-wake-test")
	w = httptest.NewRecorder()
	g.proxy(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "data: [DONE]") {
		t.Fatalf("proxy: %d %s", w.Code, w.Body.String())
	}
	p := g.db.People[0]
	if p.Requests != 1 || p.PromptTokens != 12 || p.CompletionTokens != 4 || p.CachedTokens != 5 || p.BiggestPrompt != 12 {
		t.Fatalf("stats: %+v", p)
	}
	if g.lastRate <= 0 || g.lastFirstToken <= 0 {
		t.Fatalf("request timing missing: rate=%v first=%v", g.lastRate, g.lastFirstToken)
	}
}

func TestReasoningEffortAliases(t *testing.T) {
	cases := []struct{ input, want string }{
		{`{"reasoning_effort":"minimal","stream":true}`, `{"reasoning_effort":"low","stream":true}`},
		{`{"reasoning_effort":"medium","chat_template_kwargs":{"reasoning_effort":"max","preserve_thinking":true}}`, `{"reasoning_effort":"high","chat_template_kwargs":{"reasoning_effort":"xhigh","preserve_thinking":true}}`},
		{`{"reasoning_effort":"off","temperature":0.7}`, `{"reasoning_effort":"off","temperature":0.7}`},
	}
	for _, tc := range cases {
		var got, want any
		if json.Unmarshal(upstreamBody([]byte(tc.input), "balanced", true), &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("mapping %s: got %v, want %v", tc.input, got, want)
		}
	}
}

func TestMuseMediumEffort(t *testing.T) {
	body := []byte(`{"reasoning_effort":"medium","chat_template_kwargs":{"reasoning_effort":"medium"}}`)
	if !bytes.Equal(upstreamBody(body, "muse", true), body) {
		t.Fatal("Muse accepts medium effort directly")
	}
}

func TestRegistrationBeyondTen(t *testing.T) {
	g := &gateway{dataPath: filepath.Join(t.TempDir(), "db.json"), password: "a-long-shared-passcode", failed: make(map[string][]time.Time)}
	for i := 0; i < 10; i++ {
		g.db.People = append(g.db.People, &person{Name: string(rune('A' + i))})
	}
	r := httptest.NewRequest("POST", "http://example.test/register", strings.NewReader("name=Grace&password=a-long-shared-passcode&avatar=av02"))
	r.Header.Set("Origin", "http://example.test")
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	g.register(w, r)
	if w.Code != 200 || len(g.db.People) != 11 {
		t.Fatalf("register beyond ten: status=%d people=%d", w.Code, len(g.db.People))
	}
}

func TestOnlyTwoActive(t *testing.T) {
	testConcurrency(t, "compact", 2)
}
func TestMuseQueue(t *testing.T) {
	testConcurrency(t, "muse", 1)
}
func testConcurrency(t *testing.T, mode string, limit int64) {
	var active, maxActive atomic.Int64
	release := make(chan struct{})
	started := make(chan struct{}, 3)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.Write([]byte("ok"))
			return
		}
		n := active.Add(1)
		for {
			old := maxActive.Load()
			if n <= old || maxActive.CompareAndSwap(old, n) {
				break
			}
		}
		started <- struct{}{}
		<-release
		active.Add(-1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	g.db.Mode = modelChoice{Current: mode, Selected: mode}
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := httptest.NewRequest("POST", "http://example.test/v1/chat/completions", strings.NewReader(`{}`))
			r.Header.Set("Authorization", "Bearer sk-wake-test")
			g.proxy(httptest.NewRecorder(), r)
		}()
	}
	for i := int64(0); i < limit; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("missing active request")
		}
	}
	deadline := time.After(2 * time.Second)
	for g.queued.Load() != 3-limit {
		select {
		case <-deadline:
			t.Fatal("wrong queue depth")
		case <-time.After(5 * time.Millisecond):
		}
	}
	status := httptest.NewRecorder()
	g.status(status, httptest.NewRequest("GET", "http://example.test/status", nil))
	if !strings.Contains(status.Body.String(), `"state":"coding"`) || !strings.Contains(status.Body.String(), `"active":[{"name":"Ada","avatar":"/assets/avatars/av01.png"}]`) {
		t.Fatalf("running status: %s", status.Body.String())
	}
	unblock()
	wg.Wait()
	if maxActive.Load() != limit || g.queued.Load() != 0 || g.db.People[0].Requests != 3 {
		t.Fatalf("active=%d queued=%d requests=%d", maxActive.Load(), g.queued.Load(), g.db.People[0].Requests)
	}
	status = httptest.NewRecorder()
	g.status(status, httptest.NewRequest("GET", "http://example.test/status", nil))
	if !strings.Contains(status.Body.String(), `"active":[]`) {
		t.Fatalf("finished status: %s", status.Body.String())
	}
}

func TestWakePacket(t *testing.T) {
	listener, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	mac, _ := net.ParseMAC("02:11:22:33:44:55")
	g := &gateway{mac: mac, broadcast: listener.LocalAddr().String()}
	if err := g.wake(); err != nil {
		t.Fatal(err)
	}
	if err := listener.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	packet := make([]byte, 102)
	n, _, err := listener.ReadFromUDP(packet)
	if err != nil {
		t.Fatal(err)
	}
	if n != 102 {
		t.Fatalf("packet size %d", n)
	}
	for i := 0; i < 6; i++ {
		if packet[i] != 0xff {
			t.Fatal("bad prefix")
		}
	}
	for i := 0; i < 16; i++ {
		for j := 0; j < 6; j++ {
			if packet[6+i*6+j] != mac[j] {
				t.Fatal("bad MAC repetition")
			}
		}
	}
}

func TestWakeWithoutMAC(t *testing.T) {
	if err := (&gateway{}).wake(); err == nil || err.Error() != "wake-on-LAN is not configured" {
		t.Fatalf("wake without MAC: %v", err)
	}
}

func TestWakeIsRetriedWhileWaiting(t *testing.T) {
	listener, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer upstream.Close()
	g := testGateway(t, upstream)
	g.mac, _ = net.ParseMAC("02:11:22:33:44:55")
	g.broadcast = listener.LocalAddr().String()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- g.waitReady(ctx) }()
	defer func() { cancel(); <-done }()
	listener.SetReadDeadline(time.Now().Add(5 * time.Second))
	packet := make([]byte, 102)
	if _, _, err := listener.ReadFromUDP(packet); err != nil {
		t.Fatal("first wake:", err)
	}
	g.wakeMu.Lock()
	g.lastWake = time.Now().Add(-31 * time.Second)
	g.wakeMu.Unlock()
	if _, _, err := listener.ReadFromUDP(packet); err != nil {
		t.Fatal("wake retry:", err)
	}
}

func TestContextProfiles(t *testing.T) {
	g := testGateway(t, &httptest.Server{})
	r := httptest.NewRequest("GET", "/v1/models", nil)
	r.Header.Set("Authorization", "Bearer sk-wake-test")
	w := httptest.NewRecorder()
	g.models(w, r)
	var list struct {
		Data []struct {
			ID      string
			Context int `json:"context_length"`
		}
	}
	if json.Unmarshal(w.Body.Bytes(), &list) != nil || len(list.Data) != 4 || list.Data[0].ID != "qwen4-35b-a3b" {
		t.Fatal(w.Body.String())
	}
	for i, id := range []string{"qwen4-128k", "qwen4-256k", "qwen4-512k"} {
		if m := list.Data[i+1]; m.ID != id || m.Context != 131072<<i {
			t.Fatal(m)
		}
		for _, chat := range []bool{false, true} {
			input := []byte(`{"model":"` + id + `","prompt":"` + id + `","reasoning_effort":"medium"}`)
			var out map[string]string
			effort := "medium"
			if chat {
				effort = "high"
			}
			if json.Unmarshal(upstreamBody(input, "compact", chat), &out) != nil || out["model"] != labModel || out["prompt"] != id || out["reasoning_effort"] != effort {
				t.Fatal(out)
			}
		}
	}
}
