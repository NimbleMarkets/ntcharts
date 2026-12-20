// ntcharts - Copyright (c) 2026 Neomantra Corp.

package sparkline_test

import (
	"fmt"

	"github.com/NimbleMarkets/ntcharts/v2/sparkline"
)

func Example() {
	m := sparkline.New(6, 1)
	m.PushAll([]float64{1, 4, 2, 6, 8, 3})
	m.Draw()
	fmt.Println(m.View())
	// Output:
	// ▁▄▂▆█▃
}
