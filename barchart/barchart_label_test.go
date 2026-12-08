// ntcharts - Copyright (c) 2026 Neomantra Corp.

package barchart

import (
	"strconv"
	"strings"
	"testing"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/charmbracelet/x/ansi"
)

// labelRow draws a w-column chart of one-value bars with the given labels
// and returns its bottom row, where vertical bar labels sit.
func labelRow(w int, labels ...string) string {
	bc := New(w, 6)
	for _, l := range labels {
		bc.Push(BarData{Label: l, Values: []BarValue{{Value: 1, Style: posStyle}}})
	}
	bc.Draw()
	lines := strings.Split(strings.TrimRight(ansi.Strip(bc.View()), "\n"), "\n")
	return lines[len(lines)-1]
}

func TestLabelsBoundByTheirBarWhenAllAreSet(t *testing.T) {
	// Three bars in 40 columns are 12 wide, a column apart, with two columns
	// spare after the last. No label may leave its bar, the last included.
	got := labelRow(40, "alphaalphaalphaalpha", "beta", "gammagammagammagamma")
	want := "alphaalphaal beta         gammagammaga  "
	if got != want {
		t.Fatalf("labels\n got %q\nwant %q", got, want)
	}
}

func TestLabelRunsOnUnderUnlabelledBars(t *testing.T) {
	// The first label has the empty second slot to run into, and stops a
	// column short of the third label.
	got := labelRow(40, "alphaalphaalphaalphaalphaalpha", "", "gamma")
	want := "alphaalphaalphaalphaalpha gamma         "
	if got != want {
		t.Fatalf("labels\n got %q\nwant %q", got, want)
	}
}

func TestLastLabelRunsOnWhenLabelsAreSparse(t *testing.T) {
	// 10 one-column bars: a caller that leaves labels empty gets the last
	// label whole too, in the spare columns after its bar.
	labels := make([]string, 10)
	labels[0], labels[9] = "1", "10"
	got := labelRow(21, labels...)
	if !strings.HasSuffix(strings.TrimRight(got, " "), " 10") {
		t.Fatalf("last label cut: %q", got)
	}
}

func TestLabelsCutByWidthNotBytes(t *testing.T) {
	// Two bars of five columns: the en dash is three bytes and one column.
	got := labelRow(12, "1951–1980", "b")
	if !strings.HasPrefix(got, "1951– ") {
		t.Fatalf("multibyte label: %q", got)
	}
}

func TestHorizontalLabelsCutByWidth(t *testing.T) {
	// A two-column chart cuts "é–ü" (three columns, seven bytes) to its first
	// two columns "é–" (five bytes); byte slicing would leave "é" alone.
	bc := New(2, 4, WithHorizontalBars(), WithDataSet([]BarData{
		{Label: "é–ü", Values: []BarValue{{Value: 1, Style: posStyle}}},
	}))
	bc.Draw()
	view := ansi.Strip(bc.View())
	if !strings.HasPrefix(view, "é–\n") {
		t.Fatalf("horizontal multibyte label not cut to é–: %q", view)
	}
}

func TestHorizontalPushGrowsLabelColumn(t *testing.T) {
	bc := New(20, 4, WithHorizontalBars())
	bc.Push(BarData{Label: "shown", Values: []BarValue{{Value: 1, Style: posStyle}}})
	bc.Draw()
	view := ansi.Strip(bc.View())
	if !strings.HasPrefix(view, "shown│") {
		t.Fatalf("horizontal label missing after Push: %q", view)
	}
}

// A label takes as many canvas cells as terminal columns, so the labels
// after it stay under their bars.
func TestLabelsKeepLaterLabelsInTheirColumns(t *testing.T) {
	// Five columns: bars at columns 0-1 and 3-4.
	for _, tc := range []struct{ name, first, want string }{
		{"plain", "ab", "ab B "},
		{"double-width", "界", "界 B "},
		{"double-width, cut", "界界", "界 B "},
		{"double-width in the second column", "a界", "a  B "},
		{"combining mark", "e\u0301x", "ex B "},
		{"zero-width joiner", "a\u200db", "ab B "},
		{"emoji sequence left blank", "\u2764\ufe0f", "   B "},
		{"keycap sequence left blank", "1\ufe0f\u20e3", "   B "},
		{"ansi-colored label", "\x1b[31mA\x1b[0m", "A  B "},
	} {
		row := labelRow(5, tc.first, "B")
		if w := ansi.StringWidth(row); w != 5 {
			t.Errorf("%s: row %q is %d columns wide, want 5", tc.name, row, w)
		}
		if col := ansi.StringWidth(row[:strings.Index(row, "B")]); col != 3 {
			t.Errorf("%s: B is in column %d of %q, want 3", tc.name, col, row)
		}
		if row != tc.want {
			t.Errorf("%s: row %q, want %q", tc.name, row, tc.want)
		}
	}
}

func TestHorizontalLabelsKeepTheAxisInItsColumn(t *testing.T) {
	bc := New(20, 4, WithDataSet([]BarData{
		{Label: "界界", Values: []BarValue{{Value: 1, Style: posStyle}}},
		{Label: "abcd", Values: []BarValue{{Value: 1, Style: posStyle}}},
	}), WithHorizontalBars())
	bc.Draw()
	for _, line := range strings.Split(ansi.Strip(bc.View()), "\n") {
		if w := ansi.StringWidth(line); w != 20 {
			t.Errorf("line %q is %d columns wide, want 20", line, w)
		}
	}
}

func TestValueLabelsPrintZeroBarsButNotEmptyOnes(t *testing.T) {
	st := posStyle
	bar := func(label string, vals ...float64) BarData {
		d := BarData{Label: label}
		for _, v := range vals {
			d.Values = append(d.Values, BarValue{Name: "v", Value: v, Style: st})
		}
		return d
	}
	m := New(24, 8, WithDataSet([]BarData{bar("a", 5), bar("", 0), bar(""), bar("d", 7)}), WithMaxValue(10),
		WithValueLabels(func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }))
	m.Draw()
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "5") || !strings.Contains(v, "7") {
		t.Fatalf("values missing:\n%s", v)
	}
	if got := strings.Count(v, "0"); got != 1 {
		t.Fatalf("%d zeros printed, want one: for the unnamed zero bar, not the bar with no values:\n%s", got, v)
	}
}

// valueChart draws a w-column chart of bars with the given values, each
// value printed past the end of its bar.
func valueChart(w int, vals ...float64) string {
	var data []BarData
	for i, v := range vals {
		data = append(data, BarData{Label: string(rune('a' + i)), Values: []BarValue{{Value: v, Style: posStyle}}})
	}
	m := New(w, 8, WithDataSet(data), WithMaxValue(150),
		WithValueLabels(func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }))
	m.Draw()
	return ansi.Strip(m.View())
}

func TestValueLabelsAreWholeOrLeftOut(t *testing.T) {
	// Five columns, bars at 0-1 and 3-4: "123" is wider than its bar and
	// has no gap after it at the edge of the chart.
	v := valueChart(5, 1, 123)
	if strings.Contains(v, "12") && !strings.Contains(v, "123") {
		t.Fatalf("value cut to another number:\n%s", v)
	}
	if !strings.Contains(v, "123") {
		t.Fatalf("123 fits over the gap before its bar and should be printed:\n%s", v)
	}
	// Three columns with one-column bars: no room for "123" at all.
	if v := valueChart(3, 1, 123); strings.ContainsAny(v, "23") {
		t.Fatalf("part of a value that does not fit was printed:\n%s", v)
	}
}

func TestValueLabelsOnDifferentRowsDoNotHideEachOther(t *testing.T) {
	v := valueChart(5, 123, 1)
	if !strings.Contains(v, "123") || strings.Count(v, "1") != 2 {
		t.Fatalf("want both 123 and 1, on their own rows:\n%s", v)
	}
	// On one row they still must not touch.
	if v := valueChart(5, 123, 123); strings.Contains(v, "123123") {
		t.Fatalf("values on one row ran together:\n%s", v)
	}
}

func TestAxisLabelsReplaceTheDrawnTextOnly(t *testing.T) {
	m := New(12, 6, WithDataSet([]BarData{
		{Label: "A", Values: []BarValue{{Value: 1, Style: posStyle}}},
		{Label: "B", Values: []BarValue{{Value: 1, Style: posStyle}}},
		{Label: "C", Values: []BarValue{{Value: 1, Style: posStyle}}},
	}), WithAxisLabels([]string{"x", ""}))
	m.Draw()
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if row := strings.TrimSpace(lines[len(lines)-1]); row != "x" {
		t.Fatalf("axis row %q, want only x", row)
	}
	for i, want := range []string{"A", "B", "C"} {
		if got := m.BarDataFromPoint(canvas.Point{X: i * 4, Y: 0}).Label; got != want {
			t.Errorf("bar %d: BarDataFromPoint label %q, want %q", i, got, want)
		}
	}
	m.SetAxisLabels(nil)
	m.Draw()
	lines = strings.Split(ansi.Strip(m.View()), "\n")
	if row := lines[len(lines)-1]; !strings.Contains(row, "A") || !strings.Contains(row, "C") {
		t.Fatalf("axis row %q, want the bars' own labels back", row)
	}
}

func TestHorizontalAxisLabelsShownWhenBarsPushedAfterConstruction(t *testing.T) {
	labels := []string{"shown"}
	m := New(20, 4, WithHorizontalBars(), WithAxisLabels(labels))
	labels[0] = "mutated"
	m.Push(BarData{Label: "hidden", Values: []BarValue{{Value: 1, Style: posStyle}}})
	m.Draw()
	view := ansi.Strip(m.View())
	if !strings.HasPrefix(view, "shown│") {
		t.Fatalf("horizontal axis label after Push: %q", view)
	}
}

func TestNegativeVerticalValueLabelWithoutAxisUsesBottomRow(t *testing.T) {
	m := New(6, 4, WithNoAxis(), WithMinValue(-4), WithMaxValue(0),
		WithValueLabels(func(v float64) string { return "-3" }),
		WithDataSet([]BarData{{Label: "a", Values: []BarValue{{Value: -3, Style: posStyle}}}}))
	m.Draw()
	lines := strings.Split(ansi.Strip(m.View()), "\n")
	if got := strings.TrimSpace(lines[len(lines)-1]); got != "-3" {
		t.Fatalf("bottom row without axis = %q, want -3:\n%s", got, ansi.Strip(m.View()))
	}
}
