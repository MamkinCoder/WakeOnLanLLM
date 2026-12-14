package main

import (
	"os"
	"testing"
	"time"
)

func TestDesktopActivityThroughAutomaticLock(t *testing.T) {
	now := time.Now()
	status := desktopStatus{Enabled: true, StateLoaded: true, Screensaver: 150, Lock: 300}
	var activity desktopActivity
	activity.observe(now, status, lockStatus{})
	status.InIdleCycle = true
	activity.observe(now.Add(150*time.Second), status, lockStatus{})
	if !activity.inactive || !activity.since.Equal(now) {
		t.Fatal("idle transition did not retain the last input time")
	}
	status.InIdleCycle = false
	lock := lockStatus{Locked: true, LastEventAt: now.Add(300 * time.Second).Format(time.RFC3339Nano)}
	activity.observe(now.Add(300*time.Second), status, lock)
	if !activity.inactive || !activity.since.Equal(now) {
		t.Fatal("automatic lock reset desktop idle time")
	}
	lock.Authenticating = true
	activity.observe(now.Add(10*time.Minute), status, lock)
	if !activity.since.Equal(now.Add(10 * time.Minute)) {
		t.Fatal("lock-screen authentication was ignored")
	}
	lock.Authenticating = false
	status.StayAwake = true
	activity.observe(now.Add(11*time.Minute), status, lock)
	if activity.inactive {
		t.Fatal("stay-awake setting was ignored")
	}
}

func TestManuallyLockedDesktopStartsIdleAtLock(t *testing.T) {
	now := time.Now()
	status := desktopStatus{Enabled: true, StateLoaded: true, Screensaver: 150}
	var activity desktopActivity
	activity.observe(now, status, lockStatus{})
	activity.observe(now.Add(time.Minute), status, lockStatus{Locked: true})
	if !activity.inactive || !activity.since.Equal(now.Add(time.Minute)) {
		t.Fatal("manual lock was treated as earlier inactivity")
	}
}

func TestLiveDesktopGuard(t *testing.T) {
	if os.Getenv("SMALLTIDE_TEST_DESKTOP_GUARD") != "1" {
		t.Skip("live system check is disabled")
	}
	watcher := &desktopWatcher{activity: make(map[string]*desktopActivity)}
	allowed, err := watcher.idle(time.Now(), 40*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if allowed && len(watcher.activity) != 0 {
		t.Fatal("newly observed desktop should not be immediately idle")
	}
	t.Logf("desktop allows shutdown: %t", allowed)
}
