// ntcharts - Copyright (c) 2026 Neomantra Corp.

package barchart_test

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/NimbleMarkets/ntcharts/v2/barchart"
)

type barApp struct {
	chart barchart.Model
}

func (m barApp) Init() tea.Cmd { return m.chart.Init() }

func (m barApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.chart.Resize(msg.Width, msg.Height)
		m.chart.Draw()
	case tea.KeyPressMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m barApp) View() tea.View {
	return tea.NewView(m.chart.View())
}

func Example_bubbleTea() {
	chart := barchart.New(20, 8)
	chart.Push(barchart.BarData{Label: "A", Values: []barchart.BarValue{{Value: 3}}})
	chart.Push(barchart.BarData{Label: "B", Values: []barchart.BarValue{{Value: 1}}})
	chart.Draw()
	app := barApp{chart: chart}

	// In main, run the app with tea.NewProgram(app).Run().
	// Here we simulate the window size message without opening a terminal.
	resized, _ := app.Update(tea.WindowSizeMsg{Width: 8, Height: 5})
	for _, line := range strings.Split(resized.View().Content, "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// ███
	// ███
	// ███ ███
	// ────────
	// A   B
}
