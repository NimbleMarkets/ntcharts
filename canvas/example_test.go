// ntcharts - Copyright (c) 2026 Neomantra Corp.

package canvas_test

import (
	"fmt"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"
)

func Example() {
	m := canvas.New(5, 2)
	m.SetLines([]string{"hello", "world"})
	fmt.Println(m.View())
	// Output:
	// hello
	// world
}
