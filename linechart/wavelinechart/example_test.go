// ntcharts - Copyright (c) 2026 Neomantra Corp.

package wavelinechart_test

import (
	"fmt"
	"strings"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/linechart/wavelinechart"
)

func Example() {
	m := wavelinechart.New(12, 6, wavelinechart.WithXYRange(0, 9, 0, 4))
	for x, y := range []float64{1, 2, 3, 4, 3, 2, 1, 0, 1, 2} {
		m.Plot(canvas.Float64Point{X: float64(x), Y: y})
	}
	m.Draw()
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 4│  ╭╮
	//  │ ╭╯╰╮
	// 2│╭╯  │╭╮  ╭
	//  ├╯   ││╰╮╭╯
	// 0└────┴┴─┴┴─
	//  0 2 4 5 7
}
