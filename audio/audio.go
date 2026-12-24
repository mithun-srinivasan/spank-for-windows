// Package audio holds the embedded clips and plays them.
package audio

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"math/rand"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/effects"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

//go:embed pain/*.mp3 sexy/*.mp3 halo/*.mp3
var files embed.FS

// Mode names a set of clips.
type Mode string

const (
	Pain Mode = "pain"
	Sexy Mode = "sexy"
	Halo Mode = "halo"
)

// Modes lists every mode in display order.
var Modes = []Mode{Pain, Sexy, Halo}

// Valid reports whether m is a known mode.
func (m Mode) Valid() bool {
	for _, k := range Modes {
		if m == k {
			return true
		}
	}
	return false
}

// clip chooses a file for the recent-th slap in a row, counting from 1. Sexy
// climbs through its clips in order; the other modes pick at random.
func clip(m Mode, recent int) (string, error) {
	entries, err := files.ReadDir(string(m))
	if err != nil {
		return "", fmt.Errorf("no clips for mode %q: %w", m, err)
	}
	i := rand.Intn(len(entries))
	if m == Sexy {
		i = min(max(recent-1, 0), len(entries)-1)
	}
	return string(m) + "/" + entries[i].Name(), nil
}

const (
	sampleRate = beep.SampleRate(48000)
	bufferTime = 100 * time.Millisecond
	// tail covers audio still in the speaker buffer, plus room echo, after a
	// clip has been fully read.
	tail = bufferTime + 150*time.Millisecond
)

// Player plays clips on the default output device. The zero value is ready to
// use.
type Player struct {
	once    sync.Once
	initErr error

	mu      sync.Mutex
	active  int
	quietAt time.Time
}

// Play starts a clip at a volume of 0..1 and returns without waiting for it to
// finish.
func (p *Player) Play(m Mode, recent int, volume float64) error {
	name, err := clip(m, recent)
	if err != nil {
		return err
	}
	data, err := files.ReadFile(name)
	if err != nil {
		return fmt.Errorf("read clip: %w", err)
	}
	stream, f, err := mp3.Decode(io.NopCloser(bytes.NewReader(data)))
	if err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}

	p.once.Do(func() { p.initErr = speaker.Init(sampleRate, sampleRate.N(bufferTime)) })
	if p.initErr != nil {
		return fmt.Errorf("open speakers: %w", p.initErr)
	}

	p.mu.Lock()
	p.active++
	p.mu.Unlock()
	speaker.Play(beep.Seq(
		&effects.Gain{Streamer: beep.Resample(4, f.SampleRate, sampleRate, stream), Gain: gain(volume)},
		beep.Callback(p.finished),
	))
	return nil
}

// gain converts a volume of 0..1 to the amount effects.Gain adds to a signal's
// own level: -1 is silence and 0 is unchanged. Squaring the volume makes equal
// steps sound roughly equal.
func gain(volume float64) float64 {
	v := min(max(volume, 0), 1)
	return v*v - 1
}

func (p *Player) finished() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.active--
	p.quietAt = time.Now().Add(tail)
}

// Playing reports whether a clip can still be heard.
func (p *Player) Playing() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.active > 0 || time.Now().Before(p.quietAt)
}
