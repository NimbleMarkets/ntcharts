// ntcharts - Copyright (c) 2026 Neomantra Corp.

package spec

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/charmbracelet/x/ansi"
)

func TestBulletTargetsAtLabelBoundary(t *testing.T) {
	for _, tc := range []struct {
		width  int
		target float64
	}{{44, 298}, {72, 292}, {20, 332}} {
		for _, sign := range []float64{1, -1} {
			s := Spec{Type: ChartTypeBar, Width: tc.width, Height: 6, XAxis: XAxis{Labels: []string{"Anna"}},
				Data:       Data{Series: []Series{{Name: "sales", Values: []DataPoint{{Y: sign * 284}}}}},
				Options:    Options{Orientation: OrientationHorizontal, ShowValues: true},
				References: []Reference{{Category: "Anna", Value: tc.target * sign}}}
			want := "284"
			if sign < 0 {
				want = "-284"
			}
			if got := view(t, s); !strings.Contains(got, want) || !strings.Contains(got, "┃") {
				t.Errorf("%d columns, target %v: missing label or marker\n%s", tc.width, tc.target*sign, got)
			}
		}
	}
}

func TestRangeRowBudgetAndResize(t *testing.T) {
	s := Spec{Type: ChartTypeBar, Width: 20, Height: 8, XAxis: XAxis{Labels: []string{"A", "B", "C", "D", "E", "F"}},
		Options: Options{Orientation: OrientationHorizontal}, Data: Data{Series: []Series{{Name: "tasks"}}}}
	for i := range s.XAxis.Labels {
		s.Data.Series[0].Values = append(s.Data.Series[0].Values, DataPoint{Y0: f64(float64(i)), Y: float64(i + 1)})
	}
	b, err := Build(s)
	if err != nil {
		t.Fatal(err)
	}
	m := b.(*RangeBarModel)
	before := m.View()
	m.Resize(20, 4)
	if strings.Contains(ansi.Strip(m.View()), "█") {
		t.Fatal("overlapping tasks drawn")
	}
	m.Resize(20, 8)
	if m.View() != before {
		t.Fatal("resize changed layout")
	}
	s.Height = 4
	if _, err := Build(s); err == nil {
		t.Fatal("accepted six categories in two rows")
	}
}

func TestReversedPositionalCategories(t *testing.T) {
	for _, kind := range []ChartType{ChartTypeLine, ChartTypeScatter, ChartTypeBar} {
		pts := []DataPoint{{Y: 10, Mark: meta("a")}, {Y: 90, Mark: meta("b")}}
		if kind == ChartTypeBar {
			pts[0].Y0 = f64(0)
			pts[1].Y0 = f64(0)
		}
		s := Spec{Type: kind, Width: 42, Height: 12, XAxis: XAxis{Type: XAxisCategory, Labels: []string{"A", "B"}, Reverse: true},
			Data: Data{Series: []Series{{Name: "v", Values: pts}}}}
		m, err := BuildInteractive(s)
		if err != nil {
			t.Fatal(err)
		}
		pts[0].X = "A"
		pts[1].X = "B"
		if want, got := view(t, s), ansi.Strip(m.View()); want != got {
			t.Fatalf("%s: positional and explicit categories differ\n%s\n%s", kind, want, got)
		}
		for pt, ids := range m.cells {
			for _, id := range ids {
				if m.marks[id].ID == "a" && pt.X < 20 {
					t.Fatalf("%s: wrong category hit at %v", kind, pt)
				}
			}
		}
	}
}

func TestRangeHitsIncludeWhiskersAndUniqueEndpoints(t *testing.T) {
	for _, dir := range []string{OrientationHorizontal, OrientationVertical} {
		for _, p := range []DataPoint{
			{Y0: f64(1), Y: 8, StartSymbol: "○", EndSymbol: "•"},
			{Y0: f64(5), Y: 5, StartSymbol: "○", EndSymbol: "•"},
			{Low: f64(-3), Y0: f64(1), Mid: f64(4), Y: 8, High: f64(12)},
		} {
			s := Spec{Type: ChartTypeBar, Width: 40, Height: 16, XAxis: XAxis{Labels: []string{"A"}, Show: boolPtr(false)},
				YAxis: YAxis{Show: boolPtr(false)}, Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{p}}}}, Options: Options{Orientation: dir}}
			m, err := BuildInteractive(s)
			if err != nil {
				t.Fatal(err)
			}
			for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
				for x, r := range []rune(row) {
					if r == ' ' {
						continue
					}
					if got := m.HitTest(canvas.Point{X: x, Y: y}); len(got) != 1 {
						t.Fatalf("%s %c at %d,%d: %v", dir, r, x, y, got)
					}
				}
			}
		}
	}
}

func TestComboPickingFollowsPaintOrder(t *testing.T) {
	for _, lineFirst := range []bool{true, false} {
		bar := Series{Name: "bar", Type: "bar", Values: []DataPoint{{Y: 100, Mark: meta("a")}, {Y: 0, Mark: meta("zero")}}}
		line := Series{Name: "line", Type: "line", YAxis: YAxisRight, Values: []DataPoint{{Y: 50, Mark: meta("b")}, {Y: 60, Mark: meta("c")}}}
		s := Spec{Type: ChartTypeBar, Width: 44, Height: 12, XAxis: XAxis{Labels: []string{"A", "B"}},
			Y2Axis: &YAxis{Min: f64(0), Max: f64(100)}, Data: Data{Series: []Series{bar, line}}}
		if lineFirst {
			s.Data.Series = []Series{line, bar}
		}
		m, err := BuildInteractive(s)
		if err != nil {
			t.Fatal(err)
		}
		overlap := canvas.Point{X: -1}
		for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
			for x, r := range []rune(row) {
				if r < 0x2801 || r > 0x28ff {
					continue
				}
				pt := canvas.Point{X: x, Y: y}
				hits := m.HitTest(pt)
				if len(hits) == 0 || hits[len(hits)-1].ID == "a" {
					t.Fatalf("unpickable line %v: %v", pt, hits)
				}
				if len(hits) == 2 && hits[0].ID == "a" {
					overlap = pt
				}
			}
		}
		if overlap.X < 0 {
			t.Fatal("missing overlap")
		}
		for _, want := range []string{"b", "a"} {
			m.Update(tea.MouseClickMsg{X: overlap.X, Y: overlap.Y, Button: tea.MouseLeft})
			if f, ok := m.Focused(); !ok || f.ID != want {
				t.Fatalf("click selected %v, want %s", f, want)
			}
		}
	}
}

func TestBrailleStrokePicking(t *testing.T) {
	for _, kind := range []string{"category", "value", "time"} {
		s := Spec{Type: ChartTypeLine, Width: 44, Height: 15, YAxis: YAxis{Min: f64(0), Max: f64(10)}, Data: Data{Series: []Series{{Name: "v", Values: []DataPoint{{X: 1., Y: 4}, {X: 2., Y: 8}}}}}}
		pts := s.Data.Series[0].Values
		switch kind {
		case "category":
			s.XAxis = XAxis{Type: XAxisCategory, Labels: []string{"A", "B"}}
			pts[0].X, pts[1].X = "A", "B"
			pts[1].Y = 4
			s.Data.Series[0].Symbol = "•"
		case "time":
			s.Type = ChartTypeTimeSeries
			pts[0].X, pts[1].X = "2026-01-01", "2026-01-02"
		}
		m, err := BuildInteractive(s)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for y, row := range strings.Split(ansi.Strip(m.View()), "\n") {
			for x, r := range []rune(row) {
				if r < 0x2801 || r > 0x28ff {
					continue
				}
				count++
				if kind == "category" && !strings.Contains(row, "•") {
					t.Fatalf("detached path: %s", m.View())
				}
				if hits := m.HitTest(canvas.Point{X: x, Y: y}); len(hits) != 1 {
					t.Fatalf("%s: %d,%d hits %v", kind, x, y, hits)
				}
			}
		}
		if count < 5 {
			t.Fatalf("%s: no path", kind)
		}
	}
}

func TestPinnedBulletNeverPrintsPartialCurrency(t *testing.T) {
	s := Spec{Type: ChartTypeBar, Width: 44, Height: 6, XAxis: XAxis{Labels: []string{"A"}},
		YAxis:      YAxis{Min: f64(0), Max: f64(400), Format: Format{Kind: "currency", Currency: "USD "}},
		Data:       Data{Series: []Series{{Name: "sales", Values: []DataPoint{{Y: 284}}}}},
		Options:    Options{Orientation: OrientationHorizontal, ShowValues: true},
		References: []Reference{{Category: "A"}}}
	for goal := 285; goal <= 400; goal += 3 {
		s.References[0].Value = float64(goal)
		got := view(t, s)
		rest := strings.ReplaceAll(got, "USD 284.00", "")
		if strings.ContainsAny(rest, "USD0123456789.") || !strings.Contains(got, "┃") {
			t.Fatalf("goal %d: broken currency label or missing target\n%s", goal, got)
		}
	}
}

func TestWaterfallLabelsClearOtherBars(t *testing.T) {
	s := Spec{Type: ChartTypeBar, Width: 20, Height: 5, XAxis: XAxis{Labels: []string{"A", "B", "C", "D", "E", "F"}},
		YAxis: YAxis{Format: Format{Kind: "currency"}}, Options: Options{ShowValues: true},
		Data: Data{Series: []Series{{Name: "steps", Values: []DataPoint{
			{Y0: f64(0), Y: 1000}, {Y0: f64(1000), Y: 600}, {Y0: f64(600), Y: 420},
			{Y0: f64(420), Y: 250}, {Y0: f64(250), Y: 170}, {Y0: f64(0), Y: 170},
		}}}}}
	labelled := view(t, s)
	s.Options.ShowValues = false
	plain := view(t, s)
	if strings.Count(labelled, "█") != strings.Count(plain, "█") {
		t.Fatalf("label hides bar\n%s", labelled)
	}
	for _, row := range strings.Split(labelled, "\n") {
		_, plot, found := strings.Cut(row, "│")
		if !found {
			continue
		}
		for _, v := range []string{"$1000.00", "$600.00", "$420.00", "$250.00", "$170.00"} {
			plot = strings.ReplaceAll(plot, v, "")
		}
		if strings.ContainsAny(plot, "$0123456789.") {
			t.Fatalf("truncated label\n%s", labelled)
		}
	}
}

func TestReversedRankNiceTicksAlignOnTallAndShortPanes(t *testing.T) {
	zero := 0
	makeSpec := func(h int) Spec {
		return Spec{
			Type:    ChartTypeLine,
			Width:   56,
			Height:  h,
			XAxis:   XAxis{Type: XAxisCategory, Labels: []string{"2012", "2016", "2020", "2024"}},
			YAxis:   YAxis{Min: f64(1), Max: f64(5), Reverse: true, Format: Format{Kind: "number", Precision: &zero}},
			Options: Options{NiceTicks: true},
			Data: Data{Series: []Series{
				{Name: "r1", Symbol: "•", Values: []DataPoint{{X: "2012", Y: 1}, {X: "2024", Y: 1}}},
				{Name: "r2", Symbol: "•", Values: []DataPoint{{X: "2012", Y: 2}, {X: "2024", Y: 2}}},
				{Name: "r3", Symbol: "•", Values: []DataPoint{{X: "2012", Y: 3}, {X: "2024", Y: 3}}},
			}},
		}
	}
	short := view(t, makeSpec(8))
	for _, row := range strings.Split(short, "\n") {
		if label, _, ok := strings.Cut(row, "│"); ok && strings.TrimSpace(label) == "0" {
			t.Fatalf("short reversed rank axis invented rank 0:\n%s", short)
		}
	}
	for _, h := range []int{21, 22} {
		tall := view(t, makeSpec(h))
		rows := strings.Split(tall, "\n")
		if !strings.Contains(rows[0], "1│") || !strings.Contains(rows[0], "•") {
			t.Fatalf("h=%d: tall reversed rank 1 label drifted off top rank row:\n%s", h, tall)
		}
		r2Label, r2Dot, r3Label, r3Dot := -1, -1, -1, -1
		for idx, row := range rows {
			if strings.Contains(row, "2│") {
				r2Label = idx
			}
			if strings.Contains(row, "3│") {
				r3Label = idx
			}
			if idx > 0 && idx < 7 && strings.Contains(row, "•") {
				r2Dot = idx
			}
			if idx >= 7 && strings.Contains(row, "•") {
				r3Dot = idx
			}
		}
		abs := func(n int) int {
			if n < 0 {
				return -n
			}
			return n
		}
		if r2Label < 0 || r2Dot < 0 || abs(r2Label-r2Dot) > 1 || r3Label < 0 || r3Dot < 0 || abs(r3Label-r3Dot) > 1 {
			t.Fatalf("h=%d: tall reversed rank labels misaligned (r2=%d/%d, r3=%d/%d):\n%s", h, r2Label, r2Dot, r3Label, r3Dot, tall)
		}
	}
}

func TestSelectedBulletTargetContrastAndLineOverlapDimming(t *testing.T) {
	// 1. Selected bullet bar keeps high-contrast target marker on accent background.
	bullet := Spec{
		Type:       ChartTypeBar,
		Width:      44,
		Height:     6,
		XAxis:      XAxis{Labels: []string{"Frank"}},
		YAxis:      YAxis{Min: f64(0)},
		Data:       Data{Series: []Series{{Name: "sales", Color: "#2f855a", Values: []DataPoint{{X: "Frank", Y: 226, Mark: meta("frank")}}}}},
		References: []Reference{{Category: "Frank", Value: 210}},
		Options:    Options{Orientation: OrientationHorizontal, ShowValues: true},
	}
	bm, err := BuildInteractive(bullet)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Highlight("frank"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ansi.Strip(bm.View()), "┃") {
		t.Fatalf("missing target marker in selected bullet bar:\n%s", ansi.Strip(bm.View()))
	}
	bc := bm.model.(interface{ View() string })
	_ = bc
	// Verify raw ANSI does not pair yellow foreground with old green #2f855a (47;133;90) background on ┃.
	if strings.Contains(bm.View(), "48;2;47;133;90") {
		t.Fatalf("selected bullet target retained unselected green background: %q", bm.View())
	}

	// 2. Combo line crossing over bar dims/brightens according to line vs bar selection.
	combo := Spec{
		Type:   ChartTypeBar,
		Width:  44,
		Height: 12,
		XAxis:  XAxis{Labels: []string{"A", "B"}},
		Y2Axis: &YAxis{Min: f64(0), Max: f64(100)},
		Data: Data{Series: []Series{
			{Name: "bar", Type: "bar", Color: "#4e79a7", Values: []DataPoint{{Y: 100, Mark: meta("barA")}, {Y: 100, Mark: meta("barB")}}},
			{Name: "line", Type: "line", Color: "#f28e2c", YAxis: YAxisRight, Values: []DataPoint{{Y: 50, Mark: meta("lineA")}, {Y: 50, Mark: meta("lineB")}}},
		}},
	}
	cm, err := BuildInteractive(combo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cm.Highlight("lineA"); err != nil {
		t.Fatal(err)
	}
	// Crossing Braille cells must stay bright (not faint) when lineA is selected.
	if strings.Contains(cm.View(), "\x1b[2;38;2;242;142;44") {
		t.Fatalf("selected combo line stroke was dimmed over unselected bar: %q", cm.View())
	}
	// Conversely, selecting barA must dim the unselected line stroke where it crosses the bar.
	cm.Clear()
	if _, err := cm.Highlight("barA"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cm.View(), "\x1b[2;38;2;242;142;44") {
		t.Fatalf("unselected combo line stroke was not dimmed over selected bar: %q", cm.View())
	}

	// 3. Uncolored multi-series line chart dims the unselected series.
	uncolored := Spec{
		Type:   ChartTypeLine,
		Width:  40,
		Height: 10,
		YAxis:  YAxis{Min: f64(0), Max: f64(10)},
		Data: Data{Series: []Series{
			{Name: "top", Values: []DataPoint{{X: 0., Y: 9, Mark: meta("t0")}, {X: 10., Y: 9, Mark: meta("t1")}}},
			{Name: "bot", Values: []DataPoint{{X: 0., Y: 1, Mark: meta("b0")}, {X: 10., Y: 1, Mark: meta("b1")}}},
		}},
	}
	um, err := BuildInteractive(uncolored)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := um.Highlight("t0"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(um.View(), "\x1b[2m") && !strings.Contains(um.View(), "\x1b[2;") {
		t.Fatalf("unselected uncolored line series did not dim: %q", um.View())
	}
}
