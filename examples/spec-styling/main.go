// ntcharts - Copyright (c) 2026 Neomantra Corp.

// Spec-styling is an interactive terminal gallery for the declarative spec
// styling and layout options: show_values, sparse tick_labels, scatter symbols,
// zero_line, nice_ticks (including dual-axis and live Resize refitting), wide
// CJK category labels, and block candlesticks.
//
// Resize your terminal window (or step dimensions with +/-, [/], j/k, and f to
// re-fit) to inspect how ticks, labels, value room, and candle widths adapt.
package main

import (
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	booba "github.com/NimbleMarkets/go-booba"
	tslc "github.com/NimbleMarkets/ntcharts/v2/linechart/timeserieslinechart"
	"github.com/NimbleMarkets/ntcharts/v2/spec"
)

const (
	tabBars = iota
	tabZeroNice
	tabDualTime
	tabCategorical
	tabOHLC
	numTabs
)

var tabTitles = [numTabs]string{
	"1:Bars+Values",
	"2:Zero+Nice",
	"3:Dual-Axis TS",
	"4:CJK Category",
	"5:Block OHLC",
}

var (
	frameStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("63"))
	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("63")).
			Padding(0, 1)
	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245")).
				Padding(0, 1)
	metaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))
)

type viewModel interface {
	View() string
}

type model struct {
	tab        int
	winW, winH int
	w, h       int
	fitWindow  bool

	// Interactive option toggles
	niceTicks   bool
	zeroLine    bool
	showValues  bool
	sparseTicks bool
	horizontal  bool
	lineMode    bool
	blockCandle bool
	showVolume  bool

	// Retained built model so pure dimension changes exercise live Resize()
	// on models that support stateful resizing.
	built    any
	buildErr error
}

func newModel() model {
	m := model{
		tab:         tabBars,
		winW:        84,
		winH:        24,
		w:           82,
		h:           19,
		fitWindow:   true,
		niceTicks:   true,
		zeroLine:    true,
		showValues:  true,
		sparseTicks: true,
		blockCandle: true,
		showVolume:  true,
	}
	m.rebuild()
	return m
}

func (m *model) syncWindowSize() {
	if m.fitWindow {
		m.w = max(12, m.winW-2)
		m.h = max(5, m.winH-5)
	}
}

func (m *model) resizeOrRebuild() {
	if m.built != nil && m.buildErr == nil {
		switch chart := m.built.(type) {
		case *spec.CategoricalModel:
			chart.Resize(m.w, m.h)
			return
		case *spec.ComboModel:
			chart.Resize(m.w, m.h)
			return
		case *spec.OHLCModel:
			chart.Resize(m.w, m.h)
			return
		case *tslc.Model:
			if m.tab == tabDualTime {
				chart.Resize(m.w, m.h)
				chart.DrawBrailleAll()
				return
			}
		}
	}
	m.rebuild()
}

func (m *model) rebuild() {
	m.built, m.buildErr = spec.Build(m.currentSpec())
}

func (m model) currentSpec() spec.Spec {
	switch m.tab {
	case tabBars:
		return m.barsSpec()
	case tabZeroNice:
		return m.zeroNiceSpec()
	case tabDualTime:
		return m.dualTimeSpec()
	case tabCategorical:
		return m.categoricalSpec()
	default:
		return m.ohlcSpec()
	}
}

func (m model) barsSpec() spec.Spec {
	orient := spec.OrientationVertical
	if m.horizontal {
		orient = spec.OrientationHorizontal
	}
	// Includes 3-sig-fig SI values (1.17k, 1.23k, 1.95k), fractional stacked
	// boundaries, a negative total, a named zero bar, and an unnamed zero spacer.
	labels := []string{"2025-Q1", "2025-Q2", "2025-Q3", "2025-Q4", "", "2026-Q1", "2026-Q2", "2026-Q3", "2026-Q4"}
	var ticks []string
	if m.sparseTicks {
		ticks = []string{"Q1 '25", "", "", "", "", "Q1 '26", "", "", "Q4 '26"}
	}
	return spec.Spec{
		Type:  spec.ChartTypeBar,
		Width: m.w, Height: m.h,
		XAxis: spec.XAxis{Labels: labels, TickLabels: ticks},
		Options: spec.Options{
			Stacked:     true,
			Orientation: orient,
			ShowValues:  m.showValues,
		},
		Theme: spec.Theme{Palette: []string{"#63b3ed", "#f6ad55", "#68d391"}},
		Data: spec.Data{Series: []spec.Series{
			{Name: "Core", Values: []spec.DataPoint{
				{Y: 720}, {Y: 810}, {Y: 0}, {Y: 1120}, {Y: 0}, {Y: 940}, {Y: -320}, {Y: 1210}, {Y: 1300},
			}},
			{Name: "Cloud", Values: []spec.DataPoint{
				{Y: 450}, {Y: 420}, {Y: 0}, {Y: 530}, {Y: 0}, {Y: 610}, {Y: -140}, {Y: 490}, {Y: 649},
			}},
			{Name: "Edge", Values: []spec.DataPoint{
				{Y: 0}, {Y: 0}, {Y: 0}, {Y: 300}, {Y: 0}, {Y: 180}, {Y: 0}, {Y: 251}, {Y: 0},
			}},
		}},
	}
}

func (m model) zeroNiceSpec() spec.Spec {
	typ := spec.ChartTypeScatter
	if m.lineMode {
		typ = spec.ChartTypeLine
	}
	return spec.Spec{
		Type:  typ,
		Width: m.w, Height: m.h,
		Options: spec.Options{
			NiceTicks: m.niceTicks,
			ZeroLine:  m.zeroLine,
		},
		Theme: spec.Theme{Palette: []string{"#63b3ed", "#fc8181"}},
		Data: spec.Data{Series: []spec.Series{
			{
				Name:   "North",
				Symbol: "•",
				Values: []spec.DataPoint{
					{X: 0.0, Y: -3.2}, {X: 2.0, Y: -1.4}, {X: 4.0, Y: 0.0},
					{X: 6.0, Y: 2.7}, {X: 8.0, Y: 5.4}, {X: 10.0, Y: 7.9},
				},
			},
			{
				Name:   "South",
				Symbol: "×",
				Values: []spec.DataPoint{
					{X: 0.0, Y: 4.6}, {X: 2.0, Y: 2.1}, {X: 4.0, Y: 0.0},
					{X: 6.0, Y: -0.9}, {X: 8.0, Y: -2.3}, {X: 10.0, Y: -2.8},
				},
			},
		}},
	}
}

func (m model) dualTimeSpec() spec.Spec {
	two := 2
	co2 := []float64{315.9, 326.8, 338.7, 354.4, 369.5, 389.9, 414.2, 421.1}
	anomaly := []float64{0.03, 0.11, 0.26, 0.45, 0.61, 0.73, 1.02, 1.18}
	var left, right []spec.DataPoint
	for i := range co2 {
		ts := time.Date(1960+i*9, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
		left = append(left, spec.DataPoint{X: ts, Y: co2[i]})
		right = append(right, spec.DataPoint{X: ts, Y: anomaly[i]})
	}
	minLeft := 315.9
	return spec.Spec{
		Type:  spec.ChartTypeTimeSeries,
		Width: m.w, Height: m.h,
		XAxis:  spec.XAxis{Format: spec.Format{Kind: "time", Layout: "2006"}},
		YAxis:  spec.YAxis{Min: &minLeft},
		Y2Axis: &spec.YAxis{Format: spec.Format{Kind: "number", Precision: &two}},
		Options: spec.Options{
			NiceTicks: m.niceTicks,
		},
		Theme: spec.Theme{Palette: []string{"#68d391", "#f6ad55"}},
		Data: spec.Data{Series: []spec.Series{
			{Name: "CO2 ppm", Values: left},
			{Name: "Anomaly C", YAxis: spec.YAxisRight, Values: right},
		}},
	}
}

func (m model) categoricalSpec() spec.Spec {
	typ := spec.ChartTypeLine
	if !m.lineMode {
		typ = spec.ChartTypeScatter
	}
	labels := []string{
		"東京 W1", "東京 W2", "東京 W3", "東京 W4",
		"上海 W5", "上海 W6", "上海 W7", "上海 W8",
		"서울 W9", "서울 W10", "서울 W11", "서울 W12",
	}
	var ticks []string
	if m.sparseTicks {
		ticks = []string{
			"東京 W1", "", "", "",
			"上海 W5", "", "", "",
			"서울 W9", "", "", "서울 W12",
		}
	}
	ys := []float64{-2.4, -1.1, 0.0, 1.8, 3.4, 2.2, 0.6, -0.8, -1.9, 0.4, 2.9, 4.3}
	pts := make([]spec.DataPoint, len(labels))
	for i, k := range labels {
		pts[i] = spec.DataPoint{X: k, Y: ys[i]}
	}
	return spec.Spec{
		Type:  typ,
		Width: m.w, Height: m.h,
		XAxis: spec.XAxis{
			Type:       spec.XAxisCategory,
			Labels:     labels,
			TickLabels: ticks,
		},
		Options: spec.Options{
			NiceTicks: m.niceTicks,
			ZeroLine:  m.zeroLine,
		},
		Theme: spec.Theme{Palette: []string{"#b794f4"}},
		Data:  spec.Data{Series: []spec.Series{{Name: "Delta", Symbol: "◆", Values: pts}}},
	}
}

func (m model) ohlcSpec() spec.Spec {
	candleStyle := spec.CandleStyleLine
	if m.blockCandle {
		candleStyle = spec.CandleStyleBlock
	}
	start := time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)
	deltas := []float64{3.2, -2.4, 4.1, -1.5, -3.6, 2.8, 3.9, -2.1, 1.4, -3.0, 4.4, 2.2, -1.8, 3.1}
	price := 104.0
	pts := make([]spec.OHLCPoint, len(deltas))
	for i, d := range deltas {
		day := i + (i/5)*2 // skip weekends
		closeP := price + d
		highP := max(price, closeP) + 1.8 + float64(i%3)*0.7
		lowP := min(price, closeP) - 1.6 - float64((i+1)%3)*0.6
		vol := 14000 + float64((i*11)%13)*1350
		pts[i] = spec.OHLCPoint{
			T: start.AddDate(0, 0, day),
			O: price, H: highP, L: lowP, C: closeP,
			V: &vol,
		}
		price = closeP
	}
	return spec.Spec{
		Type:  spec.ChartTypeOHLC,
		Width: m.w, Height: m.h,
		XAxis: spec.XAxis{Format: spec.Format{Kind: "time", Layout: "Jan 02"}},
		Options: spec.Options{
			CandleStyle: candleStyle,
			Volume:      m.showVolume,
			NiceTicks:   m.niceTicks,
		},
		Data: spec.Data{Series: []spec.Series{{Name: "Price", OHLC: pts}}},
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.winW, m.winH = msg.Width, msg.Height
		m.fitWindow = true
		m.syncWindowSize()
		m.resizeOrRebuild()
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1", "2", "3", "4", "5":
			m.tab = int(msg.String()[0] - '1')
			m.rebuild()
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % numTabs
			m.rebuild()
		case "shift+tab", "left", "h":
			m.tab = (m.tab - 1 + numTabs) % numTabs
			m.rebuild()
		case "n":
			m.niceTicks = !m.niceTicks
			m.rebuild()
		case "z":
			m.zeroLine = !m.zeroLine
			m.rebuild()
		case "v":
			if m.tab == tabOHLC {
				m.showVolume = !m.showVolume
			} else {
				m.showValues = !m.showValues
			}
			m.rebuild()
		case "t":
			m.sparseTicks = !m.sparseTicks
			m.rebuild()
		case "o":
			m.horizontal = !m.horizontal
			m.rebuild()
		case "m":
			m.lineMode = !m.lineMode
			m.rebuild()
		case "c":
			m.blockCandle = !m.blockCandle
			m.rebuild()
		case "+", "=":
			m.fitWindow = false
			m.w, m.h = m.w+6, m.h+2
			m.resizeOrRebuild()
		case "-", "_":
			m.fitWindow = false
			m.w, m.h = max(8, m.w-6), max(4, m.h-2)
			m.resizeOrRebuild()
		case "]":
			m.fitWindow = false
			m.w += 4
			m.resizeOrRebuild()
		case "[":
			m.fitWindow = false
			m.w = max(8, m.w-4)
			m.resizeOrRebuild()
		case "k":
			m.fitWindow = false
			m.h++
			m.resizeOrRebuild()
		case "j":
			m.fitWindow = false
			m.h = max(4, m.h-1)
			m.resizeOrRebuild()
		case "f":
			m.fitWindow = true
			m.syncWindowSize()
			m.resizeOrRebuild()
		}
	}
	return m, nil
}

func (m model) tabBar() string {
	var out string
	for i, title := range tabTitles {
		if i == m.tab {
			out += activeTabStyle.Render(title)
		} else {
			out += inactiveTabStyle.Render(title)
		}
		if i+1 < len(tabTitles) {
			out += " "
		}
	}
	return out
}

func (m model) statusLine() string {
	mode := "fit"
	if !m.fitWindow {
		mode = "manual"
	}
	var opts string
	switch m.tab {
	case tabBars:
		opts = fmt.Sprintf("v:values=%t  t:sparse_ticks=%t  o:horiz=%t", m.showValues, m.sparseTicks, m.horizontal)
	case tabZeroNice:
		opts = fmt.Sprintf("n:nice=%t  z:zero_line=%t  m:line=%t", m.niceTicks, m.zeroLine, m.lineMode)
	case tabDualTime:
		opts = fmt.Sprintf("n:nice=%t  (live Resize on *timeserieslinechart.Model)", m.niceTicks)
	case tabCategorical:
		opts = fmt.Sprintf("n:nice=%t  z:zero_line=%t  t:sparse_ticks=%t  m:scatter=%t", m.niceTicks, m.zeroLine, m.sparseTicks, m.lineMode)
	case tabOHLC:
		opts = fmt.Sprintf("c:block=%t  v:volume=%t  n:nice=%t", m.blockCandle, m.showVolume, m.niceTicks)
	}
	return metaStyle.Render(fmt.Sprintf(
		"size:%dx%d (%s)  %s  |  1-5/tab:chart  +/-,[/],j/k:size  f:fit  q:quit",
		m.w, m.h, mode, opts,
	))
}

func (m model) View() tea.View {
	body := ""
	if m.buildErr != nil {
		body = fmt.Sprintf("Build error at %dx%d:\n  %v\n\n(Press + or f to enlarge.)", m.w, m.h, m.buildErr)
	} else if vm, ok := m.built.(viewModel); ok {
		body = vm.View()
	}
	s := m.tabBar() + "\n" + m.statusLine() + "\n" + frameStyle.Render(body)
	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

func main() {
	if err := booba.Run(newModel()); err != nil {
		fmt.Fprintln(os.Stderr, "Error running program:", err)
		os.Exit(1)
	}
}
