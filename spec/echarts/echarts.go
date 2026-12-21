// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/types"
)

// ToECharts converts a Spec into a go-echarts/v2 chart renderer.
//
// The concrete return type depends on Spec.Type:
//
//   - spec.ChartTypeBar         -> *charts.Bar
//   - spec.ChartTypeHeatmap     -> *charts.HeatMap
//   - spec.ChartTypeLine        -> *charts.Line (numeric or categorical X)
//   - spec.ChartTypeScatter     -> *charts.Scatter (numeric or categorical X)
//   - spec.ChartTypeOHLC        -> *charts.Kline (optional volume grid)
//   - spec.ChartTypeTimeSeries  -> *charts.Line (with "time" type X axis)
//
// Callers can render the result with its Render(io.Writer) method, embed it
// in an *echarts.Page, or type-assert it for finer control.
//
// ToECharts does not mutate s.
func ToECharts(s spec.Spec) (any, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if s.Type == spec.ChartTypeHeatmap {
		return toEChartsHeatmap(s)
	}
	if spec.IsCategoricalCombo(s) {
		return toEChartsCombo(s)
	}
	for i, ser := range s.Data.Series {
		// Preserve the adapter's existing time-series bar overlay support.
		if ser.Type != "" && ser.Type != string(s.Type) && !(s.Type == spec.ChartTypeTimeSeries && (ser.Type == "bar" || ser.Type == "line")) {
			return nil, fmt.Errorf("echarts: series[%d] type %q is unsupported in %q charts", i, ser.Type, s.Type)
		}
	}
	if s.Type == spec.ChartTypeBar && s.Y2Axis != nil {
		return nil, fmt.Errorf("echarts: bar y2_axis requires a categorical combo")
	}
	switch s.Type {
	case spec.ChartTypeBar:
		return toEChartsBar(s)
	case spec.ChartTypeTimeSeries:
		return toEChartsTimeSeries(s)
	case spec.ChartTypeOHLC:
		return toEChartsOHLC(s)
	case spec.ChartTypeLine, spec.ChartTypeScatter:
		return toEChartsCartesian(s)
	case spec.ChartTypeStreamline,
		spec.ChartTypeSparkline,
		spec.ChartTypeCanvas:
		return nil, fmt.Errorf("echarts: ToECharts for chart type %q is not yet implemented", s.Type)
	default:
		return nil, fmt.Errorf("echarts: unknown chart type %q", s.Type)
	}
}

// toEChartsBar produces a go-echarts Bar chart that mirrors the Spec.
func toEChartsBar(s spec.Spec) (*charts.Bar, error) {
	if spec.IsRangeBar(s) {
		return toEChartsRangeBar(s)
	}
	labels := s.XAxis.Labels
	if len(labels) == 0 {
		labels = spec.DeriveBarLabels(s.Data)
	}
	bar := newBarChart(s, labels, yAxisOpt(s.YAxis, ""))
	var seriesOpts []charts.SeriesOpts
	var totals map[[2]int]*opts.Label
	var spacers []bool
	if s.Options.ShowValues {
		spacers = barSpacers(s, labels)
	}
	if s.Options.Stacked && s.Options.ShowValues {
		totals = stackLabels(s)
	}
	if s.Options.Stacked {
		seriesOpts = append(seriesOpts, charts.WithBarChartOpts(opts.BarChart{Stack: "total"}))
	}
	for i, ser := range s.Data.Series {
		items := make([]opts.BarData, 0, len(ser.Values))
		for j, p := range ser.Values {
			item := opts.BarData{Value: p.Y}
			if s.Options.ShowValues && (j >= len(spacers) || !spacers[j]) {
				if totals != nil {
					item.Label = totals[[2]int{i, j}]
				} else {
					item.Label = barLabel(s, p.Y)
				}
			}
			if ser.Color != "" {
				item.ItemStyle = &opts.ItemStyle{Color: ser.Color}
			}
			items = append(items, item)
		}
		bar.AddSeries(ser.Name, items, seriesOpts...)
	}

	addReferences(&bar.RectChart, s, labels)
	return bar, nil
}

// ECharts defaults to local time. Set the top-level option so calendar ticks
// use the same UTC boundaries as spec.FormatValue and the terminal renderer.
type utcTimeAxis struct {
	charts.BaseConfigurationVisitor
}

func (utcTimeAxis) Visit(chart map[string]any) { chart["useUTC"] = true }

// newBarChart shares category order, axis orientation and styling between
// ordinary bars and custom range marks.
func newBarChart(s spec.Spec, labels []string, value opts.YAxis) *charts.Bar {
	bar := charts.NewBar()
	horizontal := s.Options.Orientation == spec.OrientationHorizontal
	kind := s.XAxis.Type
	if horizontal || kind == "" {
		kind = spec.XAxisCategory
	}
	if kind == spec.XAxisTime || value.Type == spec.XAxisTime {
		bar.Accept(utcTimeAxis{})
	}
	category := xAxisOpt(s.XAxis, kind)
	if s.XAxis.Reverse {
		category.Inverse = opts.Bool(true)
	}
	if horizontal {
		// XYReversal moves only the data during Validate. Move the axis
		// settings too, and put the first category at the top as in barchart.
		bar.XYReversal()
		bar.SetGlobalOptions(
			charts.WithXAxisOpts(opts.XAxis{
				Type: value.Type, Name: value.Name, Min: value.Min, Max: value.Max,
				Scale: value.Scale, Inverse: value.Inverse, Show: value.Show, AxisLabel: value.AxisLabel,
			}),
			charts.WithYAxisOpts(opts.YAxis{
				Type: category.Type, Name: category.Name, Data: labels,
				Inverse: opts.Bool(!s.XAxis.Reverse), Show: category.Show, AxisLabel: category.AxisLabel,
			}),
		)
	} else {
		category.Data = labels
		bar.SetGlobalOptions(charts.WithXAxisOpts(category), charts.WithYAxisOpts(value))
	}
	bar.SetGlobalOptions(titleOpt(s), initOpt(s), legendOpt(s), gridOpt(s), charts.WithColorsOpts(s.Theme.Palette))
	bar.SetXAxis(labels)

	return bar
}

// toEChartsTimeSeries produces a go-echarts Line chart configured with a
// "time" type X axis, so the browser renders the series using real calendar
// time rather than evenly-spaced categorical ticks.
//
// Implementation notes for extenders:
//
//  1. Every DataPoint is emitted as an []any of [time.Time, float64] which
//     go-echarts serialises as a two-element tuple understood by the ECharts
//     frontend when xAxis.type == "time".
//  2. Spec.XAxis.Format.Layout is translated by goLayoutToECharts from a Go
//     time layout (e.g. "2006-01") into an ECharts axis-label template
//     (e.g. "{yyyy}-{MM}") and surfaced via AxisLabel.Formatter. Layouts
//     that already look like ECharts templates (containing "{") pass
//     through verbatim; when nothing is translated, no formatter is set and
//     ECharts uses its own default time-axis labels.
//  3. Series Color is passed through via LineStyleOpts. Theme.Palette is
//     wired into the chart's Colors global option.
//  4. YAxis.Min / YAxis.Max pin the Y axis. YAxis.Title names the axis
//     and YAxis.Format controls numeric tick labels independently on each side.
//     Spec.Y2Axis adds a right-hand axis the same way, and series with
//     YAxis == spec.YAxisRight (lines or bars) are drawn against it. A bar
//     series without it shares the left axis.
func toEChartsTimeSeries(s spec.Spec) (*charts.Line, error) {
	left, err := formattedYAxis(s.YAxis, "")
	if err != nil {
		return nil, fmt.Errorf("y_axis: %w", err)
	}
	line := charts.NewLine()
	line.Accept(utcTimeAxis{})

	// A series on the right-hand axis (Series.YAxis == spec.YAxisRight) is
	// drawn against the extended axis (index 1) built from Spec.Y2Axis.
	// Bar series are overlaid on the Line chart as real bars, on whichever
	// axis their YAxis names.
	hasBar := false
	for _, ser := range s.Data.Series {
		if ser.Type == "bar" {
			hasBar = true
			break
		}
	}

	line.SetGlobalOptions(
		titleOpt(s),
		initOpt(s),
		legendOpt(s),
		gridOpt(s),
		charts.WithYAxisOpts(left),
		charts.WithColorsOpts(s.Theme.Palette),
		charts.WithXAxisOpts(xAxisOpt(s.XAxis, spec.XAxisTime)),
	)
	if s.Y2Axis != nil {
		right, err := formattedYAxis(*s.Y2Axis, "right")
		if err != nil {
			return nil, fmt.Errorf("y2_axis: %w", err)
		}
		line.ExtendYAxis(right)
	}

	// ECharts requires an X axis to be set on a Line chart before adding series;
	// for a time axis the values come from the series tuples, so an empty slice
	// is sufficient.
	line.SetXAxis([]any{})

	for _, ser := range s.Data.Series {
		if ser.Type == "bar" {
			continue // handled by the bar overlay below
		}
		items := make([]opts.LineData, 0, len(ser.Values))
		for i, p := range ser.Values {
			t, ok := spec.PointTime(spec.PointX(p, i, s.Data.XAxisData))
			if !ok {
				// Skip points that cannot be interpreted as time — a strict
				// renderer would error here; we prefer best-effort rendering.
				continue
			}
			items = append(items, opts.LineData{Value: []any{t.Format(time.RFC3339Nano), p.Y}})
		}
		seriesOpts := []charts.SeriesOpts{}
		if ser.YAxis == spec.YAxisRight {
			seriesOpts = append(seriesOpts, charts.WithLineChartOpts(opts.LineChart{YAxisIndex: 1}))
		}
		if ser.Color != "" {
			seriesOpts = append(seriesOpts,
				charts.WithLineStyleOpts(opts.LineStyle{Color: ser.Color}),
				charts.WithItemStyleOpts(opts.ItemStyle{Color: ser.Color}),
			)
		}
		line.AddSeries(ser.Name, items, seriesOpts...)
	}

	if hasBar {
		bar := charts.NewBar()
		bar.SetXAxis([]any{})
		for _, ser := range s.Data.Series {
			if ser.Type != "bar" {
				continue
			}
			items := make([]opts.BarData, 0, len(ser.Values))
			for i, p := range ser.Values {
				t, ok := spec.PointTime(spec.PointX(p, i, s.Data.XAxisData))
				if !ok {
					continue
				}
				items = append(items, opts.BarData{Value: []any{t.Format(time.RFC3339Nano), p.Y}})
			}
			seriesOpts := []charts.SeriesOpts{}
			if ser.YAxis == spec.YAxisRight {
				seriesOpts = append(seriesOpts, charts.WithBarChartOpts(opts.BarChart{YAxisIndex: 1}))
			}
			if ser.Color != "" {
				seriesOpts = append(seriesOpts, charts.WithItemStyleOpts(opts.ItemStyle{Color: ser.Color}))
			}
			bar.AddSeries(ser.Name, items, seriesOpts...)
		}
		line.Overlap(bar)
	}

	addReferences(&line.RectChart, s, nil)
	return line, nil
}

// titleOpt builds the ECharts title option from the Spec.
func titleOpt(s spec.Spec) charts.GlobalOpts {
	return charts.WithTitleOpts(opts.Title{
		Title:    s.Title,
		Subtitle: s.Subtitle,
	})
}

// initOpt configures the chart canvas (pixel dimensions, background).
func initOpt(s spec.Spec) charts.GlobalOpts {
	w, h := s.Width, s.Height
	// Terminal-sized specs are tiny for a web browser; scale up so they
	// render usefully by default while keeping the aspect ratio.
	if w < 200 {
		w *= 8
	}
	if h < 200 {
		h *= 16
	}
	return charts.WithInitializationOpts(opts.Initialization{
		Width:           fmt.Sprintf("%dpx", w),
		Height:          fmt.Sprintf("%dpx", h),
		BackgroundColor: s.Theme.Background,
	})
}

// legendOpt toggles the legend according to Options.ShowLegend.
func legendOpt(s spec.Spec) charts.GlobalOpts {
	legend := opts.Legend{Show: opts.Bool(s.Options.ShowLegend)}
	switch s.Options.LegendPosition {
	case spec.LegendNone:
		legend.Show = opts.Bool(false)
	case spec.LegendTop:
		legend.Top = "0"
	case spec.LegendBottom:
		legend.Bottom = "0"
	}
	return charts.WithLegendOpts(legend)
}

// gridOpt toggles the background grid according to Options.ShowGrid.
func gridOpt(s spec.Spec) charts.GlobalOpts {
	return charts.WithGridOpts(opts.Grid{Show: opts.Bool(s.Options.ShowGrid)})
}

// yAxisOpt describes one Y axis: its title as the ECharts axis name, Min /
// Max pins when they are non-nil, and its position ("" for the default
// left, "right" for a second axis).
func yAxisOpt(a spec.YAxis, position string) opts.YAxis {
	y := opts.YAxis{Type: spec.XAxisValue, Name: a.Title, Position: position, Show: a.Show, AxisLabel: labelVisibility(nil, a.ShowLabels)}
	if a.Reverse {
		y.Inverse = opts.Bool(true)
	}
	if a.Min != nil {
		y.Min = *a.Min
	}
	if a.Max != nil {
		y.Max = *a.Max
	}
	return y
}

// formattedYAxis applies numeric tick formatting independently of axis scale.
func formattedYAxis(a spec.YAxis, position string) (opts.YAxis, error) {
	axis := yAxisOpt(a, position)
	if !a.Format.IsZero() {
		label, err := numericAxisLabel(a.Format, "")
		if err != nil {
			return axis, err
		}
		axis.AxisLabel = labelVisibility(label, a.ShowLabels)
	}
	return axis, nil
}

// goLayoutReplacer best-effort-translates the common Go time-layout tokens
// into their ECharts axis-label template equivalents.
var goLayoutReplacer = strings.NewReplacer(
	"2006", "{yyyy}", "06", "{yy}",
	"January", "{MMMM}", "Jan", "{MMM}", "01", "{MM}",
	"Monday", "{eeee}", "Mon", "{ee}", "02", "{dd}", "_2", "{d}",
	"03", "{hh}", "PM", "{A}", "pm", "{a}",
	"15", "{HH}", "04", "{mm}", "05", "{ss}",
)

// goLayoutToECharts best-effort-translates a Go time layout into an ECharts
// axis-label template ({yyyy}-{MM} style). Layouts already containing "{"
// are assumed to be ECharts templates and pass through verbatim.
func goLayoutToECharts(layout string) string {
	if strings.Contains(layout, "{") {
		return layout
	}
	return goLayoutReplacer.Replace(layout)
}

// xAxisTimeLabelOpt builds the AxisLabel formatter for a time-type X axis
// from a Go time layout (or an already-ECharts-style template). When the
// layout is empty or nothing recognizable was translated, nil is returned so
// ECharts falls back to its own default time-axis labels instead of
// rendering the raw, untranslated layout string as literal text.
func xAxisTimeLabelOpt(layout string) *opts.AxisLabel {
	translated := goLayoutToECharts(layout)
	if translated == layout && !strings.Contains(translated, "{") {
		return nil
	}
	return &opts.AxisLabel{Show: opts.Bool(true), Formatter: types.FuncStr(translated)}
}

// labelVisibility keeps an existing time or numeric formatter intact.
func labelVisibility(label *opts.AxisLabel, show *bool) *opts.AxisLabel {
	if show == nil {
		return label
	}
	if label == nil {
		label = &opts.AxisLabel{}
	}
	label.Show = show
	return label
}

func xAxisOpt(a spec.XAxis, kind string) opts.XAxis {
	var label *opts.AxisLabel
	if kind == spec.XAxisTime {
		label = xAxisTimeLabelOpt(a.Format.Layout)
	} else if kind == spec.XAxisCategory && len(a.TickLabels) > 0 {
		// Keep category identity for tooltips. The formatter is embedded as raw
		// JavaScript by go-echarts. Encode quotes, spaces and the __f__ marker
		// that go-echarts strips, then decode the array once per chart.
		data, _ := json.Marshal(a.TickLabels)
		encoded := encodeJSString(string(data))
		const formatter = "(function(labels){return function(v,i){return labels[i]||'';};})"
		label = &opts.AxisLabel{Formatter: opts.FuncOpts(formatter + "(JSON.parse(decodeURIComponent('" + encoded + "')))")}
	}
	return opts.XAxis{Type: kind, Name: a.Title, Show: a.Show, AxisLabel: labelVisibility(label, a.ShowLabels)}
}

// Escape text embedded in single-quoted decodeURIComponent arguments.
// go-echarts removes __f__ even inside raw JavaScript string literals.
func encodeJSString(s string) string {
	return strings.NewReplacer("+", "%20", "_", "%5F").Replace(url.QueryEscape(s))
}

func numericAxisLabel(f spec.Format, color string) (*opts.AxisLabel, error) {
	label := &opts.AxisLabel{Show: opts.Bool(true), Color: color}
	if f.IsZero() {
		return label, nil
	}
	precision := -1
	if f.Precision != nil {
		precision = *f.Precision
	}
	if precision > 100 {
		return nil, fmt.Errorf("echarts: axis precision must be <= 100")
	}
	if f.Kind == "time" {
		return nil, fmt.Errorf("echarts: numeric axes do not support time formatting")
	}
	number := func(expr string, p int) string {
		if p < 0 {
			return "String(" + expr + ")"
		}
		return fmt.Sprintf("(%s).toFixed(%d)", expr, p)
	}
	expr := number("v", precision)
	switch f.Kind {
	case "percent":
		if precision < 0 {
			precision = 0
		}
		expr = number("v*100", precision) + "+'%'"
	case "currency":
		if precision < 0 {
			precision = 2
		}
		symbol := f.Currency
		if symbol == "" {
			symbol = "$"
		}
		expr = "decodeURIComponent('" + encodeJSString(symbol) + "')+" + number("v", precision)
	case "si":
		if precision < 0 {
			precision = 1
		}
		label.Formatter = opts.FuncOpts("function(v){var units=[[1e12,'T'],[1e9,'G'],[1e6,'M'],[1e3,'k']];for(var i=0;i<units.length;i++){if(Math.abs(v)>=units[i][0]){return " + number("v/units[i][0]", precision) + "+units[i][1];}}return " + number("v", precision) + ";}")
		return label, nil
	}
	label.Formatter = opts.FuncOpts("function(v){return " + expr + ";}")
	return label, nil
}
