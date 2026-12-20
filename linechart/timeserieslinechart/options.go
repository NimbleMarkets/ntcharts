// ntcharts - Copyright (c) 2024 Neomantra Corp.

package timeserieslinechart

// File contains options used by the timeserieslinechart during initialization with New().

import (
	"time"

	"github.com/NimbleMarkets/ntcharts/v2/canvas/runes"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"

	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

// Option is used to set options when initializing a timeserieslinechart. Example:
//
//	tslc := New(width, height, minX, maxX, minY, maxY, WithStyles(someLineStyle, someLipglossStyle))
type Option func(*Model)

// WithLineChart sets internal linechart to given linechart.
func WithLineChart(lc *linechart.Model) Option {
	return func(m *Model) {
		m.Model = *lc
	}
}

// WithUpdateHandler sets the UpdateHandler used
// when processing bubbletea Msg events in Update().
func WithUpdateHandler(h linechart.UpdateHandler) Option {
	return func(m *Model) {
		m.UpdateHandler = h
	}
}

// WithZoneManager sets the bubblezone Manager used
// when processing bubbletea Msg mouse events in Update().
func WithZoneManager(zm *zone.Manager) Option {
	return func(m *Model) {
		m.SetZoneManager(zm)
	}
}

// WithXLabelFormatter sets the default X label formatter for displaying X values as strings.
func WithXLabelFormatter(fmter linechart.LabelFormatter) Option {
	return func(m *Model) {
		m.XLabelFormatter = fmter
	}
}

// WithYLabelFormatter sets the default Y label formatter for displaying Y values as strings.
func WithYLabelFormatter(fmter linechart.LabelFormatter) Option {
	return func(m *Model) {
		m.YLabelFormatter = fmter
	}
}

// WithAxesStyles sets the axes line and line label styles.
func WithAxesStyles(as lipgloss.Style, ls lipgloss.Style) Option {
	return func(m *Model) {
		m.AxisStyle = as
		m.LabelStyle = ls
	}
}

// WithXYSteps sets the number of steps when drawing X and Y axes values.
// If X steps 0, then X axis will be hidden.
// If Y steps 0, then Y axis will be hidden.
func WithXYSteps(x, y int) Option {
	return func(m *Model) {
		m.SetXStep(x)
		m.SetYStep(y)
	}
}

// WithNiceTicks sets whether a linear X or Y axis labels round values
// where they fall, rather than every xStep / yStep cells. See Model.SetNiceTicks.
func WithNiceTicks(x, y bool) Option {
	return func(m *Model) {
		m.SetNiceTicks(x, y)
	}
}

// WithYScale sets the scale of the Y axis: linechart.ScaleLinear (the
// default) or linechart.ScaleLog. See Model.SetYScale.
// The X axis is time and is always linear.
func WithYScale(s linechart.Scale) Option {
	return func(m *Model) {
		m.SetYScale(s)
	}
}

// WithYRange sets the initial expected and displayed Y range.
// Automatic ranging can still expand it when new points fall outside it.
func WithYRange(min, max float64) Option {
	return func(m *Model) {
		m.SetYRange(min, max)
		m.SetViewYRange(min, max)
	}
}

// WithTimeRange sets expected and displayed minimun and maximum
// time values range on the X axis.
func WithTimeRange(min, max time.Time) Option {
	return func(m *Model) {
		m.SetTimeRange(min, max)
		m.SetViewTimeRange(min, max)
	}
}

// WithLineStyle sets the default line style of data sets.
func WithLineStyle(ls runes.LineStyle) Option {
	return func(m *Model) {
		m.SetLineStyle(ls)
	}
}

// WithDataSetLineStyle sets the line style of the data set given by name.
func WithDataSetLineStyle(n string, ls runes.LineStyle) Option {
	return func(m *Model) {
		m.SetDataSetLineStyle(n, ls)
	}
}

// WithStyle sets the default lipgloss style of data sets.
func WithStyle(s lipgloss.Style) Option {
	return func(m *Model) {
		m.SetStyle(s)
	}
}

// WithDataSetStyle sets the lipgloss style of the data set given by name.
func WithDataSetStyle(n string, s lipgloss.Style) Option {
	return func(m *Model) {
		m.SetDataSetStyle(n, s)
	}
}

// WithTimeSeries adds []TimePoint values to the default data set.
func WithTimeSeries(p []TimePoint) Option {
	return func(m *Model) {
		for _, v := range p {
			m.Push(v)
		}
	}
}

// WithDataSetTimeSeries adds []TimePoint data points to the data set given by name.
func WithDataSetTimeSeries(n string, p []TimePoint) Option {
	return func(m *Model) {
		for _, v := range p {
			m.PushDataSet(n, v)
		}
	}
}

// WithY2Axis adds a right Y axis. See Model.SetY2Axis.
func WithY2Axis(a linechart.Axis) Option {
	return func(m *Model) {
		m.SetY2Axis(a)
	}
}

// WithDataSetYAxis puts the data set given by name on the left or right Y
// axis. See Model.SetDataSetYAxis. Give it and WithY2Axis before the data
// set's data (WithDataSetTimeSeries) so that data auto-ranges the right axis.
func WithDataSetYAxis(n string, side linechart.YAxisSide) Option {
	return func(m *Model) {
		m.SetDataSetYAxis(n, side)
	}
}
