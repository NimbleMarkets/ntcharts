// ntcharts - Copyright (c) 2026 Neomantra Corp.

package spec

import (
	"fmt"
	"image/color"
	"math"
	"sort"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/NimbleMarkets/ntcharts/v2/barchart"
	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/runes"
	"github.com/NimbleMarkets/ntcharts/v2/heatmap"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"
)

func axisShown(show *bool) bool {
	return show == nil || *show
}

func axisLabelsShown(show, showLabels *bool) bool {
	return axisShown(show) && (showLabels == nil || *showLabels)
}

func cleanZero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

func reverseFormatter(base linechart.LabelFormatter) linechart.LabelFormatter {
	if base == nil {
		base = linechart.DefaultLabelFormatter()
	}
	return func(i int, v float64) string {
		return base(i, cleanZero(-v))
	}
}

func emptyFormatter() linechart.LabelFormatter {
	return func(int, float64) string { return "" }
}

// resolvePinnedXRange applies XAxis.Min / XAxis.Max pins to an observed
// numeric X range [min, max] using the same one-sided pin rule as YAxis.
func resolvePinnedXRange(axis XAxis, min, max float64, ok bool) (float64, float64, error) {
	if !ok {
		min, max = 0, 0
	}
	if axis.Min != nil {
		min = *axis.Min
	}
	if axis.Max != nil {
		max = *axis.Max
	}
	if min > max {
		return 0, 0, fmt.Errorf("spec: x_axis min %v exceeds max %v", min, max)
	}
	if min == max {
		if axis.Min != nil && axis.Max != nil {
			return 0, 0, fmt.Errorf("spec: x_axis min and max must differ")
		}
		if axis.Min == nil {
			min--
		}
		if axis.Max == nil {
			max++
		}
	}
	return min, max, nil
}

// widenRangeWithRefs expands unpinned [min, max] bounds to include finite
// references on targetAxis ("" counts as ReferenceAxisY).
func widenRangeWithRefs(refs []Reference, targetAxis string, pinMin, pinMax bool, min, max float64, ok bool) (float64, float64, bool) {
	for _, ref := range refs {
		ax := ref.Axis
		if ax == "" {
			ax = ReferenceAxisY
		}
		if ax != targetAxis || math.IsNaN(ref.Value) || math.IsInf(ref.Value, 0) {
			continue
		}
		if !ok {
			min, max, ok = ref.Value, ref.Value, true
			continue
		}
		if !pinMin && ref.Value < min {
			min = ref.Value
		}
		if !pinMax && ref.Value > max {
			max = ref.Value
		}
	}
	return min, max, ok
}

// applyLineAxisVisibility configures X and Y axis/label visibility on a linechart.Model.
func applyLineAxisVisibility(m *linechart.Model, x XAxis, y YAxis) {
	if !axisShown(x.Show) {
		m.SetXStep(0)
	} else if !axisLabelsShown(x.Show, x.ShowLabels) {
		m.XLabelFormatter = emptyFormatter()
		m.UpdateGraphSizes()
	}
	if !axisShown(y.Show) {
		m.SetYStep(0)
	} else if !axisLabelsShown(y.Show, y.ShowLabels) {
		m.YLabelFormatter = emptyFormatter()
		m.UpdateGraphSizes()
		if m.YStep() > 0 {
			m.SetYStep(m.YStep())
		}
	}
}

func refStyle(ref Reference, fallback lipgloss.Style) lipgloss.Style {
	if ref.Color != "" {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(ref.Color))
	}
	return fallback
}

// drawLineReferences draws Spec.References onto a linechart-backed model.
// When categoryCenters is non-nil (categorical X), X references with Category
// snap to the matching category slot center.
func drawLineReferences(m *linechart.Model, s Spec, labels []string, centers []int, timeAxis bool, drawLabels bool) {
	if len(s.References) == 0 || m.GraphWidth() < 1 || m.GraphHeight() < 1 {
		return
	}
	startX := 0
	if m.YStep() > 0 {
		startX = m.Origin().X + 1
	}
	endX := startX + m.GraphWidth() - 1
	topY := 0
	botY := m.GraphHeight() - 1
	if m.XStep() > 0 {
		botY = min(botY, m.Origin().Y-1)
	}
	minX, maxX := m.ViewMinX(), m.ViewMaxX()
	minY, maxY := m.ViewMinY(), m.ViewMaxY()

	for _, ref := range s.References {
		style := refStyle(ref, m.AxisStyle)
		ax := ref.Axis
		if ax == "" {
			ax = ReferenceAxisY
		}
		if ax == ReferenceAxisY {
			v := ref.Value
			if s.YAxis.Reverse {
				v = -v
			}
			if s.YAxis.Scale == ScaleLog && !logOK(v) {
				continue
			}
			if v < minY || v > maxY || !(maxY > minY) {
				continue
			}
			var pos int
			if s.YAxis.Scale == ScaleLog {
				pt, ok := m.PointCell(canvas.Float64Point{X: minX, Y: v})
				if !ok {
					continue
				}
				if drawLabels {
					drawRefLabel(m, ref.Label, endX, pt.Y, style)
				} else {
					for col := startX; col <= endX; col++ {
						p := canvas.Point{X: col, Y: pt.Y}
						if cur := m.Canvas.Cell(p); cur.Rune == runes.Null || cur.Rune == ' ' {
							m.Canvas.SetCell(p, canvas.NewCellWithStyle('┄', style))
						}
					}
				}
				continue
			}
			pos = int(math.Round((v - minY) / (maxY - minY) * float64(m.GraphHeight())))
			y := m.Origin().Y - pos
			if m.XStep() > 0 {
				y = min(y, m.Origin().Y-1)
			}
			y = max(topY, min(y, botY))
			if drawLabels {
				drawRefLabel(m, ref.Label, endX, y, style)
			} else {
				for col := startX; col <= endX; col++ {
					p := canvas.Point{X: col, Y: y}
					if cur := m.Canvas.Cell(p); cur.Rune == runes.Null || cur.Rune == ' ' {
						m.Canvas.SetCell(p, canvas.NewCellWithStyle('┄', style))
					}
				}
			}
			continue
		}

		// X-axis reference rule.
		col := -1
		if len(centers) > 0 && ref.Category != "" {
			for i, l := range labels {
				if l == ref.Category && i < len(centers) {
					col = startX + centers[i]
					break
				}
			}
		} else {
			v := ref.Value
			if timeAxis {
				v = v / 1000.0
			} else if s.XAxis.Reverse {
				v = -v
			}
			if s.XAxis.Scale == ScaleLog && !logOK(v) {
				continue
			}
			if pt, ok := m.PointCell(canvas.Float64Point{X: v, Y: minY}); ok {
				col = pt.X
			} else if maxX > minX && v >= minX && v <= maxX {
				frac := (v - minX) / (maxX - minX)
				col = startX + int(math.Round(frac*float64(max(0, m.GraphWidth()-1))))
			}
		}
		if col < startX || col > endX {
			continue
		}
		if drawLabels {
			if ref.Label != "" {
				w := ansi.StringWidth(ref.Label)
				x := min(col+1, endX-w+1)
				if x >= startX && w <= m.GraphWidth() {
					m.Canvas.SetTextWithStyle(canvas.Point{X: x, Y: topY}, ref.Label, style)
				}
			}
		} else {
			for y := topY; y <= botY; y++ {
				p := canvas.Point{X: col, Y: y}
				if cur := m.Canvas.Cell(p); cur.Rune == runes.Null || cur.Rune == ' ' {
					m.Canvas.SetCell(p, canvas.NewCellWithStyle('┊', style))
				}
			}
		}
	}
}

func drawRefLabel(m *linechart.Model, label string, endX, y int, style lipgloss.Style) {
	if label == "" {
		return
	}
	w := ansi.StringWidth(label)
	startX := 0
	if m.YStep() > 0 {
		startX = m.Origin().X + 1
	}
	if w <= 0 || w > endX-startX+1 {
		return
	}
	labelY := y
	if y > 0 {
		labelY = y - 1
	}
	m.Canvas.SetTextWithStyle(canvas.Point{X: endX - w + 1, Y: labelY}, label, style)
}

// drawBarReferences renders plot-wide reference lines and per-category Bullet
// Chart target markers on a barchart.Model.
func drawBarReferences(m *barchart.Model, s Spec, labels []string) {
	if len(s.References) == 0 || m.Scale() <= 0 {
		return
	}
	horizontal := m.Horizontal()
	axisOff := 0
	if m.ShowAxis() {
		axisOff = 1
	}
	// Discover canvas spans occupied by each bar index so per-category targets
	// cover the exact columns (vertical) or rows (horizontal) of that bar.
	barSpans := map[int][2]int{}
	// Also locate origin from MinValue/MaxValue/Scale.
	length := m.Height()
	if horizontal {
		length = m.Width()
	}
	if length <= 0 {
		return
	}

	// Probe SegmentAt or inspect canvas layout using known barchart geometry:
	// Label width on horizontal bars with showAxis is max display width of axis labels.
	display := labels
	if len(s.XAxis.TickLabels) > 0 {
		display = make([]string, len(labels))
		copy(display, s.XAxis.TickLabels)
	}
	labelW := 0
	if horizontal && m.ShowAxis() && axisLabelsShown(s.XAxis.Show, s.XAxis.ShowLabels) {
		for _, l := range display {
			labelW = max(labelW, ansi.StringWidth(l))
		}
	}
	graphLen := m.Height()
	if m.ShowAxis() && !horizontal {
		graphLen -= 2
	}
	if horizontal {
		graphLen = m.Width() - labelW - axisOff
	}
	if graphLen <= 0 {
		return
	}
	posCells := graphLen
	minV, maxV := m.MinValue(), m.MaxValue()
	if rng := maxV - minV; minV < 0 && rng > 0 {
		posCells = int(math.Round(float64(graphLen) * maxV / rng))
		if maxV > 0 && posCells == 0 && graphLen > 1 {
			posCells = 1
		}
		negCells := graphLen - posCells
		if negCells == 0 && graphLen > 1 {
			posCells--
		}
	}
	originX, originY := 0, posCells
	if horizontal {
		negCells := graphLen - posCells
		originX, originY = labelW+negCells, 0
	}

	crossLen := m.Width()
	if horizontal {
		crossLen = m.Height()
	}
	bw, bg := m.BarWidth(), m.BarGap()
	if bw > 0 {
		bIdx := 0
		for pos := 0; pos < crossLen && bIdx < len(labels); pos += bw + bg {
			end := min(pos+bw-1, crossLen-1)
			barSpans[bIdx] = [2]int{pos, end}
			bIdx++
		}
	}

	cellForValue := func(v float64) (int, bool) {
		if v < minV || v > maxV {
			return 0, false
		}
		sf := m.Scale()
		if horizontal {
			if v >= 0 {
				off := int(math.Round(v * sf))
				if off > 0 {
					off--
				}
				x := originX + axisOff + max(0, off)
				return min(x, m.Width()-1), x < m.Width()
			}
			off := int(math.Round(-v * sf))
			if off > 0 {
				off--
			}
			x := originX - 1 - max(0, off)
			minPlotX := 0
			if m.ShowAxis() && labelW > 0 {
				minPlotX = labelW + 1
			}
			return max(x, minPlotX), x >= minPlotX
		}
		if v >= 0 {
			off := int(math.Round(v * sf))
			if off > 0 {
				off--
			}
			y := originY - 1 - max(0, off)
			return max(0, y), y >= 0
		}
		off := int(math.Round(-v * sf))
		if off > 0 {
			off--
		}
		y := originY + axisOff + max(0, off)
		maxPlotY := m.Height() - 1
		if m.ShowAxis() {
			maxPlotY--
		}
		return min(y, maxPlotY), y <= maxPlotY
	}

	for _, ref := range s.References {
		ax := ref.Axis
		if ax == "" {
			ax = ReferenceAxisY
		}
		if ax != ReferenceAxisY {
			continue
		}
		coord, ok := cellForValue(ref.Value)
		if !ok {
			continue
		}
		defaultMarkerStyle := lipgloss.NewStyle().Bold(true)
		if s.Theme.Foreground != "" {
			defaultMarkerStyle = defaultMarkerStyle.Foreground(lipgloss.Color(s.Theme.Foreground))
		}
		style := refStyle(ref, defaultMarkerStyle)

		if ref.Category != "" {
			bIdx := -1
			for i, l := range labels {
				if l == ref.Category {
					bIdx = i
					break
				}
			}
			span, exists := barSpans[bIdx]
			if bIdx < 0 || !exists {
				continue
			}
			glyph := '━'
			if horizontal {
				glyph = '┃'
			}
			for c := span[0]; c <= span[1]; c++ {
				pt := canvas.Point{X: c, Y: coord}
				if horizontal {
					pt = canvas.Point{X: coord, Y: c}
					shiftHorizontalValueLabel(m, labelW, originX, coord, c)
				}
				st := style
				under := m.Canvas.Cell(pt)
				if under.Rune == runes.FullBlock {
					st = st.Background(under.Style.GetForeground())
				}
				m.Canvas.SetCell(pt, canvas.NewCellWithStyle(glyph, st))
			}
			continue
		}

		// Plot-wide reference rule across all bar lanes.
		if horizontal {
			for y := 0; y < m.Height(); y++ {
				pt := canvas.Point{X: coord, Y: y}
				under := m.Canvas.Cell(pt)
				st := style
				glyph := '┊'
				if under.Rune == runes.FullBlock {
					glyph = '│'
					st = st.Background(under.Style.GetForeground())
				} else if under.Rune != runes.Null && under.Rune != ' ' {
					continue
				}
				m.Canvas.SetCell(pt, canvas.NewCellWithStyle(glyph, st))
			}
		} else {
			for x := 0; x < m.Width(); x++ {
				pt := canvas.Point{X: x, Y: coord}
				under := m.Canvas.Cell(pt)
				st := style
				glyph := '┄'
				if under.Rune == runes.FullBlock {
					glyph = '─'
					st = st.Background(under.Style.GetForeground())
				} else if under.Rune != runes.Null && under.Rune != ' ' {
					continue
				}
				m.Canvas.SetCell(pt, canvas.NewCellWithStyle(glyph, st))
			}
		}
	}
}

func isHorizontalBarBlock(r rune) bool {
	return r >= runes.FullBlock && r <= '▏'
}

// shiftHorizontalValueLabel moves a horizontal bar's value label
// past `coord` when a per-category target marker (`┃`) would otherwise
// overwrite one of its characters (for example turning `284` into `2┃4`).
func shiftHorizontalValueLabel(m *barchart.Model, minPlotX, origin, coord, row int) {
	w := m.Width()
	if row < 0 || row >= m.Height() || coord < minPlotX || coord >= w {
		return
	}
	isLabelRune := func(r rune) bool {
		// Printed spaces (for example in a currency prefix) belong to the label.
		return r != runes.Null && !isHorizontalBarBlock(r) && r != '┃' && r != '┊' && r != '│'
	}
	for x := max(0, minPlotX); x < w; {
		if !isLabelRune(m.Canvas.Cell(canvas.Point{X: x, Y: row}).Rune) {
			x++
			continue
		}
		start := x
		for x < w && isLabelRune(m.Canvas.Cell(canvas.Point{X: x, Y: row}).Rune) {
			x++
		}
		end := x - 1
		adjacent := coord >= origin && coord == start-1 || coord < origin && coord == end+1
		if adjacent || coord >= start && coord <= end {
			// Pinned limits can leave no room beyond a marker. In that
			// case omit the entire label instead of overwriting one digit.
			length := end - start + 1
			saved := make([]canvas.Cell, length)
			for i := range saved {
				pt := canvas.Point{X: start + i, Y: row}
				saved[i] = m.Canvas.Cell(pt)
				m.Canvas.SetCell(pt, canvas.Cell{})
			}
			for _, gap := range []int{1, 0} {
				dst := coord + 1 + gap
				if coord < origin {
					dst = coord - length - gap
				}
				if dst < minPlotX || dst+length > w {
					continue
				}
				free := true
				for i := range saved {
					r := m.Canvas.Cell(canvas.Point{X: dst + i, Y: row}).Rune
					if r != runes.Null && r != ' ' {
						free = false
						break
					}
				}
				if free {
					for i, cell := range saved {
						m.Canvas.SetCell(canvas.Point{X: dst + i, Y: row}, cell)
					}
					break
				}
			}
			return
		}
	}
}

// steppedHeatScale resolves n discrete class colours for HeatData.Breaks,
// sampling Theme.Gradient or the heatmap package's default scale.
func steppedHeatScale(stops []string, n int) ([]color.Color, error) {
	if n <= 0 {
		return nil, nil
	}
	if len(stops) > 0 {
		return gradientScaleN(stops, n)
	}
	def := heatmap.GetDefaultColorScale()
	if len(def) == 0 {
		return nil, nil
	}
	if n == 1 {
		return []color.Color{def[len(def)-1]}, nil
	}
	out := make([]color.Color, n)
	for i := range out {
		idx := int(math.Round(float64(i) / float64(n-1) * float64(len(def)-1)))
		out[i] = def[max(0, min(idx, len(def)-1))]
	}
	return out, nil
}

// heatClassIndex returns the 0-based stepped class index for z against ascending breaks.
func heatClassIndex(z float64, breaks []float64) int {
	return sort.Search(len(breaks), func(i int) bool { return z < breaks[i] })
}
