// Package detector decides whether a peak in a stream of audio levels is an
// impact, as opposed to steady background noise.
package detector

// Config tunes the detector.
type Config struct {
	// MinAmplitude is the quietest peak (0..1) that can count as a slap.
	MinAmplitude float64
	// SpikeRatio is how many times louder than the recent average a peak
	// must be.
	SpikeRatio float64
	// AvgWindow is how many preceding samples form that average.
	AvgWindow int
}

// DefaultConfig suits one sample per WASAPI packet, typically 10 ms of audio,
// which makes the averaging window about 100 ms.
func DefaultConfig() Config {
	return Config{MinAmplitude: 0.104, SpikeRatio: 2, AvgWindow: 10}
}

// minBackground keeps digital silence from turning tiny noises into spikes.
const minBackground = 0.001

// Detector is not safe for concurrent use.
type Detector struct {
	cfg  Config
	ring []float64
	next int
	full bool
}

// New returns a detector. It reports nothing until its window has filled.
func New(cfg Config) *Detector {
	if cfg.AvgWindow < 1 {
		cfg.AvgWindow = 1
	}
	return &Detector{cfg: cfg, ring: make([]float64, cfg.AvgWindow)}
}

// SetMinAmplitude changes the threshold without losing the background history.
func (d *Detector) SetMinAmplitude(v float64) { d.cfg.MinAmplitude = v }

// Add feeds one peak level and reports whether it is an impact.
func (d *Detector) Add(amp float64) bool {
	hit := d.full && amp >= d.cfg.MinAmplitude &&
		amp >= d.cfg.SpikeRatio*max(d.average(), minBackground)

	d.ring[d.next] = amp
	d.next++
	if d.next == len(d.ring) {
		d.next, d.full = 0, true
	}
	return hit
}

func (d *Detector) average() float64 {
	var sum float64
	for _, v := range d.ring {
		sum += v
	}
	return sum / float64(len(d.ring))
}
