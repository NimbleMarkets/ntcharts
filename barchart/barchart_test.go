// ntcharts - Copyright (c) 2024 Neomantra Corp.

package barchart

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
)

func TestBarchart(t *testing.T) {
	w := 6
	h := 10
	bw := 3 // will be auto updated
	max := 50.0
	// scale is calculated using origin.Y which is h - 2 when showAxis is true (default)
	scale := float64(h-2) / max
	bc := New(w, h, WithMaxValue(max), WithBarWidth(bw))

	if bc.Width() != w {
		t.Errorf("Width not initialized:%d", bc.Width())
	}
	if bc.Height() != h {
		t.Errorf("Height not initialized:%d", bc.Height())
	}
	if bc.MaxValue() != max {
		t.Errorf("MaxValue not initialized:%f", bc.MaxValue())
	}
	if bc.Scale() != scale {
		t.Errorf("Scale not initialized:%f", bc.Scale())
	}
	if bc.BarWidth() != 1 {
		t.Errorf("BarWidth not initialized:%d", bc.BarWidth())
	}
	if bc.BarGap() != 1 {
		t.Errorf("BarGap not initialized:%d", bc.BarGap())
	}

	bc.Push(BarData{
		Label: "LesserThanMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.1, Style: lipgloss.NewStyle()},
		},
	})
	if bc.MaxValue() != max {
		t.Errorf("MaxValue changed when max value did not:%f", bc.MaxValue())
	}
	if bc.Scale() != scale {
		t.Errorf("Scale changed when max value did not:%f", bc.Scale())
	}
	if bc.BarWidth() != w {
		t.Errorf("BarWidth expected to be graph width when only 1 bar:%d", bc.BarWidth())
	}

	max = 66.6
	scale = float64(h-2) / max
	bc.Push(BarData{
		Label: "GreaterThanMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.2, Style: lipgloss.NewStyle()},
			{Value: 33.3, Style: lipgloss.NewStyle()},
		},
	})
	if bc.MaxValue() != max {
		t.Errorf("MaxValue not correct after new max value:%f", bc.MaxValue())
	}
	if bc.Scale() != scale {
		t.Errorf("Scale not correct after new max value:%f", bc.Scale())
	}
	if bc.BarWidth() != 2 { // 2 bars w/ 1 gap = [0][0][-1][1][1][-1] graph indices
		t.Errorf("BarWidth expected to be 2 ( 2 bars + 1 gap ):%d", bc.BarWidth())
	}

	bc.Push(BarData{
		Label: "EqualToMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.2, Style: lipgloss.NewStyle()},
			{Value: 33.3, Style: lipgloss.NewStyle()},
		},
	})
	if bc.MaxValue() != max {
		t.Errorf("MaxValue not correct after new max value:%f", bc.MaxValue())
	}
	if bc.Scale() != scale {
		t.Errorf("Scale not correct after new max value:%f", bc.Scale())
	}
	if bc.BarWidth() != 1 { // 3 bars w/ 1 gap = [0][-1][1][-1][2][-1] graph indices
		t.Errorf("BarWidth expected to be 1 ( 3 bars + 1 gap ):%d", bc.BarWidth())
	}
}

func TestBarNoAutoMaxValue(t *testing.T) {
	w := 6
	h := 10
	max := 50.0
	// scale is calculated using origin.Y which is h - 2 when showAxis is true (default)
	scale := float64(h-2) / max
	bc := New(w, h, WithMaxValue(max), WithNoAutoMaxValue())

	bc.Push(BarData{
		Label: "LesserThanMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.1, Style: lipgloss.NewStyle()},
		},
	})
	if bc.MaxValue() != max {
		t.Errorf("MaxValue changed when max value did not:%f", bc.MaxValue())
	}
	if bc.Scale() != scale {
		t.Errorf("Scale changed when max value did not:%f", bc.Scale())
	}

	bc.Push(BarData{
		Label: "GreaterThanMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.2, Style: lipgloss.NewStyle()},
			{Value: 33.3, Style: lipgloss.NewStyle()},
		},
	})
	if bc.MaxValue() != max {
		t.Errorf("MaxValue changed with AutoMaxValue disabled:%f", bc.MaxValue())
	}
	if bc.Scale() != scale {
		t.Errorf("Scale changed with AutoMaxValue disabled:%f", bc.Scale())
	}
}

func TestBarNoAutoBarWidth(t *testing.T) {
	w := 6
	h := 10
	bw := 3
	bc := New(w, h, WithNoAutoBarWidth(), WithBarWidth(bw))

	bc.Push(BarData{
		Label: "LesserThanMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.1, Style: lipgloss.NewStyle()},
		},
	})
	if bc.BarWidth() != bw { // 1 bars w/ 3 bar width and w/ 1 gap = [0][0][0][-1][-1][-1] graph indices
		t.Errorf("BarWidth changed with AutoBarWidth disabled:%d", bc.BarWidth())
	}

	bc.Push(BarData{
		Label: "GreaterThanMaxValue",
		Values: []BarValue{
			{Value: 11.1, Style: lipgloss.NewStyle()},
			{Value: 22.2, Style: lipgloss.NewStyle()},
			{Value: 33.3, Style: lipgloss.NewStyle()},
		},
	})
	if bc.BarWidth() != bw { // 2 bars w/ 3 bar width and w/ 1 gap = [0][0][0][-1][1][1] graph indices
		t.Errorf("BarWidth changed with AutoBarWidth disabled:%d", bc.BarWidth())
	}
}

func TestModelData(t *testing.T) {
	bd := []BarData{
		{Label: "A", Values: []BarValue{{Name: "v", Value: 10}}},
		{Label: "B", Values: []BarValue{{Name: "v", Value: 20}}},
	}
	m := New(20, 10)
	m.PushAll(bd)

	got := m.Data()
	if len(got) != 2 {
		t.Fatalf("Data() len = %d, want 2", len(got))
	}
	if got[0].Label != "A" || got[1].Label != "B" {
		t.Errorf("labels = %q,%q", got[0].Label, got[1].Label)
	}
	if got[0].Values[0].Value != 10 || got[1].Values[0].Value != 20 {
		t.Errorf("values = %v,%v", got[0].Values[0].Value, got[1].Values[0].Value)
	}
}

// letterBars returns n bars labelled A, B, C, ... with values 1, 2, 3, ...
func letterBars(n int) (bars []BarData) {
	for i := range n {
		bars = append(bars, BarData{
			Label:  string(rune('A' + i)),
			Values: []BarValue{{Name: "v", Value: float64(i + 1)}},
		})
	}
	return bars
}

func TestGapNarrowsWhenBarsWouldNotFit(t *testing.T) {
	bars := []BarData{
		{Label: "A", Values: []BarValue{{Value: 1}}},
		{Label: "B", Values: []BarValue{{Value: 2}}},
		{Label: "C", Values: []BarValue{{Value: 4}}},
	}
	h := New(6, 3, WithHorizontalBars(), WithDataSet(bars))
	h.Draw()
	if got, want := h.View(), "A│█   \nB│██  \nC│████"; got != want {
		t.Errorf("three bars in three rows:\n%s\nwant:\n%s", got, want)
	}
	v := New(3, 6, WithDataSet(bars))
	v.Draw()
	if got, want := v.View(), "  █\n  █\n ██\n███\n───\nABC"; got != want {
		t.Errorf("three bars in three columns:\n%s\nwant:\n%s", got, want)
	}
}

// Every bar is drawn, in order, in any chart with a cell for each.
func TestEveryBarIsDrawnWhenThereIsRoom(t *testing.T) {
	const n = 10
	want := "ABCDEFGHIJ"
	for _, gap := range []int{0, 1, 2, 5} {
		for size := n; size <= 60; size++ {
			for _, horizontal := range []bool{true, false} {
				opts := []Option{WithNoAxis(), WithBarGap(gap)}
				w, h := size, 20
				if horizontal {
					opts = append(opts, WithHorizontalBars())
					w, h = 20, size
				}
				m := New(w, h, append(opts, WithDataSet(letterBars(n)))...)
				m.Draw()
				got, last := "", ""
				for i := range size {
					p := canvas.Point{X: i, Y: h - 1} // the foot of a vertical bar
					if horizontal {
						p = canvas.Point{X: 0, Y: i}
					}
					if m.Canvas.Cell(p).Rune != '█' {
						continue
					}
					if l := m.BarDataFromPoint(p).Label; l != last {
						got += l
						last = l
					}
				}
				if got != want {
					t.Fatalf("gap %d, size %d, horizontal %t: drew bars %q, want %q", gap, size, horizontal, got, want)
				}
			}
		}
	}
}

func TestGapNarrowsOnlyAsFarAsNeeded(t *testing.T) {
	for _, tt := range []struct {
		height, gap, width int
	}{
		{4, 0, 1},
		{6, 0, 1},
		{7, 1, 1},
		{10, 2, 1},
		{13, 3, 1}, // the gap asked for
		{17, 3, 2}, // room to spare goes to the bars
	} {
		m := New(20, tt.height, WithHorizontalBars(), WithBarGap(3), WithDataSet(letterBars(4)))
		if m.BarGap() != tt.gap || m.BarWidth() != tt.width {
			t.Errorf("4 bars in %d rows: gap %d, width %d; want gap %d, width %d",
				tt.height, m.BarGap(), m.BarWidth(), tt.gap, tt.width)
		}
	}
}

func TestGapComesBackWithTheRoomForIt(t *testing.T) {
	m := New(20, 10, WithHorizontalBars(), WithDataSet(letterBars(10)))
	if m.BarGap() != 0 {
		t.Errorf("10 bars in 10 rows: gap %d, want 0", m.BarGap())
	}
	m.Resize(20, 19)
	if m.BarGap() != 1 || m.BarWidth() != 1 {
		t.Errorf("10 bars in 19 rows: gap %d, width %d; want 1, 1", m.BarGap(), m.BarWidth())
	}
}

func TestFixedBarWidthKeepsItsGap(t *testing.T) {
	m := New(20, 10, WithHorizontalBars(), WithNoAutoBarWidth(), WithBarWidth(1), WithBarGap(2), WithDataSet(letterBars(10)))
	if m.BarGap() != 2 || m.BarWidth() != 1 {
		t.Errorf("gap %d, width %d; want the 2 and 1 asked for", m.BarGap(), m.BarWidth())
	}
}

// A value may use the gap beside its bar, so not a gap that has gone.
func TestValuesDoNotUseANarrowedGap(t *testing.T) {
	label := func(v float64) string { return fmt.Sprintf("%.0f!", v) }
	m := New(3, 8, WithMaxValue(6), WithNoAutoMaxValue(), WithValueLabels(label), WithDataSet(letterBars(3)))
	m.Draw()
	if got := m.View(); strings.Contains(got, "!") {
		t.Errorf("a value two columns wide is drawn over the next bar's column:\n%s", got)
	}
}
