// ntcharts - Copyright (c) 2026 Neomantra Corp.

package timeserieslinechart_test

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/NimbleMarkets/ntcharts/v2/linechart/timeserieslinechart"
)

func Example() {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m := timeserieslinechart.New(22, 6,
		timeserieslinechart.WithTimeRange(start, start.Add(48*time.Hour)))
	for i, v := range []float64{1, 4, 2} {
		t := start.AddDate(0, 0, i)
		m.Push(timeserieslinechart.TimePoint{Time: t, Value: v})
	}
	m.Draw()
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 4│        ╭───╮
	//  │     ╭──╯   ╰────╮
	// 2│ ╭───╯           ╰──
	//  ├─╯
	// 0└────────────────────
	//  '26 01/01   01/02
}

// Start the Y axis near the prices so small daily changes are visible.
func ExampleWithYRange_prices() {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	prices := []float64{498, 502, 496, 504, 500}
	end := start.AddDate(0, 0, len(prices)-1)
	m := timeserieslinechart.New(32, 8,
		timeserieslinechart.WithTimeRange(start, end),
		timeserieslinechart.WithYRange(494, 506))
	for i, price := range prices {
		m.Push(timeserieslinechart.TimePoint{Time: start.AddDate(0, 0, i), Value: price})
	}
	m.Draw()
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 506│
	//    │                    ╭─╮
	// 502│     ╭──╮         ╭─╯ ╰───╮
	//    │ ╭───╯  ╰─╮     ╭─╯       ╰─
	// 498├─╯        ╰─╮ ╭─╯
	//    │            ╰─╯
	// 494└────────────────────────────
	//    '26 01/01   01/02   01/03
}

func ExampleModel_DrawCandle() {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	m := timeserieslinechart.New(22, 8,
		timeserieslinechart.WithTimeRange(start, start.Add(72*time.Hour)),
		timeserieslinechart.WithYRange(0, 6))
	for i, bar := range []struct{ open, high, low, close float64 }{{2, 5, 1, 4}, {4, 6, 1, 3}} {
		t := start.AddDate(0, 0, i+1)
		m.PushDataSet("open", timeserieslinechart.TimePoint{Time: t, Value: bar.open})
		m.PushDataSet("high", timeserieslinechart.TimePoint{Time: t, Value: bar.high})
		m.PushDataSet("low", timeserieslinechart.TimePoint{Time: t, Value: bar.low})
		m.PushDataSet("close", timeserieslinechart.TimePoint{Time: t, Value: bar.close})
	}
	m.DrawCandle("open", "high", "low", "close", lipgloss.NewStyle(), lipgloss.NewStyle())
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 6│      ╷      │
	//  │      ╽      ╽
	// 4│      ┃      ┃
	//  │      ┃      │
	// 2│      │      │
	//  │
	// 0└────────────────────
	//  '26 01/01   01/02
}
