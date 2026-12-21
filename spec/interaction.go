package spec

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/NimbleMarkets/ntcharts/v2/barchart"
	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/graph"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/runes"
	"github.com/NimbleMarkets/ntcharts/v2/heatmap"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"
	"github.com/NimbleMarkets/ntcharts/v2/linechart/timeserieslinechart"
)

// MarkMetadata preserves a producer's stable identity and original field values.
// IDs must be unique within a chart. Fields must contain JSON-compatible values.
// Aggregate marks describe their aggregate, not an arbitrary contributing row.
type MarkMetadata struct {
	ID     string         `json:"id"`
	Fields map[string]any `json:"fields,omitempty"`
}

// Mark identifies an inspectable observation. Series and Point are zero-based;
// heatmap marks use Series=-1 and Point indexes the flattened row-major cells.
type Mark struct {
	MarkMetadata
	Kind          ChartType
	Series, Point int
}

// InspectionMsg reports keyboard focus or mouse inspection without selecting.
type InspectionMsg struct{ Mark Mark }

// SelectionMsg is a snapshot of all selected marks, in chart order. Empty means
// cleared. Field maps are owned by the recipient, never shared with the model.
type SelectionMsg struct{ Marks []Mark }

// InteractiveModel adds keyboard inspection, mark selection and local-coordinate
// picking to a static chart. Build retains its existing return types; callers
// explicitly opt in through BuildInteractive. Call Update and retain its Cmd to
// deliver InspectionMsg/SelectionMsg to the host. This is a pointer model.
type InteractiveModel struct {
	spec     Spec
	marks    []Mark
	cells    map[canvas.Point][]int
	selected map[string]bool
	focus    int
	model    interface{ View() string }
}

// BuildInteractive supports bar (including range bars and categorical combos),
// line, timeseries, scatter and heatmap charts. Marks with metadata use
// producer IDs; without metadata IDs are positional and are stable only while
// data order is unchanged. If any mark has metadata, missing metadata denotes
// a synthetic/noninteractive datum.
func BuildInteractive(s Spec) (*InteractiveModel, error) {
	switch s.Type {
	case ChartTypeBar, ChartTypeScatter, ChartTypeHeatmap, ChartTypeLine, ChartTypeTimeSeries:
	default:
		return nil, fmt.Errorf("spec: interactive rendering supports bar, line, timeseries, scatter and heatmap")
	}
	// Validate before normalizing matrix data. draw builds the model with hit recording.
	if err := s.Validate(); err != nil {
		return nil, err
	}
	// Take ownership of all nested data, including arbitrary field maps.
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var owned Spec
	if err := json.Unmarshal(raw, &owned); err != nil {
		return nil, err
	}
	if owned.Heat != nil && len(owned.Heat.Matrix) > 0 {
		owned.Heat.Cells = nil
		for y, row := range owned.Heat.Matrix {
			for x, z := range row {
				owned.Heat.Cells = append(owned.Heat.Cells, HeatCell{X: float64(x), Y: float64(y), Z: z})
			}
		}
		owned.Heat.Matrix = nil
	}
	if owned.Type == ChartTypeHeatmap {
		owned.Data.Series = nil
	} else {
		owned.Heat = nil
	}
	m := &InteractiveModel{spec: owned, focus: -1, selected: map[string]bool{}}
	hasMetadata := false
	for _, s := range owned.Data.Series {
		for _, p := range s.Values {
			hasMetadata = hasMetadata || p.Mark != nil
		}
	}
	if owned.Heat != nil {
		for _, p := range owned.Heat.Cells {
			hasMetadata = hasMetadata || p.Mark != nil
		}
	}
	seen := map[string]bool{}
	add := func(meta *MarkMetadata, series, point int, fields map[string]any) error {
		if meta == nil && hasMetadata {
			return nil
		}
		if meta == nil {
			meta = &MarkMetadata{ID: fmt.Sprintf("%s/%d/%d", owned.Type, series, point), Fields: fields}
		}
		if meta.ID == "" || seen[meta.ID] {
			return fmt.Errorf("spec: interactive marks require nonempty unique IDs: %q", meta.ID)
		}
		seen[meta.ID] = true
		m.marks = append(m.marks, Mark{MarkMetadata: *meta, Kind: owned.Type, Series: series, Point: point})
		return nil
	}
	for i, s := range owned.Data.Series {
		for j, p := range s.Values {
			if err := add(p.Mark, i, j, map[string]any{"x": PointX(p, j, owned.Data.XAxisData), "y": p.Y, "series": s.Name}); err != nil {
				return nil, err
			}
		}
	}
	if owned.Type == ChartTypeHeatmap {
		for j, p := range owned.Heat.Cells {
			if err := add(p.Mark, -1, j, map[string]any{"x": p.X, "y": p.Y, "z": p.Z}); err != nil {
				return nil, err
			}
		}
	}
	if err := m.draw(); err != nil {
		return nil, err
	}
	return m, nil
}

func cloneMark(mark Mark) Mark {
	b, _ := json.Marshal(mark.Fields)
	mark.Fields = nil
	_ = json.Unmarshal(b, &mark.Fields)
	return mark
}

// Marks returns independent metadata snapshots in keyboard traversal order.
func (m *InteractiveModel) Marks() []Mark {
	out := make([]Mark, len(m.marks))
	for i, v := range m.marks {
		out[i] = cloneMark(v)
	}
	return out
}

// Selection returns an independent selection snapshot.
func (m *InteractiveModel) Selection() SelectionMsg {
	out := SelectionMsg{Marks: []Mark{}}
	for _, v := range m.marks {
		if m.selected[v.ID] {
			out.Marks = append(out.Marks, cloneMark(v))
		}
	}
	return out
}

// Focused returns the inspected mark, if any.
func (m *InteractiveModel) Focused() (Mark, bool) {
	if m.focus < 0 {
		return Mark{}, false
	}
	return cloneMark(m.marks[m.focus]), true
}

// Highlight replaces selection atomically. Unknown IDs leave state unchanged.
func (m *InteractiveModel) Highlight(ids ...string) (SelectionMsg, error) {
	next := map[string]bool{}
	for _, id := range ids {
		found := false
		for _, v := range m.marks {
			if v.ID == id {
				found = true
				break
			}
		}
		if !found {
			return m.Selection(), fmt.Errorf("spec: unknown mark %q", id)
		}
		next[id] = true
	}
	m.selected = next
	_ = m.draw()
	return m.Selection(), nil
}

// Clear removes selection; keyboard inspection remains where it was.
func (m *InteractiveModel) Clear() SelectionMsg { s, _ := m.Highlight(); return s }

// Inspect focuses a mark without changing selection.
func (m *InteractiveModel) Inspect(id string) (InspectionMsg, error) {
	for i, v := range m.marks {
		if v.ID == id {
			m.focus = i
			_ = m.draw()
			return InspectionMsg{cloneMark(v)}, nil
		}
	}
	return InspectionMsg{}, fmt.Errorf("spec: unknown mark %q", id)
}

// HitTest returns every mark occupying the local canvas cell, in drawing order.
// Braille segments pick the nearer endpoint. Line and combo clicks start with
// the topmost mark. Repeated clicks cycle the marks at the same cell.
func (m *InteractiveModel) HitTest(p canvas.Point) []Mark {
	out := []Mark{}
	for _, i := range m.cells[p] {
		out = append(out, cloneMark(m.marks[i]))
	}
	return out
}

// Resize rebuilds geometry while preserving focus and selection by ID. On an
// invalid/small viewport it leaves the previous chart and state unchanged.
func (m *InteractiveModel) Resize(w, h int) error {
	oldW, oldH := m.spec.Width, m.spec.Height
	m.spec.Width, m.spec.Height = w, h
	if err := m.draw(); err != nil {
		m.spec.Width, m.spec.Height = oldW, oldH
		return err
	}
	return nil
}

// Model returns the current terminal model, with the same concrete type as
// Build. Treat it as read-only and fetch it again after a redraw or resize.
func (m *InteractiveModel) Model() any { return m.model }

func (m *InteractiveModel) View() string { return m.model.View() }

// Update handles arrows/Tab (inspect), Home/End, Space/Enter (toggle), Escape
// (clear), and left mouse clicks. Mouse coordinates must be chart-local; hosts
// embedding charts translate their coordinates first. Key releases are ignored.
func (m *InteractiveModel) Update(msg tea.Msg) tea.Cmd {
	var event tea.Msg
	switch v := msg.(type) {
	case tea.KeyPressMsg:
		key := v.String()
		switch key {
		case "left", "up", "shift+tab", "right", "down", "tab", "home", "end":
			if len(m.marks) == 0 {
				return nil
			}
			n := m.focus
			switch key {
			case "home":
				n = 0
			case "end":
				n = len(m.marks) - 1
			case "left", "up", "shift+tab":
				if n < 0 {
					n = 0
				}
				n = (n - 1 + len(m.marks)) % len(m.marks)
			default:
				n = (n + 1) % len(m.marks)
			}
			e, _ := m.Inspect(m.marks[n].ID)
			event = e
		case "space", "enter":
			if m.focus < 0 {
				return nil
			}
			id := m.marks[m.focus].ID
			if m.selected[id] {
				delete(m.selected, id)
			} else {
				m.selected[id] = true
			}
			_ = m.draw()
			event = m.Selection()
		case "esc":
			event = m.Clear()
		}
	case tea.MouseClickMsg:
		mouse := v.Mouse()
		if mouse.Button != tea.MouseLeft {
			return nil
		}
		hits := m.cells[canvas.Point{X: mouse.X, Y: mouse.Y}]
		if len(hits) == 0 {
			return nil
		}
		// Repeated clicks cycle marks that occupy the same cell.
		// Keep the existing traversal order for bars and scatter points.
		// On line charts the last stroke was painted on top.
		step, n := 1, hits[0]
		if m.spec.Type == ChartTypeLine || m.spec.Type == ChartTypeTimeSeries || IsCategoricalCombo(m.spec) {
			step, n = -1, hits[len(hits)-1]
		}
		for j, i := range hits {
			if i == m.focus {
				n = hits[(j+len(hits)+step)%len(hits)]
				break
			}
		}
		m.focus = n
		id := m.marks[n].ID
		if m.selected[id] {
			delete(m.selected, id)
		} else {
			m.selected[id] = true
		}
		_ = m.draw()
		event = m.Selection()
	case tea.WindowSizeMsg:
		_ = m.Resize(v.Width, v.Height)
	}
	if event == nil {
		return nil
	}
	return func() tea.Msg { return event }
}

// lineHits receives painted cells by series and category slot or point index.
// Segment interiors are pickable but only vertices anchor line badges.
type lineHits func(series, slot int, p canvas.Point, anchor bool)

func brailleCell(start int, dot canvas.Point) canvas.Point {
	return canvas.Point{X: start + dot.X/2, Y: dot.Y / 4}
}

// Resolve each stroke cell to the nearer endpoint. The rasterizer may
// traverse the segment in either direction.
func (hit lineHits) segment(series, left, right, start int, from, to canvas.Point, dots []canvas.Point) {
	prev := canvas.Point{X: -1, Y: -1}
	for _, dot := range dots {
		if dot.X < 0 || dot.Y < 0 {
			continue
		}
		pt := brailleCell(start, dot)
		if pt == prev {
			continue
		}
		prev = pt
		slot := left
		d1, d2 := dot.Sub(from), dot.Sub(to)
		if d1.X*d1.X+d1.Y*d1.Y > d2.X*d2.X+d2.Y*d2.Y {
			slot = right
		}
		hit(series, slot, pt, false)
	}
}

func (m *InteractiveModel) draw() error {
	type slotKey struct{ series, slot int }
	vertices := map[slotKey][]canvas.Point{}
	strokes := map[slotKey][]canvas.Point{}
	record := lineHits(func(series, slot int, p canvas.Point, anchor bool) {
		k := slotKey{series, slot}
		if anchor {
			vertices[k] = append(vertices[k], p)
		} else {
			strokes[k] = append(strokes[k], p)
		}
	})
	built, err := buildWithHits(m.spec, record)
	if err != nil {
		return err
	}
	var c *canvas.Model
	switch b := built.(type) {
	case *barchart.Model:
		c = &b.Canvas
	case *RangeBarModel:
		c = &b.Canvas
	case *ComboModel:
		c = &b.Canvas
	case *linechart.Model:
		c = &b.Canvas
	case *CategoricalModel:
		c = &b.Canvas
	case *timeserieslinechart.Model:
		c = &b.Canvas
	case *heatmap.Model:
		c = &b.Canvas
	default:
		return fmt.Errorf("spec: unsupported interactive model %T", built)
	}
	heatRows := len(m.spec.YAxis.Labels)
	if m.spec.Heat != nil {
		for _, p := range m.spec.Heat.Cells {
			heatRows = max(heatRows, int(math.Floor(p.Y))+1)
		}
	}
	segments := map[canvas.Point][]int{}
	cells := map[canvas.Point][]int{}
	add := func(p canvas.Point, i int) {
		if p.X >= 0 && p.Y >= 0 && p.X < c.Width() && p.Y < c.Height() {
			cells[p] = append(cells[p], i)
		}
	}
	switch b := built.(type) {
	case *barchart.Model:
		indices := map[[2]int]int{}
		for i, v := range m.marks {
			segment := 0
			for j := 0; j < v.Series; j++ {
				if v.Point < len(m.spec.Data.Series[j].Values) {
					segment++
				}
			}
			indices[[2]int{v.Point, segment}] = i
		}
		for y := 0; y < c.Height(); y++ {
			for x := 0; x < c.Width(); x++ {
				p := canvas.Point{X: x, Y: y}
				bar, seg, ok := b.SegmentAt(p)
				if ok {
					if i, exists := indices[[2]int{bar, seg}]; exists {
						add(p, i)
					}
				}
			}
		}
	case *RangeBarModel:
		for i, v := range m.marks {
			for _, cp := range b.hitCells[[2]int{v.Series, v.Point}] {
				add(cp, i)
			}
		}
	case *ComboModel:
		slots := make(map[string]int, len(b.data.Labels))
		for slot, name := range b.data.Labels {
			slots[name] = slot
		}
		for i, v := range m.marks {
			p := m.spec.Data.Series[v.Series].Values[v.Point]
			slot := v.Point
			if x := PointX(p, v.Point, m.spec.Data.XAxisData); x != nil {
				name, _ := pointString(x)
				slot = slots[name]
			}
			key := slotKey{v.Series, slot}
			for _, pt := range vertices[key] {
				add(pt, i)
			}
			for _, pt := range strokes[key] {
				segments[pt] = append(segments[pt], i)
			}
		}
	default:
		// Numeric and time lines scale both axes over the full Braille grid.
		// Never bridge a synthetic point or a gap between series.
		var grid *graph.BrailleGrid
		var lastDot canvas.Point
		linePoint := func(b *linechart.Model, i int, point canvas.Float64Point) {
			if grid == nil {
				grid = graph.NewBrailleGrid(b.GraphWidth(), b.GraphHeight(), 0, float64(b.GraphWidth()), 0, float64(b.GraphHeight()))
			}
			dot := grid.GridPoint(b.ScaleFloat64PointForLine(point))
			start := 0
			if b.YStep() > 0 {
				start = b.Origin().X + 1
			}
			if i > 0 && m.marks[i-1].Series == m.marks[i].Series && m.marks[i-1].Point+1 == m.marks[i].Point {
				dots := graph.GetLinePointsWithLimit(lastDot, dot, b.MaxInterpolationPoints)
				hit := lineHits(func(_, idx int, pt canvas.Point, _ bool) {
					if pt.X < c.Width() && pt.Y < c.Height() {
						r := c.Cell(pt).Rune
						if r > runes.BrailleBlockOffset && r <= runes.BrailleBlockOffset+255 {
							segments[pt] = append(segments[pt], idx)
						}
					}
				})
				hit.segment(m.marks[i].Series, i-1, i, start, lastDot, dot, dots)
			}
			lastDot = dot
			if dot.X >= 0 && dot.Y >= 0 && dot.X < 2*b.GraphWidth() && dot.Y < 4*b.GraphHeight() {
				add(brailleCell(start, dot), i)
			}
		}
		for i, v := range m.marks {
			switch b := built.(type) {
			case *linechart.Model:
				ser := m.spec.Data.Series[v.Series]
				p := ser.Values[v.Point]
				x := resolveXFloat(m.spec, p, v.Point)
				if m.spec.XAxis.Reverse {
					x = -x
				}
				y := p.Y
				if ser.YAxis == YAxisRight {
					if m.spec.Y2Axis != nil && m.spec.Y2Axis.Reverse {
						y = b.Y2ToY(-y)
					} else {
						y = b.Y2ToY(y)
					}
				} else if m.spec.YAxis.Reverse {
					y = -y
				}
				if m.spec.Type == ChartTypeLine {
					linePoint(b, i, canvas.Float64Point{X: x, Y: y})
				}
				if m.spec.Type == ChartTypeScatter || ser.Symbol != "" {
					if cp, ok := b.PointCell(canvas.Float64Point{X: x, Y: y}); ok {
						add(cp, i)
					}
				}
			case *CategoricalModel:
				ser := m.spec.Data.Series[v.Series]
				p := ser.Values[v.Point]
				cIdx := positionalCategory(v.Point, len(b.labels), m.spec.XAxis.Reverse)
				if x := PointX(p, v.Point, m.spec.Data.XAxisData); x != nil {
					if str, ok := pointString(x); ok {
						for k, l := range b.labels {
							if l == str {
								cIdx = k
								break
							}
						}
					}
				}
				if cIdx < 0 || cIdx >= len(b.labels) {
					continue
				}
				for _, pt := range strokes[slotKey{v.Series, cIdx}] {
					segments[pt] = append(segments[pt], i)
				}
				centers := categoryCenters(b.GraphWidth(), len(b.labels))
				y := p.Y
				if ser.YAxis == YAxisRight {
					if m.spec.Y2Axis != nil && m.spec.Y2Axis.Reverse {
						y = b.Y2ToY(-y)
					} else {
						y = b.Y2ToY(y)
					}
				} else if m.spec.YAxis.Reverse {
					y = -y
				}
				x := float64(len(b.labels)) * float64(centers[cIdx]) / float64(max(1, b.GraphWidth()-1))
				if cp, ok := b.PointCell(canvas.Float64Point{X: x, Y: y}); ok {
					add(cp, i)
				}
			case *timeserieslinechart.Model:
				ser := m.spec.Data.Series[v.Series]
				p := ser.Values[v.Point]
				t, ok := PointTime(PointX(p, v.Point, m.spec.Data.XAxisData))
				if !ok {
					continue
				}
				x := float64(t.UnixMilli()) / 1e3
				y := p.Y
				if ser.YAxis == YAxisRight {
					if m.spec.Y2Axis != nil && m.spec.Y2Axis.Reverse {
						y = b.Y2ToY(-y)
					} else {
						y = b.Y2ToY(y)
					}
				} else if m.spec.YAxis.Reverse {
					y = -y
				}
				linePoint(&b.Model, i, canvas.Float64Point{X: x, Y: y})
			case *heatmap.Model:
				p := m.spec.Heat.Cells[v.Point]
				ny := heatRows
				for _, cp := range b.CellPoints(heatmap.NewHeatPoint(p.X, float64(ny-1)-p.Y, p.Z)) {
					add(cp, i)
				}
			}
		}
	}
	combo, isCombo := built.(*ComboModel)
	isBrailleRune := func(r rune) bool {
		return r >= runes.BrailleBlockOffset && r <= runes.BrailleBlockOffset+0xff
	}
	// On line/timeseries/combo charts, dim unselected Braille line segments when
	// any mark is selected so selected series stand out clearly.
	activeSeries := map[int]bool{}
	for _, v := range m.marks {
		if m.selected[v.ID] && v.Series >= 0 {
			activeSeries[v.Series] = true
		}
	}
	if len(m.selected) > 0 && (m.spec.Type == ChartTypeLine || m.spec.Type == ChartTypeTimeSeries || isCombo) {
		activeStrokeCells := map[canvas.Point]bool{}
		for pt, idxs := range cells {
			for _, idx := range idxs {
				if activeSeries[m.marks[idx].Series] && (!isCombo || m.marks[idx].Series == combo.data.LineIndex) {
					activeStrokeCells[pt] = true
				}
			}
		}
		for pt, idxs := range segments {
			for _, idx := range idxs {
				if activeSeries[m.marks[idx].Series] {
					activeStrokeCells[pt] = true
				}
			}
		}
		activeColors := map[color.Color]bool{}
		for idx := range activeSeries {
			if idx < len(m.spec.Data.Series) && (!isCombo || idx == combo.data.LineIndex) {
				fg := seriesStyle(m.spec.Data.Series[idx], idx, m.spec.Theme).GetForeground()
				if _, noCol := fg.(lipgloss.NoColor); fg != nil && !noCol {
					activeColors[fg] = true
				}
			}
		}
		for y := 0; y < c.Height(); y++ {
			for x := 0; x < c.Width(); x++ {
				p := canvas.Point{X: x, Y: y}
				cell := c.Cell(p)
				if isBrailleRune(cell.Rune) {
					fg := cell.Style.GetForeground()
					if !activeStrokeCells[p] && (fg == nil || !activeColors[fg]) {
						c.SetCellStyle(p, cell.Style.Faint(true))
					}
				}
			}
		}
	}
	for p, indices := range cells {
		cell := c.Cell(p)
		// On a ComboModel, a Braille cell painted over a bar displays the line
		// stroke, not the bar underneath: style it according to the line series.
		if isCombo && isBrailleRune(cell.Rune) {
			lineSel, lineFoc := false, false
			for _, i := range indices {
				if m.marks[i].Series == combo.data.LineIndex {
					lineSel = lineSel || m.selected[m.marks[i].ID]
					lineFoc = lineFoc || i == m.focus
				}
			}
			if !lineSel && !lineFoc {
				if len(m.selected) > 0 && !activeSeries[combo.data.LineIndex] {
					c.SetCellStyle(p, cell.Style.Faint(true))
				}
				continue
			}
			accent := lipgloss.Color("14")
			if lineSel {
				accent = lipgloss.Color("11")
			}
			c.SetCellStyle(p, cell.Style.Faint(false).Bold(true).Foreground(accent))
			continue
		}
		selected, focused := false, false
		for _, i := range indices {
			selected = selected || m.selected[m.marks[i].ID]
			focused = focused || i == m.focus
		}
		style := cell.Style
		if len(m.selected) > 0 && !selected {
			style = style.Faint(true)
		}
		if selected || focused {
			accent := lipgloss.Color("14") // cyan focus; yellow selection
			if selected {
				accent = lipgloss.Color("11")
			}
			style = style.Faint(false).Bold(true)
			bg := cell.Style.GetBackground()
			_, noBg := bg.(lipgloss.NoColor)
			if m.spec.Type == ChartTypeHeatmap {
				style = style.Background(accent)
			} else if bg != nil && !noBg && cell.Rune != runes.FullBlock {
				// Target markers (┃ / ━) painted over a filled bar carry the bar's
				// fill as their background; use dark ink on the accent background.
				style = style.Foreground(lipgloss.Color("0")).Background(accent)
			} else {
				style = style.Foreground(accent)
			}
		}
		c.SetCellStyle(p, style)
	}
	// Put an ASCII badge in one painted cell per active mark. Unlike underline
	// or reverse video on block glyphs, it remains legible without ANSI color.
	// Choose topmost/leftmost cells deterministically, independent of map order.
	anchors := map[int]canvas.Point{}
	for p, indices := range cells {
		braille := isCombo && isBrailleRune(c.Cell(p).Rune)
		for _, i := range indices {
			if !m.selected[m.marks[i].ID] && i != m.focus {
				continue
			}
			old, exists := anchors[i]
			if isCombo && m.marks[i].Series == combo.data.BarIndex {
				oldBraille := exists && isBrailleRune(c.Cell(old).Rune)
				if exists && braille && !oldBraille {
					continue
				}
				if exists && !braille && oldBraille {
					anchors[i] = p
					continue
				}
			}
			if !exists || p.Y < old.Y || (p.Y == old.Y && p.X < old.X) {
				anchors[i] = p
			}
		}
	}
	badges := map[canvas.Point][2]bool{}
	for i, p := range anchors {
		flags := badges[p]
		flags[0] = flags[0] || m.selected[m.marks[i].ID]
		flags[1] = flags[1] || i == m.focus
		badges[p] = flags
	}
	for p, flags := range badges {
		glyph, accent := '>', lipgloss.Color("14")
		if flags[0] {
			glyph, accent = '*', lipgloss.Color("11")
		}
		if flags[0] && flags[1] {
			glyph = '@'
		}
		c.SetCell(p, canvas.NewCellWithStyle(glyph, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(accent)))
	}
	// Interior cells participate only in picking. Keep the emphasis and
	// badge on the observation, not on the first cell in its segment.
	for pt, indices := range segments {
		for _, i := range indices {
			add(pt, i)
		}
	}
	for pt, indices := range cells {
		if len(indices) < 2 {
			continue
		}
		slices.SortFunc(indices, func(i, j int) int {
			a, b := m.marks[i].Series, m.marks[j].Series
			if isCombo && a != b {
				if a == combo.data.BarIndex {
					return -1
				}
				return 1
			}
			return i - j
		})
		cells[pt] = slices.Compact(indices)
	}
	m.cells = cells
	m.model = built.(interface{ View() string })
	return nil
}
