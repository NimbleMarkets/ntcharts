// ntcharts - Copyright (c) 2024 Neomantra Corp.

package timeserieslinechart

import (
	"math"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

func TestHourTimeLabelFormatterRoundsToNearestMillisecond(t *testing.T) {
	f := HourTimeLabelFormatter()
	base := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

	v := float64(base.Add(-400*time.Microsecond).UnixMilli())/1e3 + 0.0006
	if got, want := f(0, v), "03:04:05"; got != want {
		t.Fatalf("HourTimeLabelFormatter() = %q, want %q", got, want)
	}
}

func TestDateTimeLabelFormatterRoundsToNearestMillisecond(t *testing.T) {
	f := DateTimeLabelFormatter()
	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	v := float64(base.Add(-400*time.Microsecond).UnixMilli())/1e3 + 0.0006
	if got, want := f(0, v), "'26 01/01"; got != want {
		t.Fatalf("DateTimeLabelFormatter() = %q, want %q", got, want)
	}
}

// When xStep == 0 the X axis is hidden, GraphHeight() == h, but
// Origin().Y == h-1. The Y scale factor must use GraphHeight() (matching
// the streamlinechart #7 fix) so pushed values don't lose a row of resolution.
func TestNewDataSet_YScaleUsesGraphHeight_WhenXStepZero(t *testing.T) {
	const h = 10
	m := New(20, h, WithXYSteps(0, 2))

	if m.GraphHeight() != h {
		t.Fatalf("precondition: expected GraphHeight=%d with xStep=0, got %d", h, m.GraphHeight())
	}
	if m.Origin().Y != h-1 {
		t.Fatalf("precondition: expected Origin().Y=%d, got %d", h-1, m.Origin().Y)
	}

	want := float64(m.GraphHeight()) / (m.ViewMaxY() - m.ViewMinY())
	got := m.dSets[DefaultDataSetName].tBuf.Scale().Y
	if got != want {
		t.Fatalf("newDataSet Y scale = %v, want %v (GraphHeight()/range, not Origin().Y/range)", got, want)
	}
}

// rescaleData (called by SetViewYRange/Resize/etc.) must apply the same
// GraphHeight()-based factor.
func TestRescaleData_YScaleUsesGraphHeight_WhenXStepZero(t *testing.T) {
	const h = 10
	m := New(20, h, WithXYSteps(0, 2), WithYRange(0, 10))

	m.SetViewYRange(0, 5)

	want := float64(m.GraphHeight()) / (m.ViewMaxY() - m.ViewMinY())
	got := m.dSets[DefaultDataSetName].tBuf.Scale().Y
	if got != want {
		t.Fatalf("rescaled Y scale = %v, want %v", got, want)
	}
}

func TestPushPreservesMillisecondResolution(t *testing.T) {
	m := New(40, 10)
	start := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	end := start.Add(20 * time.Millisecond)
	m.SetTimeRange(start, end)
	m.SetViewTimeRange(start, end)

	m.Push(TimePoint{Time: start.Add(1 * time.Millisecond), Value: 1})
	m.Push(TimePoint{Time: start.Add(2 * time.Millisecond), Value: 2})

	raw := m.dSets[DefaultDataSetName].tBuf.ReadAllRaw()
	if len(raw) != 2 {
		t.Fatalf("expected 2 raw points, got %d", len(raw))
	}

	firstMillis := int64(math.Round(raw[0].X * 1e3))
	secondMillis := int64(math.Round(raw[1].X * 1e3))
	if diff := secondMillis - firstMillis; diff != 1 {
		t.Fatalf("rounded raw X diff = %dms, want 1ms", diff)
	}
}

// A data set without points draws nothing, and must not keep the data sets
// named after it off the chart.
func TestDrawDataSetsSkipsEmptyDataSets(t *testing.T) {
	base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	newChart := func() Model {
		m := New(40, 10, WithTimeRange(base, base.Add(4*time.Minute)), WithYRange(0, 10))
		m.SetDataSetStyle("styled", lipgloss.NewStyle())
		m.PushDataSet("cleared", TimePoint{base, 5})
		m.ClearDataSet("cleared")
		m.PushDataSet("trimmed", TimePoint{base, 5})
		m.TrimBefore(base.Add(time.Second))
		for i, v := range []float64{1, 7, 3, 9} {
			at := base.Add(time.Duration(i+1) * time.Minute)
			m.PushDataSet("a", TimePoint{at, v})
			m.PushDataSet("b", TimePoint{at, 10 - v})
		}
		return m
	}
	for _, draw := range []struct {
		name string
		do   func(*Model, []string)
	}{
		{"line", (*Model).DrawDataSets},
		{"braille", (*Model).DrawBrailleDataSets},
	} {
		view := func(names ...string) string {
			m := newChart()
			draw.do(&m, names)
			return m.View()
		}
		axes, want := view("missing"), view("a", "b")
		if want == axes {
			t.Fatalf("%s: no data drawn", draw.name)
		}
		for _, names := range [][]string{
			{"styled", "a", "b"},
			{"cleared", "a", "b"},
			{"trimmed", "a", "b"},
			{"a", "styled", "b"},
			{"a", "b", "styled"},
			{"styled", "cleared", "a", "trimmed", "b"},
		} {
			if got := view(names...); got != want {
				t.Errorf("%s: drawing %v gave\n%s\nwant\n%s", draw.name, names, got, want)
			}
		}
		if got := view("styled", "cleared"); got != axes {
			t.Errorf("%s: empty data sets gave\n%s\nwant\n%s", draw.name, got, axes)
		}
	}
}
