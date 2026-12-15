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
