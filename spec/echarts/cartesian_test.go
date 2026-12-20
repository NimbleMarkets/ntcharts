// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts_test

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// Render before checking the axes: go-echarts copies X data during Validate.
func renderCartesian(t *testing.T, s spec.Spec) *charts.RectChart {
	t.Helper()
	before, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Build(s); err != nil {
		t.Fatalf("terminal: %v", err)
	}
	model, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	var chart *charts.RectChart
	if s.Type == spec.ChartTypeLine {
		line := model.(*charts.Line)
		chart = &line.RectChart
		err = line.Render(&out)
	} else {
		scatter := model.(*charts.Scatter)
		chart = &scatter.RectChart
		err = scatter.Render(&out)
	}
	if err != nil || out.Len() == 0 {
		t.Fatalf("render: %v", err)
	}
	after, _ := json.Marshal(s)
	if !bytes.Equal(before, after) {
		t.Fatal("render mutated spec")
	}
	return chart
}

func TestNumericLineAndScatter(t *testing.T) {
	for _, kind := range []spec.ChartType{spec.ChartTypeLine, spec.ChartTypeScatter} {
		t.Run(string(kind), func(t *testing.T) {
			s := spec.Spec{Type: kind, Width: 60, Height: 18,
				XAxis:  spec.XAxis{Min: f64(1), Max: f64(20), Reverse: true, Title: "Distance"},
				YAxis:  spec.YAxis{Format: spec.Format{Kind: "currency", Currency: "£"}, ShowLabels: opts.Bool(false)},
				Y2Axis: &spec.YAxis{Title: "Count", Scale: spec.ScaleLog, Min: f64(1), Max: f64(100)},
				Data: spec.Data{XAxisData: []any{int64(15), 8}, Series: []spec.Series{
					{Name: "cost", Color: "#225599", Values: []spec.DataPoint{{Y: 2}, {X: float32(4.5), Y: 3}, {Y: 0}}},
					{Name: "items", YAxis: spec.YAxisRight, Values: []spec.DataPoint{{Y: 10}, {Y: 50}}},
				}},
			}
			c := renderCartesian(t, s)
			x, y, right := c.XAxisList[0], c.YAxisList[0], c.YAxisList[1]
			if x.Type != "value" || x.Min != 1.0 || x.Max != 20.0 || x.Inverse == nil || !*x.Inverse || x.Name != "Distance" {
				t.Fatalf("numeric X: %+v", x)
			}
			if y.AxisLabel == nil || *y.AxisLabel.Show || !strings.Contains(string(y.AxisLabel.Formatter), "%C2%A3") {
				t.Fatalf("label: %+v", y.AxisLabel)
			}
			if right.Type != "log" || right.Position != "right" || right.Min != 1.0 || right.Max != 100.0 || c.MultiSeries[1].YAxisIndex != 1 {
				t.Fatalf("right axis: %+v", right)
			}
			series := c.MultiSeries[0]
			if series.ItemStyle.Color != "#225599" || kind == spec.ChartTypeLine && series.LineStyle.Color != "#225599" {
				t.Fatal("series color lost")
			}
			got, err := json.Marshal(series.Data)
			if err != nil || string(got) != `[{"value":[15,2]},{"value":[4.5,3]},{"value":[2,0]}]` {
				t.Fatalf("shared, explicit and positional X: %s (%v)", got, err)
			}
		})
	}
}

func TestCategoricalLineGaps(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeLine, Width: 60, Height: 18,
		XAxis: spec.XAxis{Type: spec.XAxisCategory, Labels: []string{"B", "A", "C", "D"}, TickLabels: []string{"first", "", "third"}, Reverse: true},
		Data:  spec.Data{Series: []spec.Series{{Name: "counts", Values: []spec.DataPoint{{X: "C", Y: 5}, {X: "B", Y: 0}}}}},
	}
	c := renderCartesian(t, s)
	x, ser := c.XAxisList[0], c.MultiSeries[0]
	if !reflect.DeepEqual(x.Data, s.XAxis.Labels) || x.Inverse == nil || !*x.Inverse || x.AxisLabel == nil || x.AxisLabel.Formatter == "" {
		t.Fatalf("categories: %+v", x)
	}
	data, err := json.Marshal(ser.Data)
	if err != nil || string(data) != `[{"value":0},{"value":null},{"value":5},{"value":null}]` || *ser.ConnectNulls || !*ser.ShowSymbol {
		t.Fatalf("isolated points: %s (%v)", data, err)
	}
}

func TestCategoricalScatterRepeatedObservations(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeScatter, Width: 60, Height: 18, XAxis: spec.XAxis{Type: spec.XAxisCategory},
		Data: spec.Data{Series: []spec.Series{
			{Name: "a", Values: []spec.DataPoint{{X: "B", Y: 2}, {X: "A", Y: 3}, {X: "B", Y: 7}}},
			{Name: "b", Values: []spec.DataPoint{{X: "C", Y: 5}}},
		}}}
	c := renderCartesian(t, s)
	if !reflect.DeepEqual(c.XAxisList[0].Data, []string{"B", "A", "C"}) {
		t.Fatal("lost first appearance order")
	}
	data, _ := json.Marshal(c.MultiSeries[0].Data)
	if string(data) != `[{"value":[0,2]},{"value":[1,3]},{"value":[0,7]}]` {
		t.Fatalf("scatter: %s", data)
	}
	s.Data.XAxisData = []any{"C", "A", "B"}
	s.Data.Series[0].Values[0].X = nil
	c = renderCartesian(t, s)
	if !reflect.DeepEqual(c.XAxisList[0].Data, []string{"C", "A", "B"}) {
		t.Fatal("lost shared category order")
	}
}

func TestCartesianErrors(t *testing.T) {
	for name, edit := range map[string]func(*spec.Spec){
		"unknown category":       func(s *spec.Spec) { s.Data.Series[0].Values[0].X = "Z" },
		"duplicate label":        func(s *spec.Spec) { s.XAxis.Labels = []string{"A", "A"} },
		"duplicate line point":   func(s *spec.Spec) { s.Data.Series[0].Values[1].X = "A" },
		"extra positional point": func(s *spec.Spec) { s.XAxis.Labels = []string{"A"} },
		"numeric category":       func(s *spec.Spec) { s.Data.Series[0].Values[1].X = 1 },
		"log category":           func(s *spec.Spec) { s.XAxis.Scale = spec.ScaleLog },
		"nonfinite":              func(s *spec.Spec) { s.Data.Series[0].Values[0].Y = math.NaN() },
		"log zero index":         func(s *spec.Spec) { s.XAxis = spec.XAxis{Scale: spec.ScaleLog} },
		"inverted pins":          func(s *spec.Spec) { s.XAxis = spec.XAxis{Min: f64(3), Max: f64(1)} },
		"reversed log":           func(s *spec.Spec) { s.YAxis = spec.YAxis{Scale: spec.ScaleLog, Reverse: true} },
		"log right zero": func(s *spec.Spec) {
			s.Y2Axis = &spec.YAxis{Scale: spec.ScaleLog}
			s.Data.Series[0].YAxis = spec.YAxisRight
			s.Data.Series[0].Values[0].Y = 0
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := spec.Spec{Type: spec.ChartTypeLine, Width: 60, Height: 18, XAxis: spec.XAxis{Type: spec.XAxisCategory, Labels: []string{"A", "B"}}, Data: spec.Data{Series: []spec.Series{{Name: "s", Values: []spec.DataPoint{{Y: 1}, {Y: 2}}}}}}
			edit(&s)
			if _, err := spec.Build(s); err == nil {
				t.Error("terminal accepted invalid spec")
			}
			if _, err := echarts.ToECharts(s); err == nil {
				t.Error("web accepted invalid spec")
			}
		})
	}
}
