package linechart

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// returns runs f and fails the test if it has not returned in a second.
func returns(t *testing.T, name string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("%s did not return", name)
	}
}

func TestNiceTicksReturnOnExtremeRanges(t *testing.T) {
	format := func(_ int, v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	for _, r := range [][2]float64{
		{-1e308, 1e308},                     // span overflows to +Inf
		{-math.MaxFloat64, math.MaxFloat64}, // as above, at the limit
		{0, math.MaxFloat64},                // widening overflows
		{1e16, 1e16 + 2},                    // multiples of the stride are not distinct floats
		{1e300, 1e300 * (1 + 1e-15)},        // as above, far from zero
		{0, 5e-324},                         // span / cells underflows to zero
		{-5e-324, 5e-324},                   // strides underflow to zero
		{math.Inf(-1), math.Inf(1)},         // not a range
		{0, math.NaN()},                     // not a range
	} {
		name := strconv.FormatFloat(r[0], 'g', -1, 64) + ".." + strconv.FormatFloat(r[1], 'g', -1, 64)
		returns(t, "NiceRange "+name, func() {
			lo, hi := NiceRange(r[0], r[1], 8, 2)
			if math.IsInf(r[0], 0) || math.IsInf(r[1], 0) || math.IsNaN(r[1]) {
				return
			}
			if math.IsInf(lo, 0) || math.IsInf(hi, 0) || math.IsNaN(lo) || math.IsNaN(hi) || lo > r[0] || hi < r[1] {
				t.Errorf("NiceRange(%s) = %v, %v", name, lo, hi)
			}
		})
		returns(t, "niceAxis.ticks "+name, func() {
			for _, x := range []bool{false, true} {
				ticks := niceAxis{min: r[0], max: r[1], size: 40, last: 40, step: 2, format: format, labelCells: x}.ticks()
				if len(ticks) > 41 {
					t.Errorf("%s: %d ticks on 41 cells", name, len(ticks))
				}
			}
		})
	}
}

func TestNiceTicksExtremeXLabelsBothEnds(t *testing.T) {
	m := New(50, 10, 1e16, 1e16+2, 0, 10,
		WithXLabelFormatter(func(_ int, v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) }),
		WithNiceTicks(true, true),
	)
	m.DrawXYAxisAndLabel()
	lines := strings.Split(strings.TrimRight(ansi.Strip(m.View()), "\n"), "\n")
	row := lines[len(lines)-1]
	if !strings.Contains(row, "10000000000000000") || !strings.Contains(row, "10000000000000002") {
		t.Fatalf("extreme X range not labelled at both ends: %q", row)
	}
}
