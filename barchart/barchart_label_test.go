// ntcharts - Copyright (c) 2026 Neomantra Corp.

package barchart

import (
	"strings"
	"testing"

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
	// The label column is sized when the orientation is set, so the data
	// goes in first.
	bc := New(20, 4, WithDataSet([]BarData{
		{Label: "é–ü", Values: []BarValue{{Value: 1, Style: posStyle}}},
	}), WithHorizontalBars())
	bc.Draw()
	if view := ansi.Strip(bc.View()); strings.ContainsRune(view, '�') || !strings.Contains(view, "é–ü") {
		t.Fatalf("horizontal multibyte label: %q", view)
	}
}
