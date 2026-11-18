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
}
