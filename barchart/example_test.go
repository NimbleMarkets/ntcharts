// ntcharts - Copyright (c) 2026 Neomantra Corp.

package barchart_test

import (
	"fmt"
	"strings"

	"github.com/NimbleMarkets/ntcharts/v2/barchart"
)

func Example() {
	m := barchart.New(10, 6)
	m.Push(barchart.BarData{Label: "A", Values: []barchart.BarValue{{Value: 5}}})
	m.Push(barchart.BarData{Label: "B", Values: []barchart.BarValue{{Value: 2}}})
	m.Draw()
	for _, line := range strings.Split(m.View(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// ████
	// ████
	// ████ ▅▅▅▅
	// ████ ████
	// ──────────
	// A    B
}
