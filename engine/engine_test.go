package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
	"github.com/mithun-srinivasan/spank-for-windows/detector"
)

type played struct {
	mode   audio.Mode
	recent int
	volume float64
}

type fakePlayer struct {
	playing bool
	err     error
	plays   chan played
}

func (p *fakePlayer) Playing() bool { return p.playing }
func (p *fakePlayer) Play(m audio.Mode, recent int, volume float64) error {
	p.plays <- played{m, recent, volume}
	return p.err
}

type sourceFunc func(context.Context, func(float64)) error

func (f sourceFunc) Listen(ctx context.Context, emit func(float64)) error { return f(ctx, emit) }

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

// rig drives an engine by hand with a fake clock.
type rig struct {
	*Engine
	player *fakePlayer
	det    *detector.Detector
	clock  time.Time
	slaps  int
}

func newRig(ev Events) *rig {
	r := &rig{
		player: &fakePlayer{plays: make(chan played, 100)},
		det:    detector.New(detector.DefaultConfig()),
		clock:  time.Unix(1000, 0),
	}
	if ev.Slap == nil {
		ev.Slap = func(total int, _ time.Time) { r.slaps = total }
	}
	r.Engine = New(nil, r.player, Settings{
		Mode: audio.Sexy, MinAmplitude: 0.1, Cooldown: 750 * time.Millisecond, Volume: 0.5, IgnoreOwnSound: true,
	}, ev)
	r.now = func() time.Time { return r.clock }
	return r
}

func (r *rig) slap() {
	for i := 0; i < 10; i++ {
		r.handle(r.det, 0.001)
	}
	r.handle(r.det, 0.8)
}

func TestCooldown(t *testing.T) {
	r := newRig(Events{})
	r.slap()
	r.clock = r.clock.Add(700 * time.Millisecond)
	r.slap()
	if r.slaps != 1 {
		t.Fatalf("slaps = %d during cooldown, want 1", r.slaps)
	}
	r.clock = r.clock.Add(50 * time.Millisecond)
	r.slap()
	if r.slaps != 2 {
		t.Fatalf("slaps = %d after cooldown, want 2", r.slaps)
	}
}

func TestIgnoresOwnSound(t *testing.T) {
	r := newRig(Events{})
	r.player.playing = true
	r.slap()
	if r.slaps != 0 {
		t.Fatal("triggered on its own clip")
	}
	r.Update(func(s *Settings) { s.IgnoreOwnSound = false })
	r.slap()
	if r.slaps != 1 {
		t.Fatal("should trigger once the setting is off")
	}
}

func TestStreakExpiresAndResetsOnModeChange(t *testing.T) {
	r := newRig(Events{})
	next := func(gap time.Duration) played {
		r.clock = r.clock.Add(gap)
		r.slap()
		return receive(t, r.player.plays)
	}
	for i, step := range []struct {
		gap  time.Duration
		want int
	}{{0, 1}, {time.Second, 2}, {time.Second, 3}, {streakWindow, 1}, {time.Second, 2}} {
		if got := next(step.gap); got.recent != step.want {
			t.Errorf("step %d: recent = %d, want %d", i, got.recent, step.want)
		}
	}
	r.Update(func(s *Settings) { s.Mode = audio.Halo })
	if got := next(time.Second); got != (played{audio.Halo, 1, 0.5}) {
		t.Errorf("after mode change got %+v", got)
	}
}

func TestPreviewDoesNotCount(t *testing.T) {
	r := newRig(Events{})
	r.Preview()
	if got := receive(t, r.player.plays); got != (played{audio.Sexy, 1, 0.5}) {
		t.Errorf("preview played %+v", got)
	}
	r.slap()
	if r.slaps != 1 {
		t.Errorf("slaps = %d after a preview and a slap, want 1", r.slaps)
	}
}

func TestReset(t *testing.T) {
	r := newRig(Events{})
	r.slap()
	receive(t, r.player.plays)
	r.Reset()
	r.clock = r.clock.Add(time.Second)
	r.slap()
	if got := receive(t, r.player.plays); r.slaps != 1 || got.recent != 1 {
		t.Errorf("after reset: slaps = %d, recent = %d; want 1, 1", r.slaps, got.recent)
	}
}

func TestPlayErrorIsReported(t *testing.T) {
	errs := make(chan error, 1)
	r := newRig(Events{PlayError: func(err error) { errs <- err }})
	r.player.err = errors.New("no speakers")
	r.slap()
	if err := receive(t, errs); err != r.player.err {
		t.Errorf("got %v", err)
	}
}

func TestTakePeakResets(t *testing.T) {
	r := newRig(Events{})
	r.handle(r.det, 0.3)
	r.handle(r.det, 0.2)
	if p := r.TakePeak(); p != 0.3 {
		t.Errorf("peak = %v, want 0.3", p)
	}
	if p := r.TakePeak(); p != 0 {
		t.Errorf("second peak = %v, want 0", p)
	}
}

func TestSourceFailureStopsTheEngine(t *testing.T) {
	want := errors.New("unplugged")
	failed := make(chan error, 1)
	src := sourceFunc(func(context.Context, func(float64)) error { return want })
	e := New(src, &fakePlayer{}, Settings{}, Events{Failed: func(err error) { failed <- err }})
	e.Start()
	if err := receive(t, failed); err != want {
		t.Errorf("got %v", err)
	}
	if e.Running() {
		t.Error("still running after failure")
	}
}

func TestStopCancelsQuietlyAndCanRestart(t *testing.T) {
	started, stopped := make(chan bool, 2), make(chan bool, 2)
	src := sourceFunc(func(ctx context.Context, _ func(float64)) error {
		started <- true
		<-ctx.Done()
		stopped <- true
		return errors.New("late error after stop")
	})
	e := New(src, &fakePlayer{}, Settings{}, Events{Failed: func(err error) { t.Errorf("Failed(%v)", err) }})
	for i := 0; i < 2; i++ {
		e.Start()
		e.Start() // no-op
		receive(t, started)
		e.Stop()
		e.Stop() // no-op
		receive(t, stopped)
	}
	if len(started) != 0 {
		t.Error("a second Start launched another listener")
	}
}
