// ntcharts - Copyright (c) 2026 Neomantra Corp.

package canvas

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestContinuationKeepsOneColumnPerCell(t *testing.T) {
	set := func(c *Model, runes ...rune) {
		for x, r := range runes {
			c.SetCell(Point{X: x, Y: 0}, NewCell(r))
		}
	}
	view := func(c Model) string { return ansi.Strip(c.View()) }

	c := New(5, 1)
	set(&c, '界', Continuation, 'a', 0, 'b')
	if got := view(c); got != "界a b" || ansi.StringWidth(got) != 5 {
		t.Errorf("after a double-width rune: %q", got)
	}

	// With no double-width rune before it, a continuation is a blank.
	c = New(5, 1)
	set(&c, 'x', Continuation, 'a', 0, 'b')
	if got := view(c); got != "x a b" {
		t.Errorf("orphan continuation: %q", got)
	}

	// A view that starts or ends inside a double-width rune draws a blank
	// for the half it has.
	c = New(5, 1)
	set(&c, '界', Continuation, 'a', '界', Continuation)
	c.ViewWidth = 3
	c.SetCursor(Point{X: 1, Y: 0})
	if got := view(c); got != " a " {
		t.Errorf("view cutting two double-width runes: %q", got)
	}

	// Overwriting the continuation cell clears the wide rune that owned it.
	c = New(4, 1)
	set(&c, '界', Continuation, 0, 0)
	c.SetCell(Point{X: 1, Y: 0}, NewCell('X'))
	if got := view(c); got != " X  " || ansi.StringWidth(got) != 4 {
		t.Errorf("overwrite continuation cell: %q (width %d)", got, ansi.StringWidth(got))
	}

	// Shrinking or shifting a wide rune across the right edge clears it.
	c = New(4, 1)
	set(&c, 0, 0, '界', Continuation)
	c.Resize(3, 1)
	c.ViewWidth = 3
	if got := view(c); got != "   " || ansi.StringWidth(got) != 3 {
		t.Errorf("resize cutting wide rune: %q", got)
	}
	c = New(3, 1)
	set(&c, 0, '界', Continuation)
	c.ShiftRight()
	if got := view(c); got != "   " || ansi.StringWidth(got) != 3 {
		t.Errorf("ShiftRight cutting wide rune: %q", got)
	}
	c = New(3, 1)
	set(&c, '界', Continuation, 'a')
	c.ShiftLeft()
	if got := view(c); got != " a " || ansi.StringWidth(got) != 3 {
		t.Errorf("ShiftLeft cutting wide rune: %q", got)
	}
	if got := c.Cell(Point{X: 0, Y: 0}).Rune; got == Continuation {
		t.Errorf("ShiftLeft left an orphan Continuation rune in column 0")
	}

	// SetTextWithStyle overwriting the second half of a wide glyph clears it,
	// and a multi-rune sequence whose first rune is narrower blanks all its columns.
	c = New(4, 1)
	c.SetTextWithStyle(Point{X: 0, Y: 0}, "界", defaultStyle)
	c.SetTextWithStyle(Point{X: 1, Y: 0}, "X", defaultStyle)
	if got := view(c); got != " X  " || ansi.StringWidth(got) != 4 {
		t.Errorf("SetTextWithStyle over continuation: %q (width %d)", got, ansi.StringWidth(got))
	}
	c = New(4, 1)
	c.SetTextWithStyle(Point{X: 0, Y: 0}, "ABCD", defaultStyle)
	c.SetTextWithStyle(Point{X: 0, Y: 0}, "\u2764\ufe0f", defaultStyle)
	if got := view(c); got != "  CD" || ansi.StringWidth(got) != 4 {
		t.Errorf("SetTextWithStyle sequence blanking over ABCD: %q (width %d)", got, ansi.StringWidth(got))
	}

	// Text clipped off the left edge counts only columns drawn inside the canvas.
	c = New(4, 1)
	if n := c.SetTextWithStyle(Point{X: -3, Y: 0}, "ab", defaultStyle); n != 0 || view(c) != "    " {
		t.Errorf("SetTextWithStyle fully left-clipped: n=%d, view=%q", n, view(c))
	}
	if n := c.SetTextWithStyle(Point{X: -1, Y: 0}, "ab", defaultStyle); n != 1 || view(c) != "b   " {
		t.Errorf("SetTextWithStyle partially left-clipped: n=%d, view=%q", n, view(c))
	}
	c = New(4, 1)
	if n := c.SetTextWithStyle(Point{X: -1, Y: 0}, "界b", defaultStyle); n != 2 || view(c) != " b  " {
		t.Errorf("SetTextWithStyle left-clipped wide rune: n=%d, view=%q", n, view(c))
	}

	// ANSI escape sequences are skipped so cell writing matches ansi.StringWidth.
	c = New(4, 1)
	c.SetTextWithStyle(Point{X: 0, Y: 0}, "XXXX", defaultStyle)
	if n := c.SetTextWithStyle(Point{X: 0, Y: 0}, "\x1b[31mA\x1b[0m", defaultStyle); n != 1 || view(c) != "AXXX" {
		t.Errorf("SetTextWithStyle ANSI SGR overwrote adjacent cells: n=%d, view=%q", n, view(c))
	}
	if n := c.SetTextWithStyle(Point{X: 1, Y: 0}, "\x1b]8;;https://example.com\x07界\x1b]8;;\x07", defaultStyle); n != 2 || view(c) != "A界X" {
		t.Errorf("SetTextWithStyle ANSI OSC overwrote adjacent cells: n=%d, view=%q", n, view(c))
	}
}
