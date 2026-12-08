package main

import (
	"testing"
	"time"
)

func TestFramePacerKeepsTheSchedule(t *testing.T) {
	var p framePacer
	now := time.Unix(100, 0)
	if p.delay(now, 100) != 0 {
		t.Fatal("first frame waited")
	}
	if d := p.delay(now.Add(4*time.Millisecond), 100); d != 6*time.Millisecond {
		t.Fatal("short frame", d)
	}
	if d := p.delay(now.Add(50*time.Millisecond), 100); d != 0 {
		t.Fatal("late frame", d)
	}
	if p.delay(now, 0) != 0 {
		t.Fatal("unlimited waited")
	}
}

func TestFrameLimitThrottlesUnfocusedWindow(t *testing.T) {
	if got := frameLimit(0, true); got != 0 {
		t.Fatalf("focused unlimited = %d, want 0", got)
	}
	if got := frameLimit(120, true); got != 120 {
		t.Fatalf("focused capped = %d, want 120", got)
	}
	if got := frameLimit(0, false); got != backgroundFrameLimit {
		t.Fatalf("unfocused unlimited = %d, want %d", got, backgroundFrameLimit)
	}
	if got := frameLimit(120, false); got != backgroundFrameLimit {
		t.Fatalf("unfocused high cap = %d, want %d", got, backgroundFrameLimit)
	}
	if got := frameLimit(15, false); got != 15 {
		t.Fatalf("unfocused lower cap = %d, want 15", got)
	}
}
