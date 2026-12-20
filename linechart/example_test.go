// ntcharts - Copyright (c) 2026 Neomantra Corp.

package linechart_test

import (
	"fmt"
	"strings"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/linechart"
)

func Example() {
	m := linechart.New(16, 6, 0, 10, 0, 4)
	m.DrawXYAxisAndLabel()
	m.DrawBrailleLine(canvas.Float64Point{X: 0, Y: 1}, canvas.Float64Point{X: 10, Y: 4})
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 4│         ⢀⡠⠤⠒⠉
	//  │    ⢀⣀⠤⠒⠉⠁
	// 2│⣀⠤⠒⠊⠁
	//  │
	// 0└──────────────
	//  0 1 3 4 6 7 9
}

func ExampleModel_DrawRune() {
	m := linechart.New(16, 6, 0, 10, 0, 4)
	m.DrawXYAxisAndLabel()
	for _, p := range []canvas.Float64Point{{X: 2, Y: 3}, {X: 5, Y: 1}, {X: 8, Y: 2}} {
		m.DrawRune(p, '•')
	}
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 4│
	//  │   •      •
	// 2│       •
	//  │
	// 0└──────────────
	//  0 1 3 4 6 7 9
}
