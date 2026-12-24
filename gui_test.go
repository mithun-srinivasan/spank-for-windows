package main

import (
	"context"
	"image/png"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
	"github.com/mithun-srinivasan/spank-for-windows/sensor"
)

type fakeMic struct{ err error }

func (m fakeMic) Listen(ctx context.Context, _ func(float64)) error {
	if m.err != nil {
		return m.err
	}
	<-ctx.Done()
	return nil
}

type silentPlayer struct{}

func (silentPlayer) Play(audio.Mode, int) error { return nil }
func (silentPlayer) Playing() bool              { return false }

func newTestUI(t *testing.T, mic fakeMic, args ...string) *ui {
	t.Helper()
	opts, err := parseArgs(args, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	a := test.NewTempApp(t)
	a.Settings().SetTheme(newTheme())
	u := newUI(a, mic, silentPlayer{}, opts)
	t.Cleanup(u.engine.Stop)
	return u
}

func TestToggle(t *testing.T) {
	u := newTestUI(t, fakeMic{})
	test.Tap(u.start)
	if !u.engine.Running() || u.start.Text != "Stop listening" {
		t.Errorf("after start: running=%v button=%q", u.engine.Running(), u.start.Text)
	}
	test.Tap(u.start)
	if u.engine.Running() || u.start.Text != "Start listening" {
		t.Errorf("after stop: running=%v button=%q", u.engine.Running(), u.start.Text)
	}
}

func TestMicrophoneFailureIsShown(t *testing.T) {
	u := newTestUI(t, fakeMic{err: sensor.ErrNoMicrophone})
	test.Tap(u.start)
	want := describe(sensor.ErrNoMicrophone)
	for deadline := time.Now().Add(2 * time.Second); u.status.Text != want; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("status = %q, want %q", u.status.Text, want)
		}
	}
	if u.start.Text != "Start listening" {
		t.Errorf("button = %q after failure", u.start.Text)
	}
}

func TestSettingsApplyAndPersist(t *testing.T) {
	u := newTestUI(t, fakeMic{})
	u.mode.SetSelected("Halo")
	u.slider.SetValue(8)
	u.ignoreOwn.SetChecked(false)

	s := u.engine.Settings()
	if s.Mode != audio.Halo || s.MinAmplitude != minAmplitude(8) || s.IgnoreOwnSound {
		t.Errorf("engine settings = %+v", s)
	}
	defaults, _ := parseArgs(nil, os.Stderr)
	if got := withSavedPreferences(u.app.Preferences(), defaults); got != s {
		t.Errorf("saved settings = %+v, want %+v", got, s)
	}
	flags, _ := parseArgs([]string{"-mode", "sexy", "-min-amp", "0.5"}, os.Stderr)
	if got := withSavedPreferences(u.app.Preferences(), flags); got.Mode != audio.Sexy || got.MinAmplitude != 0.5 {
		t.Errorf("flags should beat saved settings, got %+v", got)
	}
}

// TestRender draws the window. Set SPANK_SCREENSHOT to a path to keep the PNG.
func TestRender(t *testing.T) {
	u := newTestUI(t, fakeMic{})
	test.Tap(u.start)
	u.showSlap(12, time.Date(2026, 1, 1, 21, 4, 5, 0, time.UTC))
	u.meter.setLevel(0.5)
	img := u.win.Canvas().Capture()

	path := os.Getenv("SPANK_SCREENSHOT")
	if path == "" {
		return
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
