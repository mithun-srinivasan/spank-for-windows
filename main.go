// Command spank listens for slaps on the laptop and yells back.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
	"github.com/mithun-srinivasan/spank-for-windows/engine"
	"github.com/mithun-srinivasan/spank-for-windows/sensor"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() { os.Exit(run()) }

func run() int {
	if len(os.Args) > 1 {
		attachConsole()
	}
	opts, err := parseArgs(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}

	switch {
	case opts.showVersion:
		fmt.Println("spank", version)
	case opts.listModes:
		for _, m := range audio.Modes {
			fmt.Println(m)
		}
	case opts.headless:
		return runHeadless(opts)
	default:
		runGUI(opts)
	}
	return 0
}

func runHeadless(opts options) int {
	failed := make(chan error, 1)
	eng := engine.New(sensor.Microphone{}, new(audio.Player), opts.settings, engine.Events{
		Slap: func(total int, at time.Time) {
			fmt.Printf("[%s] slap #%d\n", at.Format(time.RFC3339), total)
		},
		PlayError: func(err error) { fmt.Fprintln(os.Stderr, "Could not play clip:", err) },
		Failed:    func(err error) { failed <- err },
	})

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)

	var timeout <-chan time.Time
	if opts.runFor > 0 {
		timeout = time.After(opts.runFor)
	}

	s := opts.settings
	fmt.Printf("Listening: mode=%s min-amp=%.3f cooldown=%s. Press Ctrl+C to stop.\n", s.Mode, s.MinAmplitude, s.Cooldown)
	eng.Start()
	defer eng.Stop()

	select {
	case <-interrupt:
	case <-timeout:
	case err := <-failed:
		fmt.Fprintln(os.Stderr, "Error:", describe(err))
		return 1
	}
	fmt.Println("Stopped.")
	return 0
}

// describe explains a microphone failure and what to do about it.
func describe(err error) string {
	switch {
	case errors.Is(err, sensor.ErrNoMicrophone):
		return "No microphone found. Connect or enable one in Windows sound settings, then start again."
	case errors.Is(err, sensor.ErrAccessDenied):
		return "Windows is blocking the microphone. Allow desktop apps under Settings > Privacy & security > Microphone, then start again."
	case errors.Is(err, sensor.ErrDisconnected):
		return "The microphone was disconnected or changed. Start again to use the current one."
	case errors.Is(err, sensor.ErrInUse):
		return "Another app has taken over the microphone. Close it, then start again."
	}
	return "Microphone problem: " + err.Error() + "."
}
