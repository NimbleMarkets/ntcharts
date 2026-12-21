// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
)

func ExampleToECharts_rangeBar() {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 640, Height: 320,
		Options: spec.Options{Orientation: spec.OrientationHorizontal},
		Data: spec.Data{Series: []spec.Series{{Name: "Schedule", Values: []spec.DataPoint{
			{X: "Design", Y0: new(1.0), Y: 4},
			{X: "Build", Y0: new(3.0), Y: 8},
		}}}},
	}
	chart, err := echarts.ToECharts(s)
	if err != nil {
		panic(err)
	}
	var html bytes.Buffer
	if err := chart.(*charts.Bar).Render(&html); err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(html.String(), `"type":"custom"`))
	// Output: true
}

func renderRange(t *testing.T, s spec.Spec) (*charts.Bar, string) {
	t.Helper()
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
	after, _ := json.Marshal(s)
	if !bytes.Equal(before, after) {
		t.Fatal("render mutated spec")
	}
	html := out.String()
	if strings.Count(html, `"renderItem":(function`) != len(s.Data.Series) || strings.Contains(html, "__f__") {
		t.Fatal("missing or quoted custom renderer")
	}
	return bar, html
}

func TestRangeBarWaterfall(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20,
		XAxis:   spec.XAxis{Labels: []string{"Open", "Costs", "Net"}},
		Options: spec.Options{ShowValues: true},
		Data: spec.Data{Series: []spec.Series{
			{Name: "Loss", Color: "#cc5566", Values: []spec.DataPoint{{X: "Costs", Y0: f64(155), Y: -20}}},
			{Name: "Total", Values: []spec.DataPoint{{Y: 155}, {X: "Net", Y: -20}}},
		}}}
	bar, html := renderRange(t, s)
	if y := bar.YAxisList[0]; y.Min != nil || y.Max != nil || y.Scale == nil || !*y.Scale {
		t.Fatal("expected automatic floating bounds")
	}
	for _, want := range []string{`"value":[1,155,-20,null,null,null,0,0,0,1,`, `"value":[2,0,-20,null,null,null,0,0,0,1,`, `"color":"#cc5566"`, `%22-20%22`, `"x":0,"y":[1,2,3,4,5,10,11]`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestHorizontalRangeBar(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20,
			Options: spec.Options{Orientation: spec.OrientationHorizontal},
			XAxis:   spec.XAxis{Reverse: reverse}, YAxis: spec.YAxis{Reverse: reverse},
			Data: spec.Data{XAxisData: []any{"Design", "Test"}, Series: []spec.Series{{Name: "Duration", Values: []spec.DataPoint{{Y0: f64(4), Y: 9}, {Y0: f64(8), Y: 7, StartSymbol: "○", EndSymbol: "•"}}}}}}
		bar, html := renderRange(t, s)
		x, y := bar.XAxisList[0], bar.YAxisList[0]
		if x.Min != nil || x.Max != nil || x.Scale == nil || !*x.Scale || (x.Inverse != nil && *x.Inverse) != reverse || y.Inverse == nil || *y.Inverse == reverse || !slices.Equal(y.Data.([]string), []string{"Design", "Test"}) {
			t.Fatalf("incorrect horizontal axes for reverse=%v", reverse)
		}
		if !strings.Contains(html, `"x":[1,2,3,4,5,10,11],"y":0`) || !strings.Contains(html, fmt.Sprintf("[1,8,7,null,null,null,%d,%d,0,1,", '○', '•')) {
			t.Fatal("missing horizontal encoding or endpoint symbols")
		}
	}
}

func TestRangeBarSummaryLanes(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20, Data: spec.Data{Series: []spec.Series{
		{Name: "A", Values: []spec.DataPoint{{Y0: f64(-2), Y: 3, Low: f64(-5), Mid: f64(0), High: f64(7)}, {Y0: f64(1), Y: 2}}},
		{Name: "B", Values: []spec.DataPoint{{Y0: f64(2), Y: 4}}},
	}}}
	bar, html := renderRange(t, s)
	if !slices.Equal(bar.XAxisList[0].Data.([]string), []string{"1", "2"}) || bar.YAxisList[0].Min != nil || bar.YAxisList[0].Max != nil {
		t.Fatal("missing positional categories or whisker bounds")
	}
	for _, want := range []string{"[0,-2,3,-5,0,7,0,0,0,2,-5.6,7.6]", "[0,2,4,null,null,null,0,0,1,2,null,null]", "[1,1,2,null,null,null,0,0,0,1,null,null]"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestRangeBarErrors(t *testing.T) {
	for name, edit := range map[string]func(*spec.Spec){
		"log":       func(s *spec.Spec) { s.YAxis.Scale = spec.ScaleLog },
		"dual":      func(s *spec.Spec) { s.Y2Axis = &spec.YAxis{} },
		"bounds":    func(s *spec.Spec) { s.YAxis.Min, s.YAxis.Max = f64(3), f64(3) },
		"unknown":   func(s *spec.Spec) { s.Data.Series[0].Values[0].X = "B" },
		"numeric":   func(s *spec.Spec) { s.Data.Series[0].Values[0].X = 1 },
		"overflow":  func(s *spec.Spec) { s.Data.Series[0].Values = append(s.Data.Series[0].Values, spec.DataPoint{Y: 2}) },
		"nonfinite": func(s *spec.Spec) { s.Data.Series[0].Values[0].Y = math.NaN() },
	} {
		t.Run(name, func(t *testing.T) {
			s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20, XAxis: spec.XAxis{Labels: []string{"A"}}, Data: spec.Data{Series: []spec.Series{{Name: "S", Values: []spec.DataPoint{{Y0: f64(1), Y: 4}}}}}}
			edit(&s)
			if _, err := echarts.ToECharts(s); err == nil {
				t.Fatal("invalid range accepted")
			}
		})
	}
}

func TestRangeBarPinnedBoundsAndFormattedLabel(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 60, Height: 20,
		YAxis:   spec.YAxis{Min: f64(2), Max: f64(10), Format: spec.Format{Kind: "currency", Currency: "£'__f__"}},
		Options: spec.Options{ShowValues: true},
		Data: spec.Data{Series: []spec.Series{{Name: "Price", Values: []spec.DataPoint{
			{X: "A", Low: f64(1), Y0: f64(3), Y: 9, High: f64(12)},
		}}}},
	}
	bar, html := renderRange(t, s)
	if y := bar.YAxisList[0]; y.Min != 2.0 || y.Max != 10.0 {
		t.Fatalf("whiskers overrode pins: %v..%v", y.Min, y.Max)
	}
	if !strings.Contains(html, "%C2%A3%27%5F%5Ff%5F%5F9.00") {
		t.Fatal("missing escaped currency label")
	}
}

func TestTemporalGantt(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 64, Height: 20,
		Options: spec.Options{Orientation: spec.OrientationHorizontal, ShowValues: true},
		YAxis:   spec.YAxis{Format: spec.Format{Kind: "time", Layout: "Jan 02"}, Min: f64(1767571200000)},
		Data:    spec.Data{Series: []spec.Series{{Name: "Plan", Values: []spec.DataPoint{{X: "Design", Y0: f64(1768780800000), Y: 1771200000000}}}}}}
	bar, html := renderRange(t, s)
	if bar.JSON()["useUTC"] != true || !strings.Contains(html, `"useUTC":true`) {
		t.Fatal("Gantt ticks must use the same UTC dates as endpoint labels")
	}
	x := bar.XAxisList[0]
	if x.Type != "time" || x.Min != *s.YAxis.Min || x.Max != nil || x.AxisLabel.Formatter != "{MMM} {dd}" || !strings.Contains(html, "Feb%2016") {
		t.Fatalf("expected temporal axis and February endpoint, got %+v", x)
	}
	s.Options.Orientation = spec.OrientationVertical
	s.YAxis.Format.Layout = ""
	bar, _ = renderRange(t, s)
	if bar.JSON()["useUTC"] != true {
		t.Fatal("vertical time axis must use UTC")
	}
	if y := bar.YAxisList[0]; y.Type != "time" || y.AxisLabel.Formatter != "{yyyy}-{MM}-{dd}" {
		t.Fatalf("default date layout: %+v", y)
	}
}

func TestRangeLabelRoom(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeBar, Width: 64, Height: 20, Options: spec.Options{ShowValues: true},
		Data: spec.Data{Series: []spec.Series{{Name: "Waterfall", Values: []spec.DataPoint{{X: "Revenue", Y0: f64(0), Y: 1800}}}}}}
	_, html := renderRange(t, s)
	if !strings.Contains(html, "1.8k") || !strings.Contains(html, "1980") {
		t.Fatal("missing compact label or space above the highest bar")
	}
}
