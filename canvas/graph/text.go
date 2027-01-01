package graph

import (
	"cmp"
	"math"
	"slices"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// TextFit controls what happens when text and path lengths differ.
type TextFit int

const (
	// TextTruncate stops at the end of the text or path, whichever comes first.
	TextTruncate TextFit = iota
	// TextRepeat repeats the text until the next character no longer fits.
	TextRepeat
	// TextStretch leaves even gaps between characters, including the gap
	// back to the start on a circle. Text longer than the path is truncated.
	TextStretch
)

type textOptions struct {
	fit              TextFit
	start            float64
	counterClockwise bool
}

// TextOption configures text drawn along a path.
type TextOption func(*textOptions)

// WithTextFit sets the fit mode. The default is TextTruncate.
func WithTextFit(fit TextFit) TextOption {
	return func(o *textOptions) { o.fit = fit }
}

// WithTextStartAngle starts circle text at the first point at or past the
// given angle, measured in radians clockwise from the right (default zero).
func WithTextStartAngle(angle float64) TextOption {
	return func(o *textOptions) { o.start = angle }
}

// WithTextCounterClockwise reverses the default clockwise circle direction.
func WithTextCounterClockwise() TextOption {
	return func(o *textOptions) { o.counterClockwise = true }
}

func newTextOptions(opts []TextOption) (o textOptions) {
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// DrawTextLine draws text from a to b, including both endpoints.
// See DrawTextOnPoints for how text fits the path.
func DrawTextLine(m *canvas.Model, a, b canvas.Point, text string, style lipgloss.Style, opts ...TextOption) {
	pts := GetLinePoints(a, b)
	// GetLinePoints orders by the dominant axis, regardless of endpoint order.
	if len(pts) > 0 && pts[0] != a {
		slices.Reverse(pts)
	}
	DrawTextOnPoints(m, pts, text, style, opts...)
}

// DrawTextCircle draws text clockwise from the rightmost point by default.
// A nonpositive radius draws nothing. See DrawTextOnPoints for text fitting.
func DrawTextCircle(m *canvas.Model, c canvas.Point, r int, text string, style lipgloss.Style, opts ...TextOption) {
	o := newTextOptions(opts)
	pts := GetCirclePoints(c, r)
	// Midpoint-circle points come in groups of eight, with the axis and
	// diagonal points repeated. Sort by distance around the circle first.
	angle := func(p canvas.Point) float64 {
		a := math.Atan2(float64(p.Y-c.Y), float64(p.X-c.X)) - o.start
		if o.counterClockwise {
			a = -a
		}
		a = math.Mod(a, 2*math.Pi)
		if a < 0 {
			a += 2 * math.Pi
		}
		return a
	}
	slices.SortFunc(pts, func(a, b canvas.Point) int {
		return cmp.Compare(angle(a), angle(b))
	})
	o.draw(m, slices.Compact(pts), text, style, true)
}

// DrawTextOnPoints draws text along pts in order. By default the first
// character goes at the first point and the text is truncated to fit.
// Empty paths draw nothing. A single point can hold one narrow character.
// Off-canvas points consume their positions. Text never wraps to another path.
//
// As in canvas.Model.SetTextWithStyle, each grapheme uses its first rune
// when its width permits. A wide character uses two path positions and
// renders horizontally, even on a slope. It can extend off the path and
// later writes can overlap it. A partial wide character is never drawn.
func DrawTextOnPoints(m *canvas.Model, pts []canvas.Point, text string, style lipgloss.Style, opts ...TextOption) {
	newTextOptions(opts).draw(m, pts, text, style, false)
}

func (o textOptions) draw(m *canvas.Model, pts []canvas.Point, text string, style lipgloss.Style, closed bool) {
	type glyph struct {
		text  string
		width int
	}
	var glyphs []glyph
	width := 0
	for s := ansi.Strip(text); s != "" && width < len(pts); {
		g, w := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
		if g == "" {
			break
		}
		s = s[len(g):]
		if w <= 0 {
			continue
		}
		if width+w > len(pts) {
			o.fit = TextTruncate
			break
		}
		glyphs = append(glyphs, glyph{g, w})
		width += w
	}
	if len(glyphs) == 0 {
		return
	}
	extra := int64(len(pts) - width)
	gaps := int64(len(glyphs) - 1)
	if closed {
		gaps++
	}
	for pos, i := 0, 0; pos < len(pts); i++ {
		if i == len(glyphs) {
			if o.fit != TextRepeat {
				break
			}
			i = 0
		}
		g := glyphs[i]
		index := pos
		if o.fit == TextStretch && gaps > 0 {
			index += int((int64(i)*extra + gaps/2) / gaps)
		}
		if index+g.width > len(pts) {
			break
		}
		p := pts[index]
		if g.width == 2 && pts[index+1] == p.Sub(canvas.Point{X: 1}) {
			p = pts[index+1]
		}
		if p.X >= 0 && p.X <= m.Width()-g.width {
			m.SetTextWithStyle(p, g.text, style)
		}
		pos += g.width
	}
}
