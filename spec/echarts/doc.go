// ntcharts - Copyright (c) 2026 Neomantra Corp.

// Package echarts renders a spec.Spec as an Apache ECharts web chart using
// go-echarts/v2.
//
// It is the web surface of the ntcharts spec package: the same Spec that
// spec.Build renders to a terminal model can be handed to ToECharts to obtain
// a go-echarts chart with a Render(io.Writer) method.
//
// This package lives in its own Go module,
// github.com/NimbleMarkets/ntcharts/spec/echarts/v2, so that the go-echarts
// dependency is only pulled in by programs that render to the web. Terminal
// consumers of github.com/NimbleMarkets/ntcharts/v2/spec are unaffected.
//
// ToECharts supports bar, heatmap, time series, OHLC, line and scatter charts.
// Time series support independent numeric tick formats on YAxis and Y2Axis.
// For example, use currency for prices on the left and SI for volume on the right.
// For floating bars, set DataPoint.Y0 and Y to the start and end. Use
// horizontal orientation for a Gantt chart, StartSymbol and EndSymbol for
// ranged dots, or Low, Mid and High for box plots. Render the returned
// *charts.Bar to include the custom series drawing function. Calendar
// schedules use Unix milliseconds and YAxis.Format.Kind set to "time".
// Options.ShowValues labels individual bars, net stack totals and range
// endpoints. On Cartesian charts other than heatmaps, use Spec.References
// for axis rules and category targets and Options.ZeroLine for a baseline.
// These annotations add an unnamed scatter series on the primary axes.
// Heatmaps accept a row-major matrix or sparse cells. Set HeatData.Breaks
// for discrete color classes or omit it for a continuous gradient.
// For line and scatter charts, use spec.XAxisCategory for ordered slots
// or leave the X axis type empty for numeric coordinates. Missing category
// slots break lines, and scatter series can repeat a category.
package echarts
