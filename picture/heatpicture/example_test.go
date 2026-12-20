// ntcharts - Copyright (c) 2026 Neomantra Corp.

package heatpicture_test

import (
	"fmt"
	"image/color"

	"github.com/charmbracelet/x/ansi"

	"github.com/NimbleMarkets/ntcharts/v2/picture/heatpicture"
)

func Example() {
	m := heatpicture.New()
	m.SetSize(8, 2)
	m.SetColorScale([]color.Color{color.Black, color.White})
	cmd := m.SetSampler(func(x, y float64) float64 { return (x + y) / 2 })
	m.Update(cmd())
	// Print the view directly in a terminal to keep the colors.
	fmt.Println(ansi.Strip(m.View().Content))
	// Output:
	// ▄▄▄▄▄▄▄▄
	// ▄▄▄▄▄▄▄▄
}
