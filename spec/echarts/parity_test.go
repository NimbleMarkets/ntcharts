// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts_test

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestBarOrientationAndStacking(t *testing.T) {
	for _, tc := range []struct {
		name, orientation string
		stacked           bool
	}{
		{"default", "", false}, {"stacked", spec.OrientationVertical, true},
		{"horizontal", spec.OrientationHorizontal, false}, {"horizontal stack", spec.OrientationHorizontal, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20,
				Options: spec.Options{Orientation: tc.orientation, Stacked: tc.stacked, ShowLegend: true, LegendPosition: spec.LegendBottom},
				XAxis:   spec.XAxis{Title: "Quarter", ShowLabels: opts.Bool(false)},
				YAxis:   spec.YAxis{Title: "Amount", Min: f64(-5), Max: f64(10), Show: opts.Bool(false)},
				Data: spec.Data{Series: []spec.Series{
					{Name: "a", Values: []spec.DataPoint{{X: "Q1", Y: 2}, {X: "Q2", Y: -3}}},
					{Name: "b", Values: []spec.DataPoint{{Y: 3}, {Y: -1}}},
				}}}
			before, _ := json.Marshal(s)
			v, err := echarts.ToECharts(s)
			if err != nil {
				t.Fatal(err)
			}
			bar := v.(*charts.Bar)
			var out bytes.Buffer
			if err := bar.Render(&out); err != nil {
				t.Fatal(err)
			}
			x, y := bar.XAxisList[0], bar.YAxisList[0]
			if tc.orientation == spec.OrientationHorizontal {
				if x.Type != "value" || x.Name != "Amount" || x.Min != -5.0 || x.Max != 10.0 || x.Data != nil || x.Show == nil || *x.Show {
					t.Fatalf("value axis: %+v", x)
				}
				if y.Type != "category" || y.Name != "Quarter" || y.Inverse == nil || !*y.Inverse || !slices.Equal(y.Data.([]string), []string{"Q1", "Q2"}) || *y.AxisLabel.Show {
					t.Fatalf("categories: %+v", y)
				}
			} else {
				if y.Type != "value" || y.Name != "Amount" || y.Min != -5.0 || y.Max != 10.0 || y.Show == nil || *y.Show {
					t.Fatalf("value axis: %+v", y)
				}
				if x.Type != "category" || x.Name != "Quarter" || !slices.Equal(x.Data.([]string), []string{"Q1", "Q2"}) || *x.AxisLabel.Show {
					t.Fatalf("categories: %+v", x)
				}
			}
			if (bar.MultiSeries[0].Stack != "") != tc.stacked || bar.MultiSeries[0].Stack != bar.MultiSeries[1].Stack {
				t.Fatalf("wrong stacking: %s", out.String())
			}
			if bar.Legend.Bottom != "0" || !*bar.Legend.Show {
				t.Fatal("missing bottom legend")
			}
			after, _ := json.Marshal(s)
			if !bytes.Equal(before, after) {
				t.Fatal("render mutated spec")
			}
		})
	}
}

func TestCategoryTicksKeepNames(t *testing.T) {
	horizontal := spec.Spec{
		Type: spec.ChartTypeBar, Width: 60, Height: 20,
		XAxis:   spec.XAxis{Labels: []string{"B", "A", "C"}},
		Options: spec.Options{Orientation: spec.OrientationHorizontal},
		Data:    spec.Data{Series: []spec.Series{{Name: "n", Values: []spec.DataPoint{{Y: 2}, {Y: 3}, {Y: 4}}}}},
	}
	for _, s := range []spec.Spec{categoricalCombo(), horizontal} {
		s.XAxis.TickLabels = []string{"one + two", "</script>'__f__"}
		v, err := echarts.ToECharts(s)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := v.(*charts.Bar).Render(&out); err != nil {
			t.Fatal(err)
		}
		html := out.String()
		for _, want := range []string{`"data":["B","A","C"]`, "one%20%2B%20two", "%27%5F%5Ff%5F%5F", "labels[i]||''"} {
			if !strings.Contains(html, want) {
				t.Errorf("missing %q in %s", want, html)
			}
		}
	}
}

func TestTimeSeriesAxisVisibilityAndReversal(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeTimeSeries, Width: 60, Height: 20,
		XAxis:   spec.XAxis{Title: "Date", Format: spec.Format{Kind: "time", Layout: "2006-01"}, ShowLabels: opts.Bool(false)},
		YAxis:   spec.YAxis{Reverse: true, ShowLabels: opts.Bool(false)},
		Y2Axis:  &spec.YAxis{Show: opts.Bool(false)},
		Options: spec.Options{ShowLegend: true, LegendPosition: spec.LegendNone},
		Data: spec.Data{XAxisData: []any{"2026-01-01"}, Series: []spec.Series{
			{Name: "Rank", Values: []spec.DataPoint{{Y: 1}}},
			{Name: "Count", YAxis: spec.YAxisRight, Values: []spec.DataPoint{{Y: 40}}},
		}}}
	v, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	line := v.(*charts.Line)
	if line.JSON()["useUTC"] != true {
		t.Fatal("expected UTC time-series axis")
	}
	x, y, right := line.XAxisList[0], line.YAxisList[0], line.YAxisList[1]
	if x.Name != "Date" || *x.AxisLabel.Show || x.AxisLabel.Formatter != "{yyyy}-{MM}" {
		t.Fatalf("time axis: %+v", x)
	}
	if !*y.Inverse || *y.AxisLabel.Show || *right.Show || right.Inverse != nil || *line.Legend.Show {
		t.Fatal("axis or legend flags lost")
	}
}

func TestTimeSeriesValueFormats(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeTimeSeries, Width: 80, Height: 24,
		YAxis:  spec.YAxis{Format: spec.Format{Kind: "currency", Currency: "£"}, Min: f64(100), Max: f64(200)},
		Y2Axis: &spec.YAxis{Format: spec.Format{Kind: "si"}, ShowLabels: opts.Bool(false)},
		Data: spec.Data{XAxisData: []any{"2026-01-01"}, Series: []spec.Series{
			{Name: "Price", Values: []spec.DataPoint{{Y: 125.5}}},
			{Name: "Volume", Type: "bar", YAxis: spec.YAxisRight, Values: []spec.DataPoint{{Y: 1500000}}},
		}}}
	v, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	line := v.(*charts.Line)
	left, right := line.YAxisList[0], line.YAxisList[1]
	if left.Min != 100.0 || left.Max != 200.0 || !strings.Contains(string(left.AxisLabel.Formatter), "%C2%A3") || !strings.Contains(string(left.AxisLabel.Formatter), "toFixed(2)") {
		t.Fatalf("currency axis: %+v", left)
	}
	if right.Position != "right" || *right.AxisLabel.Show || !strings.Contains(string(right.AxisLabel.Formatter), "1e6,'M'") || line.MultiSeries[1].YAxisIndex != 1 {
		t.Fatalf("volume axis: %+v", right)
	}
	var html bytes.Buffer
	if err := line.Render(&html); err != nil {
		t.Fatal(err)
	}
	if strings.Count(html.String(), `"formatter":function(v)`) != 2 {
		t.Fatal("expected two executable formatters")
	}
}

func TestTimeSeriesValueFormatPrecision(t *testing.T) {
	precision := 3
	s := spec.Spec{Type: spec.ChartTypeTimeSeries, Width: 80, Height: 24,
		Data: spec.Data{Series: []spec.Series{{Name: "Ratio", Values: []spec.DataPoint{{X: "2026-01-01", Y: 0.123}}}}}}
	for kind, want := range map[string]string{"percent": "(v*100).toFixed(3)", "number": "(v).toFixed(3)"} {
		s.YAxis.Format = spec.Format{Kind: kind, Precision: &precision}
		v, err := echarts.ToECharts(s)
		if err != nil {
			t.Fatal(err)
		}
		label := v.(*charts.Line).YAxisList[0].AxisLabel
		if !strings.Contains(string(label.Formatter), want) {
			t.Errorf("%s: got %s", kind, label.Formatter)
		}
	}
	s.YAxis.Format = spec.Format{Kind: "time"}
	if _, err := echarts.ToECharts(s); err == nil || !strings.Contains(err.Error(), "y_axis") {
		t.Fatalf("time format: %v", err)
	}
	precision = 101
	s.YAxis.Format = spec.Format{}
	s.Y2Axis = &spec.YAxis{Format: spec.Format{Kind: "number", Precision: &precision}}
	if _, err := echarts.ToECharts(s); err == nil || !strings.Contains(err.Error(), "y2_axis") {
		t.Fatalf("precision: %v", err)
	}
}
