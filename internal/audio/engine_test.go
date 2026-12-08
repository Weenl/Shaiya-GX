package audio

import "testing"

func TestSetMutedPreservesConfiguredVolume(t *testing.T) {
	e := &Engine{musicMix: 1, effectsMix: 1, ambientMix: 1}
	e.SetVolume(0.6)
	if e.effectiveVolume() != 0.6 {
		t.Fatalf("effectiveVolume() = %v, want 0.6", e.effectiveVolume())
	}

	e.SetMuted(true)
	if !e.Muted() {
		t.Fatal("Muted() = false, want true")
	}
	if e.effectiveVolume() != 0 {
		t.Fatalf("effectiveVolume() while muted = %v, want 0", e.effectiveVolume())
	}
	if e.volume != 0.6 {
		t.Fatalf("volume while muted = %v, want 0.6", e.volume)
	}

	e.SetVolume(0.8)
	e.SetMix(0.5, 0.5, 0.5)
	if e.effectiveVolume() != 0 {
		t.Fatalf("effectiveVolume() after SetVolume while muted = %v, want 0", e.effectiveVolume())
	}

	e.SetMuted(false)
	if e.Muted() {
		t.Fatal("Muted() = true after unmute, want false")
	}
	if e.effectiveVolume() != 0.8 {
		t.Fatalf("effectiveVolume() after unmute = %v, want 0.8", e.effectiveVolume())
	}
}

func TestPlaySkippedWhileMuted(t *testing.T) {
	ready := make(chan struct{})
	close(ready)
	e := &Engine{
		ready:      ready,
		volume:     1,
		effectsMix: 1,
		read: func(string) ([]byte, error) {
			t.Fatal("read called while muted")
			return nil, nil
		},
	}
	e.SetMuted(true)
	if err := e.Play("Sound/ui_button001.ogg", 1); err != nil {
		t.Fatalf("Play() error = %v, want nil", err)
	}
}
