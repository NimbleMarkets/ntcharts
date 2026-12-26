// ntcharts - Copyright (c) 2024 Neomantra Corp.

package barchart

import (
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

// Option is used to set options when initializing a barchart. Example:
//
//	bc := New(width, height, WithMaxValue(someValue))
type Option func(*Model)

// WithZoneManager sets the bubblezone Manager used
// when processing bubbletea Msg mouse events in Update().
func WithZoneManager(zm *zone.Manager) Option {
	return func(m *Model) {
		m.SetZoneManager(zm)
	}
}

// WithStyles sets the axis line and label string styles.
func WithStyles(as lipgloss.Style, ls lipgloss.Style) Option {
	return func(m *Model) {
		m.AxisStyle = as
		m.LabelStyle = ls
	}
}

// WithValueLabels prints each bar's value, formatted by f, just past the end
// of the bar. A value is printed whole or left out: above a vertical bar,
// one wider than the bar and its gap, or one that would run into the value
// before it on the same row, is left out. A bar with no values prints
// nothing. Auto-scaling sizes the longest bar to the full plot, so widen the
// range with WithMaxValue or WithMinValue to leave room past its end.
func WithValueLabels(f func(float64) string) Option {
	return func(m *Model) {
		m.valueLabel = f
	}
}

// WithAxisLabels sets the text drawn on the axis for each bar, in place of
// its Label. See SetAxisLabels.
func WithAxisLabels(labels []string) Option {
	return func(m *Model) {
		m.SetAxisLabels(labels)
	}
}

// WithNoAxis disables drawing axis and labels on to the barchart.
func WithNoAxis() Option {
	return func(m *Model) {
		m.SetShowAxis(false)
	}
}

// WithHorizontalBars lays out bars from top to bottom. Positive values
// extend to the right of zero and negative values extend to the left.
func WithHorizontalBars() Option {
	return func(m *Model) {
		m.SetHorizontal(true)
	}
}

// WithNoAutoMaxValue prevents Push from expanding either end of the range.
// Use WithMinValue and WithMaxValue to set the bounds.
func WithNoAutoMaxValue() Option {
	return func(m *Model) {
		m.AutoMaxValue = false
	}
}

// WithMaxValue sets the initial maximum. By default, Push raises it when
// a bar's positive values add up to more than f. To keep a fixed range,
// use WithNoAutoMaxValue before adding data.
func WithMaxValue(f float64) Option {
	return func(m *Model) {
		m.SetMax(f)
	}
}

// WithMinValue sets the expected minimum data value
// to given float64. Values above 0 are clamped to 0.
// Use with negative bar values to fix the axis position
// instead of letting it follow the data.
func WithMinValue(f float64) Option {
	return func(m *Model) {
		m.SetMin(f)
	}
}

// WithNoAutoBarWidth disables automatically setting the bar widths
// to fill the canvas when drawing.
func WithNoAutoBarWidth() Option {
	return func(m *Model) {
		m.AutoBarWidth = false
	}
}

// WithBarWidth sets the thickness of each bar in terminal cells.
// Options run in order. WithBarWidth is ignored unless automatic sizing
// has already been disabled, as in New(w, h, WithNoAutoBarWidth(), WithBarWidth(2)).
func WithBarWidth(w int) Option {
	return func(m *Model) {
		m.SetBarWidth(w)
	}
}

// WithBarGap sets the empty spaces between bars when drawing.
// Automatic sizing draws narrower gaps where the bars would not otherwise fit.
func WithBarGap(g int) Option {
	return func(m *Model) {
		m.SetBarGap(g)
	}
}

// WithDataSet adds all bar data values in
// []BarData to barchart data set.
func WithDataSet(d []BarData) Option {
	return func(m *Model) {
		m.PushAll(d)
	}
}
