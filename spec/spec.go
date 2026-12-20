// ntcharts - Copyright (c) 2026 Neomantra Corp.

// Package spec defines a neutral, surface-agnostic chart specification.
//
// A Spec is a declarative description of a chart (type, data, options, theme)
// that can be rendered to multiple surfaces:
//
//   - ntcharts terminal models via Build()
//   - Apache ECharts (go-echarts/v2) web charts via echarts.ToECharts() in
//     the separate github.com/NimbleMarkets/ntcharts/spec/echarts/v2 module,
//     so terminal consumers never pull in go-echarts
//
// The goal is a single source of truth: author once, render anywhere.
// Specs are JSON-marshalable so they can be persisted, transported over the
// wire, or authored in configuration files.
//
// Build draws the chart. For a sparkline, import
// github.com/NimbleMarkets/ntcharts/v2/sparkline and use the returned model.
//
//	m, err := spec.Build(spec.Spec{
//		Type: spec.ChartTypeSparkline, Width: 6, Height: 1,
//		Data: spec.Data{Series: []spec.Series{{
//			Name: "load",
//			Values: []spec.DataPoint{{Y: 1}, {Y: 4}, {Y: 2}, {Y: 6}, {Y: 8}, {Y: 3}},
//		}}},
//	})
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(m.(*sparkline.Model).View())
package spec

import (
	"encoding/json"
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// ChartType identifies the kind of chart described by a Spec.
// The constants below mirror the chart families exposed by ntcharts.
type ChartType string

// ChartType constants. These mirror the ntcharts chart families. Build
// renders every type except Streamline and Canvas, which are reserved for
// future support; the web surface (spec/echarts) implements Bar, OHLC and
// TimeSeries. See spec/README.md for the per-type status table.
const (
	// ChartTypeBar renders a bar chart (barchart package).
	ChartTypeBar ChartType = "bar"
	// ChartTypeLine renders a generic (numeric-X) line chart (linechart package).
	ChartTypeLine ChartType = "line"
	// ChartTypeTimeSeries renders a time-indexed line chart
	// (linechart/timeserieslinechart package).
	ChartTypeTimeSeries ChartType = "timeseries"
	// ChartTypeStreamline renders a streamline chart
	// (linechart/streamlinechart package).
	ChartTypeStreamline ChartType = "streamline"
	// ChartTypeSparkline renders a sparkline (sparkline package).
	ChartTypeSparkline ChartType = "sparkline"
	// ChartTypeHeatmap renders a heatmap (heatmap package).
	ChartTypeHeatmap ChartType = "heatmap"
	// ChartTypeOHLC renders an open/high/low/close financial chart.
	ChartTypeOHLC ChartType = "ohlc"
	// ChartTypeScatter renders a scatter plot.
	ChartTypeScatter ChartType = "scatter"
	// ChartTypeCanvas renders a raw canvas chart (canvas package).
	ChartTypeCanvas ChartType = "canvas"
)

// IsKnown reports whether the ChartType is one of the recognized constants.
func (t ChartType) IsKnown() bool {
	switch t {
	case ChartTypeBar, ChartTypeLine, ChartTypeTimeSeries,
		ChartTypeStreamline, ChartTypeSparkline, ChartTypeHeatmap,
		ChartTypeOHLC, ChartTypeScatter, ChartTypeCanvas:
		return true
	}
	return false
}

// X-axis type constants used by XAxis.Type.
const (
	// XAxisCategory indicates a discrete, ordered set of labels
	// (e.g. bar chart categories).
	XAxisCategory = "category"
	// XAxisTime indicates time-valued X coordinates (time.Time or ms-since-epoch).
	XAxisTime = "time"
	// XAxisValue indicates numeric (float64) X coordinates.
	XAxisValue = "value"
)

// Axis scale constants used by XAxis.Scale and YAxis.Scale.
const (
	// ScaleLinear spaces values evenly along the axis. It is the default
	// when Scale is empty.
	ScaleLinear = "linear"
	// ScaleLog spaces values by their base-10 logarithm, so each decade
	// takes the same length of axis. Every value on the axis, including a
	// pinned YAxis.Min / YAxis.Max, must be positive.
	ScaleLog = "log"
)

// Series.YAxis values: which Y axis a series is plotted against.
const (
	// YAxisLeft is the chart's main Y axis (Spec.YAxis). It is the default
	// when Series.YAxis is empty.
	YAxisLeft = "left"
	// YAxisRight is the optional right-hand Y axis (Spec.Y2Axis).
	YAxisRight = "right"
)

// Orientation constants for Options.Orientation.
const (
	OrientationVertical   = "vertical"
	OrientationHorizontal = "horizontal"
)

// Legend positions for Options.LegendPosition.
const (
	LegendTop       = "top"
	LegendBottom    = "bottom"
	LegendNone      = "none"
	LegendSeriesEnd = "series-end"
)

// Reference axis constants for Reference.Axis.
const (
	ReferenceAxisX = "x"
	ReferenceAxisY = "y"
)

// CandleStyle constants for Options.CandleStyle.
const (
	CandleStyleLine  = "line"
	CandleStyleBlock = "block"
)

// Format describes how numeric or time values render as labels.
//
// Kind is one of:
//   - "" or "number": plain numeric formatting
//   - "percent": v*100 followed by a "%" suffix
//   - "currency": Currency symbol prefix
//   - "si": k/M/G/T suffix (SI-style magnitude abbreviation)
//   - "time": ms-since-epoch rendered via Layout
//
// Note: chart-internal axis values for timeseries charts are
// seconds-since-epoch (not milliseconds); FormatValue and the timeseries
// axis formatters convert between the two internally, so callers of
// FormatValue always pass milliseconds regardless of which surface renders
// the chart.
type Format struct {
	// Kind selects the formatting family. See the Format doc comment.
	Kind string `json:"kind,omitempty"`
	// Precision is the number of decimals. nil means the kind's default.
	Precision *int `json:"precision,omitempty"`
	// Currency is the symbol used for kind "currency". Defaults to "$".
	Currency string `json:"currency,omitempty"`
	// Layout is the Go time layout string used for kind "time".
	Layout string `json:"layout,omitempty"`
}

// IsZero reports whether f is the zero value (no formatting directive set).
func (f Format) IsZero() bool {
	return f.Kind == "" && f.Precision == nil && f.Currency == "" && f.Layout == ""
}

// XAxis describes the X axis of a chart.
type XAxis struct {
	// Title is the optional axis title.
	Title string `json:"title,omitempty"`
	// Type declares the kind of X axis: XAxisCategory, XAxisTime, or
	// XAxisValue. If empty, a sensible default is inferred from the chart type.
	Type string `json:"type,omitempty"`
	// Labels is the optional list of category labels, used when
	// Type == XAxisCategory. Line/scatter charts preserve these ordered slots;
	// an omitted line point breaks the connection across that slot. If Labels
	// is absent, category order comes from XAxisData or string X values.
	// For a heatmap, Labels[i] names the column of
	// cells at X = i and is drawn under the plot.
	Labels []string `json:"labels,omitempty"`
	// TickLabels optionally replaces the text drawn under each category of a
	// bar, combo or categorical line/scatter chart, without changing the
	// categories themselves: TickLabels[i] is drawn for Labels[i]. An empty
	// entry draws nothing there, and a label may then run on across the empty
	// slots beside it, so a caller can label every few categories of an
	// ordered axis and keep each label whole. Missing entries are empty.
	TickLabels []string `json:"tick_labels,omitempty"`
	// Format describes how axis labels render.
	Format Format `json:"format,omitzero"`
	// Scale is "" or ScaleLinear for a linear axis, or ScaleLog for a
	// base-10 logarithmic one. Build honours ScaleLog for line and scatter
	// charts (numeric X); it is a Build error on every other chart type,
	// and for any X value <= 0. Unknown values fail Validate.
	Scale string `json:"scale,omitempty"`
	// Min pins the numeric X axis minimum on line and scatter charts.
	Min *float64 `json:"min,omitempty"`
	// Max pins the numeric X axis maximum on line and scatter charts.
	Max *float64 `json:"max,omitempty"`
	// Reverse inverts a linear numeric X axis so larger values sit on the left.
	Reverse bool `json:"reverse,omitempty"`
	// Show controls whether the X axis line and tick labels are drawn (default true).
	Show *bool `json:"show,omitempty"`
	// ShowLabels controls whether X tick labels are drawn when the axis is shown (default true).
	ShowLabels *bool `json:"show_labels,omitempty"`
}

// YAxis describes the Y axis of a chart.
type YAxis struct {
	// Title is the optional axis title.
	Title string `json:"title,omitempty"`
	// Min pins the Y axis minimum. If nil, auto-scale.
	Min *float64 `json:"min,omitempty"`
	// Max pins the Y axis maximum. If nil, auto-scale.
	Max *float64 `json:"max,omitempty"`
	// Labels is the optional list of row labels for grid-style charts. For a
	// heatmap, Labels[i] names the row of cells at Y = i; row 0 is drawn at
	// the top, and the labels are drawn left of the plot. Other chart types
	// ignore it.
	Labels []string `json:"labels,omitempty"`
	// Format describes how axis labels render.
	Format Format `json:"format,omitzero"`
	// Scale is "" or ScaleLinear for a linear axis, or ScaleLog for a
	// base-10 logarithmic one. Build honours ScaleLog for line, scatter,
	// timeseries, and OHLC charts; it is a Build error on bar, heatmap, and
	// sparkline charts, and for any Y value or Min / Max pin <= 0. An
	// unpinned bound widens to a whole decade; Min and Max stay in data
	// units. Unknown values fail Validate.
	Scale string `json:"scale,omitempty"`
	// Reverse inverts a linear Y axis so smaller values (e.g. rank 1) sit at the top.
	Reverse bool `json:"reverse,omitempty"`
	// Show controls whether the Y axis line and tick labels are drawn (default true).
	Show *bool `json:"show,omitempty"`
	// ShowLabels controls whether Y tick labels are drawn when the axis is shown (default true).
	ShowLabels *bool `json:"show_labels,omitempty"`
}

// Spec is the top-level neutral description of a chart.
//
// A Spec fully describes the chart. Surface-specific concerns (styles,
// interactivity, mouse/keyboard handling) are derived from Spec by the
// corresponding renderer.
type Spec struct {
	// Type selects the chart family. Required.
	Type ChartType `json:"type"`
	// Title is the optional main chart title.
	Title string `json:"title,omitempty"`
	// Subtitle is an optional secondary title.
	Subtitle string `json:"subtitle,omitempty"`
	// Width is the suggested width of the chart. For terminal surfaces this
	// is columns; for web surfaces this is a pixel hint.
	Width int `json:"width"`
	// Height is the suggested height. Columns/rows on terminal, pixels on web.
	Height int `json:"height"`

	// XAxis describes the X axis (title, type, labels, format).
	XAxis XAxis `json:"x_axis,omitzero"`
	// YAxis describes the Y axis (title, min/max, format).
	YAxis YAxis `json:"y_axis,omitzero"`
	// Y2Axis describes the optional right-hand Y axis. Series select it
	// with Series.YAxis = YAxisRight. Build supports it on line, scatter
	// and timeseries charts, and categorical bar/line combos. Its fields
	// match YAxis
	// (Labels is ignored). Nil means the chart has one Y axis.
	Y2Axis *YAxis `json:"y2_axis,omitempty"`

	// Data holds the series data for the chart.
	Data Data `json:"data"`
	// Heat holds heatmap cell/matrix data. Required (non-nil, non-empty) for
	// ChartTypeHeatmap.
	Heat *HeatData `json:"heat,omitempty"`
	// References holds optional reference rules or per-category target markers.
	References []Reference `json:"references,omitempty"`
	// Options holds common, surface-agnostic rendering options.
	Options Options `json:"options,omitzero"`
	// Theme holds surface-agnostic colour theming.
	Theme Theme `json:"theme,omitzero"`
}

// Reference describes a reference rule across the plot or a target marker on a category.
type Reference struct {
	// Axis selects which axis Value is measured on: "" or ReferenceAxisY for
	// the primary value axis, or ReferenceAxisX for the domain/X axis.
	Axis string `json:"axis,omitempty"`
	// Value is the data coordinate on Axis.
	Value float64 `json:"value"`
	// Category optionally restricts a target marker to one category label on
	// a bar or categorical chart (e.g. a Bullet Chart target).
	Category string `json:"category,omitempty"`
	// Label is an optional short caption drawn at the rule when room allows.
	Label string `json:"label,omitempty"`
	// Color is an optional hex or named colour for the rule.
	Color string `json:"color,omitempty"`
}

// Data describes the series of a chart.
type Data struct {
	// Series is the ordered collection of data series. At least one series is
	// required for most chart types.
	Series []Series `json:"series"`
	// XAxisData is an optional shared X-axis value list (time.Time, float64,
	// string, or int). If provided, per-series DataPoint.X may be omitted and
	// points are zipped against this slice. An explicit DataPoint.X takes
	// precedence. Used by bar, line, scatter, and timeseries charts.
	XAxisData []any `json:"x_axis_data,omitempty"`
}

// Series is a named collection of DataPoints.
type Series struct {
	// Name is the series name (shown in legends and tooltips). Required.
	Name string `json:"name"`
	// Type optionally overrides the parent Spec.Type for this series
	// (e.g. mixing "line" into a "bar" chart). Build supports one left bar
	// and one right line on a categorical bar spec; see ResolveCategoricalCombo.
	// Unsupported mixtures return errors rather than substituting marks.
	Type string `json:"type,omitempty"`
	// Values is the ordered list of points in the series.
	Values []DataPoint `json:"values"`
	// OHLC is the ordered list of open/high/low/close points in the series,
	// used by ChartTypeOHLC. Build renders them as candlesticks.
	OHLC []OHLCPoint `json:"ohlc,omitempty"`
	// Color is an optional per-series colour (hex, "#rrggbb", or a named
	// colour). If empty, the Theme palette or surface default is used.
	Color string `json:"color,omitempty"`
	// Symbol is the one-cell rune a scatter series draws its points with,
	// so series stay apart without colour. Empty means "•".
	Symbol string `json:"symbol,omitempty"`
	// YAxis selects the Y axis the series is plotted against: "" or
	// YAxisLeft for the main axis, or YAxisRight for the right-hand axis,
	// which requires Spec.Y2Axis.
	YAxis string `json:"y_axis,omitempty"`
}

// DataPoint is a single datum in a Series.
//
// X may be a string (category), time.Time (time series), float64 or int
// (numeric value). When unmarshaled from JSON, time values are represented
// as RFC 3339 strings and resolved by helpers in this package when needed.
type DataPoint struct {
	// Mark identifies this observation for interactive rendering.
	Mark *MarkMetadata `json:"mark,omitempty"`

	// X is the independent-axis coordinate.
	X any `json:"x,omitempty"`
	// Y0 is an optional starting value for a floating/range bar ([Y0, Y]).
	Y0 *float64 `json:"y0,omitempty"`
	// Y is the dependent-axis value.
	Y float64 `json:"y"`
	// Low is an optional lower whisker/extent for summary range marks (e.g. Boxplot).
	Low *float64 `json:"low,omitempty"`
	// Mid is an optional interior marker for summary range marks (e.g. Boxplot median).
	Mid *float64 `json:"mid,omitempty"`
	// High is an optional upper whisker/extent for summary range marks (e.g. Boxplot).
	High *float64 `json:"high,omitempty"`
	// StartSymbol is an optional single-cell rune drawn at Y0 on range marks (e.g. Ranged Dot Plot).
	StartSymbol string `json:"start_symbol,omitempty"`
	// EndSymbol is an optional single-cell rune drawn at Y on range marks (e.g. Ranged Dot Plot).
	EndSymbol string `json:"end_symbol,omitempty"`
	// Size is an optional scatter point weight. Surfaces that do not support
	// variable point sizing may ignore it.
	Size *float64 `json:"size,omitempty"`
}

// OHLCPoint is a single open/high/low/close datum, used by ChartTypeOHLC.
type OHLCPoint struct {
	// T is the point's time: time.Time, RFC3339 string, or ms-since-epoch.
	T any `json:"t"`
	// O is the opening value.
	O float64 `json:"o"`
	// H is the high value.
	H float64 `json:"h"`
	// L is the low value.
	L float64 `json:"l"`
	// C is the closing value.
	C float64 `json:"c"`
	// V is optional non-negative volume. Nil means missing; zero is a known zero.
	V *float64 `json:"v,omitempty"`
}

// HeatCell is a single (x, y, z) datum in a HeatData.Cells list.
type HeatCell struct {
	// Mark identifies this cell for interactive rendering.
	Mark *MarkMetadata `json:"mark,omitempty"`

	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// HeatData holds heatmap cell/matrix data, used by ChartTypeHeatmap.
type HeatData struct {
	// Cells is a sparse list of (x, y, z) cells.
	Cells []HeatCell `json:"cells,omitempty"`
	// Matrix is a row-major dense alternative to Cells: Matrix[y][x].
	// A nonempty Matrix takes precedence over Cells.
	Matrix [][]float64 `json:"matrix,omitempty"`
	// MinValue pins the colour-scale domain minimum. If nil, auto.
	MinValue *float64 `json:"min_value,omitempty"`
	// MaxValue pins the colour-scale domain maximum. If nil, auto.
	MaxValue *float64 `json:"max_value,omitempty"`
	// Breaks optionally partitions cell values into len(Breaks)+1 stepped
	// colour classes at strictly ascending thresholds: values < Breaks[0]
	// take class 0, [Breaks[k-1], Breaks[k]) take class k, and >= Breaks[last]
	// take the final class.
	Breaks []float64 `json:"breaks,omitempty"`
}

// Options are common, surface-agnostic rendering options.
//
// Surfaces are free to ignore options they do not support.
type Options struct {
	// Volume shows an OHLC volume panel below price when any point has V set.
	// It is supported only for ChartTypeOHLC; missing volumes leave gaps.
	Volume bool `json:"volume,omitempty"`
	// ShowLegend toggles the legend.
	ShowLegend bool `json:"show_legend,omitempty"`
	// ShowGrid toggles the background grid.
	ShowGrid bool `json:"show_grid,omitempty"`
	// Orientation controls bar chart orientation: "" or OrientationVertical
	// for vertical bars, OrientationHorizontal for horizontal bars.
	Orientation string `json:"orientation,omitempty"`
	// Stacked stacks bar chart series instead of grouping them.
	Stacked bool `json:"stacked,omitempty"`
	// CandleStyle selects the OHLC candle rendering style: "" or
	// CandleStyleLine for box-drawing line runes, CandleStyleBlock for
	// solid block bodies. Unknown values are a Build error.
	CandleStyle string `json:"candle_style,omitempty"`
	// ShowValues prints each bar's value at its end (bar charts). A value
	// with no room there is left out. A category with no name whose values
	// are all zero is a spacer between groups and prints nothing.
	ShowValues bool `json:"show_values,omitempty"`
	// ZeroLine draws a dashed reference line at Y = 0 when the Y range
	// crosses zero (line, scatter and categorical line/scatter charts).
	ZeroLine bool `json:"zero_line,omitempty"`
	// NiceTicks labels a linear value axis with round values (1, 2 or 5
	// times a power of ten, or 25 times one) where they fall, and widens
	// linear Y ranges (including y2_axis and pinned bounds) to whole
	// multiples of that stride so they start and end on a label, as
	// Vega-Lite's nice scales do (line, scatter, timeseries, OHLC, combo and
	// categorical line/scatter charts; a categorical or time X axis keeps
	// its own labels). Built models retain their un-widened Y bounds so
	// Resize refits the nice Y range (note that native *linechart.Model and
	// single-pane OHLC models still require rebuilding or redrawing marks
	// after Resize).
	NiceTicks bool `json:"nice_ticks,omitempty"`
	// LegendPosition says where a host that frames the chart should put its
	// legend: LegendTop, LegendBottom or LegendNone; empty is the host's
	// choice. Build itself draws no legend.
	LegendPosition string `json:"legend_position,omitempty"`
}

// Theme describes surface-agnostic colours. Individual surfaces map these
// to their native style systems (lipgloss on terminal, CSS colours on web).
type Theme struct {
	// Background is a hex or named background colour for the chart area.
	Background string `json:"background,omitempty"`
	// Foreground is the default colour for axes, labels and text.
	Foreground string `json:"foreground,omitempty"`
	// Palette is an ordered list of colours used for series that do not
	// supply their own Color.
	Palette []string `json:"palette,omitempty"`
	// Gradient is an ordered list of hex stops ("#rrggbb") used for
	// sequential colormaps (heatmap).
	Gradient []string `json:"gradient,omitempty"`
}

// validFormatKinds enumerates the recognized Format.Kind values.
var validFormatKinds = map[string]bool{
	"": true, "number": true, "percent": true, "currency": true, "si": true, "time": true,
}

// validateFormat reports an error if f.Kind is not one of the recognized
// Format kinds. name identifies the axis in the error message (e.g. "x_axis").
func validateFormat(name string, f Format) error {
	if !validFormatKinds[f.Kind] {
		return fmt.Errorf("spec: %s format kind %q is not one of number|percent|currency|si|time", name, f.Kind)
	}
	return nil
}

// validateScale reports an error if scale is not a recognized axis scale.
// name identifies the axis in the error message (e.g. "x_axis").
func validateScale(name, scale string) error {
	switch scale {
	case "", ScaleLinear, ScaleLog:
		return nil
	}
	return fmt.Errorf("spec: %s scale %q must be linear or log", name, scale)
}

// Validate reports the first structural error in the Spec, if any.
//
// Validate is intentionally lightweight: it catches the obvious mistakes
// (missing type, zero dimensions, empty series, a right-hand series without
// y2_axis) without prejudging what the target surface considers renderable.
func (s Spec) Validate() error {
	if s.Type == "" {
		return fmt.Errorf("spec: Type is required")
	}
	if !s.Type.IsKnown() {
		return fmt.Errorf("spec: unknown chart type %q", s.Type)
	}
	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf("spec: Width and Height must be positive (got %d x %d)", s.Width, s.Height)
	}

	switch s.Type {
	case ChartTypeHeatmap:
		if s.Heat == nil || (len(s.Heat.Cells) == 0 && len(s.Heat.Matrix) == 0) {
			return fmt.Errorf("spec: heatmap requires Heat data (cells or matrix)")
		}
		for i, br := range s.Heat.Breaks {
			if math.IsNaN(br) || math.IsInf(br, 0) {
				return fmt.Errorf("spec: heat breaks[%d] must be finite", i)
			}
			if i > 0 && !(br > s.Heat.Breaks[i-1]) {
				return fmt.Errorf("spec: heat breaks must be strictly ascending (%v then %v)", s.Heat.Breaks[i-1], br)
			}
		}
	default:
		if len(s.Data.Series) == 0 {
			return fmt.Errorf("spec: at least one Series is required")
		}
	}

	if s.Options.Volume && s.Type != ChartTypeOHLC {
		return fmt.Errorf("spec: volume requires an ohlc chart")
	}

	// Series that share a name share a data set on the terminal, so they
	// must share a Y axis too.
	type namedAxis struct {
		index int
		right bool
	}
	seen := make(map[string]namedAxis, len(s.Data.Series))
	for i, ser := range s.Data.Series {
		for j, p := range ser.OHLC {
			if p.V != nil && (math.IsNaN(*p.V) || math.IsInf(*p.V, 0) || *p.V < 0) {
				return fmt.Errorf("spec: series[%d] ohlc point %d volume must be finite and non-negative", i, j)
			}
		}
		if ser.Name == "" {
			return fmt.Errorf("spec: series[%d] Name is required", i)
		}
		if ser.Type != "" && !ChartType(ser.Type).IsKnown() {
			return fmt.Errorf("spec: series[%d] type %q is not a known chart type", i, ser.Type)
		}
		switch ser.YAxis {
		case "", YAxisLeft:
		case YAxisRight:
			if s.Y2Axis == nil {
				return fmt.Errorf("spec: series[%d] y_axis %q requires y2_axis", i, YAxisRight)
			}
		default:
			return fmt.Errorf("spec: series[%d] y_axis %q must be left or right", i, ser.YAxis)
		}
		right := ser.YAxis == YAxisRight
		if prev, ok := seen[ser.Name]; ok && prev.right != right {
			return fmt.Errorf("spec: series[%d] %q is also series[%d] but on a different y_axis", i, ser.Name, prev.index)
		} else if !ok {
			seen[ser.Name] = namedAxis{index: i, right: right}
		}
	}

	switch s.XAxis.Type {
	case "", XAxisCategory, XAxisTime, XAxisValue:
	default:
		return fmt.Errorf("spec: x_axis type %q must be category, time, or value", s.XAxis.Type)
	}

	if s.Type == ChartTypeOHLC {
		hasOHLC := false
		for _, ser := range s.Data.Series {
			if len(ser.OHLC) > 0 {
				hasOHLC = true
				break
			}
		}
		if !hasOHLC {
			return fmt.Errorf("spec: ohlc requires Series.OHLC points")
		}
	}

	switch s.Options.Orientation {
	case "", OrientationVertical, OrientationHorizontal:
	default:
		return fmt.Errorf("spec: orientation %q must be vertical or horizontal", s.Options.Orientation)
	}
	switch s.Options.LegendPosition {
	case "", LegendTop, LegendBottom, LegendNone, LegendSeriesEnd:
	default:
		return fmt.Errorf("spec: legend_position %q must be top, bottom, none or series-end", s.Options.LegendPosition)
	}
	for i, ser := range s.Data.Series {
		if ser.Symbol != "" && (utf8.RuneCountInString(ser.Symbol) != 1 || ansi.StringWidth(ser.Symbol) != 1) {
			return fmt.Errorf("spec: series[%d] symbol %q must be one single-width rune", i, ser.Symbol)
		}
		for j, p := range ser.Values {
			for _, f := range []struct {
				name string
				v    *float64
			}{{"y0", p.Y0}, {"low", p.Low}, {"mid", p.Mid}, {"high", p.High}} {
				if f.v != nil && (math.IsNaN(*f.v) || math.IsInf(*f.v, 0)) {
					return fmt.Errorf("spec: series[%d] point %d %s must be finite", i, j, f.name)
				}
			}
			if p.StartSymbol != "" && (utf8.RuneCountInString(p.StartSymbol) != 1 || ansi.StringWidth(p.StartSymbol) != 1) {
				return fmt.Errorf("spec: series[%d] point %d start_symbol %q must be one single-width rune", i, j, p.StartSymbol)
			}
			if p.EndSymbol != "" && (utf8.RuneCountInString(p.EndSymbol) != 1 || ansi.StringWidth(p.EndSymbol) != 1) {
				return fmt.Errorf("spec: series[%d] point %d end_symbol %q must be one single-width rune", i, j, p.EndSymbol)
			}
		}
	}
	for i, ref := range s.References {
		switch ref.Axis {
		case "", ReferenceAxisX, ReferenceAxisY:
		default:
			return fmt.Errorf("spec: references[%d] axis %q must be x or y", i, ref.Axis)
		}
		if math.IsNaN(ref.Value) || math.IsInf(ref.Value, 0) {
			return fmt.Errorf("spec: references[%d] value must be finite", i)
		}
	}

	if err := validateFormat("x_axis", s.XAxis.Format); err != nil {
		return err
	}
	if err := validateFormat("y_axis", s.YAxis.Format); err != nil {
		return err
	}
	if err := validateScale("x_axis", s.XAxis.Scale); err != nil {
		return err
	}
	if err := validateScale("y_axis", s.YAxis.Scale); err != nil {
		return err
	}
	if s.Y2Axis != nil {
		if err := validateFormat("y2_axis", s.Y2Axis.Format); err != nil {
			return err
		}
		if err := validateScale("y2_axis", s.Y2Axis.Scale); err != nil {
			return err
		}
	}

	return nil
}

// MarshalJSON implements json.Marshaler so that Spec values round-trip
// cleanly even when DataPoint.X carries a time.Time.
func (s Spec) MarshalJSON() ([]byte, error) {
	type alias Spec
	return json.Marshal(alias(s))
}

// IsRangeBar reports whether a bar spec carries range, floating-base, or
// summary-whisker points (e.g. Waterfall, Gantt, Ranged Dot, or Boxplot).
func IsRangeBar(s Spec) bool {
	if s.Type != ChartTypeBar || IsCategoricalCombo(s) {
		return false
	}
	for _, ser := range s.Data.Series {
		for _, p := range ser.Values {
			if p.Y0 != nil || p.Low != nil || p.Mid != nil || p.High != nil || p.StartSymbol != "" || p.EndSymbol != "" {
				return true
			}
		}
	}
	return false
}

// HasVolume reports whether the OHLC volume panel is enabled and has data.
func (s Spec) HasVolume() bool {
	if s.Type != ChartTypeOHLC || !s.Options.Volume {
		return false
	}
	for _, ser := range s.Data.Series {
		for _, p := range ser.OHLC {
			if p.V != nil {
				return true
			}
		}
	}
	return false
}
