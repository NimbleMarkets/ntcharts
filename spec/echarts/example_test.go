// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts_test

import (
	"fmt"
	"time"

	"github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
)

// ExampleToECharts shows rendering a bar chart Spec to the web. The same
// Spec renders to a terminal with spec.Build.
func ExampleToECharts() {
	s := spec.Spec{
		Type:   spec.ChartTypeBar,
		Title:  "Quarterly Revenue",
		Width:  60,
		Height: 20,
		XAxis: spec.XAxis{
			Type:   spec.XAxisCategory,
			Labels: []string{"Q1", "Q2", "Q3", "Q4"},
		},
		Data: spec.Data{Series: []spec.Series{
			{Name: "Online", Color: "#157e97", Values: []spec.DataPoint{{Y: 80}, {Y: 110}, {Y: 60}, {Y: 140}}},
			{Name: "Retail", Color: "#ec9142", Values: []spec.DataPoint{{Y: 40}, {Y: 70}, {Y: 35}, {Y: 70}}},
		}},
		Options: spec.Options{Stacked: true, Orientation: spec.OrientationHorizontal, ShowLegend: true, LegendPosition: spec.LegendBottom},
	}

	term, err := spec.Build(s)
	if err != nil {
		panic(err)
	}
	// Use term.(*barchart.Model).View() in a terminal app.
	fmt.Printf("terminal: %T\n", term)
	web, err := echarts.ToECharts(s)
	if err != nil {
		fmt.Println("echarts error:", err)
		return
	}
	_ = web.(*charts.Bar) // call Render(w) to produce HTML
	fmt.Printf("web: %T\n", web)
	// Output:
	// terminal: *barchart.Model
	// web: *charts.Bar
}

// ExampleToECharts_timeSeries shows a time-series Spec rendered as an
// ECharts line chart with a real "time" X axis.
func ExampleToECharts_timeSeries() {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := spec.Spec{
		Type:   spec.ChartTypeTimeSeries,
		Title:  "Daily Close",
		Width:  80,
		Height: 24,
		XAxis:  spec.XAxis{Type: spec.XAxisTime, Format: spec.Format{Kind: "time", Layout: "2006-01-02"}},
		YAxis:  spec.YAxis{Format: spec.Format{Kind: "currency"}},
		Data: spec.Data{
			Series: []spec.Series{{
				Name: "Close",
				Values: []spec.DataPoint{
					{X: start, Y: 100},
					{X: start.Add(24 * time.Hour), Y: 102.5},
					{X: start.Add(48 * time.Hour), Y: 101.25},
				},
			}},
		},
		Options: spec.Options{ShowLegend: true},
	}

	web, err := echarts.ToECharts(s)
	if err != nil {
		fmt.Println("echarts error:", err)
		return
	}
	fmt.Printf("web: %T\n", web)
	// Output: web: *charts.Line
}

// ExampleToECharts_categorical shows how the same observations make a
// line with a gap or a scatter chart with two points.
func ExampleToECharts_categorical() {
	s := spec.Spec{
		Width: 60, Height: 16,
		XAxis: spec.XAxis{Type: spec.XAxisCategory, Labels: []string{"Before", "Middle", "After"}},
		Data: spec.Data{Series: []spec.Series{{
			Name: "Score", Values: []spec.DataPoint{{X: "Before", Y: 10}, {X: "After", Y: 30}},
		}}},
	}
	for _, kind := range []spec.ChartType{spec.ChartTypeLine, spec.ChartTypeScatter} {
		s.Type = kind
		chart, err := echarts.ToECharts(s)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%T\n", chart)
	}
	// Output:
	// *charts.Line
	// *charts.Scatter
}

// ExampleToECharts_heatmap uses three classes: negative, zero to below
// ten, and ten or more. Row zero appears at the top on both surfaces.
func ExampleToECharts_heatmap() {
	s := spec.Spec{
		Type: spec.ChartTypeHeatmap, Width: 60, Height: 18,
		XAxis:   spec.XAxis{Labels: []string{"Mon", "Tue", "Wed"}},
		YAxis:   spec.YAxis{Labels: []string{"North", "South"}},
		Heat:    &spec.HeatData{Matrix: [][]float64{{-2, 0, 12}, {10, 5, -1}}, Breaks: []float64{0, 10}},
		Theme:   spec.Theme{Gradient: []string{"#2166ac", "#f7f7f7", "#b2182b"}},
		Options: spec.Options{ShowLegend: true},
	}
	chart, err := echarts.ToECharts(s)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%T\n", chart)
	// Output: *charts.HeatMap
}
