// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	"math"
	"slices"

	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// Use an unnamed series on the primary axes so toggling a data series in
// the legend never hides a reference. ECharts excludes markLine/markPoint
// from auto-ranging. A pair with one null coordinate extends just the other
// axis without drawing a point or moving an explicit axis pin.
func addReferences(chart *charts.RectChart, s spec.Spec, labels []string) {
	if len(s.References) == 0 && !s.Options.ZeroLine {
		return
	}
	horizontal := s.Type == spec.ChartTypeBar && s.Options.Orientation == spec.OrientationHorizontal
	xy := func(x, y any) [2]any {
		if horizontal {
			return [2]any{y, x}
		}
		return [2]any{x, y}
	}
	var data [][2]any
	var lines, targets []any
	zero := s.Options.ZeroLine && crossesZero(s, labels)
	for _, r := range s.References {
		isX := r.Axis == spec.ReferenceAxisX
		var value any = r.Value
		if isX && len(labels) > 0 {
			if r.Category != "" {
				slot := slices.Index(labels, r.Category)
				if slot < 0 {
					continue
				}
				value = slot
			} else if s.Type == spec.ChartTypeOHLC {
				slot := slices.IndexFunc(labels, func(label string) bool {
					t, ok := spec.PointTime(label)
					return ok && float64(t.UnixMilli()) == r.Value
				})
				if slot < 0 {
					continue
				}
				value = slot
			}
		} else if isX {
			if s.XAxis.Scale == spec.ScaleLog && r.Value <= 0 {
				continue
			}
			data = append(data, xy(value, nil))
		} else {
			if !validValueReference(s, r, labels) {
				continue
			}
			data = append(data, xy(nil, value))
			if r.Category != "" {
				slot := slices.Index(labels, r.Category)
				size := [2]int{20, 3}
				if horizontal {
					size = [2]int{3, 20}
				}
				color := referenceColor(r)
				targets = append(targets, map[string]any{"coord": xy(slot, value), "symbol": "rect", "symbolSize": size,
					"itemStyle": opts.ItemStyle{Color: color}, "label": referenceLabel(r, "top")})
				continue
			}
			if r.Value == 0 {
				zero = false
			}
		}
		lines = append(lines, referenceLine(r, value, isX != horizontal))
	}
	if zero {
		lines = append(lines, referenceLine(spec.Reference{}, 0, horizontal))
	}
	if len(lines) == 0 && len(targets) == 0 {
		return
	}
	overlay := charts.SingleSeries{Type: "scatter", Symbol: "none", Data: data}
	if len(lines) > 0 {
		overlay.MarkLines = &opts.MarkLines{Data: lines, MarkLineStyle: opts.MarkLineStyle{Symbol: []string{"none", "none"}}}
	}
	if len(targets) > 0 {
		overlay.MarkPoints = &opts.MarkPoints{Data: targets}
	}
	chart.MultiSeries = append(chart.MultiSeries, overlay)
}

func referenceColor(r spec.Reference) string {
	if r.Color != "" {
		return r.Color
	}
	return "#808080"
}

func referenceLabel(r spec.Reference, position string) *opts.Label {
	if r.Label == "" {
		return &opts.Label{Show: opts.Bool(false)}
	}
	return textLabel(r.Label, position, referenceColor(r))
}

func referenceLine(r spec.Reference, value any, vertical bool) map[string]any {
	axis := "yAxis"
	if vertical {
		axis = "xAxis"
	}
	return map[string]any{axis: value, "lineStyle": opts.LineStyle{Color: referenceColor(r), Type: "dashed"}, "label": referenceLabel(r, "insideEndTop")}
}

// ZeroLine must not widen a one-sided domain or use secondary-axis data.
func crossesZero(s spec.Spec, labels []string) bool {
	if s.YAxis.Scale == spec.ScaleLog {
		return false
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	observe := func(v float64) { lo, hi = min(lo, v), max(hi, v) }
	for _, ser := range s.Data.Series {
		if ser.YAxis == spec.YAxisRight {
			continue
		}
		for _, p := range ser.Values {
			observe(p.Y)
			for _, v := range []*float64{p.Y0, p.Low, p.Mid, p.High} {
				if v != nil {
					observe(*v)
				}
			}
		}
		for _, p := range ser.OHLC {
			observe(p.L)
			observe(p.H)
		}
	}
	lo, hi = includeReferences(s, labels, lo, hi)
	if s.YAxis.Min != nil {
		lo = *s.YAxis.Min
	}
	if s.YAxis.Max != nil {
		hi = *s.YAxis.Max
	}
	return lo < 0 && hi > 0
}

// The range and combo renderers compute explicit bounds before export.
func includeReferences(s spec.Spec, labels []string, lo, hi float64) (float64, float64) {
	for _, r := range s.References {
		if r.Axis == spec.ReferenceAxisX || !validValueReference(s, r, labels) {
			continue
		}
		if s.YAxis.Min == nil {
			lo = min(lo, r.Value)
		}
		if s.YAxis.Max == nil {
			hi = max(hi, r.Value)
		}
	}
	return lo, hi
}

func validValueReference(s spec.Spec, r spec.Reference, labels []string) bool {
	return (s.YAxis.Scale != spec.ScaleLog || r.Value > 0) && (r.Category == "" || slices.Contains(labels, r.Category))
}
