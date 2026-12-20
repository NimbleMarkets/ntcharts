// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func toEChartsCombo(s spec.Spec) (*charts.Bar, error) {
	c, err := spec.ResolveCategoricalCombo(s)
	if err != nil {
		return nil, err
	}
	left, right := yAxisOpt(s.YAxis, "left"), yAxisOpt(*s.Y2Axis, "right")
	left.Min, left.Max = includeReferences(s, c.Labels, c.Min, c.Max)
	right.Min, right.Max = c.Min2, c.Max2
	left.AxisLabel, err = numericAxisLabel(s.YAxis.Format, spec.ComboSeriesColor(s, c.BarIndex))
	if err != nil {
		return nil, err
	}
	right.AxisLabel, err = numericAxisLabel(s.Y2Axis.Format, spec.ComboSeriesColor(s, c.LineIndex))
	if err != nil {
		return nil, err
	}
	left.AxisLabel = labelVisibility(left.AxisLabel, s.YAxis.ShowLabels)
	right.AxisLabel = labelVisibility(right.AxisLabel, s.Y2Axis.ShowLabels)
	bar := charts.NewBar()
	bar.SetGlobalOptions(titleOpt(s), initOpt(s), legendOpt(s), gridOpt(s), charts.WithYAxisOpts(left), charts.WithXAxisOpts(xAxisOpt(s.XAxis, spec.XAxisCategory)))
	bar.ExtendYAxis(right)
	bar.SetXAxis(c.Labels)
	bars := make([]opts.BarData, len(c.Labels))
	lines := make([]opts.LineData, len(c.Labels))
	for i := range c.Labels {
		// A typed nil pointer inside Value serializes as JSON null rather than
		// omitting the field, preserving the category slot on the web.
		bars[i] = opts.BarData{Value: c.Bars[i]}
		if s.Options.ShowValues && c.Bars[i] != nil {
			bars[i].Label = barLabel(s, *c.Bars[i])
		}
		lines[i] = opts.LineData{Value: c.Line[i]}
	}
	bar.AddSeries(s.Data.Series[c.BarIndex].Name, bars, charts.WithItemStyleOpts(opts.ItemStyle{Color: spec.ComboSeriesColor(s, c.BarIndex)}))
	line := charts.NewLine()
	line.SetXAxis(c.Labels)
	color := spec.ComboSeriesColor(s, c.LineIndex)
	line.AddSeries(s.Data.Series[c.LineIndex].Name, lines,
		charts.WithLineChartOpts(opts.LineChart{YAxisIndex: 1, ConnectNulls: opts.Bool(false), ShowSymbol: opts.Bool(true)}),
		charts.WithLineStyleOpts(opts.LineStyle{Color: color}), charts.WithItemStyleOpts(opts.ItemStyle{Color: color}))
	// ECharts' line series has a higher default z than bars. Add it last too.
	bar.Overlap(line)
	addReferences(&bar.RectChart, s, c.Labels)
	return bar, nil
}
