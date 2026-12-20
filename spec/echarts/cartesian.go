// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	"fmt"
	"math"

	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// Numeric lines follow input order. Category lines use fixed slots so missing
// observations break the line, while scatter keeps every observation.
func toEChartsCartesian(s spec.Spec) (any, error) {
	x, categories, err := cartesianXAxis(s)
	if err != nil {
		return nil, err
	}
	y, err := cartesianAxis(s.YAxis, "y_axis", "")
	if err != nil {
		return nil, err
	}
	var line *charts.Line
	var scatter *charts.Scatter
	var chart *charts.RectChart
	if s.Type == spec.ChartTypeLine {
		line = charts.NewLine().SetXAxis(x.Data)
		chart = &line.RectChart
	} else {
		scatter = charts.NewScatter().SetXAxis(x.Data)
		chart = &scatter.RectChart
	}
	chart.SetGlobalOptions(titleOpt(s), initOpt(s), legendOpt(s), gridOpt(s), charts.WithColorsOpts(s.Theme.Palette), charts.WithXAxisOpts(x), charts.WithYAxisOpts(y))
	if s.Y2Axis != nil {
		right, err := cartesianAxis(*s.Y2Axis, "y2_axis", "right")
		if err != nil {
			return nil, err
		}
		chart.ExtendYAxis(right)
	}
	for _, ser := range s.Data.Series {
		axis := 0
		if ser.YAxis == spec.YAxisRight {
			axis = 1
		}
		values, err := cartesianValues(s, ser, categories, x.Type, chart.YAxisList[axis].Type)
		if err != nil {
			return nil, err
		}
		var style []charts.SeriesOpts
		if ser.Color != "" {
			style = append(style, charts.WithItemStyleOpts(opts.ItemStyle{Color: ser.Color}))
		}
		if line != nil {
			path := make([]opts.LineData, len(values))
			for i, v := range values {
				path[i].Value = v
			}
			if ser.Color != "" {
				style = append(style, charts.WithLineStyleOpts(opts.LineStyle{Color: ser.Color}))
			}
			style = append(style, charts.WithLineChartOpts(opts.LineChart{YAxisIndex: axis, ConnectNulls: opts.Bool(false), ShowSymbol: opts.Bool(true)}))
			line.AddSeries(ser.Name, path, style...)
		} else {
			points := make([]opts.ScatterData, len(values))
			for i, v := range values {
				points[i].Value = v
			}
			style = append(style, charts.WithScatterChartOpts(opts.ScatterChart{YAxisIndex: axis}))
			scatter.AddSeries(ser.Name, points, style...)
		}
	}
	labels, _ := x.Data.([]string)
	addReferences(chart, s, labels)
	if line != nil {
		return line, nil
	}
	return scatter, nil
}

// Category lines use one scalar per label, including empty slots. All other
// series use explicit coordinate pairs, including repeated scatter X values.
func cartesianValues(s spec.Spec, ser spec.Series, categories *categoryIndex, xType, yType string) ([]any, error) {
	slots := categories != nil && s.Type == spec.ChartTypeLine
	n := len(ser.Values)
	if slots {
		n = len(categories.labels)
	}
	values := make([]any, n)
	for i, p := range ser.Values {
		if !finiteValue(p.Y, yType) {
			return nil, fmt.Errorf("echarts: series %q point %d invalid Y %v for %s axis", ser.Name, i, p.Y, yType)
		}
		raw := spec.PointX(p, i, s.Data.XAxisData)
		if categories == nil {
			x := numericX(raw, i)
			if !finiteValue(x, xType) {
				return nil, fmt.Errorf("echarts: series %q point %d invalid X %v for %s axis", ser.Name, i, x, xType)
			}
			values[i] = [2]float64{x, p.Y}
			continue
		}
		slot, err := categories.slot(raw, i)
		if err != nil {
			return nil, err
		}
		if !slots {
			values[i] = [2]float64{float64(slot), p.Y}
			continue
		}
		if values[slot] != nil {
			return nil, fmt.Errorf("echarts: duplicate line point for category %q in series %q", categories.labels[slot], ser.Name)
		}
		values[slot] = p.Y
	}
	if slots {
		// A typed nil survives go-echarts' omitempty as an explicit JSON null.
		for i, v := range values {
			if v == nil {
				values[i] = (*float64)(nil)
			}
		}
	}
	return values, nil
}

func cartesianXAxis(s spec.Spec) (opts.XAxis, *categoryIndex, error) {
	a := s.XAxis
	if a.Type == spec.XAxisCategory {
		x := xAxisOpt(a, spec.XAxisCategory)
		if a.Scale == spec.ScaleLog {
			return x, nil, fmt.Errorf("echarts: categorical X axis cannot be logarithmic")
		}
		c, err := resolveCategories(s)
		if err != nil {
			return x, nil, err
		}
		x.Data = c.labels
		if a.Reverse {
			x.Inverse = opts.Bool(true)
		}
		return x, c, nil
	}
	// Numeric X uses the same scale, pins and formatting as either Y axis.
	axis, err := cartesianAxis(spec.YAxis{
		Title: a.Title, Scale: a.Scale, Min: a.Min, Max: a.Max, Reverse: a.Reverse,
		Format: a.Format, Show: a.Show, ShowLabels: a.ShowLabels,
	}, "x_axis", "")
	return opts.XAxis{
		Type: axis.Type, Name: axis.Name, Min: axis.Min, Max: axis.Max,
		Inverse: axis.Inverse, Show: axis.Show, AxisLabel: axis.AxisLabel,
	}, nil, err
}

func finiteValue(v float64, kind string) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && (kind != spec.ScaleLog || v > 0)
}

func cartesianAxis(a spec.YAxis, name, position string) (opts.YAxis, error) {
	axis := yAxisOpt(a, position)
	if a.Scale == spec.ScaleLog {
		if a.Reverse {
			return axis, fmt.Errorf("echarts: %s cannot reverse a log scale", name)
		}
		axis.Type = spec.ScaleLog
	}
	if (a.Min != nil && !finiteValue(*a.Min, axis.Type)) ||
		(a.Max != nil && !finiteValue(*a.Max, axis.Type)) ||
		(a.Min != nil && a.Max != nil && *a.Min >= *a.Max) {
		return axis, fmt.Errorf("echarts: invalid %s bounds for %s scale", name, axis.Type)
	}
	if !a.Format.IsZero() {
		label, err := numericAxisLabel(a.Format, "")
		if err != nil {
			return axis, err
		}
		axis.AxisLabel = labelVisibility(label, a.ShowLabels)
	}
	return axis, nil
}

// Match spec's numeric coercion and zero-based positional fallback.
func numericX(raw any, i int) float64 {
	switch x := raw.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	default:
		return float64(i)
	}
}

type categoryIndex struct {
	labels []string
	slots  map[string]int
}

func resolveCategories(s spec.Spec) (*categoryIndex, error) {
	labels := s.XAxis.Labels
	if len(labels) == 0 {
		for _, v := range s.Data.XAxisData {
			label, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("echarts: categorical x_axis_data must contain strings")
			}
			labels = append(labels, label)
		}
	}
	c := &categoryIndex{slots: make(map[string]int)}
	for _, name := range labels {
		if _, ok := c.slots[name]; !ok {
			c.slots[name] = len(c.labels)
		} else if s.Type != spec.ChartTypeBar {
			return nil, fmt.Errorf("echarts: duplicate category %q", name)
		}
		c.labels = append(c.labels, name)
	}
	if len(labels) == 0 {
		for _, ser := range s.Data.Series {
			for _, p := range ser.Values {
				if s.Type == spec.ChartTypeBar && p.X == nil {
					continue // range bars allow mixed named and positional items
				}
				name, ok := p.X.(string)
				if !ok {
					return nil, fmt.Errorf("echarts: categorical points require string X values or explicit labels")
				}
				if _, found := c.slots[name]; !found {
					c.slots[name] = len(c.labels)
					c.labels = append(c.labels, name)
				}
			}
		}
	}
	if len(c.labels) == 0 && s.Type == spec.ChartTypeBar {
		c.labels = spec.DeriveBarLabels(s.Data)
	}
	if len(c.labels) == 0 {
		return nil, fmt.Errorf("echarts: categorical chart requires category labels")
	}
	return c, nil
}

func (c *categoryIndex) slot(raw any, i int) (int, error) {
	if raw == nil {
		if i >= len(c.labels) {
			return 0, fmt.Errorf("echarts: more positional points than categories")
		}
		return i, nil
	}
	name, ok := raw.(string)
	if !ok {
		return 0, fmt.Errorf("echarts: categorical point X must be a string")
	}
	slot, ok := c.slots[name]
	if !ok {
		return 0, fmt.Errorf("echarts: unknown category %q", name)
	}
	return slot, nil
}
