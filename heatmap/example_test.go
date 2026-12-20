// ntcharts - Copyright (c) 2026 Neomantra Corp.

package heatmap_test

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/NimbleMarkets/ntcharts/v2/heatmap"
)

func Example() {
	m := heatmap.New(12, 5, heatmap.WithCellSize(1, 1),
		heatmap.WithXLabels([]string{"A", "B"}))
	m.SetXYRange(-0.5, 1.5, -0.5, 1.5)
	m.SetViewXYRange(-0.5, 1.5, -0.5, 1.5)
	m.PushAllMatrixRow([][]float64{{1, 4}, {3, 2}})
	m.Draw()
	// Print the view directly in a terminal to keep the colors.
	fmt.Println(strings.TrimSpace(ansi.Strip(m.View())))
	// Output:
	// A    B
}
