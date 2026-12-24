// Package engine turns microphone levels into slaps and slaps into sound.
package engine

import (
	"context"
	"sync"
	"time"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
	"github.com/mithun-srinivasan/spank-for-windows/detector"
)

// streakWindow is how far back slaps count towards escalation.
const streakWindow = 5 * time.Minute

// Source supplies peak levels until ctx is cancelled or capture fails.
type Source interface {
	Listen(ctx context.Context, emit func(peak float64)) error
}

// Player plays a clip without blocking until it ends.
type Player interface {
	Play(m audio.Mode, recent int, volume float64) error
	Playing() bool
}

// Settings can be changed while the engine is running.
type Settings struct {
	Mode         audio.Mode
	MinAmplitude float64
	Cooldown     time.Duration
	Volume       float64 // 0..1
	// IgnoreOwnSound skips detection while a clip is audible, so the
	// microphone cannot trigger on the app's own output.
	IgnoreOwnSound bool
}

// Events are optional callbacks, run on engine goroutines.
type Events struct {
	Slap func(total int, at time.Time)
	// PlayError reports a clip that could not be played. Listening continues.
	PlayError func(error)
	// Failed reports that listening ended because of an error, not Stop.
	Failed func(error)
}

// Engine listens for slaps. Create one with New.
type Engine struct {
	source Source
	player Player
	events Events
	now    func() time.Time

	mu       sync.Mutex
	settings Settings
	cancel   context.CancelFunc // nil when stopped
	run      int                // identifies the current Start
	total    int
	lastHit  time.Time
	recent   []time.Time
	peak     float64
}

// New returns a stopped engine.
func New(src Source, p Player, s Settings, ev Events) *Engine {
	return &Engine{source: src, player: p, settings: s, events: ev, now: time.Now}
}

// Start begins listening. It does nothing if already running.
func (e *Engine) Start() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	e.run++
	e.recent = nil
	go e.listen(ctx, e.run)
}

// Stop ends listening. Clips already playing are left to finish.
func (e *Engine) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.peak = 0
}

// Running reports whether the engine is listening.
func (e *Engine) Running() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.cancel != nil
}

// Settings returns the current settings.
func (e *Engine) Settings() Settings {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.settings
}

// Update changes the settings. Switching mode restarts the escalation.
func (e *Engine) Update(change func(*Settings)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	mode := e.settings.Mode
	change(&e.settings)
	if e.settings.Mode != mode {
		e.recent = nil
	}
}

// TakePeak returns the loudest level since the previous call.
func (e *Engine) TakePeak() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.peak
	e.peak = 0
	return p
}

func (e *Engine) listen(ctx context.Context, run int) {
	det := detector.New(detector.DefaultConfig())
	err := e.source.Listen(ctx, func(peak float64) {
		if ctx.Err() == nil {
			e.handle(det, peak)
		}
	})
	if err == nil || ctx.Err() != nil {
		return
	}

	e.mu.Lock()
	current := e.run == run && e.cancel != nil
	if current {
		e.cancel()
		e.cancel = nil
		e.peak = 0
	}
	e.mu.Unlock()
	if current && e.events.Failed != nil {
		e.events.Failed(err)
	}
}

func (e *Engine) handle(det *detector.Detector, peak float64) {
	playing := e.player.Playing()
	now := e.now()

	e.mu.Lock()
	e.peak = max(e.peak, peak)
	s := e.settings
	det.SetMinAmplitude(s.MinAmplitude)
	// Always feed the detector, so its background level stays current.
	hit := det.Add(peak)
	if !hit || now.Sub(e.lastHit) < s.Cooldown || (s.IgnoreOwnSound && playing) {
		e.mu.Unlock()
		return
	}
	e.lastHit = now
	e.total++
	total := e.total
	recent := e.streak(now)
	e.mu.Unlock()

	if e.events.Slap != nil {
		e.events.Slap(total, now)
	}
	e.play(s, recent)
}

// Preview plays a clip with the current settings, without counting a slap.
func (e *Engine) Preview() { e.play(e.Settings(), 1) }

// Reset clears the slap count and the escalation.
func (e *Engine) Reset() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.total = 0
	e.recent = nil
}

// play doesn't wait, because opening the speakers can be slow and would hold
// up capture or the window.
func (e *Engine) play(s Settings, recent int) {
	go func() {
		if err := e.player.Play(s.Mode, recent, s.Volume); err != nil && e.events.PlayError != nil {
			e.events.PlayError(err)
		}
	}()
}

// streak records a slap and returns how many fall within streakWindow. The
// caller must hold e.mu.
func (e *Engine) streak(now time.Time) int {
	kept := e.recent[:0]
	for _, t := range e.recent {
		if now.Sub(t) < streakWindow {
			kept = append(kept, t)
		}
	}
	e.recent = append(kept, now)
	return len(e.recent)
}
