// ntcharts - Copyright (c) 2026 Neomantra Corp.

package spec

import (
	"fmt"
	"math"
	"slices"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/runes"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"
)

// RangeBarModel renders categorical range, floating-base, dumbbell, and
// summary-whisker bars (Waterfall, Gantt, Ranged Dot Plot, and Boxplot) in
// either vertical or horizontal orientation, with a scaled value axis.
type RangeBarModel struct {
	Canvas   canvas.Model
	spec     Spec
	labels   []string
	rawMin   float64
	rawMax   float64
	viewMin  float64
	viewMax  float64
	hitCells map[[2]int][]canvas.Point
}

type resolvedRangeItem struct {
	seriesIdx int
	pointIdx  int
	catIdx    int
	y0, y     float64
	low, mid  *float64
	high      *float64
	startSym  rune
	endSym    rune
	style     lipgloss.Style
}

func buildRangeBar(s Spec) (*RangeBarModel, error) {
	if s.Y2Axis != nil {
		return nil, fmt.Errorf("spec: y2_axis is not supported for chart type %q", s.Type)
	}
	if err := checkScaleSupport(s); err != nil {
		return nil, err
	}
	labels := slices.Clone(s.XAxis.Labels)
	if len(labels) == 0 && len(s.Data.XAxisData) > 0 {
		for _, v := range s.Data.XAxisData {
			str, ok := pointString(v)
			if !ok {
				return nil, fmt.Errorf("spec: range bar x_axis_data must contain strings")
			}
			labels = append(labels, str)
		}
	}
	if len(labels) == 0 {
		seen := map[string]bool{}
		for _, ser := range s.Data.Series {
			for i, p := range ser.Values {
				if x := PointX(p, i, s.Data.XAxisData); x != nil {
					if str, ok := pointString(x); ok {
						if !seen[str] {
							seen[str] = true
							labels = append(labels, str)
						}
					}
				}
			}
		}
	}
	if len(labels) == 0 {
		labels = DeriveBarLabels(s.Data)
	}
	if len(labels) == 0 {
		return nil, fmt.Errorf("spec: bar chart requires x_axis labels or per-series X values")
	}
	if s.XAxis.Reverse {
		slices.Reverse(labels)
	}
	catIndex := make(map[string]int, len(labels))
	for i, l := range labels {
		if _, dup := catIndex[l]; !dup {
			catIndex[l] = i
		}
	}

	minV, maxV := math.Inf(1), math.Inf(-1)
	observe := func(v float64) {
		minV = math.Min(minV, v)
		maxV = math.Max(maxV, v)
	}
	hasItems := false
	for _, ser := range s.Data.Series {
		for j, p := range ser.Values {
			if math.IsNaN(p.Y) || math.IsInf(p.Y, 0) {
				return nil, fmt.Errorf("spec: range bar Y values must be finite")
			}
			if x := PointX(p, j, s.Data.XAxisData); x != nil {
				str, ok := pointString(x)
				if !ok {
					return nil, fmt.Errorf("spec: range bar point X must be a category string")
				}
				if _, ok := catIndex[str]; !ok {
					return nil, fmt.Errorf("spec: unknown category %q", str)
				}
			} else if j >= len(labels) {
				return nil, fmt.Errorf("spec: more positional points than categories")
			}
			y0 := 0.0
			if p.Y0 != nil {
				y0 = *p.Y0
			}
			observe(y0)
			observe(p.Y)
			if p.Low != nil {
				observe(*p.Low)
			}
			if p.Mid != nil {
				observe(*p.Mid)
			}
			if p.High != nil {
				observe(*p.High)
			}
			hasItems = true
		}
	}
	if !hasItems {
		minV, maxV = 0, 1
	}
	minV, maxV, _ = widenRangeWithRefs(s.References, ReferenceAxisY, s.YAxis.Min != nil, s.YAxis.Max != nil, minV, maxV, hasItems)
	minV, maxV, err := resolvePinnedYRange(yAxisRef{name: "y_axis", axis: s.YAxis}, minV, maxV)
	if err != nil {
		return nil, err
	}

	m := &RangeBarModel{
		Canvas:  canvas.New(s.Width, s.Height),
		spec:    s,
		labels:  labels,
		rawMin:  minV,
		rawMax:  maxV,
		viewMin: minV,
		viewMax: maxV,
	}
	if err := m.draw(true); err != nil {
		return nil, err
	}
	return m, nil
}

// ViewMinY reports the displayed value-axis minimum.
func (m *RangeBarModel) ViewMinY() float64 { return m.viewMin }

// ViewMaxY reports the displayed value-axis maximum.
func (m *RangeBarModel) ViewMaxY() float64 { return m.viewMax }

// View renders the canvas.
func (m *RangeBarModel) View() string { return m.Canvas.View() }

// Resize resizes and redraws the range bar chart.
func (m *RangeBarModel) Resize(w, h int) {
	m.spec.Width, m.spec.Height = max(0, w), max(0, h)
	m.Canvas.Resize(m.spec.Width, m.spec.Height)
	m.Canvas.ViewWidth, m.Canvas.ViewHeight = m.spec.Width, m.spec.Height
	_ = m.draw(false)
}

// Update handles Bubble Tea window resize messages.
func (m RangeBarModel) Update(msg tea.Msg) (RangeBarModel, tea.Cmd) {
	if sz, ok := msg.(tea.WindowSizeMsg); ok {
		m.Resize(sz.Width, sz.Height)
	}
	return m, nil
}

func (m *RangeBarModel) collectItems() []resolvedRangeItem {
	catIndex := make(map[string]int, len(m.labels))
	for i, l := range m.labels {
		if _, dup := catIndex[l]; !dup {
			catIndex[l] = i
		}
	}
	var items []resolvedRangeItem
	for i, ser := range m.spec.Data.Series {
		st := seriesStyle(ser, i, m.spec.Theme)
		for j, p := range ser.Values {
			cIdx := positionalCategory(j, len(m.labels), m.spec.XAxis.Reverse)
			if x := PointX(p, j, m.spec.Data.XAxisData); x != nil {
				if str, ok := pointString(x); ok {
					cIdx = catIndex[str]
				}
			}
			if cIdx < 0 || cIdx >= len(m.labels) {
				continue
			}
			y0 := 0.0
			if p.Y0 != nil {
				y0 = *p.Y0
			}
			var startR, endR rune
			if p.StartSymbol != "" {
				startR, _ = utf8.DecodeRuneInString(p.StartSymbol)
			}
			if p.EndSymbol != "" {
				endR, _ = utf8.DecodeRuneInString(p.EndSymbol)
			}
			items = append(items, resolvedRangeItem{
				seriesIdx: i,
				pointIdx:  j,
				catIdx:    cIdx,
				y0:        y0,
				y:         p.Y,
				low:       p.Low,
				mid:       p.Mid,
				high:      p.High,
				startSym:  startR,
				endSym:    endR,
				style:     st,
			})
		}
	}
	return items
}

func (m *RangeBarModel) valueFormatter() func(float64) string {
	if !m.spec.YAxis.Format.IsZero() {
		return func(v float64) string { return FormatValue(m.spec.YAxis.Format, v) }
	}
	return compactValue
}

func (m *RangeBarModel) draw(strict bool) error {
	m.Canvas.Clear()
	m.hitCells = map[[2]int][]canvas.Point{}
	if m.spec.Width < 1 || m.spec.Height < 1 {
		if strict {
			return fmt.Errorf("spec: %d x %d chart is too small for axes and labels", m.spec.Width, m.spec.Height)
		}
		return nil
	}
	items := m.collectItems()
	if m.spec.Options.Orientation == OrientationHorizontal {
		return m.drawHorizontal(items, strict)
	}
	return m.drawVertical(items, strict)
}

func (m *RangeBarModel) recordHit(item resolvedRangeItem, p canvas.Point) {
	if p.X >= 0 && p.Y >= 0 && p.X < m.Canvas.Width() && p.Y < m.Canvas.Height() {
		key := [2]int{item.seriesIdx, item.pointIdx}
		m.hitCells[key] = append(m.hitCells[key], p)
	}
}

func (m *RangeBarModel) axisStyles() (axisStyle, labelStyle, medianStyle lipgloss.Style) {
	if m.spec.Theme.Foreground != "" {
		fg := lipgloss.Color(m.spec.Theme.Foreground)
		axisStyle = lipgloss.NewStyle().Foreground(fg)
		labelStyle = lipgloss.NewStyle().Foreground(fg)
	}
	medianStyle = lipgloss.NewStyle().Bold(true)
	if m.spec.Theme.Foreground != "" {
		medianStyle = medianStyle.Foreground(lipgloss.Color(m.spec.Theme.Foreground))
	}
	return axisStyle, labelStyle, medianStyle
}

// medianOnFill keeps the box colour under the median. Without an explicit
// fill, reverse the terminal defaults so this works on light and dark themes.
func medianOnFill(style lipgloss.Style, under canvas.Cell) lipgloss.Style {
	if under.Rune != runes.FullBlock {
		return style
	}
	fill := under.Style.GetForeground()
	if _, unset := fill.(lipgloss.NoColor); unset {
		return lipgloss.NewStyle().Bold(true).Reverse(true)
	}
	r, g, b, _ := fill.RGBA()
	ink := "#ffffff"
	if (299*r+587*g+114*b)/1000 >= 0x8000 {
		ink = "#000000"
	}
	return style.Background(fill).Foreground(lipgloss.Color(ink))
}

func (m *RangeBarModel) drawVertical(items []resolvedRangeItem, strict bool) error {
	axisStyle, labelStyle, medianStyle := m.axisStyles()
	valFmt := m.valueFormatter()
	yf := axisLabelFormatter(m.spec.YAxis.Format, "")
	if yf == nil {
		yf = func(_ int, v float64) string { return compactValue(v) }
	}
	minY, maxY := m.rawMin, m.rawMax
	if m.spec.YAxis.Reverse {
		minY, maxY = -maxY, -minY
		yf = reverseFormatter(yf)
	}
	opts := []linechart.Option{
		linechart.WithXLabelFormatter(emptyFormatter()),
		linechart.WithYLabelFormatter(yf),
	}
	if m.spec.Options.NiceTicks && m.spec.YAxis.Format.Kind != "time" {
		opts = append(opts, linechart.WithNiceTicks(false, true))
	}
	lc := linechart.New(m.spec.Width, m.spec.Height, 0, float64(len(m.labels)), minY, maxY, opts...)
	lc.AxisStyle = axisStyle
	lc.LabelStyle = labelStyle
	applyLineAxisVisibility(&lc, m.spec.XAxis, m.spec.YAxis)
	if m.spec.Options.NiceTicks && m.spec.YAxis.Format.Kind != "time" {
		lc.SetNiceYRange(minY, maxY)
		minY, maxY = lc.ViewMinY(), lc.ViewMaxY()
	}
	if m.spec.YAxis.Reverse {
		m.viewMin, m.viewMax = -maxY, -minY
	} else {
		m.viewMin, m.viewMax = minY, maxY
	}
	w, h := lc.GraphWidth(), lc.GraphHeight()
	if w < 1 || h < 1 {
		if strict {
			return fmt.Errorf("spec: %d x %d chart is too small for axes and labels", m.spec.Width, m.spec.Height)
		}
		return nil
	}
	lc.DrawXYAxisAndLabel()
	n := len(m.labels)
	centers := categoryCenters(w, n)
	if axisLabelsShown(m.spec.XAxis.Show, m.spec.XAxis.ShowLabels) && lc.XStep() > 0 {
		ticks := m.spec.XAxis.TickLabels
		if len(ticks) > 0 {
			if m.spec.XAxis.Reverse {
				ticks = slices.Clone(ticks)
				slices.Reverse(ticks)
			}
			drawTickLabels(&lc, ticks, centers)
		} else {
			drawCategoryLabels(&lc, m.labels, centers)
		}
	}
	if m.spec.Options.ZeroLine && minY < 0 && maxY > 0 {
		drawZeroLine(&lc, 0, float64(n))
	}
	drawLineReferences(&lc, m.spec, m.labels, centers, false, false)

	startX := 0
	if lc.YStep() > 0 {
		startX = lc.Origin().X + 1
	}
	botRow := h - 1
	if lc.XStep() > 0 {
		botRow = min(botRow, lc.Origin().Y-1)
	}
	mapVal := func(v float64) float64 {
		if m.spec.YAxis.Reverse {
			return -v
		}
		return v
	}
	rowOf := func(v float64) int {
		mv := math.Max(minY, math.Min(maxY, mapVal(v)))
		if !(maxY > minY) {
			return botRow
		}
		frac := (maxY - mv) / (maxY - minY)
		r := int(math.Round(frac * float64(max(0, botRow))))
		return max(0, min(botRow, r))
	}

	// Group items per category so multiple range marks in the same category can
	// dodge when the slot is wide enough.
	byCat := make([][]resolvedRangeItem, n)
	for _, it := range items {
		byCat[it.catIdx] = append(byCat[it.catIdx], it)
	}

	var values []rangeValueLabel
	for cIdx, group := range byCat {
		if len(group) == 0 {
			continue
		}
		left, right := cIdx*w/n, (cIdx+1)*w/n
		center := centers[cIdx]
		slotW := max(1, (right-left)*3/4)
		dodge := len(group) > 1 && slotW >= 2*len(group)
		laneW := slotW
		if dodge {
			laneW = max(1, slotW/len(group))
		}
		if laneW%2 == 0 && laneW > 1 {
			laneW--
		}
		laneW = min(laneW, 7)

		for gIdx, it := range group {
			cx := center
			bw := laneW
			if dodge {
				span := len(group) * laneW
				cx = center - span/2 + gIdx*laneW + laneW/2
			}
			bw = min(bw, 2*min(cx, w-1-cx)+1)
			if bw < 1 {
				bw = 1
			}
			x0, x1 := startX+cx-(bw-1)/2, startX+cx+bw/2
			yA, yB := rowOf(it.y0), rowOf(it.y)
			top, bot := min(yA, yB), max(yA, yB)

			// Whiskers (e.g. Boxplot).
			if it.low != nil {
				wRow := rowOf(*it.low)
				loTop, loBot := min(wRow, bot), max(wRow, top)
				for y := loTop; y <= loBot; y++ {
					lc.Canvas.SetCell(canvas.Point{X: startX + cx, Y: y}, canvas.NewCellWithStyle('│', it.style))
					if y < top || y > bot {
						m.recordHit(it, canvas.Point{X: startX + cx, Y: y})
					}
				}
				capGlyph := '─'
				if wRow >= bot {
					capGlyph = '┴'
				} else if wRow <= top {
					capGlyph = '┬'
				}
				lc.Canvas.SetCell(canvas.Point{X: startX + cx, Y: wRow}, canvas.NewCellWithStyle(capGlyph, it.style))
			}
			if it.high != nil {
				wRow := rowOf(*it.high)
				hiTop, hiBot := min(wRow, top), max(wRow, bot)
				for y := hiTop; y <= hiBot; y++ {
					lc.Canvas.SetCell(canvas.Point{X: startX + cx, Y: y}, canvas.NewCellWithStyle('│', it.style))
					if y < top || y > bot {
						m.recordHit(it, canvas.Point{X: startX + cx, Y: y})
					}
				}
				capGlyph := '─'
				if wRow <= top {
					capGlyph = '┬'
				} else if wRow >= bot {
					capGlyph = '┴'
				}
				lc.Canvas.SetCell(canvas.Point{X: startX + cx, Y: wRow}, canvas.NewCellWithStyle(capGlyph, it.style))
			}

			if it.startSym != 0 || it.endSym != 0 {
				for y := top; y <= bot; y++ {
					pt := canvas.Point{X: startX + cx, Y: y}
					lc.Canvas.SetCell(pt, canvas.NewCellWithStyle('│', it.style))
					m.recordHit(it, pt)
				}
				if it.startSym != 0 {
					pt := canvas.Point{X: startX + cx, Y: yA}
					lc.Canvas.SetCell(pt, canvas.NewCellWithStyle(it.startSym, it.style))
				}
				if it.endSym != 0 {
					pt := canvas.Point{X: startX + cx, Y: yB}
					lc.Canvas.SetCell(pt, canvas.NewCellWithStyle(it.endSym, it.style))
				}
			} else {
				glyph := runes.FullBlock
				if top == bot && it.y != it.y0 {
					glyph = '▄'
					if mapVal(it.y) < mapVal(it.y0) {
						glyph = '▀'
					}
				}
				for y := top; y <= bot; y++ {
					for x := x0; x <= x1; x++ {
						pt := canvas.Point{X: x, Y: y}
						lc.Canvas.SetCell(pt, canvas.NewCellWithStyle(glyph, it.style))
						m.recordHit(it, pt)
					}
				}
			}

			if it.mid != nil {
				mRow := rowOf(*it.mid)
				for x := x0; x <= x1; x++ {
					pt := canvas.Point{X: x, Y: mRow}
					st := medianOnFill(medianStyle, lc.Canvas.Cell(pt))
					lc.Canvas.SetCell(pt, canvas.NewCellWithStyle('━', st))
				}
			}

			if m.spec.Options.ShowValues {
				txt := valFmt(it.y)
				tw := ansi.StringWidth(txt)
				var ly int
				if mapVal(it.y) >= mapVal(it.y0) {
					ly = top - 1
				} else {
					ly = bot + 1
				}
				lx := max(startX, min(startX+cx-tw/2, startX+w-tw))
				if tw > 0 && tw <= w && ly >= 0 && ly <= botRow {
					values = append(values, rangeValueLabel{canvas.Point{X: lx, Y: ly}, txt})
				}
			}
		}
	}

	drawLineReferences(&lc, m.spec, m.labels, centers, false, true)
	m.Canvas = lc.Canvas
	m.drawValueLabels(values, labelStyle)
	return nil
}

func (m *RangeBarModel) drawHorizontal(items []resolvedRangeItem, strict bool) error {
	axisStyle, labelStyle, medianStyle := m.axisStyles()
	valFmt := m.valueFormatter()

	displayLabels := m.labels
	if len(m.spec.XAxis.TickLabels) > 0 {
		displayLabels = make([]string, len(m.labels))
		copy(displayLabels, m.spec.XAxis.TickLabels)
		if m.spec.XAxis.Reverse {
			slices.Reverse(displayLabels)
		}
	}
	showCatAxis := axisShown(m.spec.XAxis.Show)
	showCatLabels := axisLabelsShown(m.spec.XAxis.Show, m.spec.XAxis.ShowLabels)
	showValAxis := axisShown(m.spec.YAxis.Show)
	showValLabels := axisLabelsShown(m.spec.YAxis.Show, m.spec.YAxis.ShowLabels)

	labelW := 0
	if showCatLabels {
		for _, l := range displayLabels {
			labelW = max(labelW, ansi.StringWidth(l))
		}
		// Keep at least half the width for the plot on tight terminals.
		if maxLabelW := max(0, m.spec.Width/2-2); labelW > maxLabelW {
			labelW = maxLabelW
		}
	}
	axisCols := 0
	if showCatAxis {
		axisCols = 1
	}
	valRows := 0
	if showValAxis {
		valRows = 1
		if showValLabels {
			valRows = 2
		}
	}
	plotLeft := labelW + axisCols
	plotW := m.spec.Width - plotLeft
	plotH := m.spec.Height - valRows
	// Sharing a row would attribute more than one task to the first label.
	if plotW < 2 || plotH < len(m.labels) {
		if strict {
			return fmt.Errorf("spec: %d x %d chart is too small for axes and labels", m.spec.Width, m.spec.Height)
		}
		return nil
	}

	minV, maxV := m.rawMin, m.rawMax
	if m.spec.Options.NiceTicks && m.spec.YAxis.Format.Kind != "time" {
		minV, maxV = linechart.NiceRangeWithFormat(minV, maxV, max(4, plotW-1), 4, func(_ int, v float64) string { return valFmt(v) })
	}
	m.viewMin, m.viewMax = minV, maxV

	colOf := func(v float64) int {
		if !(maxV > minV) {
			return plotLeft
		}
		frac := (v - minV) / (maxV - minV)
		if m.spec.YAxis.Reverse {
			frac = 1 - frac
		}
		frac = math.Max(0, math.Min(1, frac))
		return plotLeft + int(math.Round(frac*float64(plotW-1)))
	}

	// Category vertical axis and bottom value axis.
	if showCatAxis {
		for y := 0; y < plotH; y++ {
			m.Canvas.SetCell(canvas.Point{X: labelW, Y: y}, canvas.NewCellWithStyle('│', axisStyle))
		}
	}
	if showValAxis {
		if showCatAxis {
			m.Canvas.SetCell(canvas.Point{X: labelW, Y: plotH}, canvas.NewCellWithStyle('└', axisStyle))
		}
		for x := plotLeft; x < m.spec.Width; x++ {
			m.Canvas.SetCell(canvas.Point{X: x, Y: plotH}, canvas.NewCellWithStyle('─', axisStyle))
		}
		if showValLabels && plotH+1 < m.spec.Height {
			m.drawHorizontalTicks(plotLeft, plotW, plotH+1, minV, maxV, valFmt, labelStyle)
		}
	}

	// Zero line & plot-wide vertical value references.
	if m.spec.Options.ZeroLine && minV < 0 && maxV > 0 {
		zx := colOf(0)
		for y := 0; y < plotH; y++ {
			m.Canvas.SetCell(canvas.Point{X: zx, Y: y}, canvas.NewCellWithStyle('┊', axisStyle))
		}
	}
	for _, ref := range m.spec.References {
		ax := ref.Axis
		if ax == "" {
			ax = ReferenceAxisY
		}
		if ax != ReferenceAxisY || ref.Category != "" || ref.Value < minV || ref.Value > maxV {
			continue
		}
		rx := colOf(ref.Value)
		st := refStyle(ref, axisStyle)
		for y := 0; y < plotH; y++ {
			m.Canvas.SetCell(canvas.Point{X: rx, Y: y}, canvas.NewCellWithStyle('┊', st))
		}
	}

	// Row layout across plotH for n categories.
	n := len(m.labels)
	gap := 0
	if plotH >= 2*n-1 && n > 1 {
		gap = 1
	}
	barH := 1
	if avail := plotH - (n-1)*gap; n > 0 && avail >= n {
		barH = max(1, min(3, avail/n))
	}
	type band struct{ top, bot, mid int }
	bands := make([]band, n)
	for i := 0; i < n; i++ {
		top := i * (barH + gap)
		bot := top + barH - 1
		bands[i] = band{top: top, bot: bot, mid: (top + bot) / 2}
	}

	if showCatLabels && labelW > 0 {
		for i, l := range displayLabels {
			row := bands[i].mid
			if l == "" {
				continue
			}

			txt := ansi.Truncate(l, labelW, "…")
			pad := max(0, labelW-ansi.StringWidth(txt))
			m.Canvas.SetTextWithStyle(canvas.Point{X: pad, Y: row}, txt, labelStyle)
		}
	}

	byCat := make([][]resolvedRangeItem, n)
	for _, it := range items {
		byCat[it.catIdx] = append(byCat[it.catIdx], it)
	}

	var values []rangeValueLabel
	for cIdx, group := range byCat {
		b := bands[cIdx]
		if b.top >= plotH {
			continue
		}
		for _, it := range group {
			c0, c1 := colOf(it.y0), colOf(it.y)
			left, right := min(c0, c1), max(c0, c1)

			if it.low != nil {
				wCol := colOf(*it.low)
				for x := min(wCol, left); x <= max(wCol, left); x++ {
					m.Canvas.SetCell(canvas.Point{X: x, Y: b.mid}, canvas.NewCellWithStyle('─', it.style))
					if x < left || x > right {
						m.recordHit(it, canvas.Point{X: x, Y: b.mid})
					}
				}
				m.Canvas.SetCell(canvas.Point{X: wCol, Y: b.mid}, canvas.NewCellWithStyle('├', it.style))
			}
			if it.high != nil {
				wCol := colOf(*it.high)
				for x := min(right, wCol); x <= max(right, wCol); x++ {
					m.Canvas.SetCell(canvas.Point{X: x, Y: b.mid}, canvas.NewCellWithStyle('─', it.style))
					if x < left || x > right {
						m.recordHit(it, canvas.Point{X: x, Y: b.mid})
					}
				}
				m.Canvas.SetCell(canvas.Point{X: wCol, Y: b.mid}, canvas.NewCellWithStyle('┤', it.style))
			}

			if it.startSym != 0 || it.endSym != 0 {
				for x := left; x <= right; x++ {
					pt := canvas.Point{X: x, Y: b.mid}
					m.Canvas.SetCell(pt, canvas.NewCellWithStyle('─', it.style))
					m.recordHit(it, pt)
				}
				if it.startSym != 0 {
					pt := canvas.Point{X: c0, Y: b.mid}
					m.Canvas.SetCell(pt, canvas.NewCellWithStyle(it.startSym, it.style))
				}
				if it.endSym != 0 {
					pt := canvas.Point{X: c1, Y: b.mid}
					m.Canvas.SetCell(pt, canvas.NewCellWithStyle(it.endSym, it.style))
				}
			} else {
				glyph := runes.FullBlock
				if left == right && it.y != it.y0 {
					glyph = '▌'
				}
				for y := b.top; y <= b.bot; y++ {
					for x := left; x <= right; x++ {
						pt := canvas.Point{X: x, Y: y}
						m.Canvas.SetCell(pt, canvas.NewCellWithStyle(glyph, it.style))
						m.recordHit(it, pt)
					}
				}
			}

			if it.mid != nil {
				mCol := colOf(*it.mid)
				for y := b.top; y <= b.bot; y++ {
					pt := canvas.Point{X: mCol, Y: y}
					st := medianOnFill(medianStyle, m.Canvas.Cell(pt))
					m.Canvas.SetCell(pt, canvas.NewCellWithStyle('┃', st))
				}
			}

			if m.spec.Options.ShowValues {
				txt := valFmt(it.y)
				tw := ansi.StringWidth(txt)
				lx := right + 1
				if lx+tw <= m.spec.Width {
					values = append(values, rangeValueLabel{canvas.Point{X: lx, Y: b.mid}, txt})
				}
			}
		}

		// Per-category reference target markers on horizontal range bars.
		for _, ref := range m.spec.References {
			if ref.Category != m.labels[cIdx] || ref.Value < minV || ref.Value > maxV {
				continue
			}
			rx := colOf(ref.Value)
			st := refStyle(ref, medianStyle)
			for y := b.top; y <= b.bot; y++ {
				pt := canvas.Point{X: rx, Y: y}
				cellSt := st
				if under := m.Canvas.Cell(pt); under.Rune == runes.FullBlock {
					cellSt = cellSt.Background(under.Style.GetForeground())
				}
				m.Canvas.SetCell(pt, canvas.NewCellWithStyle('┃', cellSt))
			}
		}
	}

	// Reference captions at top row when room permits.
	for _, ref := range m.spec.References {
		if ref.Label == "" || ref.Category != "" || ref.Value < minV || ref.Value > maxV {
			continue
		}
		rx := colOf(ref.Value)
		st := refStyle(ref, axisStyle)
		tw := ansi.StringWidth(ref.Label)
		lx := min(rx+1, m.spec.Width-tw)
		if lx >= plotLeft && tw <= plotW {
			m.Canvas.SetTextWithStyle(canvas.Point{X: lx, Y: 0}, ref.Label, st)
		}
	}
	m.drawValueLabels(values, labelStyle)
	return nil
}

type rangeValueLabel struct {
	pos  canvas.Point
	text string
}

// Place labels after all marks and references, so a later bar cannot
// overwrite part of a previously printed number.
func (m *RangeBarModel) drawValueLabels(values []rangeValueLabel, style lipgloss.Style) {
	ends := map[int]int{}
nextLabel:
	for _, v := range values {
		if end, ok := ends[v.pos.Y]; ok && v.pos.X <= end {
			continue
		}
		width := ansi.StringWidth(v.text)
		for i := 0; i < width; i++ {
			r := m.Canvas.Cell(canvas.Point{X: v.pos.X + i, Y: v.pos.Y}).Rune
			if r != runes.Null && r != ' ' {
				continue nextLabel
			}
		}
		m.Canvas.SetTextWithStyle(v.pos, v.text, style)
		ends[v.pos.Y] = v.pos.X + width
	}
}

func (m *RangeBarModel) drawHorizontalTicks(plotLeft, plotW, row int, minV, maxV float64, valFmt func(float64) string, style lipgloss.Style) {
	if plotW < 2 {
		return
	}
	targetTicks := max(2, min(6, plotW/10+1))
	lastEnd := plotLeft - 2
	var lastText string
	for i := 0; i < targetTicks; i++ {
		frac := float64(i) / float64(targetTicks-1)
		valFrac := frac
		if m.spec.YAxis.Reverse {
			valFrac = 1 - frac
		}
		v := cleanZero(minV + valFrac*(maxV-minV))
		txt := valFmt(v)
		tw := ansi.StringWidth(txt)
		if tw == 0 || txt == lastText {
			continue
		}
		col := plotLeft + int(math.Round(frac*float64(plotW-1)))
		x := col - tw/2
		if i == 0 {
			x = plotLeft
		} else if i == targetTicks-1 {
			x = plotLeft + plotW - tw
		}
		x = max(plotLeft, min(x, plotLeft+plotW-tw))
		if x <= lastEnd+1 {
			continue
		}
		m.Canvas.SetTextWithStyle(canvas.Point{X: x, Y: row}, txt, style)
		lastEnd = x + tw - 1
		lastText = txt
	}
}
