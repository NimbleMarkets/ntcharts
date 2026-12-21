// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

//go:embed range.js
var rangeRenderer string

// Keep the *charts.Bar API, but draw floating spans directly. A transparent
// stacked base cannot represent descending intervals or spans across zero.
func toEChartsRangeBar(s spec.Spec) (*charts.Bar, error) {
	if s.XAxis.Scale == spec.ScaleLog || s.YAxis.Scale == spec.ScaleLog {
		return nil, fmt.Errorf("echarts: range bars do not support logarithmic axes")
	}
	categories, err := resolveCategories(s)
	if err != nil {
		return nil, err
	}
	slots := make([][]int, len(s.Data.Series))
	counts := make([]int, len(categories.labels))
	lo, hi := math.Inf(1), math.Inf(-1)
	for i, ser := range s.Data.Series {
		slots[i] = make([]int, len(ser.Values))
		for j, p := range ser.Values {
			slot, err := categories.slot(spec.PointX(p, j, s.Data.XAxisData), j)
			if err != nil {
				return nil, err
			}
			slots[i][j] = slot
			counts[slot]++
			if !finiteValue(p.Y, "") {
				return nil, fmt.Errorf("echarts: range bar Y must be finite")
			}
			start := rangeStart(p)
			lo, hi = min(lo, start, p.Y), max(hi, start, p.Y)
			for _, v := range []*float64{p.Low, p.Mid, p.High} {
				if v != nil {
					lo, hi = min(lo, *v), max(hi, *v)
				}
			}
		}
	}
	if math.IsInf(lo, 1) {
		lo, hi = 0, 1
	}
	lo, hi = includeReferences(s, categories.labels, lo, hi)
	if s.YAxis.Min != nil {
		lo = *s.YAxis.Min
	}
	if s.YAxis.Max != nil {
		hi = *s.YAxis.Max
	}
	if lo > hi {
		return nil, fmt.Errorf("echarts: invalid range bar bounds")
	}
	value, err := rangeAxis(s.YAxis)
	if err != nil {
		return nil, err
	}
	s.XAxis.Type = spec.XAxisCategory
	bar := newBarChart(s, categories.labels, value)
	horizontal := s.Options.Orientation == spec.OrientationHorizontal
	// ECharts does not expose boundaryGap on both axes through go-echarts.
	// Encode extra space for labels, dots and whiskers as extent-only dimensions.
	dims := []int{1, 2, 3, 4, 5}
	encode := opts.Encode{X: 0, Y: append(dims, 10, 11), Tooltip: dims, ItemName: 0}
	padding := (hi - lo) * 0.05
	if horizontal {
		encode.X, encode.Y = encode.Y, encode.X
	}
	lanes := make([]int, len(counts))
	custom := charts.NewCustom()
	for i, ser := range s.Data.Series {
		data := make([]opts.CustomData, len(ser.Values))
		var labels []string
		for j, p := range ser.Values {
			slot := slots[i][j]
			// Dimensions 6..9 select endpoint glyphs and the category lane.
			lower, upper := rangePadding(p, padding, s.Options.ShowValues)
			data[j] = opts.CustomData{Value: []any{slot, rangeStart(p), p.Y, p.Low, p.Mid, p.High,
				symbolCode(p.StartSymbol), symbolCode(p.EndSymbol), lanes[slot], counts[slot], lower, upper}}
			lanes[slot]++
			if s.Options.ShowValues {
				labels = append(labels, barValue(s.YAxis.Format, p.Y))
			}
		}
		// Encode labels as data, including any user-supplied currency symbol.
		labelArg := "null"
		if len(labels) > 0 {
			text, _ := json.Marshal(labels)
			labelArg = "JSON.parse(decodeURIComponent('" + encodeJSString(string(text)) + "'))"
		}
		render := fmt.Sprintf("(%s)(%t,%s)", rangeRenderer, horizontal, labelArg)
		options := []charts.SeriesOpts{
			charts.WithCustomChartOpts(opts.CustomChart{RenderItem: opts.FuncOpts(render)}),
			charts.WithEncodeOpts(encode),
		}
		if ser.Color != "" {
			options = append(options, charts.WithItemStyleOpts(opts.ItemStyle{Color: ser.Color}))
		}
		custom.AddSeries(ser.Name, data, options...)
	}
	bar.Overlap(custom)
	addReferences(&bar.RectChart, s, categories.labels)
	return bar, nil
}

func rangeStart(p spec.DataPoint) float64 {
	if p.Y0 != nil {
		return *p.Y0
	}
	return 0
}

func symbolCode(s string) rune {
	if s == "" {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func rangeAxis(axis spec.YAxis) (opts.YAxis, error) {
	format := axis.Format
	temporal := axis.Format.Kind == "time"
	if temporal {
		axis.Format = spec.Format{}
	}
	value, err := cartesianAxis(axis, "y_axis", "")
	if err != nil {
		return value, err
	}
	// Keep unpinned bounds automatic, without extending positive spans to zero.
	value.Scale = opts.Bool(true)
	if temporal {
		value.Type = spec.XAxisTime
		layout := format.Layout
		if layout == "" {
			layout = "2006-01-02"
		}
		value.AxisLabel = labelVisibility(xAxisTimeLabelOpt(layout), axis.ShowLabels)
	}

	return value, nil
}

// Extend only decorated endpoints, keeping an ordinary zero baseline at zero.
// Explicit pins override these dimensions just like the actual data.
func rangePadding(p spec.DataPoint, pad float64, showValues bool) (lower, upper *float64) {
	extend := func(v float64) {
		if finiteValue(v, "") {
			if lower == nil || v < *lower {
				lower = &v
			}
			if upper == nil || v > *upper {
				upper = &v
			}
		}
	}
	if p.Low != nil {
		extend(*p.Low - pad)
	}
	if p.High != nil {
		extend(*p.High + pad)
	}
	start := rangeStart(p)
	if p.StartSymbol != "" {
		extend(start - pad)
		extend(start + pad)
	}
	if p.EndSymbol != "" {
		extend(p.Y - pad)
		extend(p.Y + pad)
	}
	if showValues {
		if p.Y < start {
			extend(p.Y - 2*pad)
		} else {
			extend(p.Y + 2*pad)
		}
	}
	return
}
