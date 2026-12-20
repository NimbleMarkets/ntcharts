// ntcharts - Copyright (c) 2026 Neomantra Corp.

package streamlinechart_test

import (
	"fmt"
	"strings"

	"github.com/NimbleMarkets/ntcharts/v2/linechart/streamlinechart"
)

func Example() {
	m := streamlinechart.New(10, 5)
	for _, v := range []float64{1, 2, 4, 3, 1, 2, 3, 4} {
		m.Push(v)
	}
	m.Draw()
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// 3│  │╰╮ ╭╯
	//  │ ╭╯ │╭╯
	// 2│ │  ││
	//  │─╯  ╰╯
	// 0│
}
