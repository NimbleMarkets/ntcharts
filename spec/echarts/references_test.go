// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestReferenceAxesAndTargets(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20,
		Options: spec.Options{Orientation: spec.OrientationHorizontal, ZeroLine: true},
		Data:    spec.Data{Series: []spec.Series{{Name: "Actual", Values: []spec.DataPoint{{X: "A", Y: 4}, {X: "B", Y: -3}}}}},
		References: []spec.Reference{
			{Value: 10, Label: "Budget", Color: "#123456"},
			{Axis: "x", Category: "A"},
			{Category: "B", Value: 7, Label: "Go'al __f__"},
			{Category: "unknown", Value: 100},
		}}
	before, _ := json.Marshal(s)
	v, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	bar := v.(*charts.Bar)
	var html bytes.Buffer
	if err := bar.Render(&html); err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(s)
	if !bytes.Equal(before, after) {
		t.Fatal("mutated reference spec")
	}
	if len(bar.MultiSeries) != 2 {
		t.Fatal("expected a separate overlay")
	}
	overlay := bar.MultiSeries[1]
	if overlay.Name != "" || overlay.Type != "scatter" || len(overlay.MarkLines.Data) != 3 || len(overlay.MarkPoints.Data) != 1 {
		t.Fatal("wrong reference overlay")
	}
	for _, want := range []string{`"xAxis":10`, `"yAxis":0`, `"xAxis":0`, `"coord":[7,1]`, `"symbolSize":[3,20]`, `"color":"#123456"`, `Go%27al%20%5F%5Ff%5F%5F`, `"data":[[10,null],[7,null]]`} {
		if !strings.Contains(html.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestReferenceBounds(t *testing.T) {
	s := categoricalCombo()
	s.Options.ShowValues = true
	s.References = []spec.Reference{{Value: 60}, {Value: 90, Category: "unknown"}}
	v, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	bar := v.(*charts.Bar)
	if bar.YAxisList[0].Max != 60.0 || bar.YAxisList[1].Max != 0.8 {
		t.Fatal("reference should widen primary axis only")
	}
	bars := bar.MultiSeries[0].Data.([]opts.BarData)
	if bars[0].Label == nil || bars[2].Label != nil {
		t.Fatal("only present combo bars should be labelled")
	}
	s = spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20, YAxis: spec.YAxis{Min: f64(1)},
		Data:       spec.Data{Series: []spec.Series{{Name: "Span", Values: []spec.DataPoint{{X: "A", Y0: f64(4), Y: 8}}}}},
		References: []spec.Reference{{Value: -1}, {Category: "A", Value: 12}}}
	b, html := renderRange(t, s)
	if b.YAxisList[0].Min != 1.0 || b.YAxisList[0].Max != nil || !strings.Contains(html, `"coord":[0,12]`) || !strings.Contains(html, `[null,12]`) {
		t.Fatal("range must include target and retain explicit minimum")
	}
}

func TestZeroLine(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeLine, Width: 60, Height: 20, Options: spec.Options{ZeroLine: true},
		Y2Axis: &spec.YAxis{}, Data: spec.Data{Series: []spec.Series{
			{Name: "right", YAxis: spec.YAxisRight, Values: []spec.DataPoint{{Y: -5}}},
			{Name: "primary", Values: []spec.DataPoint{{Y: 1}, {Y: 3}}},
		}}}
	check := func(want int) {
		t.Helper()
		v, err := echarts.ToECharts(s)
		if err != nil {
			t.Fatal(err)
		}
		series := v.(*charts.Line).MultiSeries
		if want == 0 && len(series) == 2 {
			return
		}
		if len(series) != 3 || series[2].YAxisIndex != 0 || len(series[2].MarkLines.Data) != want {
			t.Fatalf("expected %d primary reference lines", want)
		}
	}
	check(0)
	s.YAxis.Min = f64(-1)
	check(1)
	s.References = []spec.Reference{{Value: 0, Label: "Baseline"}}
	check(1)
	s.YAxis = spec.YAxis{Scale: spec.ScaleLog}
	check(0)
	s.References = []spec.Reference{{Axis: "x", Value: 4}, {Value: 8}}
	check(2)
}

func TestBarLabels(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20,
		Options: spec.Options{ShowValues: true, Stacked: true},
		YAxis:   spec.YAxis{Format: spec.Format{Kind: "currency"}},
		Data: spec.Data{Series: []spec.Series{
			{Name: "A", Values: []spec.DataPoint{{Y: 7}, {Y: 4}, {Y: 2}, {Y: 0}}},
			{Name: "B", Values: []spec.DataPoint{{Y: -3}, {Y: -8}, {Y: 3}}},
		}}}
	check := func() ([]opts.BarData, []opts.BarData) {
		t.Helper()
		v, err := echarts.ToECharts(s)
		if err != nil {
			t.Fatal(err)
		}
		m := v.(*charts.Bar).MultiSeries
		return m[0].Data.([]opts.BarData), m[1].Data.([]opts.BarData)
	}
	a, b := check()
	if b[0].Label != nil || a[1].Label != nil || a[2].Label != nil {
		t.Fatal("duplicate totals")
	}
	for _, tc := range []struct {
		label     *opts.Label
		pos, text string
	}{
		{a[0].Label, "top", "%244.00"}, {b[1].Label, "bottom", "%24-4.00"}, {b[2].Label, "top", "%245.00"}, {a[3].Label, "top", "%240.00"},
	} {
		if tc.label == nil || tc.label.Position != tc.pos || !strings.Contains(string(tc.label.Formatter), tc.text) {
			t.Errorf("wanted %s at %s, got %+v", tc.text, tc.pos, tc.label)
		}
	}
	s.Options.Stacked = false
	s.Options.Orientation = spec.OrientationHorizontal
	s.YAxis.Reverse = true
	a, b = check()
	if a[0].Label.Position != "left" || b[0].Label.Position != "right" {
		t.Fatal("wrong reversed label placement")
	}
}

func TestTimeReferences(t *testing.T) {
	const event = 1767312000000.0 // 2026-01-02 UTC
	s := spec.Spec{Type: spec.ChartTypeTimeSeries, Width: 60, Height: 20,
		References: []spec.Reference{{Axis: "x", Value: event, Label: "Event"}},
		Data:       spec.Data{Series: []spec.Series{{Name: "Price", Values: []spec.DataPoint{{X: "2026-01-01", Y: 1}, {X: "2026-01-02", Y: 3}}}}}}
	v, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	overlay := v.(*charts.Line).MultiSeries[1]
	if overlay.MarkLines.Data[0].(map[string]any)["xAxis"] != event {
		t.Fatal("expected millisecond timestamp")
	}
	s.Type = spec.ChartTypeOHLC
	s.Options.Volume = true
	s.Data.Series[0] = spec.Series{Name: "Price", OHLC: []spec.OHLCPoint{
		{T: "2026-01-01", O: 1, H: 3, L: 1, C: 2, V: f64(10)},
		{T: "2026-01-02", O: 2, H: 4, L: 2, C: 3, V: f64(20)},
	}}
	v, err = echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	series := v.(*charts.Kline).MultiSeries
	if len(series) != 3 || series[1].Name != "Volume" || series[2].YAxisIndex != 0 || series[2].MarkLines.Data[0].(map[string]any)["xAxis"] != 1 {
		t.Fatal("expected event on the second candle of the price panel")
	}
}

func TestSpacerAndCompactBarLabels(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20, Options: spec.Options{ShowValues: true},
		XAxis: spec.XAxis{Labels: []string{"", "A", "", "B", "C"}, TickLabels: []string{"gap", "", "", "", ""}},
		Data: spec.Data{Series: []spec.Series{
			{Name: "A", Values: []spec.DataPoint{{}, {}, {Y: 2}, {Y: .1}, {Y: 1800}}},
			{Name: "B", Values: []spec.DataPoint{{}, {}, {Y: -2}, {Y: .2}, {}}},
		}}}
	for _, stacked := range []bool{false, true} {
		s.Options.Stacked = stacked
		v, err := echarts.ToECharts(s)
		if err != nil {
			t.Fatal(err)
		}
		series := v.(*charts.Bar).MultiSeries
		a, b := series[0].Data.([]opts.BarData), series[1].Data.([]opts.BarData)
		if a[0].Label != nil || b[0].Label != nil {
			t.Fatal("unnamed all-zero spacer labelled")
		}
		if a[1].Label == nil && b[1].Label == nil {
			t.Fatal("named zero bar hidden by empty tick")
		}
		if a[2].Label == nil || !strings.Contains(string(a[4].Label.Formatter), "1.8k") {
			t.Fatal("missing cancellation or compact label")
		}
		if stacked && !strings.Contains(string(b[3].Label.Formatter), "'0.3'") {
			t.Fatalf("unexpected sum: %s", b[3].Label.Formatter)
		}
	}
}
