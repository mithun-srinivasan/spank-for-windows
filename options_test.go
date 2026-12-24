package main

import (
	"errors"
	"flag"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
)

func TestParseArgs(t *testing.T) {
	o, err := parseArgs(strings.Fields("-mode halo -sensitivity 10 -cooldown-ms 900 -volume 40 -headless -run-for 2m"), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s := o.settings
	if s.Mode != audio.Halo || s.MinAmplitude != minAmplitude(10) || s.Cooldown != 900*time.Millisecond ||
		s.Volume != 0.4 || !s.IgnoreOwnSound || !o.headless || o.runFor != 2*time.Minute {
		t.Errorf("unexpected options: %+v", o)
	}

	o, err = parseArgs(strings.Fields("-min-amp 0.5 -sensitivity 2 -ignore-own-sound=false"), io.Discard)
	if err != nil || o.settings.MinAmplitude != 0.5 || o.settings.IgnoreOwnSound {
		t.Errorf("-min-amp should win over -sensitivity: %+v, %v", o.settings, err)
	}
}

func TestParseArgsRejects(t *testing.T) {
	for _, args := range []string{
		"-mode loud", "-sensitivity 0", "-sensitivity 11", "-min-amp 0", "-min-amp -0.5",
		"-min-amp 1.1", "-min-amp NaN", "-cooldown-ms 0", "-volume -1", "-volume 101", "-run-for -1s", "halo", "-nope",
	} {
		if _, err := parseArgs(strings.Fields(args), io.Discard); err == nil {
			t.Errorf("%q should be rejected", args)
		}
	}
	if _, err := parseArgs([]string{"-h"}, io.Discard); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h returned %v", err)
	}
}

func TestSensitivityRoundTrip(t *testing.T) {
	for s := minSensitivity; s <= maxSensitivity; s++ {
		if got := nearestSensitivity(minAmplitude(s)); got != s {
			t.Errorf("sensitivity %d became %d", s, got)
		}
	}
	if nearestSensitivity(1) != minSensitivity || nearestSensitivity(0.001) != maxSensitivity {
		t.Error("out-of-range thresholds should clamp")
	}
}
