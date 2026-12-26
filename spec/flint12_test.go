// ntcharts - Copyright (c) 2026 Neomantra Corp.

package spec

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func boolPtr(b bool) *bool { return &b }

func TestNumericLineXPinsAndReverseAxes(t *testing.T) {
	// Numeric line with fitted X pins (1990..2020) does not force 0 onto the X axis.
	s := Spec{
		Type:   ChartTypeLine,
		Width:  40,
		Height: 10,
		XAxis:  XAxis{Min: f64(1990), Max: f64(2020)},
		YAxis:  YAxis{Min: f64(1), Max: f64(5), Reverse: true},
		Data: Data{Series: []Series{
			{Name: "rank", Symbol: "•", Values: []DataPoint{{X: 1990.0, Y: 1}, {X: 2005.0, Y: 3}, {X: 2020.0, Y: 5}}},
		}},
	}
	v := view(t, s)
	if !strings.Contains(v, "1990") || !strings.Contains(v, "2020") {
		t.Fatalf("expected pinned X labels 1990 and 2020:\n%s", v)
	}
	if !strings.Contains(v, "•") {
		t.Fatalf("expected line vertex symbol •:\n%s", v)
	}
	// With YAxis.Reverse, rank 1 must sit above rank 5 on the Y axis.
	labels := yLabels(v)
	if len(labels) < 2 || labels[0] != "1" || labels[len(labels)-1] != "5" {
		t.Fatalf("expected reversed Y labels 1..5 top-to-bottom, got %v:\n%s", labels, v)
	}
}

func TestAxisVisibilityControls(t *testing.T) {
	s := Spec{
		Type:   ChartTypeLine,
		Width:  32,
		Height: 8,
		XAxis:  XAxis{ShowLabels: boolPtr(false)},
		YAxis:  YAxis{Show: boolPtr(false)},
		Data: Data{Series: []Series{
			{Name: "a", Values: []DataPoint{{X: 0.0, Y: 10}, {X: 10.0, Y: 50}}},
		}},
	}
	v := view(t, s)
	if strings.Contains(v, "│") {
		t.Fatalf("YAxis.Show=false should hide vertical Y axis rule:\n%s", v)
	}
	if !strings.Contains(v, "─") {
		t.Fatalf("XAxis.ShowLabels=false should keep horizontal X axis rule:\n%s", v)
	}
	if last := strings.TrimSpace(lastLine(v)); last != "" {
		t.Fatalf("XAxis.ShowLabels=false should suppress X tick labels, got %q", last)
	}
}

func TestReferencesAndBulletTargets(t *testing.T) {
	// Line chart with horizontal Y reference rule + label.
	line := Spec{
		Type:   ChartTypeLine,
		Width:  40,
		Height: 10,
		References: []Reference{
			{Axis: ReferenceAxisY, Value: 80, Label: "Goal"},
		},
		Data: Data{Series: []Series{
			{Name: "v", Values: []DataPoint{{X: 0.0, Y: 20}, {X: 10.0, Y: 60}}},
		}},
	}
	lv := view(t, line)
	if !strings.Contains(lv, "┄") || !strings.Contains(lv, "Goal") {
		t.Fatalf("expected reference rule ┄ and Goal label (with range widened to 80):\n%s", lv)
	}

	// Horizontal Bullet Chart with per-category target markers.
	bullet := Spec{
		Type:    ChartTypeBar,
		Width:   44,
		Height:  6,
		XAxis:   XAxis{Labels: []string{"Revenue", "Profit"}},
		Options: Options{Orientation: OrientationHorizontal, ShowValues: true},
		References: []Reference{
			{Category: "Revenue", Value: 250},
			{Category: "Profit", Value: 100},
		},
		Data: Data{Series: []Series{
			{Name: "actual", Values: []DataPoint{{Y: 275}, {Y: 85}}},
		}},
	}
	bv := view(t, bullet)
	if !strings.Contains(bv, "┃") {
		t.Fatalf("expected horizontal bullet target marker ┃:\n%s", bv)
	}
}

// Targets are placed from the bars' width and gap, so they have to follow the
// gap as drawn when a short chart has no room for the usual one.
func TestTargetsStayOnTheirBarsInAShortChart(t *testing.T) {
	v := view(t, Spec{
		Type:    ChartTypeBar,
		Width:   20,
		Height:  3,
		XAxis:   XAxis{Labels: []string{"A", "B", "C"}},
		Options: Options{Orientation: OrientationHorizontal},
		References: []Reference{
			{Category: "A", Value: 10},
			{Category: "C", Value: 10},
		},
		Data: Data{Series: []Series{
			{Name: "actual", Values: []DataPoint{{Y: 4}, {Y: 10}, {Y: 6}}},
		}},
	})
	rows := strings.Split(v, "\n")
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3:\n%s", len(rows), v)
	}
	for i, want := range []bool{true, false, true} {
		if !strings.Contains(rows[i], "█") {
			t.Errorf("row %d has no bar:\n%s", i, v)
		}
		if got := strings.Contains(rows[i], "┃"); got != want {
			t.Errorf("row %d has a target: %t, want %t:\n%s", i, got, want, v)
		}
	}
}

func TestSteppedHeatmapBreaks(t *testing.T) {
	s := Spec{
		Type:   ChartTypeHeatmap,
		Width:  20,
		Height: 6,
		Heat: &HeatData{
			Breaks: []float64{0, 10},
			Cells: []HeatCell{
				{X: 0, Y: 0, Z: -5},
				{X: 1, Y: 0, Z: 4},
				{X: 2, Y: 0, Z: 100},
			},
		},
		Theme: Theme{Gradient: []string{"#2166ac", "#f7f7f7", "#b2182b"}},
	}
	raw := rawView(t, s)
	if strings.TrimSpace(ansi.Strip(raw)) == "" && len(raw) == 0 {
		t.Fatal("expected non-empty stepped heatmap output")
	}

	// Non-ascending breaks fail Validate.
	bad := s
	bad.Heat = &HeatData{Breaks: []float64{10, 5}, Cells: s.Heat.Cells}
	if err := bad.Validate(); err == nil {
		t.Fatal("expected Validate error for non-ascending heat breaks")
	}
}

func TestRangeBarsWaterfallGanttBoxplotAndRangedDot(t *testing.T) {
	// Vertical Waterfall + Boxplot whiskers/median.
	wf := Spec{
		Type:    ChartTypeBar,
		Width:   48,
		Height:  12,
		XAxis:   XAxis{Labels: []string{"Start", "Sales", "Costs", "Net"}},
		Options: Options{NiceTicks: true, ShowValues: true},
		Data: Data{Series: []Series{
			{Name: "Gain", Color: "#2a9d8f", Values: []DataPoint{{X: "Sales", Y0: f64(100), Y: 160}}},
			{Name: "Loss", Color: "#e76f51", Values: []DataPoint{{X: "Costs", Y0: f64(160), Y: 125}}},
			{Name: "Total", Color: "#4e79a7", Values: []DataPoint{{X: "Start", Y0: f64(0), Y: 100}, {X: "Net", Y0: f64(0), Y: 125}}},
		}},
	}
	wv := view(t, wf)
	if !strings.Contains(wv, "█") || !strings.Contains(wv, "Sales") || !strings.Contains(wv, "Net") {
		t.Fatalf("unexpected waterfall view:\n%s", wv)
	}

	// Horizontal Ranged Dot Plot.
	rd := Spec{
		Type:    ChartTypeBar,
		Width:   48,
		Height:  8,
		XAxis:   XAxis{Labels: []string{"Alpha", "Beta"}},
		Options: Options{Orientation: OrientationHorizontal, NiceTicks: true},
		Data: Data{Series: []Series{
			{Name: "change", Values: []DataPoint{
				{X: "Alpha", Y0: f64(20), Y: 75, StartSymbol: "○", EndSymbol: "•", Mark: meta("alpha")},
				{X: "Beta", Y0: f64(35), Y: 60, StartSymbol: "○", EndSymbol: "•", Mark: meta("beta")},
			}},
		}},
	}
	rv := view(t, rd)
	if !strings.Contains(rv, "○") || !strings.Contains(rv, "•") || !strings.Contains(rv, "─") {
		t.Fatalf("expected horizontal ranged dot ○───•:\n%s", rv)
	}

	// Boxplot with whiskers and median.
	bp := Spec{
		Type:    ChartTypeBar,
		Width:   40,
		Height:  12,
		XAxis:   XAxis{Labels: []string{"A", "B"}},
		Options: Options{NiceTicks: true},
		Data: Data{Series: []Series{
			{Name: "dist", Values: []DataPoint{
				{X: "A", Low: f64(10), Y0: f64(25), Mid: f64(35), Y: 50, High: f64(70)},
				{X: "B", Low: f64(20), Y0: f64(30), Mid: f64(45), Y: 60, High: f64(80)},
			}},
		}},
	}
	bv := view(t, bp)
	if !strings.Contains(bv, "━") || !strings.Contains(bv, "█") {
		t.Fatalf("expected boxplot IQR block and median rule:\n%s", bv)
	}
}

func TestInteractiveLineTimeSeriesComboAndRangeBars(t *testing.T) {
	catLine := Spec{
		Type:   ChartTypeLine,
		Width:  44,
		Height: 12,
		XAxis:  XAxis{Type: XAxisCategory, Labels: []string{"Q1", "Q2", "Q3"}},
		Data: Data{Series: []Series{
			{Name: "A", Color: "#4e79a7", Values: []DataPoint{{X: "Q1", Y: 10, Mark: meta("a1")}, {X: "Q2", Y: 25, Mark: meta("a2")}, {X: "Q3", Y: 40, Mark: meta("a3")}}},
			{Name: "B", Color: "#f28e2b", Values: []DataPoint{{X: "Q1", Y: 30, Mark: meta("b1")}, {X: "Q2", Y: 20, Mark: meta("b2")}, {X: "Q3", Y: 15, Mark: meta("b3")}}},
		}},
	}
	ts := Spec{
		Type:   ChartTypeTimeSeries,
		Width:  44,
		Height: 12,
		Data: Data{Series: []Series{
			{Name: "ts", Color: "#59a14f", Values: []DataPoint{
				{X: "2026-01-01T00:00:00Z", Y: 10, Mark: meta("t1")},
				{X: "2026-01-02T00:00:00Z", Y: 20, Mark: meta("t2")},
			}},
		}},
	}
	combo := Spec{
		Type:   ChartTypeBar,
		Width:  44,
		Height: 12,
		XAxis:  XAxis{Labels: []string{"Q1", "Q2"}},
		Y2Axis: &YAxis{Min: f64(0), Max: f64(100)},
		Data: Data{Series: []Series{
			{Name: "rev", Type: "bar", Values: []DataPoint{{X: "Q1", Y: 30, Mark: meta("c1")}, {X: "Q2", Y: 50, Mark: meta("c2")}}},
			{Name: "pct", Type: "line", YAxis: YAxisRight, Values: []DataPoint{{X: "Q1", Y: 20, Mark: meta("c3")}, {X: "Q2", Y: 80, Mark: meta("c4")}}},
		}},
	}
	rangeBar := Spec{
		Type:   ChartTypeBar,
		Width:  44,
		Height: 12,
		XAxis:  XAxis{Labels: []string{"Start", "Gain"}},
		Data: Data{Series: []Series{
			{Name: "wf", Values: []DataPoint{{X: "Start", Y0: f64(0), Y: 50, Mark: meta("r1")}, {X: "Gain", Y0: f64(50), Y: 90, Mark: meta("r2")}}},
		}},
	}

	for name, s := range map[string]Spec{
		"catLine":  catLine,
		"ts":       ts,
		"combo":    combo,
		"rangeBar": rangeBar,
	} {
		t.Run(name, func(t *testing.T) {
			im, err := BuildInteractive(s)
			if err != nil {
				t.Fatalf("BuildInteractive failed: %v", err)
			}
			firstID := im.Marks()[0].ID
			cmd := im.Update(tea.KeyPressMsg{Code: tea.KeyTab})
			if cmd == nil {
				t.Fatal("expected inspection event")
			}
			if _, err := im.Highlight(firstID); err != nil {
				t.Fatalf("Highlight(%s): %v", firstID, err)
			}
			if !strings.Contains(ansi.Strip(im.View()), "@") && !strings.Contains(ansi.Strip(im.View()), "*") {
				t.Fatalf("expected selection badge:\n%s", ansi.Strip(im.View()))
			}
			im.Clear()
			if err := im.Resize(52, 14); err != nil {
				t.Fatalf("Resize: %v", err)
			}
		})
	}
}

func TestBulletTargetDoesNotClobberHorizontalValueLabel(t *testing.T) {
	s := Spec{
		Type:   ChartTypeBar,
		Width:  72,
		Height: 8,
		XAxis:  XAxis{Type: "category", Labels: []string{"Anna", "Diego"}},
		YAxis:  YAxis{Min: f64(0)},
		Data: Data{Series: []Series{
			{Name: "sales", Values: []DataPoint{
				{X: "Anna", Y: 284},
				{X: "Diego", Y: 305},
			}},
		}},
		References: []Reference{
			{Axis: ReferenceAxisY, Category: "Anna", Value: 300},
			{Axis: ReferenceAxisY, Category: "Diego", Value: 280},
		},
		Options: Options{Orientation: OrientationHorizontal, ShowValues: true},
	}
	plain := view(t, s)
	if !strings.Contains(plain, "┃") || !strings.Contains(plain, "284") {
		t.Fatalf("expected intact 284 value label beside ┃ target marker, got:\n%s", plain)
	}
}
