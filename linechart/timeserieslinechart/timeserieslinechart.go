// ntcharts - Copyright (c) 2024 Neomantra Corp.

// Package timeserieslinechart implements a linechart that draws lines
// for time series data points.
//
// Use Push and Draw for one series, PushDataSet and DrawAll for several,
// or DrawCandle for open, high, low and close data sets.
//
// The Y range starts at [0, 1] and expands as points arrive. For positive
// prices near 500, the zero baseline can hide small changes. Use WithYRange
// to start near the prices, or call m.FitYToView() after pushing points and
// before Draw to fit the visible time window.
//
//	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
//	m := timeserieslinechart.New(22, 6,
//	    timeserieslinechart.WithTimeRange(start, start.Add(48*time.Hour)))
//	for i, v := range []float64{1, 4, 2} {
//	    t := start.AddDate(0, 0, i)
//	    m.Push(timeserieslinechart.TimePoint{Time: t, Value: v})
//	}
//	m.Draw()
//	fmt.Println(m.View())
//
// For price and candlestick examples, see example_test.go in this package.
// For Bubble Tea v2, follow the same resize and redraw pattern shown in
// barchart/bubbletea_example_test.go at the module root.
package timeserieslinechart

// https://en.wikipedia.org/wiki/Moving_average

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/buffer"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/graph"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/runes"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const DefaultDataSetName = "default"

func DateTimeLabelFormatter() linechart.LabelFormatter {
	var yearLabel string
	return func(i int, v float64) string {
		if i == 0 { // reset year labeling if redisplaying values
			yearLabel = ""
		}
		t := time.UnixMilli(int64(math.Round(v * 1e3))).UTC()
		monthDay := t.Format("01/02")
		year := t.Format("'06")
		if yearLabel != year { // apply year label if first time seeing year
			yearLabel = year
			return fmt.Sprintf("%s %s", yearLabel, monthDay)
		} else {
			return monthDay
		}
	}
}

func HourTimeLabelFormatter() linechart.LabelFormatter {
	return func(i int, v float64) string {
		t := time.UnixMilli(int64(math.Round(v * 1e3))).UTC()
		return t.Format("15:04:05")
	}
}

type TimePoint struct {
	Time  time.Time
	Value float64
}

// cAverage tracks cumulative average
type cAverage struct {
	Avg   float64
	Count float64
}

// Add adds a float64 to current cumulative average
func (a *cAverage) Add(f float64) float64 {
	a.Count += 1
	a.Avg += (f - a.Avg) / a.Count
	return a.Avg
}

type dataSet struct {
	LineStyle runes.LineStyle // type of line runes to draw
	Style     lipgloss.Style

	// stores TimePoints as FloatPoint64{X:time.Time, Y: value}
	// time.Time will be converted to seconds since epoch.
	// both time and value will be scaled to fit the graphing area
	tBuf *buffer.Float64PointScaleBuffer
}

// Model contains state of a timeserieslinechart with an embedded linechart.Model
// The X axis contains time.Time values and the Y axis contains float64 values.
// A data set consists of a sequence TimePoints in chronological order.
// If multiple TimePoints map to the same column, then average value the time points
// will be used as the Y value of the column.
// The X axis contains a time range and the Y axis contains a numeric value range.
// Uses linechart Model UpdateHandler() for processing keyboard and mouse messages.
type Model struct {
	linechart.Model
	dLineStyle runes.LineStyle     // default data set LineStyletype
	dStyle     lipgloss.Style      // default data set Style
	dSets      map[string]*dataSet // maps names to data sets
	y2Sets     map[string]bool     // names of data sets on the right Y axis; nil until used
}

// New returns a timeserieslinechart Model initialized from
// width, height, Y value range and various options.
// By default, the chart will set time.Now() as the minimum time,
// enable auto set X and Y value ranges,
// and only allow moving viewport on X axis.
func New(w, h int, opts ...Option) Model {
	min := time.Now()
	max := min.Add(time.Second)
	m := Model{
		Model: linechart.New(w, h, float64(min.UnixMilli())/1e3, float64(max.UnixMilli())/1e3, 0, 1,
			linechart.WithXYSteps(4, 2),
			linechart.WithXLabelFormatter(DateTimeLabelFormatter()),
			linechart.WithAutoXYRange(),                        // automatically adjust value ranges
			linechart.WithUpdateHandler(DateUpdateHandler(1))), // only scroll on X axis, increments by 1 day
		dLineStyle: runes.ArcLineStyle,
		dStyle:     lipgloss.NewStyle(),
		dSets:      make(map[string]*dataSet),
	}
	for _, opt := range opts {
		opt(&m)
	}
	m.UpdateGraphSizes()
	m.rescaleData()
	if _, ok := m.dSets[DefaultDataSetName]; !ok {
		m.dSets[DefaultDataSetName] = m.newDataSet()
	}
	return m
}

// newDataSet returns a new initialize *dataSet.
func (m *Model) newDataSet() *dataSet {
	// use GraphHeight() for y scale factor to align with y axis ticks.
	// Origin().Y is h-1 when xStep==0, which mis-scales by one row.
	xs := float64(m.GraphWidth()) / (m.ViewMaxX() - m.ViewMinX())  // x scale factor
	ys := float64(m.GraphHeight()) / (m.ViewMaxY() - m.ViewMinY()) // y scale factor
	offset := canvas.Float64Point{X: m.ViewMinX(), Y: m.ViewMinY()}
	scale := canvas.Float64Point{X: xs, Y: ys}
	return &dataSet{
		LineStyle: m.dLineStyle,
		Style:     m.dStyle,
		tBuf:      buffer.NewFloat64PointScaleBuffer(offset, scale),
	}
}

// rescaleData will reinitialize time chunks and
// map time points into graph columns for display
func (m *Model) rescaleData() {
	// rescale time points buffer; use GraphHeight() for y scale factor
	// to align with y axis ticks (see newDataSet).
	xs := float64(m.GraphWidth()) / (m.ViewMaxX() - m.ViewMinX())  // x scale factor
	ys := float64(m.GraphHeight()) / (m.ViewMaxY() - m.ViewMinY()) // y scale factor
	offset := canvas.Float64Point{X: m.ViewMinX(), Y: m.ViewMinY()}
	scale := canvas.Float64Point{X: xs, Y: ys}
	for _, ds := range m.dSets {
		if ds.tBuf.Offset() != offset {
			ds.tBuf.SetOffset(offset)
		}
		if ds.tBuf.Scale() != scale {
			ds.tBuf.SetScale(scale)
		}
	}
}

// graphPoints returns the data set's points scaled to the graphing area.
// Points of a data set on the right Y axis are mapped onto the left axis
// first. On a log Y axis, ok[i] is false for a point with no place on it,
// which must not be drawn; ok is nil when every point can be.
func (m *Model) graphPoints(n string, ds *dataSet) (points []canvas.Float64Point, ok []bool) {
	scale, right := m.y2Scale(n)
	if !right {
		scale = m.YScale()
		if scale != linechart.ScaleLog {
			return ds.tBuf.ReadAll(), nil
		}
	}
	// the buffer scales linearly against the left axis, so scale its raw
	// data points instead
	raw := ds.tBuf.ReadAllRaw()
	points = make([]canvas.Float64Point, len(raw))
	if scale == linechart.ScaleLog {
		ok = make([]bool, len(raw))
	}
	for i, p := range raw {
		valid := scale.Valid(p.Y)
		if right {
			if valid {
				p.Y = m.Y2ToY(p.Y)
			} else {
				p.Y = m.ViewMinY()
			}
		}
		points[i] = m.ScaleFloat64PointForLine(p)
		if ok != nil {
			ok[i] = valid
		}
	}
	return points, ok
}

// SetNiceTicks sets whether a linear X or Y axis labels round values.
// See linechart.Model.SetNiceTicks. Existing data will be rescaled.
func (m *Model) SetNiceTicks(x, y bool) {
	m.Model.SetNiceTicks(x, y)
	m.rescaleData()
}

// SetNiceYRange sets the un-widened left Y range and widens it to whole ticks
// when nice Y ticks are enabled on a linear axis. See
// linechart.Model.SetNiceYRange. Existing data will be rescaled.
func (m *Model) SetNiceYRange(min, max float64) {
	m.Model.SetNiceYRange(min, max)
	m.rescaleData()
}

// SetNiceY2Range sets the un-widened right Y range and widens it to whole
// ticks when nice Y ticks are enabled on a linear right axis. See
// linechart.Model.SetNiceY2Range. Existing data will be rescaled.
func (m *Model) SetNiceY2Range(min, max float64) {
	m.Model.SetNiceY2Range(min, max)
	m.rescaleData()
}

// SetYScale sets the scale of the Y axis. See linechart.Model.SetYScale.
// On a log Y axis, values that are not greater than zero are not drawn:
// lines break around them and their candles are left out.
// Existing data will be rescaled.
func (m *Model) SetYScale(s linechart.Scale) {
	m.Model.SetYScale(s)
	m.rescaleData()
}

// SetYAxis sets the left Y axis. See linechart.Model.SetYAxis.
// Existing data will be rescaled.
func (m *Model) SetYAxis(a linechart.Axis) {
	m.Model.SetYAxis(a)
	m.rescaleData()
}

// SetY2Axis adds a right Y axis, or replaces it. See
// linechart.Model.SetY2Axis. Put data sets on it with SetDataSetYAxis.
// Data pushed to right-assigned sets before this call was auto-ranged
// against the left axis, and that left range is not undone.
// Existing data will be rescaled.
func (m *Model) SetY2Axis(a linechart.Axis) {
	m.Model.SetY2Axis(a)
	m.rescaleData()
}

// ClearY2Axis removes the right Y axis. Data sets keep their axis
// assignment, and those on the right are drawn against the left axis until
// a right axis is set again. Existing data will be rescaled.
func (m *Model) ClearY2Axis() {
	m.Model.ClearY2Axis()
	m.rescaleData()
}

// SetDataSetYAxis puts the data set given by name string on the left or
// right Y axis, creating the data set if needed. All data sets start on
// the left axis. A data set on the right axis is drawn, auto-ranged and
// fitted as a left one while the chart has no right axis (see SetY2Axis).
// Data sets drawn together by DrawCandle should share one axis.
func (m *Model) SetDataSetYAxis(n string, side linechart.YAxisSide) {
	if _, ok := m.dSets[n]; !ok {
		m.dSets[n] = m.newDataSet()
	}
	if side == linechart.YAxisRight {
		if m.y2Sets == nil {
			m.y2Sets = make(map[string]bool)
		}
		m.y2Sets[n] = true
	} else {
		delete(m.y2Sets, n)
	}
}

// y2Scale returns the right Y axis's scale and true if the data set given
// by name is drawn against the right axis: it is assigned to it and the
// chart has one.
func (m *Model) y2Scale(n string) (linechart.Scale, bool) {
	if !m.y2Sets[n] {
		return linechart.ScaleLinear, false
	}
	a, ok := m.Y2Axis()
	return a.Scale, ok
}

// autoAdjustRange auto-ranges f against the Y axis the data set given by
// name is drawn against.
func (m *Model) autoAdjustRange(n string, f canvas.Float64Point) bool {
	if _, right := m.y2Scale(n); right {
		return m.AutoAdjustY2Range(f)
	}
	return m.AutoAdjustRange(f)
}

// ClearAllData will reset stored data values in all data sets.
func (m *Model) ClearAllData() {
	for _, ds := range m.dSets {
		ds.tBuf.Clear()
	}
	m.dSets[DefaultDataSetName] = m.newDataSet()
}

// ClearDataSet will erase stored data set given by name string.
func (m *Model) ClearDataSet(n string) {
	if ds, ok := m.dSets[n]; ok {
		ds.tBuf.Clear()
	}
}

// SetTimeRange updates the minimum and maximum expected time values.
// Existing data will be rescaled.
func (m *Model) SetTimeRange(min, max time.Time) {
	m.Model.SetXRange(float64(min.UnixMilli())/1e3, float64(max.UnixMilli())/1e3)
	m.rescaleData()
}

// SetYRange updates the minimum and maximum expected Y values.
// Existing data will be rescaled.
func (m *Model) SetYRange(min, max float64) {
	m.Model.SetYRange(min, max)
	m.rescaleData()
}

// SetViewTimeRange updates the displayed minimum and maximum time values.
// Existing data will be rescaled.
func (m *Model) SetViewTimeRange(min, max time.Time) {
	m.Model.SetViewXRange(float64(min.UnixMilli())/1e3, float64(max.UnixMilli())/1e3)
	m.rescaleData()
}

// SetViewYRange updates the displayed minimum and maximum Y values.
// Existing data will be rescaled.
func (m *Model) SetViewYRange(min, max float64) {
	m.Model.SetViewYRange(min, max)
	m.rescaleData()
}

// SetViewTimeAndYRange updates the displayed minimum and maximum time and Y values.
// Existing data will be rescaled.
func (m *Model) SetViewTimeAndYRange(minX, maxX time.Time, minY, maxY float64) {
	m.Model.SetViewXRange(float64(minX.UnixMilli())/1e3, float64(maxX.UnixMilli())/1e3)
	m.Model.SetViewYRange(minY, maxY)
	m.rescaleData()
}

// Resize will change timeserieslinechart display width and height.
// Existing data will be rescaled.
func (m *Model) Resize(w, h int) {
	m.Model.Resize(w, h)
	m.rescaleData()
}

// SetLineStyle will set the default line styles of data sets.
func (m *Model) SetLineStyle(ls runes.LineStyle) {
	m.dLineStyle = ls
	m.SetDataSetLineStyle(DefaultDataSetName, ls)
}

// SetStyle will set the default lipgloss styles of data sets.
func (m *Model) SetStyle(s lipgloss.Style) {
	m.dStyle = s
	m.SetDataSetStyle(DefaultDataSetName, s)
}

// SetDataSetLineStyle will set the line style of the given data set by name string.
func (m *Model) SetDataSetLineStyle(n string, ls runes.LineStyle) {
	if _, ok := m.dSets[n]; !ok {
		m.dSets[n] = m.newDataSet()
	}
	ds := m.dSets[n]
	ds.LineStyle = ls
}

// SetDataSetStyle will set the lipgloss style of the given data set by name string.
func (m *Model) SetDataSetStyle(n string, s lipgloss.Style) {
	if _, ok := m.dSets[n]; !ok {
		m.dSets[n] = m.newDataSet()
	}
	ds := m.dSets[n]
	ds.Style = s
}

// Push will push a TimePoint data value to the default data set
// to be displayed with Draw.
func (m *Model) Push(t TimePoint) {
	m.PushDataSet(DefaultDataSetName, t)
}

// Push will push a TimePoint data value to a data set
// to be displayed with Draw. Using given data set by name string.
func (m *Model) PushDataSet(n string, t TimePoint) {
	f := canvas.Float64Point{X: float64(t.Time.UnixMilli()) / 1e3, Y: t.Value}
	// auto adjust x and y ranges if enabled
	if m.autoAdjustRange(n, f) {
		m.UpdateGraphSizes()
		m.rescaleData()
	}
	if _, ok := m.dSets[n]; !ok {
		m.dSets[n] = m.newDataSet()
	}
	ds := m.dSets[n]
	ds.tBuf.Push(f)
}

// Draw will draw lines runes displayed from left to right
// of the graphing area of the canvas. Uses default data set.
func (m *Model) Draw() {
	m.DrawDataSets([]string{DefaultDataSetName})
}

// DrawAll will draw lines runes for all data sets
// from left to right of the graphing area of the canvas.
func (m *Model) DrawAll() {
	names := make([]string, 0, len(m.dSets))
	for n, ds := range m.dSets {
		if ds.tBuf.Length() > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	m.DrawDataSets(names)
}

// DrawDataSets will draw lines runes from left to right
// of the graphing area of the canvas for each data set given
// by name strings.
func (m *Model) DrawDataSets(names []string) {
	if len(names) == 0 {
		return
	}
	m.Clear()
	m.DrawXYAxisAndLabel()
	for _, n := range names {
		if ds, ok := m.dSets[n]; ok {
			dataPoints, ok := m.graphPoints(n, ds)
			dataLen := len(dataPoints)
			if dataLen == 0 {
				continue
			}
			// get sequence of line values for graphing
			seqY, filled := m.getLineSequence(dataPoints, ok)
			// convert to canvas coordinates and avoid drawing below X axis
			yCoords := canvas.CanvasYCoordinates(m.Origin().Y, seqY)
			if m.XStep() > 0 {
				for i, v := range yCoords {
					if v > m.Origin().Y {
						yCoords[i] = m.Origin().Y
					}
				}
			}
			startX := m.GraphRight() - len(yCoords)
			if ok != nil {
				// A column without data has no value to rest on: a log
				// axis has no zero. Draw each run of filled columns alone.
				for from := 0; from < len(yCoords); from++ {
					if !filled[from] {
						continue
					}
					to := from
					for to < len(yCoords) && filled[to] {
						to++
					}
					graph.DrawLineSequence(&m.Canvas,
						(startX+from == m.Origin().X),
						startX+from,
						yCoords[from:to],
						ds.LineStyle,
						ds.Style)
					from = to
				}
				continue
			}
			graph.DrawLineSequence(&m.Canvas,
				(startX == m.Origin().X),
				startX,
				yCoords,
				ds.LineStyle,
				ds.Style)
		}
	}
}

// DrawBraille will draw braille runes displayed from left to right
// of the graphing area of the canvas. Uses default data set.
func (m *Model) DrawBraille() {
	m.DrawBrailleDataSets([]string{DefaultDataSetName})
}

// DrawBrailleAll will draw braille runes for all data sets
// from left to right of the graphing area of the canvas.
func (m *Model) DrawBrailleAll() {
	names := make([]string, 0, len(m.dSets))
	for n, ds := range m.dSets {
		if ds.tBuf.Length() > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	m.DrawBrailleDataSets(names)
}

// DrawCandleOpts configures candle drawing.
type DrawCandleOpts struct {
	// Width is the candle body width in columns; < 1 is treated as 1.
	Width int
	// Block renders solid block bodies (█ ▄ ▀) instead of line runes.
	Block bool
	// SnapTimeBounds retains boundary candles displaced by floating-point
	// rounding (within 1e-9 graph columns). The default preserves strict clipping.
	SnapTimeBounds bool
}

// DrawCandleWithOpts draws candles with the given body width and style. The
// body spans opts.Width columns centered on the candle's time-scaled column,
// the wick stays in the center column. Width < 1 is treated as 1.
//
// Side columns are clamped to the graph area: columns at or left of the
// y-axis (Origin().X when YStep() > 0, or left of Origin().X when
// YStep() == 0 since there is no axis line) are skipped so wide candles
// never overdraw the y-axis or its tick labels, both of which live inside
// the canvas.
// Values outside the Y viewport are clipped before drawing so candles do
// not overwrite the x-axis or its labels.
//
// The candle's center column is clamped so its whole body fits in the
// drawable span (edge inset): edge candles shift inward up to half a body
// from their true time position instead of rendering half-clipped. This
// deliberately changes the output for the first and newest candles: at
// width 1 the inset is zero (half == right == 0) so behavior is unchanged
// and reduces to the previous newest-candle clamp.
//
// Requires four data sets containing candlestick data open, high, low, close values.
// Assumes that all data sets have the same number of TimePoints and
// the TimePoint at the same index of each data set has the same Time value.
func (m *Model) DrawCandleWithOpts(openName, highName, lowName, closeName string, bullStyle, bearStyle lipgloss.Style, opts DrawCandleOpts) {
	if len(openName) == 0 || len(highName) == 0 || len(lowName) == 0 || len(closeName) == 0 {
		return
	}
	if _, ok := m.dSets[openName]; !ok {
		return
	}
	if _, ok := m.dSets[highName]; !ok {
		return
	}
	if _, ok := m.dSets[lowName]; !ok {
		return
	}
	if _, ok := m.dSets[closeName]; !ok {
		return
	}
	// only draws up to the number of candles of the data sets with the lowest
	// amount of data values if length if data is not the same across all data sets
	oData, oOK := m.graphPoints(openName, m.dSets[openName])
	hData, hOK := m.graphPoints(highName, m.dSets[highName])
	lData, lOK := m.graphPoints(lowName, m.dSets[lowName])
	cData, cOK := m.graphPoints(closeName, m.dSets[closeName])
	limit := len(oData)
	if len(hData) < limit {
		limit = len(hData)
	}
	if len(lData) < limit {
		limit = len(lData)
	}
	if len(cData) < limit {
		limit = len(cData)
	}

	m.Clear()
	m.DrawXYAxisAndLabel()
	for i := 0; i < limit; i++ {
		// assuming all time values are the same, can just any of the values to check
		// if data point is outside of the current graph view to ignore
		// Floating-point scaling can place the final timestamp a fraction
		// above GraphWidth; retain it for the right-edge clamp.
		epsilon := 0.0
		if opts.SnapTimeBounds {
			epsilon = 1e-9
		}
		if oData[i].X < -epsilon || oData[i].X > float64(m.GraphWidth())+epsilon {
			continue
		}
		// a candle with a value that has no place on a log Y axis is not drawn
		if oOK != nil && !(oOK[i] && hOK[i] && lOK[i] && cOK[i]) {
			continue
		}
		var s lipgloss.Style
		var bl, bh float64
		if oData[i].Y > cData[i].Y { // check if bearish or bullish candle
			s = bearStyle
			bl = cData[i].Y
			bh = oData[i].Y
		} else {
			s = bullStyle
			bh = cData[i].Y
			bl = oData[i].Y
		}
		// Clip the value span as well as the time span. Canvas bounds alone
		// do not protect the x-axis and label rows below the graph area.
		low, high := lData[i].Y, hData[i].Y
		ceiling := float64(m.GraphHeight())
		if ceiling <= 0 || high < 0 || low > ceiling {
			continue
		}
		low, high = max(0, min(low, ceiling)), max(0, min(high, ceiling))
		bl, bh = max(0, min(bl, ceiling)), max(0, min(bh, ceiling))
		if opts.Block {
			bl, bh = snapBlockBody(low, bl, bh, high)
		}
		cw := max(1, opts.Width)
		drawX := m.CandleColumn(oData[i].X, cw)
		minCol := m.Origin().X
		if m.YStep() > 0 {
			minCol++
		}
		half := (cw - 1) / 2
		left := drawX - half
		y := m.Origin().Y - 1
		for x := left; x < left+cw; x++ {
			// a candle wider than the plot area is not clamped above, so
			// also stop at the right Y axis
			if x < minCol || x >= m.GraphRight() {
				continue
			}
			q := canvas.Point{X: x, Y: y}
			if opts.Block {
				if x == drawX {
					graph.DrawCandlestickBlockBottomToTop(&m.Canvas, q, low, bl, bh, high, s)
				} else {
					graph.DrawCandlestickBlockBottomToTop(&m.Canvas, q, bl, bl, bh, bh, s)
				}
			} else {
				if x == drawX {
					graph.DrawCandlestickBottomToTop(&m.Canvas, q, low, bl, bh, high, s)
				} else {
					graph.DrawCandlestickBottomToTop(&m.Canvas, q, bl, bl, bh, bh, s)
				}
			}
		}
	}
}

// snapBlockBody moves a block body's edges onto cell boundaries where a
// wick continues past them. A half block there would leave its empty half
// between the wick and the body, so the edge cell becomes either body or
// wick, whichever is nearer the true edge, for every column of the candle.
// Values are in rows from the bottom, as DrawCandlestickBlockBottomToTop
// takes them. The body keeps at least one cell.
func snapBlockBody(l, bl, bh, h float64) (float64, float64) {
	const inside = 1e-6 // just below a boundary: a full cell under it
	blf, bhf := math.Floor(bl), math.Floor(bh)
	if blf == bhf {
		return bl, bh
	}
	nl, nh := bl, bh
	if math.Floor(l) < blf { // a wick below
		if bl-blf > 0.5 {
			nl = blf + 1
		} else {
			nl = blf
		}
	}
	if bhf < math.Floor(h) { // a wick above
		if bh-bhf < 0.5 {
			nh = bhf - inside
		} else {
			nh = bhf + 1 - inside
		}
	}
	if math.Floor(nh) < math.Floor(nl) { // both edges rounded away: keep one cell
		if 1-(bl-blf) >= bh-bhf {
			nh = blf + 1 - inside
			nl = blf
		} else {
			nl, nh = bhf, bhf+1-inside
		}
	}
	return nl, nh
}

// DrawCandle draws single-column line-style candles. See DrawCandleWithOpts.
func (m *Model) DrawCandle(openName, highName, lowName, closeName string, bullStyle, bearStyle lipgloss.Style) {
	m.DrawCandleWithOpts(openName, highName, lowName, closeName, bullStyle, bearStyle, DrawCandleOpts{Width: 1})
}

// DrawBrailleDataSets will draw braille runes from left to right
// of the graphing area of the canvas for each data set given
// by name strings.
func (m *Model) DrawBrailleDataSets(names []string) {
	if len(names) == 0 {
		return
	}
	m.Clear()
	m.DrawXYAxisAndLabel()
	for _, n := range names {
		if ds, ok := m.dSets[n]; ok {
			dataPoints, ok := m.graphPoints(n, ds)
			dataLen := len(dataPoints)
			if dataLen == 0 {
				continue
			}
			// draw lines from each point to the next point
			bGrid := graph.NewBrailleGrid(m.GraphWidth(), m.GraphHeight(),
				0, float64(m.GraphWidth()), // X values already scaled to graph
				0, float64(m.GraphHeight())) // Y values already scaled to graph
			for i := 0; i < dataLen; i++ {
				if ok != nil && !ok[i] {
					continue
				}
				j := i + 1
				if j >= dataLen || (ok != nil && !ok[j]) {
					// Keep a valid point at the end of a run, even when
					// its next neighbour cannot sit on the log axis.
					j = i
				}
				p1 := dataPoints[i]
				p2 := dataPoints[j]
				// ignore points that will not be displayed
				bothBeforeMin := (p1.X < 0 && p2.X < 0)
				bothAfterMax := (p1.X > float64(m.GraphWidth()) && p2.X > float64(m.GraphWidth()))
				if bothBeforeMin || bothAfterMax {
					continue
				}
				// get braille grid points from two Float64Point data points
				gp1 := bGrid.GridPoint(p1)
				gp2 := bGrid.GridPoint(p2)
				// set all points in the braille grid
				// between two points that approximates a line
				points := graph.GetLinePointsWithLimit(gp1, gp2, m.MaxInterpolationPoints)
				for _, p := range points {
					bGrid.Set(p)
				}
			}

			// get all rune patterns for braille grid
			// and draw them on to the canvas
			startX := 0
			if m.YStep() > 0 {
				startX = m.Origin().X + 1
			}
			patterns := bGrid.BraillePatterns()
			graph.DrawBraillePatterns(&m.Canvas,
				canvas.Point{X: startX, Y: 0}, patterns, ds.Style)
		}
	}
}

// Set column background style to given lipgloss.Style background
// corresponding to timestamp at given time.Time.
// It is the column DrawCandle draws a candle with that time in.
func (m *Model) SetColumnBackgroundStyle(ts time.Time, s lipgloss.Style) {
	f := canvas.Float64Point{X: float64(ts.UnixMilli()) / 1e3, Y: 0}
	if f.X < m.ViewMinX() || f.X > m.ViewMaxX() || m.GraphWidth() <= 0 {
		return
	}
	// use default dataset to scale the given time to the canvas (any dataset do)
	sf := m.dSets[DefaultDataSetName].tBuf.ScaleDatum(f)
	// The newest time of the view scales to one column past the graph.
	// CandleColumn keeps it on the last column, under its candle.
	drawX := m.CandleColumn(sf.X, 1)
	for i := range m.Origin().Y {
		cs := m.Canvas.Cell(canvas.Point{X: drawX, Y: i}).Style.Copy() // copy cell foreground
		cs = cs.Background(s.GetBackground())                          // set cell background to given style background
		m.Canvas.SetCellStyle(canvas.Point{X: drawX, Y: i}, cs)
	}
}

// getLineSequence returns a sequence of Y values
// to draw line runes from a given set of scaled []FloatPoint64,
// and whether each column of the sequence holds any data.
// A non-nil ok marks the points that can be drawn (see graphPoints).
func (m *Model) getLineSequence(points []canvas.Float64Point, ok []bool) ([]int, []bool) {
	width := m.GraphRight() - m.Origin().X // line runes can draw on axes
	if width <= 0 {
		return []int{}, []bool{}
	}
	dataLen := len(points)
	// each index of the bucket corresponds to a graph column.
	// each index value is the average of data point values
	// that is mapped to that graph column.
	buckets := make([]cAverage, width)
	for i := 0; i < dataLen; i++ {
		if ok != nil && !ok[i] {
			continue
		}
		j := i + 1
		if j >= dataLen || (ok != nil && !ok[j]) {
			// A valid point before a gap still contributes its own column.
			j = i
		}
		p1 := canvas.NewPointFromFloat64Point(points[i])
		p2 := canvas.NewPointFromFloat64Point(points[j])
		// ignore points that will not be displayed on the graph
		bothBeforeMin := (p1.X < 0 && p2.X < 0)
		bothAfterMax := (p1.X > m.GraphWidth() && p2.X > m.GraphWidth())
		if bothBeforeMin || bothAfterMax {
			continue
		}
		// place all points between two points
		// that approximates a line into buckets
		points := graph.GetLinePointsWithLimit(p1, p2, m.MaxInterpolationPoints)
		for _, p := range points {
			if (p.X >= 0) && (p.X) < width {
				buckets[p.X].Add(float64(p.Y))
			}
		}
	}
	// populate sequence of Y values for drawing lines
	r := make([]int, width)
	filled := make([]bool, width)
	for i, v := range buckets {
		r[i] = int(math.Round(v.Avg))
		filled[i] = v.Count > 0
	}
	return r, filled
}

// Update processes bubbletea Msg by invoking
// UpdateHandlerFunc callback if linechart is focused.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	if !m.Focused() {
		return m, nil
	}
	m.UpdateHandler(&m.Model, msg)
	m.rescaleData()
	return m, nil
}

// CandleColumn maps a scaled graph X coordinate to a candle center column.
// It includes the Y-axis gutter, right-edge clamp and wide-body edge inset.
// Companion panels should use this with the same width as DrawCandleWithOpts.
func (m *Model) CandleColumn(x float64, width int) int {
	start := m.Origin().X
	if m.YStep() > 0 {
		start++
	}
	col := min(int(x)+start, m.GraphRight()-1)
	width = max(1, width)
	half := (width - 1) / 2
	if lo, hi := start+half, m.GraphRight()-1-(width-1-half); lo <= hi {
		col = max(lo, min(hi, col))
	}
	return col
}
