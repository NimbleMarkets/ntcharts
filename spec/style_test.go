// ntcharts - Copyright (c) 2026 Neomantra Corp.

package spec

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NimbleMarkets/ntcharts/v2/barchart"
	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/charmbracelet/x/ansi"
)

func view(t *testing.T, s Spec) string {
	t.Helper()
	m, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	return ansi.Strip(m.(interface{ View() string }).View())
}

func TestCategoryTickLabelsAreDrawnWholeAcrossEmptySlots(t *testing.T) {
	var keys, ticks []string
	var values []DataPoint
	for i := 1; i <= 24; i++ {
		key := "2026-W" + strconv.Itoa(i)
		keys = append(keys, key)
		tick := ""
		if i == 1 || i%6 == 0 {
			tick = "Week " + strconv.Itoa(i)
		}
		ticks = append(ticks, tick)
		values = append(values, DataPoint{X: key, Y: float64(i % 5)})
	}
	s := Spec{Type: ChartTypeLine, Width: 64, Height: 10, XAxis: XAxis{Type: XAxisCategory, Labels: keys, TickLabels: ticks},
		Data: Data{Series: []Series{{Name: "v", Values: values}}}}
	row := lastLine(view(t, s))
	for _, want := range []string{"Week 6", "Week 12", "Week 18", "Week 24"} {
		if !strings.Contains(row, want) {
			t.Fatalf("tick %q not drawn whole in %q", want, row)
		}
	}
	if strings.Contains(row, "2026-W") {
		t.Fatalf("category keys drawn instead of tick labels: %q", row)
	}
}

func TestBarTickLabelsReplaceTheDrawnNames(t *testing.T) {
	s := barsLabelledEvery(30, 1, 60)
	s.XAxis.TickLabels = make([]string, 30)
	for i := range s.XAxis.TickLabels {
		if (i+1)%10 == 0 {
			s.XAxis.TickLabels[i] = strconv.Itoa(i + 1)
		}
	}
	row := lastLine(view(t, s))
	if strings.Fields(row)[0] != "10" || !strings.Contains(row, "20") || !strings.Contains(row, "30") {
		t.Fatalf("row = %q, want only 10, 20 and 30", row)
	}
}

func TestBarValuesPrintAtTheEndOfEachBar(t *testing.T) {
	vertical := Spec{Type: ChartTypeBar, Width: 30, Height: 10, XAxis: XAxis{Labels: []string{"a", "b", "c"}},
		Options: Options{ShowValues: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: 120}, {Y: 1800}, {Y: -40}}}}}}
	v := view(t, vertical)
	for _, want := range []string{"120", "1.8k", "-40"} {
		if !strings.Contains(v, want) {
			t.Fatalf("value %q missing:\n%s", want, v)
		}
	}
	if top := strings.Split(v, "\n")[0]; !strings.Contains(top, "1.8k") {
		t.Fatalf("the tallest bar's value must sit on the top row, above the bar:\n%s", v)
	}
	horizontal := vertical
	horizontal.Options.Orientation = OrientationHorizontal
	horizontal.Data.Series[0].Values = []DataPoint{{Y: 120}, {Y: 1800}, {Y: 40}}
	if h := view(t, horizontal); !strings.Contains(h, "1.8k") || !strings.Contains(h, "120") {
		t.Fatalf("horizontal values missing:\n%s", h)
	}
}

func TestScatterSeriesSymbols(t *testing.T) {
	s := Spec{Type: ChartTypeScatter, Width: 30, Height: 10, Data: Data{Series: []Series{
		{Name: "a", Symbol: "×", Values: []DataPoint{{X: 1.0, Y: 1}}},
		{Name: "b", Values: []DataPoint{{X: 2.0, Y: 2}}},
	}}}
	v := view(t, s)
	if !strings.Contains(v, "×") || !strings.Contains(v, "•") {
		t.Fatalf("want × and the default •:\n%s", v)
	}
	s.Data.Series[0].Symbol = "ab"
	if _, err := Build(s); err == nil {
		t.Fatal("a two-rune symbol must be rejected")
	}
}

func TestZeroLineWhenTheRangeCrossesZero(t *testing.T) {
	s := Spec{Type: ChartTypeLine, Width: 30, Height: 10, Options: Options{ZeroLine: true},
		Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: -5}, {X: 10.0, Y: 5}}}}}}
	if !strings.Contains(view(t, s), "┄") {
		t.Fatal("no zero line")
	}
	s.Data.Series[0].Values = []DataPoint{{X: 0.0, Y: 1}, {X: 10.0, Y: 5}}
	if strings.Contains(view(t, s), "┄") {
		t.Fatal("a zero line outside the range")
	}
}

func TestLegendPositionIsValidated(t *testing.T) {
	s := barSpec(1)
	s.Options.LegendPosition = LegendBottom
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.Options.LegendPosition = "left"
	if err := s.Validate(); err == nil {
		t.Fatal("unknown legend position accepted")
	}
}

func TestBarValuesSkipSpacersAndNeverRunTogether(t *testing.T) {
	s := Spec{Type: ChartTypeBar, Width: 11, Height: 8, XAxis: XAxis{Labels: []string{"a", "b", "", "c"}},
		Options: Options{ShowValues: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: 190}, {Y: 260}, {Y: 0}, {Y: 330}}}}}}
	v := view(t, s)
	if strings.Contains(v, "190260") || strings.Contains(v, " 0 ") {
		t.Fatalf("values ran together or a spacer was labelled:\n%s", v)
	}
}

// yAxisLabels returns the labels left of a chart's Y axis, top to bottom.
func yAxisLabels(v string) []string {
	var out []string
	for _, l := range strings.Split(v, "\n") {
		if i := strings.IndexAny(l, "│└"); i > 0 {
			if f := strings.TrimSpace(l[:i]); f != "" {
				out = append(out, f)
			}
		}
	}
	return out
}

func TestNiceTicksLabelRoundValuesAndWidenTheRange(t *testing.T) {
	ys := []float64{104.9, 106.2, 108.5, 104.1, 102.3, 115.8, 117.7, 119.3, 114.0, 112.6, 120.4}
	var pts []DataPoint
	for i, y := range ys {
		pts = append(pts, DataPoint{X: float64(i * 37), Y: y})
	}
	lo, hi := 100.4, 122.5
	s := Spec{Type: ChartTypeLine, Width: 44, Height: 12, YAxis: YAxis{Min: &lo, Max: &hi},
		Options: Options{NiceTicks: true}, Data: Data{Series: []Series{{Name: "v", Values: pts}}}}
	if got := strings.Join(yAxisLabels(view(t, s)), " "); got != "125 120 115 110 105 100" {
		t.Fatalf("Y labels = %q, want 125 down to 100 in fives", got)
	}
	if got := strings.Join(strings.Fields(lastLine(view(t, s))), " "); got != "0 100 200 300" {
		t.Fatalf("X labels = %q", got)
	}
	s.Options.NiceTicks = false
	if strings.Contains(view(t, s), "125") {
		t.Fatal("the range is widened only under nice_ticks")
	}
}

func TestNiceTicksNeverRepeatALabel(t *testing.T) {
	s := Spec{Type: ChartTypeScatter, Width: 30, Height: 14, Options: Options{NiceTicks: true},
		Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: 0}, {X: 1.0, Y: 3}}}}}}
	labels := yAxisLabels(view(t, s))
	if got := strings.Join(labels, " "); got != "3 2 1 0" {
		t.Fatalf("Y labels = %q, want 3 2 1 0", got)
	}
}

func TestNiceTicksOnATimeSeries(t *testing.T) {
	var pts []DataPoint
	for i, y := range []float64{315.9, 331.2, 349.4, 371.3, 396.8, 421.1} {
		pts = append(pts, DataPoint{X: time.Date(1960+i*10, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339), Y: y})
	}
	s := Spec{Type: ChartTypeTimeSeries, Width: 50, Height: 12, Options: Options{NiceTicks: true},
		Data: Data{Series: []Series{{Name: "co2", Values: pts}}}}
	if n := len(yAxisLabels(view(t, s))); n < 3 {
		t.Fatalf("only %d Y labels", n)
	}
	for _, l := range yAxisLabels(view(t, s)) {
		if v, err := strconv.ParseFloat(l, 64); err != nil || math.Mod(v, 20) != 0 {
			t.Fatalf("Y label %q is not a round value: %q", l, yAxisLabels(view(t, s)))
		}
	}
}

func TestNiceTicksOnTheRightAxis(t *testing.T) {
	two := 2
	var left, right []DataPoint
	for i := range 8 {
		left = append(left, DataPoint{X: float64(i), Y: 101 + float64(i*i)})
		right = append(right, DataPoint{X: float64(i), Y: 0.19 + 0.023*float64(i)})
	}
	s := Spec{Type: ChartTypeLine, Width: 50, Height: 14, Options: Options{NiceTicks: true}, Y2Axis: &YAxis{Format: Format{Kind: "number", Precision: &two}},
		Data: Data{Series: []Series{{Name: "a", Values: left}, {Name: "b", YAxis: YAxisRight, Values: right}}}}
	var labels []string
	for _, l := range strings.Split(view(t, s), "\n") {
		if i := strings.LastIndex(l, "│"); i >= 0 && strings.TrimSpace(l[i+len("│"):]) != "" {
			labels = append(labels, strings.TrimSpace(l[i+len("│"):]))
		}
	}
	if len(labels) < 3 {
		t.Fatalf("right labels = %q", labels)
	}
	for _, l := range labels {
		if v, err := strconv.ParseFloat(l, 64); err != nil || math.Abs(v*20-math.Round(v*20)) > 1e-9 {
			t.Fatalf("right label %q is not a round value: %q", l, labels)
		}
	}
}

func TestHorizontalValuesFitBesideWideRuneNames(t *testing.T) {
	// "…" and "ã" are one cell but several bytes; the label column is sized
	// by cells, so the plot keeps the room show_values reserves.
	s := Spec{Type: ChartTypeBar, Width: 40, Height: 9, Options: Options{Orientation: OrientationHorizontal, ShowValues: true},
		XAxis: XAxis{Labels: []string{"São Paulo", "Jupyter ……………………", "Lima"}},
		Data:  Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: 73.6}, {Y: 28.4}, {Y: 11.9}}}}}}
	if v := view(t, s); !strings.Contains(v, "73.6") {
		t.Fatalf("the longest bar lost its value:\n%s", v)
	}
}

// A zero bar under an empty tick label is still a bar: only a category with
// no name and no value is a spacer.
func TestZeroBarsKeepTheirValueUnderEmptyTickLabels(t *testing.T) {
	s := Spec{Type: ChartTypeBar, Width: 36, Height: 8,
		XAxis:   XAxis{Labels: []string{"a", "b", "c", "d", "e", "f"}, TickLabels: []string{"a", "", "", "d", "", ""}},
		Options: Options{ShowValues: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: 5}, {Y: 0}, {Y: 7}, {Y: 0}, {Y: 0}, {Y: 9}}}}}}
	if got := strings.Count(view(t, s), "0"); got != 3 {
		t.Fatalf("%d zero bars labelled, want 3:\n%s", got, view(t, s))
	}
	s.XAxis.Labels[1] = "" // an unnamed zero category is a spacer
	if got := strings.Count(view(t, s), "0"); got != 2 {
		t.Fatalf("%d zero bars labelled, want 2 and an unlabelled spacer:\n%s", got, view(t, s))
	}
}

func TestNiceTicksBuildOnExtremeRanges(t *testing.T) {
	for _, typ := range []ChartType{ChartTypeLine, ChartTypeScatter} {
		for _, r := range [][2]float64{{-1e308, 1e308}, {0, math.MaxFloat64}, {1e16, 1e16 + 2}, {0, 5e-324}} {
			s := Spec{Type: typ, Width: 60, Height: 12, Options: Options{NiceTicks: true},
				Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: r[0], Y: r[0]}, {X: r[1], Y: r[1]}}}}}}
			done := make(chan error, 1)
			go func() { _, err := Build(s); done <- err }()
			select {
			case <-done: // an error is fine; not returning is not
			case <-time.After(2 * time.Second):
				t.Fatalf("%s %v..%v: Build did not return", typ, r[0], r[1])
			}
		}
	}
}

// rowWith returns the first line of v containing sub.
func rowWith(t *testing.T, v, sub string) string {
	t.Helper()
	for _, line := range strings.Split(v, "\n") {
		if strings.Contains(line, sub) {
			return line
		}
	}
	t.Fatalf("no line with %q:\n%s", sub, v)
	return ""
}

func TestZeroLineIsWholeOnALogXAxis(t *testing.T) {
	for _, typ := range []ChartType{ChartTypeScatter, ChartTypeLine} {
		s := Spec{Type: typ, Width: 40, Height: 12, XAxis: XAxis{Scale: ScaleLog}, Options: Options{ZeroLine: true},
			Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 1.0, Y: -5}, {X: 1000.0, Y: 2}, {X: 1e6, Y: 5}}}}}}
		line := []rune(rowWith(t, view(t, s), "┄"))
		first, last, gaps := -1, -1, 0
		for i, r := range line {
			if r == '┄' {
				if first < 0 {
					first = i
				}
				last = i
			}
		}
		for _, r := range line[first:last] {
			if r == ' ' {
				gaps++
			}
		}
		if gaps > 0 || last-first < 25 {
			t.Errorf("%s: zero line has %d holes over columns %d..%d: %q", typ, gaps, first, last, string(line))
		}
	}
}

func TestBarTickLabelsKeepTheCategoryForHitTesting(t *testing.T) {
	s := Spec{Type: ChartTypeBar, Width: 12, Height: 6,
		XAxis: XAxis{Labels: []string{"A", "B", "C"}, TickLabels: []string{"a", "b", ""}},
		Data:  Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: 1}, {Y: 1}, {Y: 1}}}}}}
	built, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	m := built.(*barchart.Model)
	if row := lastLine(ansi.Strip(m.View())); !strings.Contains(row, "a") || !strings.Contains(row, "b") || strings.ContainsAny(row, "ABC") {
		t.Fatalf("axis row %q, want the tick labels a and b", row)
	}
	for i, want := range []string{"A", "B", "C"} {
		if got := m.BarDataFromPoint(canvas.Point{X: i * 4, Y: 0}).Label; got != want {
			t.Errorf("bar %d: category %q, want %q", i, got, want)
		}
	}
}

func TestCategoryLabelsWithWideGlyphsKeepTheirColumns(t *testing.T) {
	for _, ticks := range []bool{true, false} {
		s := Spec{Type: ChartTypeScatter, Width: 30, Height: 8, XAxis: XAxis{Type: XAxisCategory, Labels: []string{"界", "B"}},
			Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: "界", Y: 1}, {X: "B", Y: 2}}}}}}
		plain := s
		plain.XAxis.Labels = []string{"AA", "B"}
		plain.Data.Series = []Series{{Name: "v", Values: []DataPoint{{X: "AA", Y: 1}, {X: "B", Y: 2}}}}
		if ticks {
			s.XAxis.TickLabels, plain.XAxis.TickLabels = []string{"界", "B"}, []string{"AA", "B"}
		}
		got, want := lastLine(view(t, s)), lastLine(view(t, plain))
		if w := ansi.StringWidth(got); w != 30 {
			t.Errorf("ticks=%v: label row %q is %d columns wide, want 30", ticks, got, w)
		}
		col := func(row string) int { return ansi.StringWidth(row[:strings.Index(row, "B")]) }
		if col(got) != col(want) {
			t.Errorf("ticks=%v: B in column %d, want %d as with single-width labels:\n%q\n%q", ticks, col(got), col(want), got, want)
		}
	}
}

func TestNegativeBarValuesKeepGapAndUseFullLength(t *testing.T) {
	vert := Spec{
		Type: ChartTypeBar, Width: 20, Height: 8,
		XAxis:   XAxis{Labels: []string{"a", "b"}},
		Options: Options{ShowValues: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: -0.5}, {Y: -0.8}}}}},
	}
	vv := view(t, vert)
	if !strings.HasPrefix(strings.Split(vv, "\n")[0], "─") {
		t.Fatalf("all-negative vertical chart reserved unused rows above the axis:\n%s", vv)
	}
	if !strings.Contains(vv, "-0.5") || !strings.Contains(vv, "-0.8") {
		t.Fatalf("all-negative vertical values missing:\n%s", vv)
	}

	horiz := Spec{
		Type: ChartTypeBar, Width: 20, Height: 6,
		XAxis:   XAxis{Labels: []string{"Lima", "Oslo"}},
		Options: Options{Orientation: OrientationHorizontal, ShowValues: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: -100}, {Y: -40}}}}},
	}
	hv := view(t, horiz)
	if strings.Contains(hv, "Lima-100") || !strings.Contains(hv, "Lima") || !strings.Contains(hv, " -100 ") {
		t.Fatalf("horizontal negative value ran into category label or was omitted:\n%s", hv)
	}
}

func TestNiceTicksOnLinearRightAxisWhenLeftIsLog(t *testing.T) {
	two := 2
	s := Spec{
		Type: ChartTypeLine, Width: 50, Height: 14,
		YAxis:   YAxis{Scale: ScaleLog},
		Y2Axis:  &YAxis{Min: ptrFloat(0.19), Format: Format{Kind: "number", Precision: &two}},
		Options: Options{NiceTicks: true},
		Data: Data{Series: []Series{
			{Name: "a", Values: []DataPoint{{X: 0.0, Y: 1}, {X: 7.0, Y: 1000}}},
			{Name: "b", YAxis: YAxisRight, Values: []DataPoint{{X: 0.0, Y: 0.19}, {X: 7.0, Y: 0.351}}},
		}},
	}
	var rightLabels []string
	for _, l := range strings.Split(view(t, s), "\n") {
		if i := strings.LastIndexAny(l, "│┘"); i >= 0 {
			rest := strings.TrimSpace(strings.TrimLeft(l[i:], "│┘"))
			if rest != "" {
				rightLabels = append(rightLabels, rest)
			}
		}
	}
	if len(rightLabels) < 3 {
		t.Fatalf("right labels = %q", rightLabels)
	}
	for _, l := range rightLabels {
		if v, err := strconv.ParseFloat(l, 64); err != nil || math.Abs(v*20-math.Round(v*20)) > 1e-9 {
			t.Fatalf("right label %q is not a round 0.05 multiple: %q", l, rightLabels)
		}
	}
}

func TestComboTickLabelsAndNiceTicksResize(t *testing.T) {
	s := Spec{
		Type: ChartTypeBar, Width: 50, Height: 10,
		XAxis:   XAxis{Labels: []string{"2026-Q1", "2026-Q2", "2026-Q3", "2026-Q4"}, TickLabels: []string{"Q1", "", "", "Q4"}},
		Y2Axis:  &YAxis{},
		Options: Options{NiceTicks: true},
		Data: Data{Series: []Series{
			{Name: "rev", Type: "bar", Values: []DataPoint{{Y: 93}, {Y: 60}, {Y: 80}, {Y: 70}}},
			{Name: "pct", Type: "line", YAxis: YAxisRight, Values: []DataPoint{{Y: 11}, {Y: 18}, {Y: 14}, {Y: 22}}},
		}},
	}
	built, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	cm := built.(*ComboModel)
	row := lastLine(ansi.Strip(cm.View()))
	if !strings.Contains(row, "Q1") || !strings.Contains(row, "Q4") || strings.Contains(row, "2026-") {
		t.Fatalf("combo tick labels row = %q", row)
	}
	cm.Resize(50, 18)
	for _, l := range yAxisLabels(ansi.Strip(cm.View())) {
		if v, err := strconv.ParseFloat(l, 64); err != nil || math.Mod(v, 10) != 0 {
			t.Fatalf("combo resized Y label %q is not round: %q", l, yAxisLabels(ansi.Strip(cm.View())))
		}
	}
}

func ptrFloat(v float64) *float64 { return &v }

func TestCategoricalNiceTicksResize(t *testing.T) {
	for _, typ := range []ChartType{ChartTypeLine, ChartTypeScatter} {
		s := Spec{
			Type: typ, Width: 50, Height: 18,
			XAxis:   XAxis{Type: XAxisCategory, Labels: []string{"Q1", "Q2", "Q3"}},
			YAxis:   YAxis{Min: ptrFloat(11)},
			Y2Axis:  &YAxis{},
			Options: Options{NiceTicks: true},
			Data: Data{Series: []Series{
				{Name: "a", Values: []DataPoint{{X: "Q1", Y: 11}, {X: "Q2", Y: 50}, {X: "Q3", Y: 83}}},
				{Name: "b", YAxis: YAxisRight, Values: []DataPoint{{X: "Q1", Y: 11}, {X: "Q2", Y: 18}, {X: "Q3", Y: 22}}},
			}},
		}
		built, err := Build(s)
		if err != nil {
			t.Fatalf("%s: %v", typ, err)
		}
		cm := built.(*CategoricalModel)
		if cm.ViewMinY() != 10 || cm.ViewMaxY() != 90 {
			t.Fatalf("%s initial Y range = %v..%v, want 10..90", typ, cm.ViewMinY(), cm.ViewMaxY())
		}
		cm.Resize(50, 1) // undersized: must preserve raw bounds for later recovery
		cm.Resize(50, 6)
		if cm.ViewMinY() != 0 || cm.ViewMaxY() != 100 {
			t.Fatalf("%s compact Y range = %v..%v, want 0..100\n%s", typ, cm.ViewMinY(), cm.ViewMaxY(), ansi.Strip(cm.View()))
		}
		for _, l := range yAxisLabels(ansi.Strip(cm.View())) {
			if v, err := strconv.ParseFloat(l, 64); err != nil || math.Mod(v, 50) != 0 {
				t.Fatalf("%s compact Y label %q is not a multiple of 50: %q", typ, l, yAxisLabels(ansi.Strip(cm.View())))
			}
		}
		cm.Resize(50, 18)
		if cm.ViewMinY() != 10 || cm.ViewMaxY() != 90 {
			t.Fatalf("%s grown Y range = %v..%v, want 10..90", typ, cm.ViewMinY(), cm.ViewMaxY())
		}
	}
}

func TestNiceTicksCheckGraphSizeAfterWidening(t *testing.T) {
	for _, typ := range []ChartType{ChartTypeLine, ChartTypeScatter} {
		// 0..93 labels "0" and "50" (2 cols), leaving 1 plot col in width 4,
		// but NiceRange widens it to 0..100 ("100" takes 3 cols, leaving 0 plot cols).
		s := Spec{
			Type: typ, Width: 4, Height: 6,
			Options: Options{NiceTicks: true},
			Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: 0}, {X: 1.0, Y: 93}}}}},
		}
		if _, err := Build(s); err == nil {
			t.Fatalf("%s: expected error when post-nice Y labels leave 0 plot columns", typ)
		}
	}
}

func TestZeroBarKeepsValueLabelWhenOtherBarsAreNegative(t *testing.T) {
	for _, orient := range []string{OrientationVertical, OrientationHorizontal} {
		s := Spec{
			Type: ChartTypeBar, Width: 32, Height: 10,
			XAxis:   XAxis{Labels: []string{"a", "b"}},
			Options: Options{Orientation: orient, ShowValues: true},
			Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: -5}, {Y: 0}}}}},
		}
		v := view(t, s)
		if !strings.Contains(v, "-5") || !strings.Contains(v, "0") {
			t.Fatalf("%s unpinned [-5, 0] lost a value label:\n%s", orient, v)
		}
		// Even with Max pinned to 0 (no positive cells), 0 still prints on the negative side.
		s.YAxis.Max = ptrFloat(0)
		vPinned := view(t, s)
		if !strings.Contains(vPinned, "-5") || !strings.Contains(vPinned, "0") {
			t.Fatalf("%s Max=0 pinned [-5, 0] lost a value label:\n%s", orient, vPinned)
		}
		// With Min pinned to -10 (or both bounds pinned so only 1 positive cell exists),
		// 0 still renders cleanly.
		s.YAxis = YAxis{Min: ptrFloat(-10)}
		vMinPinned := view(t, s)
		if !strings.Contains(vMinPinned, "-5") || !strings.Contains(vMinPinned, "0") {
			t.Fatalf("%s Min=-10 pinned [-5, 0] lost a value label:\n%s", orient, vMinPinned)
		}
		s.YAxis = YAxis{Min: ptrFloat(-10), Max: ptrFloat(0.4)}
		vBothPinned := view(t, s)
		if !strings.Contains(vBothPinned, "-5") || !strings.Contains(vBothPinned, "0") {
			t.Fatalf("%s Min=-10,Max=0.4 pinned [-5, 0] lost a value label:\n%s", orient, vBothPinned)
		}
	}
}

func TestNiceTicksShortChartDoesNotFlattenData(t *testing.T) {
	s := Spec{
		Type: ChartTypeScatter, Width: 32, Height: 5,
		Options: Options{NiceTicks: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: -1}, {X: 1.0, Y: 1}}}}},
	}
	rowsWithDot := 0
	for _, line := range strings.Split(view(t, s), "\n") {
		if strings.Contains(line, "•") {
			rowsWithDot++
		}
	}
	if rowsWithDot != 2 {
		t.Fatalf("short nice_ticks scatter put -1 and 1 on %d row(s), want 2:\n%s", rowsWithDot, view(t, s))
	}
}

func TestSparseCategoryTicksCanStartAtFirstPlotColumn(t *testing.T) {
	// Plot width is 4 (Width 6 minus 2 Y-axis cols): 4 categories have 1-col slots at cols 0..3.
	// Tick 0 ("A") has hi=0 and must appear at plot col 0; adjacent tick 1 ("B") cannot keep a
	// 1-col gap without moving off col 1 onto col 2 (under "c2"), so "B" must be omitted.
	s := Spec{
		Type: ChartTypeScatter, Width: 6, Height: 5,
		XAxis: XAxis{
			Type:       XAxisCategory,
			Labels:     []string{"c0", "c1", "c2", "c3"},
			TickLabels: []string{"A", "B", "", ""},
		},
		Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: "c0", Y: 1}, {X: "c1", Y: 2}}}}},
	}
	row := lastLine(view(t, s))
	if !strings.Contains(row, "A") {
		t.Fatalf("first 1-column tick label disappeared from %q", row)
	}
	if strings.Contains(row, "B") {
		t.Fatalf("crowded tick label B shifted onto another category's column in %q", row)
	}

	// Non-adjacent tick 2 ("C") sits at plot col 2 and draws cleanly after "A" at plot col 0.
	s.XAxis.TickLabels = []string{"A", "", "C", ""}
	rowSparse := lastLine(view(t, s))
	if got := strings.Index(rowSparse, "C") - strings.Index(rowSparse, "A"); got != 2 {
		t.Fatalf("expected A and C two columns apart under c0 and c2, got %q", rowSparse)
	}

	// Exact-fit first label across cols 0..2 ("Jan" in 3 columns before midpoint to "Jun" at col 5).
	s2 := Spec{
		Type: ChartTypeLine, Width: 9, Height: 5,
		XAxis: XAxis{
			Type:       XAxisCategory,
			Labels:     []string{"m1", "m2", "m3", "m4", "m5", "m6", "m7"},
			TickLabels: []string{"Jan", "", "", "", "", "Jun", ""},
		},
		Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: "m1", Y: 1}, {X: "m6", Y: 2}}}}},
	}
	row2 := lastLine(view(t, s2))
	if !strings.Contains(row2, "Jan") || !strings.Contains(row2, "Jun") {
		t.Fatalf("exact-fit first tick label was truncated in %q", row2)
	}
}

func TestNiceTicksKeepExactDecimalBoundsAndLabels(t *testing.T) {
	s := Spec{
		Type: ChartTypeLine, Width: 40, Height: 22,
		YAxis:   YAxis{Min: ptrFloat(0.6), Max: ptrFloat(1.2), Format: Format{Kind: "number"}},
		Options: Options{NiceTicks: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: 0.6}, {X: 1.0, Y: 1.2}}}}},
	}
	labels := yAxisLabels(view(t, s))
	if len(labels) < 2 || labels[0] != "1.2" || labels[len(labels)-1] != "0.6" {
		t.Fatalf("Y labels = %q, want 1.2 down to 0.6 without float drift or over-widening", labels)
	}
}

func TestBarCompactValuesAvoidExponentNotation(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{999.6, "1k"},
		{-999.6, "-1k"},
		{999.4, "999"},
		{1000, "1k"},
		{1170, "1.17k"},
		{1200, "1.2k"},
		{1230, "1.23k"},
		{-1230, "-1.23k"},
		{1800, "1.8k"},
		{1949, "1.95k"},
		{1951, "1.95k"},
		{12000, "12k"},
		{12340, "12.3k"},
		{120000, "120k"},
		{123400, "123k"},
		{999950, "1M"},
		{1.23e9, "1.23G"},
		{1.23e12, "1.23T"},
		{0.000012345, "0.0000123"},
		{-0.000012345, "-0.0000123"},
		{-0.0, "0"},
	} {
		if got := compactValue(tc.v); got != tc.want {
			t.Errorf("compactValue(%v) = %q, want %q", tc.v, got, tc.want)
		}
	}
	s := Spec{
		Type: ChartTypeBar, Width: 48, Height: 8,
		XAxis:   XAxis{Labels: []string{"a", "b", "c", "d"}},
		Options: Options{ShowValues: true},
		Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{
			{Y: 999.6}, {Y: 1170}, {Y: 1230}, {Y: 0.000012345},
		}}}},
	}
	v := view(t, s)
	if strings.ContainsAny(v, "eE") || !strings.Contains(v, "1k") || !strings.Contains(v, "1.17k") || !strings.Contains(v, "1.23k") || !strings.Contains(v, "0.0000123") {
		t.Fatalf("bar values rendered in exponent form or lost sig figs:\n%s", v)
	}
}

func TestBarValuesWithOneSidedYPin(t *testing.T) {
	for _, orient := range []string{OrientationVertical, OrientationHorizontal} {
		minPin := Spec{
			Type: ChartTypeBar, Width: 40, Height: 12,
			XAxis:   XAxis{Labels: []string{"a", "b"}},
			YAxis:   YAxis{Min: ptrFloat(-100)},
			Options: Options{Orientation: orient, ShowValues: true},
			Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: 10}, {Y: 100}}}}},
		}
		if v := view(t, minPin); !strings.Contains(v, "100") || !strings.Contains(v, "10") {
			t.Fatalf("%s y_axis.min=-100 lost tallest positive value label:\n%s", orient, v)
		}

		maxPin := Spec{
			Type: ChartTypeBar, Width: 40, Height: 12,
			XAxis:   XAxis{Labels: []string{"a", "b"}},
			YAxis:   YAxis{Max: ptrFloat(100)},
			Options: Options{Orientation: orient, ShowValues: true},
			Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{Y: -10}, {Y: -100}}}}},
		}
		if v := view(t, maxPin); !strings.Contains(v, "-100") || !strings.Contains(v, "-10") {
			t.Fatalf("%s y_axis.max=100 lost lowest negative value label:\n%s", orient, v)
		}
	}
}

func TestUnnamedZeroBarPreservesValuesWithoutShowValues(t *testing.T) {
	s := Spec{
		Type: ChartTypeBar, Width: 24, Height: 8,
		XAxis:   XAxis{Labels: []string{"a", "", "b"}},
		Options: Options{Stacked: true},
		Data: Data{Series: []Series{
			{Name: "s1", Values: []DataPoint{{Y: 10}, {Y: 0}, {Y: 20}}},
			{Name: "s2", Values: []DataPoint{{Y: 5}, {Y: 0}, {Y: 15}}},
		}},
	}
	built, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	m := built.(*barchart.Model)
	if got := len(m.Data()[1].Values); got != 2 {
		t.Fatalf("unnamed zero bar without show_values has %d Values, want 2", got)
	}
}

func TestNativeModelsRefitNiceTicksOnResize(t *testing.T) {
	type resizer interface {
		Resize(w, h int)
		ViewMinY() float64
		ViewMaxY() float64
	}
	specs := []Spec{
		{
			Type: ChartTypeLine, Width: 50, Height: 6,
			YAxis:   YAxis{Min: ptrFloat(11)},
			Options: Options{NiceTicks: true},
			Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: 11}, {X: 1.0, Y: 83}}}}},
		},
		{
			Type: ChartTypeScatter, Width: 50, Height: 6,
			YAxis:   YAxis{Min: ptrFloat(11)},
			Options: Options{NiceTicks: true},
			Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: 11}, {X: 1.0, Y: 83}}}}},
		},
		{
			Type: ChartTypeTimeSeries, Width: 50, Height: 6,
			YAxis:   YAxis{Min: ptrFloat(11)},
			Options: Options{NiceTicks: true},
			Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{
				{X: "2026-01-01T00:00:00Z", Y: 11},
				{X: "2026-01-02T00:00:00Z", Y: 83},
			}}}},
		},
		{
			Type: ChartTypeOHLC, Width: 50, Height: 6,
			Options: Options{NiceTicks: true},
			Data: Data{Series: []Series{{Name: "v", OHLC: []OHLCPoint{
				{T: "2026-01-01T00:00:00Z", O: 20, H: 83, L: 11, C: 70},
				{T: "2026-01-02T00:00:00Z", O: 70, H: 80, L: 15, C: 60},
			}}}},
		},
	}
	for _, s := range specs {
		built, err := Build(s)
		if err != nil {
			t.Fatalf("%s: %v", s.Type, err)
		}
		m := built.(resizer)
		if m.ViewMinY() != 0 || m.ViewMaxY() != 100 {
			t.Fatalf("%s height-6 Y range = %v..%v, want 0..100", s.Type, m.ViewMinY(), m.ViewMaxY())
		}
		m.Resize(50, 18)
		if m.ViewMinY() != 10 || m.ViewMaxY() != 90 {
			t.Fatalf("%s resized height-18 Y range = %v..%v, want 10..90", s.Type, m.ViewMinY(), m.ViewMaxY())
		}
	}
}

func TestNiceTicksDefaultWholeNumberFormatLabelsBothEnds(t *testing.T) {
	s := Spec{
		Type: ChartTypeLine, Width: 40, Height: 22,
		YAxis:   YAxis{Min: ptrFloat(0.6), Max: ptrFloat(2.9)},
		Options: Options{NiceTicks: true},
		Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: 0.6}, {X: 1.0, Y: 2.9}}}}},
	}
	labels := yAxisLabels(view(t, s))
	if got := strings.Join(labels, " "); got != "3 2 1 0" {
		t.Fatalf("Y labels = %q, want \"3 2 1 0\" with both ends labelled", got)
	}
}

func TestZeroLineAlignsWithZeroTickUnderNiceTicks(t *testing.T) {
	specs := []struct {
		name string
		spec Spec
	}{
		{
			name: "scatter",
			spec: Spec{
				Type: ChartTypeScatter, Width: 30, Height: 8,
				Options: Options{ZeroLine: true, NiceTicks: true},
				Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: -3}, {X: 4.0, Y: 3}}}}},
			},
		},
		{
			name: "line",
			spec: Spec{
				Type: ChartTypeLine, Width: 30, Height: 8,
				Options: Options{ZeroLine: true, NiceTicks: true},
				Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 0.0, Y: -3}, {X: 4.0, Y: 3}}}}},
			},
		},
		{
			name: "categorical_scatter",
			spec: Spec{
				Type: ChartTypeScatter, Width: 30, Height: 8,
				XAxis:   XAxis{Type: XAxisCategory, Labels: []string{"a", "b"}},
				Options: Options{ZeroLine: true, NiceTicks: true},
				Data:    Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: "a", Y: -3}, {X: "b", Y: 3}}}}},
			},
		},
	}
	for _, tc := range specs {
		t.Run(tc.name, func(t *testing.T) {
			v := view(t, tc.spec)
			zeroTickRow, zeroLineRow := -1, -1
			for idx, line := range strings.Split(v, "\n") {
				if bar := strings.Index(line, "│"); bar > 0 && strings.TrimSpace(line[:bar]) == "0" {
					zeroTickRow = idx
				}
				if strings.ContainsRune(line, '┄') {
					zeroLineRow = idx
				}
			}
			if zeroTickRow < 0 || zeroLineRow < 0 || zeroTickRow != zeroLineRow {
				t.Fatalf("%s: 0 tick row = %d, zero line row = %d (want equal):\n%s", tc.name, zeroTickRow, zeroLineRow, v)
			}
		})
	}
}
