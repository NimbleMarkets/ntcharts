// ntcharts - Copyright (c) 2026 Neomantra Corp.

package picture_test

import (
	"fmt"
	"image"
	"image/color"

	"github.com/charmbracelet/x/ansi"

	"github.com/NimbleMarkets/ntcharts/v2/picture"
)

func Example() {
	m := picture.New()
	m.SetSize(4, 1)
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	img.Set(0, 0, color.White)
	m.SetImage(img)
	// Print the view directly in a terminal to keep the colors.
	fmt.Println(ansi.Strip(m.View().Content))
	// Output:
	// ▄▄▄▄
}
