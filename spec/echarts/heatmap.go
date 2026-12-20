// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/NimbleMarkets/ntcharts/v2/heatmap"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func toEChartsHeatmap(s spec.Spec) (*charts.HeatMap, error) {
	if s.Y2Axis != nil {
		return nil, fmt.Errorf("echarts: heatmap does not support y2_axis")
	}
	if s.XAxis.Scale == spec.ScaleLog || s.YAxis.Scale == spec.ScaleLog {
		return nil, fmt.Errorf("echarts: heatmap axes cannot be logarithmic")
	}
	nx, ny := len(s.XAxis.Labels), len(s.YAxis.Labels)
	lo, hi := math.Inf(1), math.Inf(-1)
	var data []opts.HeatMapData
	add := func(x, y int, z float64) {
		nx, ny = max(nx, x+1), max(ny, y+1)
		lo, hi = math.Min(lo, z), math.Max(hi, z)
		data = append(data, opts.HeatMapData{Value: [3]float64{float64(x), float64(y), z}})
	}
	if len(s.Heat.Matrix) > 0 {
		for y, row := range s.Heat.Matrix {
			for x, z := range row {
				add(x, y, z)
			}
		}
	} else {
		for _, c := range s.Heat.Cells {
			// Category axes require a dense list of labels even for sparse data.
			// Bound allocations before converting untrusted coordinates to int.
			const maxSlots = 1 << 20
			if c.X < 0 || c.Y < 0 || c.X != math.Trunc(c.X) || c.Y != math.Trunc(c.Y) || c.X >= maxSlots || c.Y >= maxSlots {
				return nil, fmt.Errorf("echarts: heatmap indices must be integers in [0,%d), got (%v,%v)", maxSlots, c.X, c.Y)
			}
			add(int(c.X), int(c.Y), c.Z)
		}
	}
	if len(data) == 0 || !finiteValue(lo, "") || !finiteValue(hi, "") {
		return nil, fmt.Errorf("echarts: heatmap requires nonempty, finite data")
	}
	vm, scale, err := heatVisualMap(s, lo, hi)
	if err != nil {
		return nil, err
	}
	// Unlike Line and Bar, HeatMap.Validate does not copy SetXAxis into Data.
	xs, ys := make([]string, nx), make([]string, ny)
	copy(xs, s.XAxis.Labels)
	copy(ys, s.YAxis.Labels)
	h := charts.NewHeatMap()
	h.SetGlobalOptions(titleOpt(s), initOpt(s), gridOpt(s), charts.WithVisualMapOpts(vm),
		charts.WithXAxisOpts(opts.XAxis{
			Type: spec.XAxisCategory, Name: s.XAxis.Title, Data: xs,
			Show: s.XAxis.Show, AxisLabel: heatLabels(s.XAxis.Labels, s.XAxis.ShowLabels),
		}),
		charts.WithYAxisOpts(opts.YAxis{
			Type: spec.XAxisCategory, Name: s.YAxis.Title, Data: ys, Inverse: opts.Bool(true),
			Show: s.YAxis.Show, AxisLabel: heatLabels(s.YAxis.Labels, s.YAxis.ShowLabels),
		}))
	h.Accept(scale)
	h.AddSeries("", data)
	return h, nil
}

func heatVisualMap(s spec.Spec, lo, hi float64) (opts.VisualMap, heatScale, error) {
	colors, err := heatColors(s.Theme.Gradient, len(s.Heat.Breaks))
	if err != nil {
		return opts.VisualMap{}, heatScale{}, err
	}
	vm := opts.VisualMap{
		Show:   opts.Bool(s.Options.ShowLegend && s.Options.LegendPosition != spec.LegendNone),
		Orient: "horizontal", Left: "center",
	}
	if s.Options.LegendPosition == spec.LegendTop {
		vm.Top = "0"
	} else {
		vm.Bottom = "0"
	}
	var scale heatScale
	if len(s.Heat.Breaks) > 0 {
		vm.Type = "piecewise"
		scale.pieces = make([]heatPiece, len(colors))
		for i, color := range colors {
			piece := heatPiece{Color: color}
			if i > 0 {
				piece.Gte = new(s.Heat.Breaks[i-1])
			}
			if i < len(s.Heat.Breaks) {
				piece.Lt = new(s.Heat.Breaks[i])
			}
			scale.pieces[i] = piece
		}
	} else {
		if s.Heat.MinValue != nil {
			lo = *s.Heat.MinValue
		}
		if s.Heat.MaxValue != nil {
			hi = *s.Heat.MaxValue
		}
		if lo > hi || !finiteValue(lo, "") || !finiteValue(hi, "") {
			return opts.VisualMap{}, heatScale{}, fmt.Errorf("echarts: invalid heatmap range [%v,%v]", lo, hi)
		}
		vm.Type = "continuous"
		if lo == hi {
			colors = []string{colors[0], colors[0]}
		}
		vm.InRange = &opts.VisualMapInRange{Color: colors}
		scale.min, scale.max = &lo, &hi
	}
	return vm, scale, nil
}

func heatLabels(labels []string, show *bool) *opts.AxisLabel {
	return &opts.AxisLabel{Show: opts.Bool(len(labels) > 0 && (show == nil || *show))}
}

// go-echarts uses float32 with omitempty for bounds. Override just those
// fields during serialization so zero and close thresholds survive intact.
type heatScale struct {
	charts.BaseConfigurationVisitor
	min, max *float64
	pieces   []heatPiece
}

type heatPiece struct {
	Gte   *float64 `json:"gte,omitempty"`
	Lt    *float64 `json:"lt,omitempty"`
	Color string   `json:"color"`
}

func (s heatScale) VisitVisualMaps(maps []opts.VisualMap) any {
	out := make([]any, len(maps))
	for i, m := range maps {
		if i == 0 {
			out[i] = struct {
				opts.VisualMap
				Min    *float64    `json:"min,omitempty"`
				Max    *float64    `json:"max,omitempty"`
				Pieces []heatPiece `json:"pieces,omitempty"`
			}{m, s.min, s.max, s.pieces}
		} else {
			out[i] = m
		}
	}
	return out
}

// Sample stepped colors as in spec.Build. With no breaks, ECharts
// interpolates the original gradient stops continuously.
func heatColors(stops []string, breaks int) ([]string, error) {
	if len(stops) == 0 {
		def := heatmap.GetDefaultColorScale()
		if len(def) == 0 {
			return nil, fmt.Errorf("echarts: empty default heatmap scale")
		}
		n := len(def)
		if breaks > 0 {
			n = breaks + 1
		}
		colors := make([]string, n)
		for i := range colors {
			idx := i
			if breaks > 0 {
				idx = int(math.Round(float64(i) / float64(breaks) * float64(len(def)-1)))
			}
			r, g, b, _ := def[idx].RGBA()
			colors[i] = fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
		}
		return colors, nil
	}
	rgb := make([][3]uint8, len(stops))
	for i, stop := range stops {
		hex := strings.TrimPrefix(stop, "#")
		v, err := strconv.ParseUint(hex, 16, 24)
		if err != nil || len(hex) != 6 {
			return nil, fmt.Errorf("echarts: invalid heatmap gradient stop %q", stop)
		}
		rgb[i] = [3]uint8{uint8(v >> 16), uint8(v >> 8), uint8(v)}
	}
	n := max(2, len(stops))
	if breaks > 0 {
		n = breaks + 1
	}
	colors := make([]string, n)
	for i := range colors {
		t := float64(i)
		if n != len(rgb) {
			t = float64(i) / float64(n-1) * float64(len(rgb)-1)
		}
		a := rgb[int(t)]
		b := rgb[min(int(t)+1, len(rgb)-1)]
		for k := range a {
			a[k] = uint8(float64(a[k]) + (float64(b[k])-float64(a[k]))*(t-math.Floor(t)))
		}
		colors[i] = fmt.Sprintf("#%02x%02x%02x", a[0], a[1], a[2])
	}
	return colors, nil
}
