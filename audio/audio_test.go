package audio

import (
	"bytes"
	"io"
	"testing"

	"github.com/gopxl/beep/v2/mp3"
)

func TestEveryClipDecodes(t *testing.T) {
	for _, m := range Modes {
		entries, err := files.ReadDir(string(m))
		if err != nil || len(entries) == 0 {
			t.Fatalf("%s: %d clips, %v", m, len(entries), err)
		}
		for _, e := range entries {
			data, err := files.ReadFile(string(m) + "/" + e.Name())
			if err != nil {
				t.Fatal(err)
			}
			s, _, err := mp3.Decode(io.NopCloser(bytes.NewReader(data)))
			if err != nil {
				t.Errorf("%s/%s: %v", m, e.Name(), err)
				continue
			}
			if n, _ := s.Stream(make([][2]float64, 512)); n == 0 {
				t.Errorf("%s/%s has no audio: %v", m, e.Name(), s.Err())
			}
		}
	}
}

func TestSexyEscalatesAndStopsAtTheLastClip(t *testing.T) {
	for recent, want := range map[int]string{
		0: "sexy/01.mp3", 1: "sexy/01.mp3", 2: "sexy/02.mp3", 60: "sexy/60.mp3", 500: "sexy/60.mp3",
	} {
		if got, err := clip(Sexy, recent); err != nil || got != want {
			t.Errorf("clip(Sexy, %d) = %q, %v; want %q", recent, got, err, want)
		}
	}
}

func TestGain(t *testing.T) {
	for volume, want := range map[float64]float64{-1: -1, 0: -1, 0.5: -0.75, 1: 0, 2: 0} {
		if got := gain(volume); got != want {
			t.Errorf("gain(%v) = %v, want %v", volume, got, want)
		}
	}
}

func TestUnknownMode(t *testing.T) {
	if Mode("nope").Valid() {
		t.Error("unknown mode reported as valid")
	}
	if err := new(Player).Play("nope", 1, 1); err == nil {
		t.Error("playing an unknown mode should fail")
	}
}
