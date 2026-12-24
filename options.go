package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
	"github.com/mithun-srinivasan/spank-for-windows/engine"
)

const (
	minSensitivity     = 1
	maxSensitivity     = 10
	defaultSensitivity = 5
	defaultCooldown    = 750 * time.Millisecond
)

type options struct {
	settings    engine.Settings
	autoStart   bool
	headless    bool
	runFor      time.Duration
	listModes   bool
	showVersion bool

	// given holds the names of flags present on the command line, which take
	// priority over saved preferences.
	given map[string]bool
}

// Each step of sensitivity lowers the threshold by a quarter, because loudness
// is heard in ratios. The scale runs from 0.16 down to about 0.012.
const (
	hardestAmplitude = 0.16
	sensitivityStep  = 0.75
)

// minAmplitude converts a 1-10 sensitivity to the quietest peak that counts.
func minAmplitude(sensitivity int) float64 {
	s := min(max(sensitivity, minSensitivity), maxSensitivity)
	return hardestAmplitude * math.Pow(sensitivityStep, float64(s-1))
}

// nearestSensitivity is the inverse of minAmplitude, for showing an arbitrary
// threshold on the slider.
func nearestSensitivity(amp float64) int {
	s := int(math.Round(math.Log(amp/hardestAmplitude)/math.Log(sensitivityStep))) + 1
	return min(max(s, minSensitivity), maxSensitivity)
}

// parseArgs reads the command line. Usage and flag errors are written to out.
func parseArgs(args []string, out io.Writer) (options, error) {
	fs := flag.NewFlagSet("spank", flag.ContinueOnError)
	fs.SetOutput(out)
	mode := fs.String("mode", string(audio.Pain), "clips to play: pain, sexy or halo")
	sensitivity := fs.Int("sensitivity", defaultSensitivity, "how light a slap counts, 1 to 10")
	minAmp := fs.Float64("min-amp", 0, "exact loudness threshold, above 0 and up to 1; overrides -sensitivity")
	cooldown := fs.Int("cooldown-ms", int(defaultCooldown/time.Millisecond), "minimum gap between slaps in milliseconds")
	volume := fs.Int("volume", 100, "clip volume, 0 to 100")
	ignoreOwn := fs.Bool("ignore-own-sound", true, "ignore slaps while a clip is playing, so the app can't trigger itself")
	autoStart := fs.Bool("autostart", false, "start listening as soon as the window opens")
	headless := fs.Bool("headless", false, "run without a window and print slaps")
	runFor := fs.Duration("run-for", 0, "stop after this long in headless mode, such as 30s or 2m")
	listModes := fs.Bool("list-modes", false, "print the modes and exit")
	showVersion := fs.Bool("version", false, "print the version and exit")
	fs.Usage = func() {
		fmt.Fprint(out, "Usage: spank [flags]\n\n"+
			"  spank -mode halo -autostart\n"+
			"  spank -headless -mode sexy -sensitivity 7 -run-for 1m\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}

	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })

	switch {
	case fs.NArg() > 0:
		return options{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	case !audio.Mode(*mode).Valid():
		return options{}, fmt.Errorf("unknown mode %q: use pain, sexy or halo", *mode)
	case *sensitivity < minSensitivity || *sensitivity > maxSensitivity:
		return options{}, fmt.Errorf("-sensitivity must be from %d to %d", minSensitivity, maxSensitivity)
	case given["min-amp"] && !(*minAmp > 0 && *minAmp <= 1): // also rejects NaN
		return options{}, fmt.Errorf("-min-amp must be above 0 and at most 1")
	case *volume < 0 || *volume > 100:
		return options{}, fmt.Errorf("-volume must be from 0 to 100")
	case *cooldown <= 0:
		return options{}, fmt.Errorf("-cooldown-ms must be greater than 0")
	case *runFor < 0:
		return options{}, fmt.Errorf("-run-for cannot be negative")
	}

	threshold := minAmplitude(*sensitivity)
	if given["min-amp"] {
		threshold = *minAmp
	}
	return options{
		settings: engine.Settings{
			Mode:           audio.Mode(*mode),
			MinAmplitude:   threshold,
			Cooldown:       time.Duration(*cooldown) * time.Millisecond,
			Volume:         float64(*volume) / 100,
			IgnoreOwnSound: *ignoreOwn,
		},
		autoStart:   *autoStart,
		headless:    *headless,
		runFor:      *runFor,
		listModes:   *listModes,
		showVersion: *showVersion,
		given:       given,
	}, nil
}
