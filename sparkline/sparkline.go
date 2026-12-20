// ntcharts - Copyright (c) 2024 Neomantra Corp.

// Package sparkline implements a canvas that displays time series data
// as a chart with columns moving from right to left.
//
//	m := sparkline.New(6, 1)
//	m.PushAll([]float64{1, 4, 2, 6, 8, 3})
//	m.Draw()
//	fmt.Println(m.View())
package sparkline

// File contains a Model using the bubbletea framework
// representing the state of the sparkline
// and options used by the sparkline during initialization with New().

import (
	"math"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/buffer"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/graph"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/runes"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Model contains state of a sparkline
type Model struct {
	AutoMaxValue bool           // whether to automatically set max value when adding data
	Style        lipgloss.Style // style applied when drawing columns
	Canvas       canvas.Model

	MaxInterpolationPoints int // maximum points to interpolate for lines

	max float64                        // expected maximum data value
	buf *buffer.Float64ScaleRingBuffer // buffer with size of twice the canvas width
}

// New returns a sparkline Model initialized with given width, height
// and various options.
// By default, sparkline will automatically scale bars to new maximum data values.
func New(w, h int, opts ...Option) Model {
	m := Model{
		AutoMaxValue: true,
		Style:        lipgloss.NewStyle(),
		Canvas:       canvas.New(w, h),
		max:          1,
		buf:          buffer.NewFloat64ScaleRingBuffer(max(2*w, 0), 0, float64(h)/1),
	}
	for _, opt := range opts {
		opt(&m)
	}
	return m
}

// Width returns sparkline width.
func (m *Model) Width() int {
	return m.Canvas.Width()
}

// Height returns sparkline height.
func (m *Model) Height() int {
	return m.Canvas.Height()
}

// MaxValue returns expected maximum data value.
func (m *Model) MaxValue() float64 {
	return m.max
}

// Scale returns data scaling factor.
func (m *Model) Scale() float64 {
	return m.buf.Scale()
}

// SetMax will update the expected maximum values.
// Existing values will be updated to new scaling.
func (m *Model) SetMax(f float64) {
	m.max = f
	m.buf.SetScale(float64(m.Canvas.Height()) / m.max)
}

// Resize will change sparkline display width and height.
// Existing data values will be updated to new scaling.
// If new width is less than previous width, then
// older data will be lost after resize.
func (m *Model) Resize(w, h int) {
	m.Canvas.Resize(w, h)
	m.Canvas.ViewWidth = w
	m.Canvas.ViewHeight = h
	bufSize := max(2*w, 0)
	if m.buf.Size() != bufSize {
		buf := buffer.NewFloat64ScaleRingBuffer(bufSize, 0, float64(h)/m.max)
		for _, f := range m.buf.ReadAllRaw() {
			buf.Push(f)
		}
		m.buf = buf
	} else {
		m.buf.SetScale(float64(h) / m.max)
	}
}

// Clear will reset sparkline canvas and data.
func (m *Model) Clear() {
	m.Canvas.Clear()
	m.buf.Clear()
}

// Push adds float64 data value to sparkline data buffer.
// Negative values will be treated as the value 0.
// Data will be scaled using expected max value and sparkline height.
func (m *Model) Push(f float64) {
	var v float64
	if f > 0 && !math.IsInf(f, 0) {
		v = f
	}
	if m.AutoMaxValue && v > m.max {
		m.SetMax(v)
	}
	m.buf.Push(v)
}

// PushAll adds all data values in []float64 to sparkline data buffer.
// Negative values will be treated as the value 0.
// Data will be scaled using expected max value and sparkline height.
func (m *Model) PushAll(f []float64) {
	for _, v := range f {
		m.Push(v)
	}
}

// latest returns up to the n most recent scaled data values.
func (m *Model) latest(n int) []float64 {
	if n <= 0 {
		return nil
	}
	d := m.buf.ReadAll()
	if len(d) > n {
		d = d[len(d)-n:]
	}
	return d
}

// Draw will display the the scaled data values on to the sparkline canvas
// using columns.
// Sparkline style will be applied across entire canvas.
// Columns representing the data will be displayed going from
// from the bottom to the top and coming from the left to the right of the canvas.
func (m *Model) Draw() {
	m.DrawColumnsOnly()
	m.Canvas.SetStyle(m.Style)
}

// DrawColumnsOnly is the same as Draw except the the style will only be applied
// to the columns and not to the entire canvas.
func (m *Model) DrawColumnsOnly() {
	m.Canvas.Clear()
	d := m.latest(m.Width())
	graph.DrawColumns(&m.Canvas,
		canvas.Point{X: m.Canvas.Width() - len(d), Y: m.Canvas.Height() - 1},
		d,
		m.Style)
}

// DrawBraille will display the the scaled data values on to the sparkline canvas
// using braille lines.
// Sparkline style will be applied across entire canvas.
// Braille lines representing the data will be displayed going from
// from the bottom to the top and coming from the left to the right of the canvas.
func (m *Model) DrawBraille() {
	m.Canvas.Clear()
	d := m.latest(m.Width())
	dLen := len(d)
	grid := graph.NewBrailleGrid(m.Width(), m.Height(),
		0, float64(m.Width()),
		0, float64(m.Height())) // Y values already scaled from buffer
	startX := m.Canvas.Width() - len(d)
	for i := 0; i < dLen; i++ {
		j := i + 1
		if j >= dLen {
			j = i
		}
		gp1 := grid.GridPoint(canvas.Float64Point{X: float64(startX + i), Y: d[i]})
		gp2 := grid.GridPoint(canvas.Float64Point{X: float64(startX + j), Y: d[j]})
		points := graph.GetLinePointsWithLimit(gp1, gp2, m.MaxInterpolationPoints)
		for _, p := range points {
			grid.Set(p)
		}
	}
	graph.DrawBraillePatterns(&m.Canvas,
		canvas.Point{X: 0, Y: 0}, grid.BraillePatterns(), m.Style)
	m.Canvas.SetStyle(m.Style)
}

// DrawQuadrants will display the scaled data values on to the sparkline canvas
// using columns of quadrant block elements, two data values per column.
// Each value fills the left or right half of a column in steps of half a row.
// Sparkline style will be applied across entire canvas.
// Columns representing the data will be displayed going from
// from the bottom to the top and coming from the left to the right of the canvas.
func (m *Model) DrawQuadrants() {
	m.DrawQuadrantsColumnsOnly()
	m.Canvas.SetStyle(m.Style)
}

// DrawQuadrantsColumnsOnly is the same as DrawQuadrants except the style
// will only be applied to the columns and not to the entire canvas.
func (m *Model) DrawQuadrantsColumnsOnly() {
	m.Canvas.Clear()
	w, h := m.Width(), m.Height()
	if w <= 0 || h <= 0 {
		return
	}
	d := m.latest(2 * w)
	// half rows filled by each half column, with the latest value on the right
	n := make([]int, 2*w)
	for i, f := range d {
		n[2*w-len(d)+i] = min(int(math.Round(f*2)), 2*h)
	}
	for x := 0; x < w; x++ {
		l, r := n[2*x], n[2*x+1]
		for row := 0; row < h; row++ { // row 0 is the bottom row
			q := runes.QuadrantBlock(l > 2*row+1, r > 2*row+1, l > 2*row, r > 2*row)
			if q == runes.Null {
				continue
			}
			m.Canvas.SetCell(canvas.Point{X: x, Y: h - 1 - row}, canvas.NewCellWithStyle(q, m.Style))
		}
	}
}

func (m Model) Init() tea.Cmd {
	return m.Canvas.Init()
}

// Update forwards bubbletea Msg to underlying canvas.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	m.Canvas, cmd = m.Canvas.Update(msg)
	return m, cmd
}

// View returns a string used by the bubbletea framework to display the sparkline.
func (m Model) View() string {
	return m.Canvas.View()
}
