// ntcharts - Copyright (c) 2026 Neomantra Corp.

package echarts

import (
	"math"
	"strconv"
	"strings"

	"github.com/NimbleMarkets/ntcharts/v2/spec"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// Treat user-provided text as literal data, including currency symbols,
// formatter placeholders and go-echarts' function delimiters.
func textLabel(text, position, color string) *opts.Label {
	return &opts.Label{Show: opts.Bool(true), Position: position, Color: color,
		Formatter: opts.FuncOpts("function(){return decodeURIComponent('" + encodeJSString(text) + "')}")}
}

func barLabel(s spec.Spec, v float64) *opts.Label {
	negative := (v < 0) != s.YAxis.Reverse
	position := "top"
	if negative {
		position = "bottom"
	}
	if s.Options.Orientation == spec.OrientationHorizontal {
		position = "right"
		if negative {
			position = "left"
		}
	}
	return textLabel(barValue(s.YAxis.Format, v), position, "")
}

// ECharts stacks signs separately. Put the net total on the outermost
// segment of its sign, including for sparse or mixed-sign stacks.
func stackLabels(s spec.Spec) map[[2]int]*opts.Label {
	type stack struct {
		total                    float64
		positive, negative, last int
	}
	stacks := map[int]stack{}
	for i, ser := range s.Data.Series {
		for j, p := range ser.Values {
			st := stacks[j]
			st.total += p.Y
			st.last = i
			if p.Y > 0 {
				st.positive = i + 1
			} else if p.Y < 0 {
				st.negative = i + 1
			}
			stacks[j] = st
		}
	}
	labels := make(map[[2]int]*opts.Label, len(stacks))
	for j, st := range stacks {
		i := st.last
		if st.total < 0 {
			i = st.negative - 1
		} else if st.positive > 0 {
			i = st.positive - 1
		}
		labels[[2]int{i, j}] = barLabel(s, st.total)
	}
	return labels
}

// Spacers use category names, even when the displayed tick text is blank.
func barSpacers(s spec.Spec, labels []string) []bool {
	spacers := make([]bool, len(labels))
	for i, label := range labels {
		spacers[i] = label == ""
	}
	for _, ser := range s.Data.Series {
		for i, p := range ser.Values {
			if i < len(spacers) && p.Y != 0 {
				spacers[i] = false
			}
		}
	}
	return spacers
}

// Match the terminal's default three significant digits. Round before
// choosing the SI unit so that 999.9 becomes 1k.
func barValue(f spec.Format, v float64) string {
	if !f.IsZero() {
		return spec.FormatValue(f, v)
	}
	v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'e', 2, 64), 64)
	if v == 0 {
		return "0"
	}
	if math.Abs(v) < 1000 || math.IsInf(v, 0) || math.IsNaN(v) {
		return spec.FormatValue(f, v)
	}
	// At most two fractional digits remain after rounding to three figures.
	text := spec.FormatValue(spec.Format{Kind: "si", Precision: new(2)}, v)
	n := len(text) - 1
	return strings.TrimSuffix(strings.TrimRight(text[:n], "0"), ".") + text[n:]
}
