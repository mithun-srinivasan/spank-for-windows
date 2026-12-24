package main

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	meterBars  = 40
	meterDecay = 0.7 // how much of the level survives each update
)

// meter shows the microphone level against the slap threshold, so sensitivity
// can be set by eye. Methods must run on the UI thread.
type meter struct {
	bars      [meterBars]*canvas.Rectangle
	marker    *canvas.Rectangle
	view      *fyne.Container
	level     float64
	threshold float64
	lit       int
}

func newMeter(threshold float64) *meter {
	m := &meter{marker: canvas.NewRectangle(chalk), threshold: threshold}
	objects := make([]fyne.CanvasObject, 0, meterBars+1)
	for i := range m.bars {
		m.bars[i] = canvas.NewRectangle(coal)
		objects = append(objects, m.bars[i])
	}
	m.view = container.New(m, append(objects, m.marker)...)
	return m
}

// position maps a level to 0..1 along the meter. The square root gives quiet
// sounds, where the threshold sits, more room.
func position(level float64) float64 { return math.Sqrt(min(max(level, 0), 1)) }

// setLevel jumps up to a louder level and falls back gradually. Every redraw
// repaints the window, so the one-bar flicker of a quiet room is skipped.
func (m *meter) setLevel(v float64) {
	m.level = max(v, m.level*meterDecay)
	lit := int(math.Round(position(m.level) * meterBars))
	if d := lit - m.lit; lit != 0 && d >= -1 && d <= 1 && m.level < m.threshold/2 {
		return
	}
	for i := min(lit, m.lit); i < max(lit, m.lit); i++ {
		m.bars[i].FillColor = coal
		if i < lit {
			m.bars[i].FillColor = blend(blue, red, float64(i)/(meterBars-1))
		}
		m.bars[i].Refresh()
	}
	m.lit = lit
}

func (m *meter) clear() {
	m.level = 0
	m.setLevel(0)
}

func (m *meter) setThreshold(v float64) {
	m.threshold = v
	m.Layout(nil, m.view.Size())
}

// Layout and MinSize make meter its own fyne.Layout.
func (m *meter) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	const gap, overhang, markerWidth = 2, 6, 4
	step := (size.Width + gap) / meterBars
	for i, b := range m.bars {
		b.Move(fyne.NewPos(float32(i)*step, overhang))
		b.Resize(fyne.NewSize(step-gap, size.Height-2*overhang))
	}
	m.marker.Move(fyne.NewPos(float32(position(m.threshold))*size.Width-markerWidth/2, 0))
	m.marker.Resize(fyne.NewSize(markerWidth, size.Height))
}

func (m *meter) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(280, 64) }

func blend(a, b color.NRGBA, t float64) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 0xFF}
}
