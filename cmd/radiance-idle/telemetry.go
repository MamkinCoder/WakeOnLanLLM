package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const telemetryPath = "/var/lib/radiance-idle/telemetry.json"

const COMPLETION_DEBOUNCE_SECONDS = 5

type rgbTel struct {
	mu           sync.Mutex
	active       int
	state        string
	reasonTPS    float64
	contentTPS   float64
	promptTokens int
	ctxLimit     int
	chars        string
	health       bool
	pendingUntil time.Time
	completedAt  time.Time
	reasonWin    float64
	contentWin   float64
	winStart     time.Time
	sawReason    bool
	sawContent   bool
	doneSeen     bool
	curSuccess   bool
}

var tel = &rgbTel{state: "idle", winStart: time.Now()}

func (t *rgbTel) start() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.active++
	t.pendingUntil = time.Time{}
	t.completedAt = time.Time{}
	if t.state != "loading" {
		t.state = "prefill"
	}
	t.sawReason, t.sawContent, t.doneSeen = false, false, false
	t.curSuccess = false
	t.chars = ""
}

func (t *rgbTel) setLoading(on bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if on && t.active == 0 {
		t.state = "loading"
	} else if !on && t.state == "loading" {
		t.state = "idle"
	}
}

func (t *rgbTel) observeText(reasoning, content string, finish bool, promptTokens int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if now.Sub(t.winStart) >= time.Second {
		t.reasonTPS = t.reasonWin
		t.contentTPS = t.contentWin
		t.reasonWin, t.contentWin = 0, 0
		t.winStart = now
	}
	if reasoning != "" {
		if !t.sawReason && !t.sawContent {
			t.state = "thinking"
		}
		t.sawReason = true
		t.reasonWin += float64(len([]rune(reasoning))) / 4
	}
	if content != "" {
		t.state = "generating"
		t.sawContent = true
		t.contentWin += float64(len([]rune(content))) / 4
	}
	t.chars = (t.chars + reasoning + content)
	if len(t.chars) > 120 {
		t.chars = t.chars[len(t.chars)-120:]
	}
	if promptTokens > 0 {
		t.promptTokens = promptTokens
	}
	if finish {
		t.doneSeen = true
	}
}

func (t *rgbTel) markDone() {
	t.doneSeen = true
	t.curSuccess = true
}

func (t *rgbTel) end() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.active > 0 {
		t.active--
	}
	if t.curSuccess && t.active == 0 {
		t.pendingUntil = time.Now().Add(time.Duration(COMPLETION_DEBOUNCE_SECONDS) * time.Second)
		t.state = "completed_pending"
	} else if t.active == 0 {
		t.state = "idle"
	}
}

func (t *rgbTel) tick() {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if t.state == "completed_pending" && !now.Before(t.pendingUntil) {
		t.state = "completed"
		t.completedAt = now
	}
	if t.state == "completed" && now.Sub(t.completedAt) > 3*time.Second {
		t.state = "idle"
	}
}

func (t *rgbTel) publish() {
	t.mu.Lock()
	snapshot := struct {
		State        string  `json:"state"`
		Active       int     `json:"active"`
		Health       bool    `json:"health"`
		ReasonTPS    float64 `json:"reason_tps"`
		ContentTPS   float64 `json:"content_tps"`
		PromptTokens int     `json:"prompt_tokens"`
		CtxLimit     int     `json:"ctx_limit"`
		Chars        string  `json:"chars"`
	}{t.state, t.active, t.health, t.reasonTPS, t.contentTPS, t.promptTokens, t.ctxLimit, t.chars}
	t.mu.Unlock()
	data, _ := json.Marshal(snapshot)
	tmp := telemetryPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err == nil {
		_ = os.Rename(tmp, telemetryPath)
	}
}

type sseTap struct {
	up  io.Reader
	tel *rgbTel
	buf []byte
	done bool
}

func newSSETap(up io.Reader, t *rgbTel) *sseTap {
	return &sseTap{up: up, tel: t}
}

func (s *sseTap) Read(p []byte) (int, error) {
	n, err := s.up.Read(p)
	if n > 0 {
		s.buf = append(s.buf, p[:n]...)
		for {
			idx := bytes.IndexByte(s.buf, '\n')
			if idx < 0 {
				break
			}
			line := strings.TrimRight(string(s.buf[:idx]), "\r")
			s.buf = s.buf[idx+1:]
			s.processLine(line)
		}
	}
	if err == io.EOF && !s.done {
		s.done = true
	}
	return n, err
}

func (s *sseTap) processLine(line string) {
	rest, ok := strings.CutPrefix(line, "data: ")
	if !ok {
		return
	}
	if strings.TrimSpace(rest) == "[DONE]" {
		if !s.done {
			s.done = true
			s.tel.markDone()
			s.tel.observeText("", "", true, 0)
		}
		return
	}
	var chunk struct {
		Choices []struct {
			Delta struct {
				ReasoningContent string `json:"reasoning_content"`
				Content          string `json:"content"`
			} `json:"delta"`
			FinishReason *string `json:"finish_reason"`
		} `json:"choices"`
		Timings struct {
			PromptN int `json:"prompt_n"`
		} `json:"timings"`
	}
	if err := json.Unmarshal([]byte(rest), &chunk); err != nil {
		return
	}
	for _, ch := range chunk.Choices {
		finish := ch.FinishReason != nil && *ch.FinishReason != ""
		if finish && !s.done {
			s.done = true
			s.tel.markDone()
		}
		s.tel.observeText(ch.Delta.ReasoningContent, ch.Delta.Content, finish, chunk.Timings.PromptN)
	}
}

type bodyTap struct {
	up     io.Reader
	tel    *rgbTel
	status int
	buf    []byte
	done   bool
}

func newBodyTap(up io.Reader, t *rgbTel, status int) *bodyTap {
	return &bodyTap{up: up, tel: t, status: status}
}

func (b *bodyTap) Read(p []byte) (int, error) {
	n, err := b.up.Read(p)
	if n > 0 {
		b.buf = append(b.buf, p[:n]...)
	}
	if err == io.EOF && !b.done {
		b.done = true
		var resp struct {
			Choices []struct {
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage struct {
				PromptTokens int `json:"prompt_tokens"`
			} `json:"usage"`
		}
		if b.status == http.StatusOK && json.Unmarshal(b.buf, &resp) == nil && len(resp.Choices) > 0 {
			b.tel.markDone()
			b.tel.observeText("", "", resp.Choices[0].FinishReason != nil && *resp.Choices[0].FinishReason != "", resp.Usage.PromptTokens)
		}
	}
	return n, err
}

func telemetryLoop(client *http.Client) {
	for {
		tel.tick()
		tel.publish()
		req, err := http.NewRequest(http.MethodGet, radTargetURL+"/stats", nil)
		if err == nil {
			resp, err := client.Do(req)
			if err == nil {
				var st struct {
					KVTokensMax int `json:"kv_tokens_max"`
				}
				if json.NewDecoder(resp.Body).Decode(&st) == nil && st.KVTokensMax > 0 {
					tel.mu.Lock()
					tel.ctxLimit = st.KVTokensMax
					tel.mu.Unlock()
				}
				resp.Body.Close()
			}
		}
		req2, err := http.NewRequest(http.MethodGet, radTargetURL+"/health", nil)
		if err == nil {
			resp, err := client.Do(req2)
			if err == nil {
				tel.mu.Lock()
				tel.health = resp.StatusCode == http.StatusOK
				tel.mu.Unlock()
				resp.Body.Close()
			}
		}
		time.Sleep(2 * time.Second)
	}
}

func telemetryDir() {
	_ = os.MkdirAll("/var/lib/radiance-idle", 0o755)
}

func (s *sseTap) Close() error {
	if c, ok := s.up.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

func (b *bodyTap) Close() error {
	if c, ok := b.up.(io.Closer); ok {
		return c.Close()
	}
	return nil
}
