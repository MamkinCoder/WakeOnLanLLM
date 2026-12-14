package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

var heartbeatInterval = 15 * time.Second

type waitHeartbeat struct {
	stopCh chan struct{}
	done   chan struct{}
	once   sync.Once
	sent   bool
}

func startWaitHeartbeat(w http.ResponseWriter, stream bool, interval time.Duration) *waitHeartbeat {
	h := &waitHeartbeat{stopCh: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(h.done)
		f, ok := w.(http.Flusher)
		if !ok {
			return
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-h.stopCh:
				return
			case <-ticker.C:
				if !h.sent {
					w.Header().Set("Cache-Control", "no-store")
					w.Header().Set("X-Accel-Buffering", "no")
					if stream {
						w.Header().Set("Content-Type", "text/event-stream")
					} else {
						w.Header().Set("Content-Type", "application/json")
					}
					h.sent = true
				}
				message := " \n"
				if stream {
					message = ": waiting for model\n\n"
				}
				if _, err := fmt.Fprint(w, message); err != nil {
					return
				}
				f.Flush()
			}
		}
	}()
	return h
}

func (h *waitHeartbeat) stop() bool {
	h.once.Do(func() { close(h.stopCh) })
	<-h.done
	return h.sent
}

func writeWaitError(w http.ResponseWriter, message string, code int, started, stream bool) {
	if !started {
		http.Error(w, message, code)
		return
	}
	body, _ := json.Marshal(map[string]any{"error": map[string]any{"message": message, "type": "server_error", "code": code}})
	if stream {
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", body)
	} else {
		w.Write(body)
	}
}
