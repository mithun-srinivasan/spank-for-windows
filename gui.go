package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	_ "image/jpeg"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/mithun-srinivasan/spank-for-windows/audio"
	"github.com/mithun-srinivasan/spank-for-windows/engine"
	"github.com/mithun-srinivasan/spank-for-windows/sensor"
)

//go:embed logo.jpg
var logoJPEG []byte

//go:embed icon.ico
var iconICO []byte

const (
	appID = "io.github.mithun-srinivasan.spank"

	prefMode        = "mode"
	prefSensitivity = "sensitivity"
	prefIgnoreOwn   = "ignoreOwnSound"

	meterInterval = 50 * time.Millisecond
)

var modeNames = map[audio.Mode]string{
	audio.Pain: "Pain",
	audio.Sexy: "Sexy",
	audio.Halo: "Halo",
}

var modeHints = map[audio.Mode]string{
	audio.Pain: "A random cry of pain for every slap.",
	audio.Sexy: "Builds up the more you slap within five minutes.",
	audio.Halo: "A random Halo death sound for every slap.",
}

func runGUI(opts options) {
	a := app.NewWithID(appID)
	a.Settings().SetTheme(newTheme())
	a.SetIcon(fyne.NewStaticResource("icon.ico", iconICO))

	u := newUI(a, sensor.Microphone{}, new(audio.Player), opts)
	go func() {
		for range time.Tick(meterInterval) {
			fyne.Do(u.tick)
		}
	}()
	if opts.autoStart {
		u.toggle()
	}
	u.win.ShowAndRun()
	u.engine.Stop()
}

// ui is the main window. Its methods must run on the UI thread.
type ui struct {
	app    fyne.App
	win    fyne.Window
	engine *engine.Engine

	meter     *meter
	count     *canvas.Text
	status    *widget.Label
	start     *widget.Button
	mode      *widget.RadioGroup
	modeHint  *widget.Label
	slider    *widget.Slider
	ignoreOwn *widget.Check
}

func newUI(a fyne.App, src engine.Source, p engine.Player, opts options) *ui {
	s := withSavedPreferences(a.Preferences(), opts)
	u := &ui{app: a, win: a.NewWindow("Spank")}
	u.engine = engine.New(src, p, s, engine.Events{
		Slap: func(total int, at time.Time) {
			fyne.Do(func() { u.showSlap(total, at) })
		},
		PlayError: func(err error) {
			fyne.Do(func() {
				u.setStatus("Slap heard, but the clip couldn't play. Check your speakers. ("+err.Error()+")", widget.DangerImportance)
			})
		},
		Failed: func(err error) {
			fyne.Do(func() {
				u.showStopped()
				u.setStatus(describe(err), widget.DangerImportance)
			})
		},
	})

	u.meter = newMeter(s.MinAmplitude)
	u.count = canvas.NewText(slapText(0), chalk)
	u.count.TextSize = 40
	u.count.TextStyle.Bold = true
	u.status = widget.NewLabel("")
	u.status.Wrapping = fyne.TextWrapWord
	u.start = widget.NewButtonWithIcon("", nil, u.toggle)
	u.buildSettings(s)
	u.showStopped()

	u.win.SetContent(container.NewPadded(u.layout()))
	u.win.Resize(fyne.NewSize(440, 620))
	u.win.CenterOnScreen()
	return u
}

// withSavedPreferences fills in anything the command line left unsaid.
func withSavedPreferences(p fyne.Preferences, opts options) engine.Settings {
	s := opts.settings
	if m := audio.Mode(p.String(prefMode)); !opts.given["mode"] && m.Valid() {
		s.Mode = m
	}
	if v := p.Int(prefSensitivity); !opts.given["sensitivity"] && !opts.given["min-amp"] && v != 0 {
		s.MinAmplitude = minAmplitude(v)
	}
	if !opts.given["ignore-own-sound"] {
		s.IgnoreOwnSound = p.BoolWithFallback(prefIgnoreOwn, s.IgnoreOwnSound)
	}
	return s
}

// buildSettings creates the setting controls. Handlers are attached after the
// initial values so that loading does not count as a change.
func (u *ui) buildSettings(s engine.Settings) {
	prefs := u.app.Preferences()

	var names []string
	byName := map[string]audio.Mode{}
	for _, m := range audio.Modes {
		names = append(names, modeNames[m])
		byName[modeNames[m]] = m
	}
	u.modeHint = widget.NewLabel(modeHints[s.Mode])
	u.modeHint.Importance = widget.LowImportance
	u.modeHint.Wrapping = fyne.TextWrapWord
	u.mode = widget.NewRadioGroup(names, nil)
	u.mode.Horizontal = true
	u.mode.Required = true
	u.mode.SetSelected(modeNames[s.Mode])
	u.mode.OnChanged = func(name string) {
		m := byName[name]
		u.engine.Update(func(s *engine.Settings) { s.Mode = m })
		u.modeHint.SetText(modeHints[m])
		prefs.SetString(prefMode, string(m))
	}

	u.slider = widget.NewSlider(minSensitivity, maxSensitivity)
	u.slider.SetValue(float64(nearestSensitivity(s.MinAmplitude)))
	u.slider.OnChanged = func(v float64) {
		level := int(math.Round(v))
		amp := minAmplitude(level)
		u.engine.Update(func(s *engine.Settings) { s.MinAmplitude = amp })
		u.meter.setThreshold(amp)
		prefs.SetInt(prefSensitivity, level)
	}

	u.ignoreOwn = widget.NewCheck("Ignore slaps while a clip is playing", nil)
	u.ignoreOwn.SetChecked(s.IgnoreOwnSound)
	u.ignoreOwn.OnChanged = func(on bool) {
		u.engine.Update(func(s *engine.Settings) { s.IgnoreOwnSound = on })
		prefs.SetBool(prefIgnoreOwn, on)
	}
}

func (u *ui) layout() fyne.CanvasObject {
	heading := func(text string) *widget.Label {
		return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	light, hard := canvas.NewText("Hard slaps only", steel), canvas.NewText("Light taps", steel)
	light.TextSize, hard.TextSize = 12, 12

	content := container.NewVBox(
		logo(),
		container.NewPadded(u.count),
		u.status,
		container.NewPadded(u.meter.view),
		u.start,
		heading("Sensitivity"),
		u.slider,
		container.NewPadded(container.NewHBox(light, layout.NewSpacer(), hard)),
		heading("Sounds"),
		u.mode,
		u.modeHint,
		u.ignoreOwn,
	)
	if installed() {
		remove := widget.NewButton("Uninstall Spank", u.confirmUninstall)
		remove.Importance = widget.LowImportance
		content.Add(remove)
	}
	return container.NewVScroll(content)
}

// logo returns the wordmark without the wide black border of the source image.
func logo() fyne.CanvasObject {
	img, _, err := image.Decode(bytes.NewReader(logoJPEG))
	if err != nil {
		return widget.NewLabel("Spank")
	}
	if c, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		img = c.SubImage(image.Rect(40, 100, 955, 355))
	}
	pic := canvas.NewImageFromImage(img)
	pic.FillMode = canvas.ImageFillContain
	pic.SetMinSize(fyne.NewSize(300, 96))
	return pic
}

func (u *ui) toggle() {
	if u.engine.Running() {
		u.engine.Stop()
		u.showStopped()
		return
	}
	u.start.Importance = widget.DangerImportance
	u.start.SetIcon(theme.MediaStopIcon())
	u.start.SetText("Stop listening")
	u.setStatus("Listening. A sound that passes the white line counts as a slap.", widget.MediumImportance)
	u.engine.Start()
}

func (u *ui) showStopped() {
	u.meter.clear()
	u.start.Importance = widget.HighImportance
	u.start.SetIcon(theme.MediaPlayIcon())
	u.start.SetText("Start listening")
	u.setStatus("Not listening.", widget.MediumImportance)
}

func (u *ui) showSlap(total int, at time.Time) {
	u.count.Text = slapText(total)
	u.count.Refresh()
	if u.engine.Running() {
		u.setStatus("Last slap at "+at.Format("15:04:05")+".", widget.MediumImportance)
	}
}

func (u *ui) setStatus(text string, importance widget.Importance) {
	u.status.Importance = importance
	u.status.SetText(text)
}

func (u *ui) tick() {
	if u.engine.Running() {
		u.meter.setLevel(u.engine.TakePeak())
	}
}

func (u *ui) confirmUninstall() {
	d := dialog.NewConfirm("Uninstall Spank?",
		"This deletes the app, its shortcuts and your settings.",
		func(ok bool) {
			if !ok {
				return
			}
			if err := startUninstall(u.app.Storage().RootURI().Path()); err != nil {
				dialog.ShowError(err, u.win)
				return
			}
			u.app.Quit()
		}, u.win)
	d.SetConfirmText("Uninstall")
	d.SetDismissText("Cancel")
	d.Show()
}

func slapText(n int) string {
	switch n {
	case 0:
		return "No slaps yet"
	case 1:
		return "1 slap"
	}
	return fmt.Sprintf("%d slaps", n)
}
