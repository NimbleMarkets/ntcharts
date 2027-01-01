// Draw a compass with a needle pointing northeast.
package main

import (
	"fmt"
	"image"
	"math"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
	"github.com/NimbleMarkets/ntcharts/v2/canvas/graph"

	"charm.land/lipgloss/v2"
)

func main() {
	m := canvas.New(13, 13)
	center := image.Pt(6, 6)
	labels := lipgloss.NewStyle().Bold(true)
	needle := lipgloss.NewStyle().Foreground(lipgloss.Color("1"))

	graph.DrawTextCircle(&m, center, 6, "·", lipgloss.NewStyle(), graph.WithTextFit(graph.TextRepeat))
	graph.DrawTextCircle(&m, center, 6, "NESW", labels,
		graph.WithTextStartAngle(-math.Pi/2), graph.WithTextFit(graph.TextStretch))
	graph.DrawTextLine(&m, center, image.Pt(9, 3), "/", needle, graph.WithTextFit(graph.TextRepeat))
	m.SetRune(center, '+')
	fmt.Println(m.View())
}
