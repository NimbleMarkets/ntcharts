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
	if lo == hi {
		if s.YAxis.Min == nil {
			lo--
		}
		if s.YAxis.Max == nil {
			hi++
		}
	}
	s.YAxis.Min, s.YAxis.Max = &lo, &hi
	value, err := cartesianAxis(s.YAxis, "y_axis", "")
	if err != nil {
		return nil, err
	}
	s.XAxis.Type = spec.XAxisCategory
	bar := newBarChart(s, categories.labels, value)
	horizontal := s.Options.Orientation == spec.OrientationHorizontal
	dims := []int{1, 2, 3, 4, 5}
	encode := opts.Encode{X: 0, Y: dims, Tooltip: dims, ItemName: 0}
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
			// Dimensions 0..5 drive the axes and tooltips. The remaining
			// dimensions select endpoint glyphs and a lane within this category.
			data[j] = opts.CustomData{Value: []any{slot, rangeStart(p), p.Y, p.Low, p.Mid, p.High,
				symbolCode(p.StartSymbol), symbolCode(p.EndSymbol), lanes[slot], counts[slot]}}
			lanes[slot]++
			if s.Options.ShowValues {
				labels = append(labels, spec.FormatValue(s.YAxis.Format, p.Y))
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
