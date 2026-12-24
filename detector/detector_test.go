package detector

import "testing"

func feed(d *Detector, amp float64, n int) (hits int) {
	for i := 0; i < n; i++ {
		if d.Add(amp) {
			hits++
		}
	}
	return hits
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name       string
		background float64
		warmup     int
		peak       float64
		want       bool
	}{
		{"slap in a quiet room", 0.005, 10, 0.5, true},
		{"slap after digital silence", 0, 10, 0.5, true},
		{"too quiet", 0.005, 10, 0.05, false},
		{"loud room, no spike", 0.4, 10, 0.5, false},
		{"loud room, real spike", 0.4, 10, 0.9, true},
		{"window not full yet", 0.005, 9, 0.5, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := New(DefaultConfig())
			if n := feed(d, tt.background, tt.warmup); n != 0 {
				t.Fatalf("background triggered %d hits", n)
			}
			if got := d.Add(tt.peak); got != tt.want {
				t.Errorf("Add(%v) = %v, want %v", tt.peak, got, tt.want)
			}
		})
	}
}

func TestSustainedNoiseStopsTriggering(t *testing.T) {
	d := New(DefaultConfig())
	feed(d, 0.005, 10)
	feed(d, 0.5, 10)
	if n := feed(d, 0.5, 100); n != 0 {
		t.Errorf("steady loud noise triggered %d hits", n)
	}
}

func TestSetMinAmplitudeKeepsHistory(t *testing.T) {
	d := New(DefaultConfig())
	feed(d, 0.005, 10)
	d.SetMinAmplitude(0.04)
	if !d.Add(0.05) {
		t.Error("lowered threshold should take effect at once")
	}
}
