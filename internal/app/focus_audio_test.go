package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/audio"
)

func TestSetWindowFocusedMutesAudio(t *testing.T) {
	(&App{}).SetWindowFocused(false)

	a := &App{sound: &audio.Engine{}}
	a.SetWindowFocused(false)
	if !a.sound.Muted() {
		t.Fatal("sound.Muted() = false when unfocused, want true")
	}
	a.SetWindowFocused(true)
	if a.sound.Muted() {
		t.Fatal("sound.Muted() = true when focused, want false")
	}
}
