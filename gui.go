package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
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

	prefMode      = "mode"
	prefThreshold = "threshold"
	prefVolume    = "volume"
	prefIgnoreOwn = "ignoreOwnSound"
	// prefOldSensitivity is the 1-10 slider position saved by v1.1.0, which
	// used a different scale.
	prefOldSensitivity = "sensitivity"

	meterInterval = 70 * time.Millisecond
	// backgroundTicks slows the meter while another window is in front.
	backgroundTicks = 4

	countSize = 44
	popSize   = 58 // how big the count jumps on a slap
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
	a.Lifecycle().SetOnEnteredForeground(func() { u.background = false })
	a.Lifecycle().SetOnExitedForeground(func() { u.background = true })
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
	reset     *widget.Button
	header    *fyne.Container
	status    *widget.Label
	start     *widget.Button
	modes     map[audio.Mode]*widget.Button
	modeHint  *widget.Label
	threshold *widget.Slider
	volume    *widget.Slider
	ignoreOwn *widget.Check

	pop        *fyne.Animation
	background bool
	ticks      int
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
	u.count.TextSize = countSize
	u.count.TextStyle.Bold = true
	u.pop = fyne.NewAnimation(300*time.Millisecond, u.drawPop)
	u.pop.Curve = fyne.AnimationEaseOut
	u.reset = widget.NewButton("Reset count", u.resetCount)
	u.reset.Importance = widget.LowImportance
	u.reset.Hide()
	u.status = widget.NewLabel("")
	u.status.Wrapping = fyne.TextWrapWord
	u.start = widget.NewButtonWithIcon("", nil, u.toggle)
	u.buildSettings(s)
	u.showStopped()

	u.win.SetContent(container.NewPadded(u.layout()))
	height := float32(640)
	if installed() {
		height += 48 // for the uninstall button
	}
	u.win.Resize(fyne.NewSize(460, height))
	u.win.CenterOnScreen()
	return u
}

// withSavedPreferences fills in anything the command line left unsaid.
func withSavedPreferences(p fyne.Preferences, opts options) engine.Settings {
	s := opts.settings
	if m := audio.Mode(p.String(prefMode)); !opts.given["mode"] && m.Valid() {
		s.Mode = m
	}
	if !opts.given["sensitivity"] && !opts.given["min-amp"] {
		if v := p.Float(prefThreshold); v > 0 && v <= 1 {
			s.MinAmplitude = v
		} else if old := p.Int(prefOldSensitivity); old >= 1 && old <= 10 {
			s.MinAmplitude = 0.16 - float64(old-1)*0.014
		}
	}
	if !opts.given["volume"] {
		s.Volume = min(max(p.FloatWithFallback(prefVolume, s.Volume), 0), 1)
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

	u.modeHint = widget.NewLabel("")
	u.modeHint.Importance = widget.LowImportance
	u.modeHint.Wrapping = fyne.TextWrapWord
	u.modes = map[audio.Mode]*widget.Button{}
	for _, m := range audio.Modes {
		u.modes[m] = widget.NewButton(modeNames[m], func() {
			u.engine.Update(func(s *engine.Settings) { s.Mode = m })
			u.showMode(m)
			prefs.SetString(prefMode, string(m))
		})
	}
	u.showMode(s.Mode)

	// The slider runs from light taps to hard slaps, the same way as the
	// meter, so the line moves in the direction of the drag.
	u.threshold = widget.NewSlider(minSensitivity, maxSensitivity)
	u.threshold.SetValue(flip(nearestSensitivity(s.MinAmplitude)))
	u.threshold.OnChanged = func(v float64) {
		amp := minAmplitude(int(flip(int(math.Round(v)))))
		u.engine.Update(func(s *engine.Settings) { s.MinAmplitude = amp })
		u.meter.setThreshold(amp)
		prefs.SetFloat(prefThreshold, amp)
	}

	u.volume = widget.NewSlider(0, 100)
	u.volume.Step = 5
	u.volume.SetValue(s.Volume * 100)
	u.volume.OnChanged = func(v float64) {
		u.engine.Update(func(s *engine.Settings) { s.Volume = v / 100 })
		prefs.SetFloat(prefVolume, v/100)
	}

	u.ignoreOwn = widget.NewCheck("Ignore slaps while a clip is playing", nil)
	u.ignoreOwn.SetChecked(s.IgnoreOwnSound)
	u.ignoreOwn.OnChanged = func(on bool) {
		u.engine.Update(func(s *engine.Settings) { s.IgnoreOwnSound = on })
		prefs.SetBool(prefIgnoreOwn, on)
	}
}

// flip converts between sensitivity and slider position, which run in opposite
// directions.
func flip(sensitivity int) float64 {
	return float64(minSensitivity + maxSensitivity - sensitivity)
}

func (u *ui) layout() fyne.CanvasObject {
	u.header = container.NewBorder(nil, nil, nil, container.NewCenter(u.reset),
		container.NewStack(spacer(0, 72), container.NewPadded(u.count)))
	bigStart := container.NewStack(spacer(0, 52), u.start)
	preview := widget.NewButtonWithIcon("Play a sample", theme.MediaPlayIcon(), u.engine.Preview)

	modes := container.NewGridWithColumns(len(audio.Modes))
	for _, m := range audio.Modes {
		modes.Add(u.modes[m])
	}

	content := container.NewVBox(
		logo(),
		u.header,
		u.status,
		panel(
			u.meter.view,
			u.threshold,
			container.NewHBox(caption("Light taps count"), layout.NewSpacer(), caption("Only hard slaps")),
		),
		spacer(0, 4),
		bigStart,
		spacer(0, 4),
		panel(
			modes,
			u.modeHint,
			container.NewBorder(nil, nil, widget.NewLabel("Volume"), preview, u.volume),
			u.ignoreOwn,
		),
	)
	if installed() {
		remove := widget.NewButton("Uninstall Spank", u.confirmUninstall)
		remove.Importance = widget.LowImportance
		content.Add(remove)
	}
	return container.NewVScroll(content)
}

// panel groups related controls on a slightly raised surface.
func panel(objects ...fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(ash)
	bg.CornerRadius = 10
	return container.NewStack(bg, container.NewPadded(container.NewPadded(container.NewVBox(objects...))))
}

// spacer reserves room without drawing anything.
func spacer(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func caption(text string) fyne.CanvasObject {
	t := canvas.NewText(text, steel)
	t.TextSize = 12
	return t
}

// showMode marks the chosen mode with a tick as well as a colour.
func (u *ui) showMode(chosen audio.Mode) {
	for m, b := range u.modes {
		b.Importance = widget.MediumImportance
		b.Icon = nil
		if m == chosen {
			b.Importance = widget.WarningImportance // plum in our theme
			b.Icon = theme.ConfirmIcon()
		}
		b.Refresh()
	}
	u.modeHint.SetText(modeHints[chosen])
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
	u.setStatus("Listening. Slap hard enough to pass the white line.", widget.MediumImportance)
	u.engine.Start()
}

func (u *ui) showStopped() {
	u.meter.clear()
	u.start.Importance = widget.HighImportance
	u.start.SetIcon(theme.MediaPlayIcon())
	u.start.SetText("Start listening")
	u.setStatus("Press start, then slap the laptop.", widget.MediumImportance)
}

func (u *ui) showSlap(total int, at time.Time) {
	u.count.Text = slapText(total)
	if !u.reset.Visible() {
		u.reset.Show()
		u.header.Refresh() // make room for the button
	}
	if u.app.Settings().ShowAnimations() {
		u.pop.Stop()
		u.pop.Start()
	} else {
		u.count.Refresh()
	}
	if u.engine.Running() {
		u.setStatus("Last slap at "+at.Format("15:04:05")+".", widget.MediumImportance)
	}
}

// drawPop shrinks the count from its slap size and colour back to normal.
func (u *ui) drawPop(done float32) {
	u.count.TextSize = popSize + (countSize-popSize)*done
	u.count.Color = blend(red, chalk, float64(done))
	u.count.Refresh()
}

func (u *ui) resetCount() {
	u.engine.Reset()
	u.count.Text = slapText(0)
	u.count.Refresh()
	u.reset.Hide()
}

func (u *ui) setStatus(text string, importance widget.Importance) {
	u.status.Importance = importance
	u.status.SetText(text)
}

func (u *ui) tick() {
	u.ticks++
	if u.background && u.ticks%backgroundTicks != 0 {
		return // the engine holds the peak until the next update
	}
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
