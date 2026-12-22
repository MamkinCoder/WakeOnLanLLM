package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var avatars = []string{"av01", "av02", "av03", "av04", "av05", "av06", "av07", "av08", "av09", "av10", "av11", "av12", "av13", "av14", "av15", "av16", "av17", "av18", "av19", "av20", "av21", "av22", "av23", "av24"}
var legacyAvatars = []string{"🦊", "🐸", "🦆", "🦝", "🐙", "🦄", "🦖", "🐧", "🦉", "🦔", "🐢", "🦀"}
var avatarNames = []string{"Глаз", "Медведь", "Ракета", "Кодер", "Кофе", "Планета", "Мозг", "Куб", "Кот", "Паук", "Медведь в очках", "Учёный", "Лампочка", "Колба", "Слои", "Терминал", "Шестерня", "Облако", "Портал", "База данных", "Чип", "Бесконечность", "Сеть", "Монитор"}

func avatarIndex(value string) int {
	for i, avatar := range avatars {
		if avatar == value {
			return i
		}
	}
	for i, avatar := range legacyAvatars {
		if avatar == value {
			return i
		}
	}
	return 0
}

func avatarPath(value string) string {
	return "/assets/avatars/" + avatars[avatarIndex(value)] + ".png"
}

type person struct {
	Name             string    `json:"name"`
	Avatar           string    `json:"avatar"`
	Active           int       `json:"-"`
	KeyHash          string    `json:"key_hash"`
	Requests         int64     `json:"requests"`
	PromptTokens     int64     `json:"prompt_tokens"`
	CompletionTokens int64     `json:"completion_tokens"`
	CachedTokens     int64     `json:"cached_tokens"`
	BiggestPrompt    int64     `json:"biggest_prompt"`
	LastUsed         time.Time `json:"last_used"`
}

type activePerson struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

type database struct {
	Mode   modelChoice `json:"mode"`
	People []*person   `json:"people"`
}

type usage struct {
	PromptTokens        int64 `json:"prompt_tokens"`
	CompletionTokens    int64 `json:"completion_tokens"`
	PromptTokensDetails struct {
		CachedTokens int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

type gateway struct {
	switching, modeError bool
	mu                   sync.Mutex
	db                   database
	dataPath             string
	password             string
	stateSecret          string
	upstream             *url.URL
	client               *http.Client
	probe                *http.Client
	slots                chan struct{}
	museSlot             chan struct{}
	queued               atomic.Int64
	waking               atomic.Int64
	lastRate             float64
	lastFirstToken       float64
	wakeMu               sync.Mutex
	lastWake             time.Time
	pendingWake          time.Time
	wakeClaimed          bool
	mac                  net.HardwareAddr
	broadcast            string
	stateMu              sync.Mutex
	gamingUntil          time.Time
	failedMu             sync.Mutex
	failed               map[string][]time.Time
}

func main() {
	if _, err := pageTemplates.load(); err != nil {
		log.Fatalf("load page template: %v", err)
	}
	password := os.Getenv("REGISTRATION_PASSWORD")
	secret := os.Getenv("STATE_SECRET")
	upstream, err := url.Parse(os.Getenv("STRATA_URL"))
	if err != nil || upstream.Host == "" || upstream.Scheme != "http" || len(password) < 16 || len(secret) < 16 {
		log.Fatal("set STRATA_URL (http), REGISTRATION_PASSWORD and STATE_SECRET (at least 16 characters each)")
	}
	var mac net.HardwareAddr
	if value := os.Getenv("PC_MAC"); value != "" {
		mac, err = net.ParseMAC(value)
		if err != nil || len(mac) != 6 {
			log.Fatal("PC_MAC must be the PC Ethernet adapter MAC")
		}
	}
	dataPath := os.Getenv("DATA_PATH")
	if dataPath == "" {
		dataPath = "data/gateway.json"
	}
	g := &gateway{dataPath: dataPath, password: password, stateSecret: secret, upstream: upstream,
		client: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 2}, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }},
		probe:  &http.Client{Timeout: 2 * time.Second}, slots: make(chan struct{}, 2), museSlot: make(chan struct{}, 1),
		mac: mac, broadcast: os.Getenv("WOL_BROADCAST"), failed: make(map[string][]time.Time)}
	if g.broadcast == "" {
		g.broadcast = "255.255.255.255:9"
	}
	if err := g.load(); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", g.home)
	mux.Handle("GET /assets/fonts/", http.StripPrefix("/assets/fonts/", http.FileServer(http.Dir("assets/fonts"))))
	mux.HandleFunc("GET /assets/terminal.js", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/terminal.js") })
	mux.HandleFunc("GET /assets/theme.js", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/theme.js") })
	mux.HandleFunc("GET /assets/status.js", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/status.js") })
	mux.HandleFunc("GET /assets/lab.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, "assets/lab.js")
	})
	mux.HandleFunc("GET /assets/logo.png", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/logo.png") })
	mux.HandleFunc("GET /assets/aperture-spinner.png", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/aperture-spinner.png") })
	mux.HandleFunc("GET /assets/status-gaming.png", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/status-gaming.png") })
	mux.HandleFunc("GET /assets/status-loading.png", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/status-loading.png") })
	mux.HandleFunc("GET /assets/status-sleep.png", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "assets/status-sleep.png") })
	mux.Handle("GET /assets/avatars/", http.StripPrefix("/assets/avatars/", http.FileServer(http.Dir("assets/avatars"))))
	mux.HandleFunc("POST /register", g.register)
	mux.HandleFunc("POST /internal/state", g.setState)
	mux.HandleFunc("POST /internal/wake-intent", g.claimWake)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /status", g.status)
	mux.HandleFunc("GET /lab/stats", g.labStats)
	mux.HandleFunc("POST /lab/mode", g.selectMode)
	mux.HandleFunc("POST /lab/restart", g.restartStrata)
	go func() {
		for {
			g.syncMode()
			time.Sleep(5 * time.Second)
		}
	}()
	mux.HandleFunc("GET /lab/strata/metrics", g.monitor)
	mux.HandleFunc("GET /lab/strata/api/expert-heat", g.monitor)
	mux.HandleFunc("GET /lab/strata/{file}", monitorAsset)
	mux.HandleFunc("GET /v1/models", g.models)
	mux.HandleFunc("POST /v1/chat/completions", g.proxy)
	mux.HandleFunc("POST /v1/completions", g.proxy)
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("gateway listening on %s", addr)
	log.Fatal((&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}).ListenAndServe())
}

func (g *gateway) load() error {
	b, err := os.ReadFile(g.dataPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &g.db)
}

func (g *gateway) save() error {
	if err := os.MkdirAll(filepath.Dir(g.dataPath), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(g.db, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(g.dataPath), ".gateway-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), g.dataPath)
}

func (g *gateway) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	g.mu.Lock()
	people := make([]person, 0, len(g.db.People))
	for _, p := range g.db.People {
		people = append(people, *p)
	}
	g.mu.Unlock()
	sort.Slice(people, func(i, j int) bool {
		a := people[i].PromptTokens + people[i].CompletionTokens
		b := people[j].PromptTokens + people[j].CompletionTokens
		if a == b {
			return people[i].Name < people[j].Name
		}
		return a > b
	})
	status, _ := g.currentStatus(r.Context())
	d := struct {
		People         []person
		Avatars        []string
		State          string
		Queued         int64
		WakeConfigured bool
		Key            string
		Error          string
		Endpoint       string
	}{
		People: people, Avatars: avatars, State: status, Queued: g.queued.Load(), WakeConfigured: len(g.mac) == 6, Endpoint: endpoint(r),
	}
	page(w, d)
}

func endpoint(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host + "/v1"
}

func (g *gateway) checkPassword(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	if !sameOrigin(r) {
		http.Error(w, "Нельзя отправить форму с другого сайта", http.StatusForbidden)
		return false
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if forwarded := net.ParseIP(r.Header.Get("CF-Connecting-IP")); forwarded != nil {
		ip = forwarded.String()
	}
	if g.tooManyFailures(ip) {
		http.Error(w, "Слишком много попыток. Попробуй позже", http.StatusTooManyRequests)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Ошибка формы. Проверь поля и попробуй снова", 400)
		return false
	}
	if g.password == "" || subtle.ConstantTimeCompare([]byte(r.PostFormValue("password")), []byte(g.password)) != 1 {
		g.recordFailure(ip)
		http.Error(w, "Неверный общий пароль", 403)
		return false
	}
	return true
}

func (g *gateway) register(w http.ResponseWriter, r *http.Request) {
	if !g.checkPassword(w, r) {
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if len(name) < 2 || len(name) > 40 || strings.ContainsAny(name, "\n\r\t") {
		http.Error(w, "Имя должно содержать от 2 до 40 символов", 400)
		return
	}
	avatar := r.FormValue("avatar")
	validAvatar := false
	for _, a := range avatars {
		if a == avatar {
			validAvatar = true
			break
		}
	}
	if !validAvatar {
		http.Error(w, "Выбери аватар", 400)
		return
	}
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		http.Error(w, "Не удалось создать ключ. Попробуй снова", 500)
		return
	}
	key := "sk-wake-" + hex.EncodeToString(keyBytes)
	hash := sha256.Sum256([]byte(key))
	g.mu.Lock()
	for _, p := range g.db.People {
		if strings.EqualFold(p.Name, name) {
			g.mu.Unlock()
			http.Error(w, "Это имя уже занято. Выбери другое", 409)
			return
		}
	}
	p := &person{Name: name, Avatar: avatar, KeyHash: hex.EncodeToString(hash[:])}
	g.db.People = append(g.db.People, p)
	if err := g.save(); err != nil {
		g.db.People = g.db.People[:len(g.db.People)-1]
		g.mu.Unlock()
		log.Print(err)
		http.Error(w, "Не удалось сохранить аккаунт. Попробуй снова", 500)
		return
	}
	g.mu.Unlock()
	page(w, struct {
		People   []person
		Avatars  []string
		State    string
		Queued   int64
		Key      string
		Error    string
		Endpoint string
	}{Key: key, Endpoint: endpoint(r)})
}

func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	return o == "https://"+r.Host || o == "http://"+r.Host
}

func (g *gateway) tooManyFailures(ip string) bool {
	g.failedMu.Lock()
	defer g.failedMu.Unlock()
	var recent []time.Time
	for _, t := range g.failed[ip] {
		if time.Since(t) < 15*time.Minute {
			recent = append(recent, t)
		}
	}
	g.failed[ip] = recent
	return len(recent) >= 5
}

func (g *gateway) recordFailure(ip string) {
	g.failedMu.Lock()
	defer g.failedMu.Unlock()
	g.failed[ip] = append(g.failed[ip], time.Now())
}

func (g *gateway) person(r *http.Request) *person {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return nil
	}
	h := sha256.Sum256([]byte(strings.TrimPrefix(auth, "Bearer ")))
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, p := range g.db.People {
		stored, err := hex.DecodeString(p.KeyHash)
		if err == nil && len(stored) == len(h) && subtle.ConstantTimeCompare(stored, h[:]) == 1 {
			return p
		}
	}
	return nil
}

const labModel = "qwen4-35b-a3b"

var contextProfiles = []struct {
	id     string
	tokens int
}{
	{"qwen4-128k", 131072},
	{"qwen4-256k", 262144},
	{"qwen4-512k", 524288},
}

func (g *gateway) models(w http.ResponseWriter, r *http.Request) {
	if g.person(r) == nil {
		unauthorized(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	data := []map[string]any{{"id": labModel, "object": "model", "owned_by": "qwen"}}
	for _, profile := range contextProfiles {
		data = append(data, map[string]any{"id": profile.id, "object": "model", "owned_by": "qwen", "context_length": profile.tokens})
	}
	json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "invalid API key", 401)
}

func (g *gateway) setState(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Gateway-Secret")), []byte(g.stateSecret)) != 1 {
		http.Error(w, "forbidden", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	var body struct {
		State string `json:"state"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || (body.State != "gaming" && body.State != "off") {
		http.Error(w, "state must be gaming or off", 400)
		return
	}
	g.stateMu.Lock()
	if body.State == "gaming" {
		g.gamingUntil = time.Now().Add(20 * time.Second)
	} else {
		g.gamingUntil = time.Time{}
	}
	g.stateMu.Unlock()
	if body.State == "gaming" {
		g.wakeMu.Lock()
		g.pendingWake = time.Time{}
		g.wakeClaimed = false
		g.wakeMu.Unlock()
	}
	w.WriteHeader(204)
}

func (g *gateway) isGaming() bool {
	g.stateMu.Lock()
	defer g.stateMu.Unlock()
	return time.Now().Before(g.gamingUntil)
}

func (g *gateway) upstreamReady(ctx context.Context) bool {
	u := *g.upstream
	u.Path = "/health"
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return false
	}
	resp, err := g.probe.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

func (g *gateway) pcState(ctx context.Context) string {
	if g.isGaming() {
		return "gaming"
	}
	if g.upstreamReady(ctx) {
		return "ready"
	}
	if g.waking.Load() > 0 {
		return "starting"
	}
	return "off"
}

func (g *gateway) currentStatus(ctx context.Context) (string, []activePerson) {
	state := g.pcState(ctx)
	g.mu.Lock()
	active := make([]activePerson, 0, len(g.db.People))
	for _, p := range g.db.People {
		if p.Active > 0 {
			active = append(active, activePerson{Name: p.Name, Avatar: avatarPath(p.Avatar)})
		}
	}
	g.mu.Unlock()
	if state != "gaming" && len(active) > 0 {
		state = "coding"
	}
	return state, active
}

func (g *gateway) status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	state, active := g.currentStatus(r.Context())
	json.NewEncoder(w).Encode(struct {
		State          string         `json:"state"`
		WakeConfigured bool           `json:"wake_configured"`
		Active         []activePerson `json:"active"`
	}{State: state, WakeConfigured: len(g.mac) == 6, Active: active})
}

func (g *gateway) wake() error {
	if len(g.mac) != 6 {
		return errors.New("wake-on-LAN is not configured")
	}
	g.wakeMu.Lock()
	defer g.wakeMu.Unlock()
	if time.Since(g.lastWake) < 30*time.Second {
		return nil
	}
	addr, err := net.ResolveUDPAddr("udp4", g.broadcast)
	if err != nil {
		return err
	}
	c, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return err
	}
	defer c.Close()
	raw, err := c.SyscallConn()
	if err != nil {
		return err
	}
	var socketErr error
	if err := raw.Control(func(fd uintptr) {
		socketErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
	}); err != nil {
		return err
	}
	if socketErr != nil {
		return socketErr
	}
	if err := c.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return err
	}
	packet := append(bytes.Repeat([]byte{0xff}, 6), bytes.Repeat(g.mac, 16)...)
	_, err = c.Write(packet)
	if err == nil {
		g.lastWake = time.Now()
		if g.pendingWake.IsZero() || g.wakeClaimed || g.lastWake.Sub(g.pendingWake) > 8*time.Minute {
			g.pendingWake = g.lastWake
			g.wakeClaimed = false
		}
	}
	return err
}

func (g *gateway) waitReady(ctx context.Context) error {
	if g.isGaming() {
		return errors.New("PC is gaming")
	}
	if g.upstreamReady(ctx) {
		return nil
	}
	if err := g.wake(); err != nil {
		return err
	}
	g.waking.Add(1)
	defer g.waking.Add(-1)
	timer := time.NewTimer(8 * time.Minute)
	defer timer.Stop()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return errors.New("PC did not become ready after wake")
		case <-ticker.C:
			if g.isGaming() {
				return errors.New("PC is gaming")
			}
			if g.upstreamReady(ctx) {
				return nil
			}
			if err := g.wake(); err != nil {
				log.Printf("wake retry: %v", err)
			}
		}
	}
}

func (g *gateway) acquire(ctx context.Context, slots chan struct{}) bool {
	select {
	case slots <- struct{}{}:
	default:
		g.queued.Add(1)
		select {
		case slots <- struct{}{}:
			g.queued.Add(-1)
		case <-ctx.Done():
			g.queued.Add(-1)
			return false
		}
	}
	return true
}

func (g *gateway) proxy(w http.ResponseWriter, r *http.Request) {
	p := g.person(r)
	if p == nil {
		unauthorized(w)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "request too large", 413)
		return
	}
	if !json.Valid(body) {
		http.Error(w, "invalid JSON", 400)
		return
	}
	var options struct {
		Stream bool `json:"stream"`
	}
	json.Unmarshal(body, &options)
	heartbeat := startWaitHeartbeat(w, options.Stream, heartbeatInterval)
	defer heartbeat.stop()
	if !g.acquire(r.Context(), g.slots) {
		return
	}
	defer func() { <-g.slots }()
	if err := g.waitReady(r.Context()); err != nil {
		writeWaitError(w, err.Error(), 503, heartbeat.stop(), options.Stream)
		return
	}
	var mode string
	for {
		if err := g.waitMode(r.Context()); err != nil {
			writeWaitError(w, err.Error(), 503, heartbeat.stop(), options.Stream)
			return
		}
		g.mu.Lock()
		mode = g.choice().Current
		g.mu.Unlock()
		if mode != "muse" {
			break
		}
		if !g.acquire(r.Context(), g.museSlot) {
			return
		}
		g.mu.Lock()
		choice := g.choice()
		g.mu.Unlock()
		if choice.Current == mode && choice.Selected == mode {
			defer func() { <-g.museSlot }()
			break
		}
		<-g.museSlot
	}
	body = upstreamBody(body, mode, r.URL.Path == "/v1/chat/completions")
	u := *g.upstream
	u.Path = r.URL.Path
	up, err := http.NewRequestWithContext(r.Context(), "POST", u.String(), bytes.NewReader(body))
	if err != nil {
		writeWaitError(w, "upstream request failed", 502, heartbeat.stop(), options.Stream)
		return
	}
	up.Header.Set("Content-Type", "application/json")
	started := time.Now()
	g.mu.Lock()
	p.Active++
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		p.Active--
		g.mu.Unlock()
	}()
	resp, err := g.client.Do(up)
	if err != nil {
		writeWaitError(w, "model unavailable", 502, heartbeat.stop(), options.Stream)
		return
	}
	defer resp.Body.Close()
	var reader *bufio.Reader
	if resp.StatusCode >= 200 && resp.StatusCode < 300 && strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		reader = bufio.NewReader(resp.Body)
		if _, err := reader.Peek(1); err != nil {
			writeWaitError(w, "model stream closed before first event", 502, heartbeat.stop(), options.Stream)
			return
		}
	}
	startedResponse := heartbeat.stop()
	if !startedResponse {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if startedResponse {
			writeWaitError(w, "model unavailable", resp.StatusCode, true, options.Stream)
			return
		}
		io.Copy(w, io.LimitReader(resp.Body, 1<<20))
		return
	}
	var count usage
	complete := false
	var firstToken time.Duration
	if reader != nil {
		for {
			line, e := reader.ReadBytes('\n')
			if len(line) > 0 {
				if _, writeErr := w.Write(line); writeErr != nil {
					return
				}
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				trimmed := bytes.TrimSpace(line)
				if bytes.Equal(trimmed, []byte("data: [DONE]")) {
					complete = true
				}
				if bytes.HasPrefix(trimmed, []byte("data: ")) {
					var part struct {
						Usage   *usage `json:"usage"`
						Choices []struct {
							Delta struct {
								Content   string `json:"content"`
								Reasoning string `json:"reasoning_content"`
							} `json:"delta"`
						} `json:"choices"`
					}
					if json.Unmarshal(trimmed[6:], &part) == nil && part.Usage != nil {
						count = *part.Usage
					}
					if firstToken == 0 && len(part.Choices) > 0 && (part.Choices[0].Delta.Content != "" || part.Choices[0].Delta.Reasoning != "") {
						firstToken = time.Since(started)
					}
				}
			}
			if e != nil {
				break
			}
		}
	} else {
		b, e := io.ReadAll(io.LimitReader(resp.Body, 16<<20+1))
		if e != nil || len(b) > 16<<20 {
			return
		}
		if _, e = w.Write(b); e != nil {
			return
		}
		var result struct {
			Usage *usage `json:"usage"`
		}
		if json.Unmarshal(b, &result) == nil && result.Usage != nil {
			count = *result.Usage
			complete = true
		}
	}
	if complete {
		g.recordUsage(p, count)
		if count.CompletionTokens > 0 {
			g.mu.Lock()
			g.lastRate = float64(count.CompletionTokens) / time.Since(started).Seconds()
			g.lastFirstToken = firstToken.Seconds()
			g.mu.Unlock()
		}
	}
}

func upstreamBody(body []byte, mode string, chat bool) []byte {
	var request map[string]json.RawMessage
	if json.Unmarshal(body, &request) != nil || request == nil {
		return body
	}
	changed := chat && mapReasoningEffort(request, mode)
	var model string
	if json.Unmarshal(request["model"], &model) == nil {
		for _, profile := range contextProfiles {
			if model == profile.id {
				request["model"], _ = json.Marshal(labModel)
				changed = true
				break
			}
		}
	}
	if !changed {
		return body
	}
	updated, err := json.Marshal(request)
	if err != nil {
		return body
	}
	return updated
}

func mapReasoningEffort(request map[string]json.RawMessage, mode string) bool {
	aliases := map[string]string{"minimal": "low", "medium": "high", "max": "xhigh"}
	if mode == "muse" {
		delete(aliases, "medium")
	}
	mapField := func(fields map[string]json.RawMessage) bool {
		var effort string
		if json.Unmarshal(fields["reasoning_effort"], &effort) != nil {
			return false
		}
		mapped, ok := aliases[effort]
		if !ok {
			return false
		}
		fields["reasoning_effort"], _ = json.Marshal(mapped)
		return true
	}
	changed := mapField(request)
	var kwargs map[string]json.RawMessage
	if json.Unmarshal(request["chat_template_kwargs"], &kwargs) == nil && kwargs != nil && mapField(kwargs) {
		request["chat_template_kwargs"], _ = json.Marshal(kwargs)
		changed = true
	}
	return changed
}

func (g *gateway) recordUsage(p *person, u usage) {
	g.mu.Lock()
	defer g.mu.Unlock()
	p.Requests++
	p.PromptTokens += u.PromptTokens
	p.CompletionTokens += u.CompletionTokens
	p.CachedTokens += u.PromptTokensDetails.CachedTokens
	if u.PromptTokens > p.BiggestPrompt {
		p.BiggestPrompt = u.PromptTokens
	}
	p.LastUsed = time.Now().UTC()
	if err := g.save(); err != nil {
		log.Printf("stats save failed: %v", err)
	}
}

func compactTokens(n int64) string {
	value, suffix := float64(n), ""
	switch {
	case n >= 999_995_000_000:
		value, suffix = value/1e12, " трлн"
	case n >= 999_995_000:
		value, suffix = value/1e9, " млрд"
	case n >= 999_995:
		value, suffix = value/1e6, " млн"
	case n >= 1_000:
		value, suffix = value/1e3, " тыс."
	default:
		return strconv.FormatInt(n, 10)
	}
	formatted := strconv.FormatFloat(value, 'f', 2, 64)
	formatted = strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
	return strings.ReplaceAll(formatted, ".", ",") + suffix
}

var pageFunctions = template.FuncMap{
	"rank":       func(i int) int { return i + 1 },
	"total":      func(p person) int64 { return p.PromptTokens + p.CompletionTokens },
	"compact":    compactTokens,
	"avatarPath": avatarPath,
	"avatarName": func(i int) string { return avatarNames[i] },
}

type pageTemplateStore struct {
	mu      sync.Mutex
	path    string
	source  string
	current *template.Template
}

func (s *pageTemplateStore) load() (*template.Template, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if s.current != nil {
			return s.current, nil
		}
		return nil, err
	}
	if string(data) == s.source && s.current != nil {
		return s.current, nil
	}
	t, err := template.New("page").Funcs(pageFunctions).Parse(string(data))
	if err != nil {
		if s.current != nil {
			log.Printf("page template reload: %v", err)
			return s.current, nil
		}
		return nil, err
	}
	s.source, s.current = string(data), t
	return t, nil
}

var pageTemplates = pageTemplateStore{path: "web/page.html"}

func page(w http.ResponseWriter, data any) {
	t, err := pageTemplates.load()
	if err != nil {
		log.Printf("page template: %v", err)
		http.Error(w, "page unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'unsafe-inline'; img-src 'self'; font-src 'self'; connect-src 'self'; frame-src 'self' https://www.youtube-nocookie.com; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	if err := t.Execute(w, data); err != nil {
		log.Printf("page: %v", err)
	}
}
