package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type loginSession struct {
	UID   int     `json:"uid"`
	Class string  `json:"class"`
	Seat  *string `json:"seat"`
	TTY   *string `json:"tty"`
}

type desktopStatus struct {
	Enabled     bool `json:"enabled"`
	StayAwake   bool `json:"stayAwake"`
	StateLoaded bool `json:"stayAwakeStateLoaded"`
	Idle        bool `json:"idle"`
	InIdleCycle bool `json:"inIdleCycle"`
	Screensaver int  `json:"screensaver"`
	Lock        int  `json:"lock"`
}

type lockStatus struct {
	Locked         bool   `json:"locked"`
	Authenticating bool   `json:"authenticating"`
	LastEventAt    string `json:"lastEventAt"`
}

type desktopActivity struct {
	since       time.Time
	inactive    bool
	locked      bool
	lockEventAt string
}

func (a *desktopActivity) observe(now time.Time, status desktopStatus, lock lockStatus) {
	inactive := status.Enabled && status.StateLoaded && !status.StayAwake && (status.Idle || status.InIdleCycle || lock.Locked)
	if a.since.IsZero() || !inactive {
		a.since = now
	} else if !a.inactive {
		a.since = now
		if !lock.Locked {
			first := status.Screensaver
			if first <= 0 || (status.Lock > 0 && status.Lock < first) {
				first = status.Lock
			}
			if first > 0 {
				a.since = now.Add(-time.Duration(first) * time.Second)
			}
		}
	}
	if lock.Locked && (lock.Authenticating || (a.locked && lock.LastEventAt != "" && lock.LastEventAt != a.lockEventAt)) {
		a.since = now
	}
	a.inactive = inactive
	a.locked = lock.Locked
	a.lockEventAt = lock.LastEventAt
}

type desktopWatcher struct {
	activity map[string]*desktopActivity
}

func queryShell(path, target string, status any) error {
	conn, err := net.DialTimeout("unix", path, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	if _, err := io.WriteString(conn, target+"\x1fstatus\x1e"); err != nil {
		return err
	}
	result, err := bufio.NewReader(io.LimitReader(conn, 65536)).ReadString('\x1e')
	if err != nil || !strings.HasPrefix(result, "OK\x1f") {
		return errors.New("desktop status unavailable")
	}
	return json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(result, "OK\x1f"), "\x1e")), status)
}

func (w *desktopWatcher) idle(now time.Time, threshold time.Duration) (allowed bool, resultErr error) {
	defer func() {
		if resultErr != nil {
			clear(w.activity)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/usr/bin/loginctl", "list-sessions", "--json=short").Output()
	if err != nil {
		return false, err
	}
	var sessions []loginSession
	if err := json.Unmarshal(data, &sessions); err != nil {
		return false, err
	}
	data, err = exec.CommandContext(ctx, "/usr/bin/systemd-inhibit", "--list", "--json=short").Output()
	if err != nil {
		return false, err
	}
	var inhibitors []struct {
		What string `json:"what"`
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal(data, &inhibitors); err != nil {
		return false, err
	}
	for _, inhibitor := range inhibitors {
		if inhibitor.Mode == "block" {
			for _, kind := range strings.Split(inhibitor.What, ":") {
				if kind == "idle" || kind == "sleep" || kind == "shutdown" {
					clear(w.activity)
					return false, nil
				}
			}
		}
	}
	checked := make(map[int]bool)
	seen := make(map[string]bool)
	allIdle := true
	for _, session := range sessions {
		if session.Class != "user" {
			continue
		}
		if session.Seat == nil || *session.Seat == "" {
			if session.TTY != nil && *session.TTY != "" {
				clear(w.activity)
				return false, nil
			}
			continue
		}
		if checked[session.UID] {
			continue
		}
		checked[session.UID] = true
		paths, err := filepath.Glob(fmt.Sprintf("/run/user/%d/omarchy-shell-*.sock", session.UID))
		if err != nil || len(paths) == 0 {
			return false, errors.New("desktop idle monitor unavailable")
		}
		for _, path := range paths {
			seen[path] = true
			var status desktopStatus
			if err := queryShell(path, "idle", &status); err != nil {
				return false, err
			}
			var lock lockStatus
			if err := queryShell(path, "lock", &lock); err != nil {
				return false, err
			}
			activity := w.activity[path]
			if activity == nil {
				activity = &desktopActivity{}
				w.activity[path] = activity
			}
			activity.observe(now, status, lock)
			if !activity.inactive || now.Sub(activity.since) < threshold {
				allIdle = false
			}
		}
	}
	for path := range w.activity {
		if !seen[path] {
			delete(w.activity, path)
		}
	}
	return allIdle, nil
}
