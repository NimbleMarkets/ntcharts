// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
	"github.com/NimbleMarkets/ntcharts/v2/heatmap"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

type visualMap struct {
	Type     string
	Min, Max *float64
	Show     bool
	Pieces   []struct {
		Gte, Lt *float64
		Color   string
	}
	InRange struct{ Color []string }
}

func renderHeat(t *testing.T, s spec.Spec) (*charts.HeatMap, visualMap) {
	t.Helper()
	before, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	model, err := echarts.ToECharts(s)
	if err != nil {
		t.Fatal(err)
	}
	h := model.(*charts.HeatMap)
	var html bytes.Buffer
	if err := h.Render(&html); err != nil {
		t.Fatal(err)
	}
	// Check the final options, including the visitor's full-precision bounds.
	data, err := json.Marshal(h.JSON()["visualMap"])
	if err != nil {
		t.Fatal(err)
	}
	var maps []visualMap
	if err := json.Unmarshal(data, &maps); err != nil || len(maps) != 1 || !bytes.Contains(html.Bytes(), data) {
		t.Fatalf("visualMap %s missing or invalid: %v", data, err)
	}
	after, _ := json.Marshal(s)
	if !bytes.Equal(before, after) {
		t.Fatal("mutated spec")
	}
	return h, maps[0]
}

func TestHeatmapMatrixAndPins(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeHeatmap, Width: 40, Height: 12,
		Heat:  &spec.HeatData{Matrix: [][]float64{{-3, 0}, {4}}, Cells: []spec.HeatCell{{X: 5, Y: 6, Z: 999}}, MaxValue: f64(0)},
		XAxis: spec.XAxis{Labels: []string{"A", "B", "C"}, ShowLabels: opts.Bool(false)},
		YAxis: spec.YAxis{Labels: []string{"North", "South"}},
		Theme: spec.Theme{Gradient: []string{"#112233", "#445566"}},
	}
	h, vm := renderHeat(t, s)
	x, y := h.XAxisList[0], h.YAxisList[0]
	if !reflect.DeepEqual(x.Data, s.XAxis.Labels) || !reflect.DeepEqual(y.Data, s.YAxis.Labels) || !*y.Inverse || *x.AxisLabel.Show || !*y.AxisLabel.Show {
		t.Fatalf("wrong axes: %+v %+v", x, y)
	}
	data, _ := json.Marshal(h.MultiSeries[0].Data)
	if string(data) != `[{"value":[0,0,-3]},{"value":[1,0,0]},{"value":[0,1,4]}]` {
		t.Fatalf("wrong row order or matrix precedence: %s", data)
	}
	if vm.Type != "continuous" || vm.Min == nil || *vm.Min != -3 || vm.Max == nil || *vm.Max != 0 || vm.Show || !reflect.DeepEqual(vm.InRange.Color, s.Theme.Gradient) {
		t.Fatalf("continuous scale: %+v", vm)
	}
}

func TestHeatmapSparseAndConstant(t *testing.T) {
	s := spec.Spec{Type: spec.ChartTypeHeatmap, Width: 40, Height: 12,
		Heat:  &spec.HeatData{Cells: []spec.HeatCell{{X: 2, Y: 1, Z: 1.25}}, MinValue: f64(-1.5)},
		XAxis: spec.XAxis{Labels: []string{"First"}}}
	h, vm := renderHeat(t, s)
	if !reflect.DeepEqual(h.XAxisList[0].Data, []string{"First", "", ""}) || !reflect.DeepEqual(h.YAxisList[0].Data, []string{"", ""}) || *h.YAxisList[0].AxisLabel.Show {
		t.Fatal("missing sparse grid slots")
	}
	if *vm.Min != -1.5 || *vm.Max != 1.25 || len(vm.InRange.Color) != len(heatmap.GetDefaultColorScale()) {
		t.Fatalf("sparse scale: %+v", vm)
	}
	s.Heat.MinValue = nil
	_, vm = renderHeat(t, s)
	if *vm.Min != 1.25 || *vm.Max != 1.25 || !reflect.DeepEqual(vm.InRange.Color, []string{"#000000", "#000000"}) {
		t.Fatalf("constant scale: %+v", vm)
	}
}

func TestHeatmapBreaksMatchTerminal(t *testing.T) {
	next := math.Nextafter(1, 2)
	for _, gradient := range [][]string{nil, {"#2166ac", "#b2182b"}, {"#000000", "#123456", "#abcdef", "#ffffff"}} {
		s := spec.Spec{Type: spec.ChartTypeHeatmap, Width: 40, Height: 12,
			Heat:  &spec.HeatData{Breaks: []float64{0, 1, next}, Matrix: [][]float64{{-1, 0, 1, next}}, MinValue: f64(20)},
			Theme: spec.Theme{Gradient: gradient}, Options: spec.Options{ShowLegend: true}}
		term, err := spec.Build(s)
		if err != nil {
			t.Fatal(err)
		}
		_, vm := renderHeat(t, s)
		if vm.Type != "piecewise" || !vm.Show || len(vm.Pieces) != 4 || vm.Min != nil || vm.Max != nil {
			t.Fatalf("piecewise scale: %+v", vm)
		}
		for i, p := range vm.Pieces {
			var lower, upper *float64
			if i > 0 {
				lower = &s.Heat.Breaks[i-1]
			}
			if i < len(s.Heat.Breaks) {
				upper = &s.Heat.Breaks[i]
			}
			var color string
			if len(gradient) == len(vm.Pieces) {
				color = gradient[i] // One stop per class must survive verbatim.
			} else {
				r, g, b, _ := term.(*heatmap.Model).ColorScale[i].RGBA()
				color = fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
			}
			if !reflect.DeepEqual(p.Gte, lower) || !reflect.DeepEqual(p.Lt, upper) || p.Color != color {
				t.Fatalf("class %d: %+v, want bounds %v and color %s", i, p, s.Heat.Breaks, color)
			}
		}
	}
}

func TestHeatmapErrors(t *testing.T) {
	for name, edit := range map[string]func(*spec.Spec){
		"negative":    func(s *spec.Spec) { s.Heat.Cells[0].X = -1 },
		"fraction":    func(s *spec.Spec) { s.Heat.Cells[0].Y = 1.5 },
		"oversized":   func(s *spec.Spec) { s.Heat.Cells[0].X = 1e100 },
		"nonfinite":   func(s *spec.Spec) { s.Heat.Cells[0].Z = math.NaN() },
		"empty rows":  func(s *spec.Spec) { s.Heat.Matrix = [][]float64{{}} },
		"bounds":      func(s *spec.Spec) { s.Heat.MinValue = f64(5) },
		"bad stops":   func(s *spec.Spec) { s.Theme.Gradient = []string{"red"} },
		"break order": func(s *spec.Spec) { s.Heat.Breaks = []float64{1, 1} },
		"log":         func(s *spec.Spec) { s.YAxis.Scale = spec.ScaleLog },
		"second axis": func(s *spec.Spec) { s.Y2Axis = &spec.YAxis{} },
	} {
		t.Run(name, func(t *testing.T) {
			s := spec.Spec{Type: spec.ChartTypeHeatmap, Width: 40, Height: 12, Heat: &spec.HeatData{Cells: []spec.HeatCell{{Z: 1}}}}
			edit(&s)
			if _, err := echarts.ToECharts(s); err == nil {
				t.Fatal("accepted invalid heatmap")
			}
		})
	}
}
