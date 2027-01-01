package graph

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/NimbleMarkets/ntcharts/v2/canvas"

	"github.com/charmbracelet/x/ansi"
)

func TestDrawTextFit(t *testing.T) {
	// Four points each, in reading order. The line goes right to left.
	line := []canvas.Point{image.Pt(3, 0), image.Pt(2, 0), image.Pt(1, 0), image.Pt(0, 0)}
	circle := []canvas.Point{image.Pt(2, 1), image.Pt(1, 2), image.Pt(0, 1), image.Pt(1, 0)}
	for _, tc := range []struct {
		fit                TextFit
		text, line, circle string
	}{
		{TextTruncate, "ab", "ab..", "ab.."},
		{TextTruncate, "abcd", "abcd", "abcd"},
		{TextTruncate, "abcde", "abcd", "abcd"},
		{TextRepeat, "ab", "abab", "abab"},
		{TextRepeat, "abcd", "abcd", "abcd"},
		{TextRepeat, "abcde", "abcd", "abcd"},
		{TextStretch, "ab", "a..b", "a.b."},
		{TextStretch, "abcd", "abcd", "abcd"},
		{TextStretch, "abcde", "abcd", "abcd"},
	} {
		m := canvas.New(4, 3)
		check := func(pts []canvas.Point, want string) {
			t.Helper()
			for i, r := range want {
				if got := m.Cell(pts[i]).Rune; got != r {
					t.Errorf("fit %d, text %q at %v: got %q, want %q", tc.fit, tc.text, pts[i], got, r)
				}
			}
		}
		m.Fill(canvas.NewCell('.'))
		DrawTextLine(&m, line[0], line[3], tc.text, red, WithTextFit(tc.fit))
		check(line, tc.line)
		m.Fill(canvas.NewCell('.'))
		DrawTextCircle(&m, image.Pt(1, 1), 1, tc.text, red, WithTextFit(tc.fit))
		check(circle, tc.circle)
	}
}

func TestDrawTextCircleStartAndDirection(t *testing.T) {
	m := canvas.New(7, 7)
	DrawTextCircle(&m, image.Pt(3, 3), 3, "ABCDE", blue, WithTextStartAngle(-math.Pi/2), WithTextCounterClockwise())
	// Both the axis and the diagonal have duplicate points in GetCirclePoints.
	for i, p := range []canvas.Point{image.Pt(3, 0), image.Pt(2, 0), image.Pt(1, 1), image.Pt(0, 2), image.Pt(0, 3)} {
		expectCell(t, &m, p, rune('A'+i), blue.GetForeground(), nil, false)
	}
}

func TestDrawTextPathWidths(t *testing.T) {
	for _, tc := range []struct {
		text string
		a, b int
		fit  TextFit
		want string
	}{
		{"e\u0301界!", 0, 3, TextTruncate, "e界!"},
		{"A界Z", 3, 0, TextTruncate, "Z界A"},
		{"👩\u200d💻x", 0, 3, TextRepeat, "👩x "},
		{"界x", 0, 3, TextStretch, "界 x"},
		{"abc界", 0, 3, TextTruncate, "abc "},
		{"", 0, 3, TextRepeat, "    "},
		{"\u0301", 0, 3, TextRepeat, "    "},
	} {
		m := canvas.New(4, 1)
		DrawTextLine(&m, image.Pt(tc.a, 0), image.Pt(tc.b, 0), tc.text, red, WithTextFit(tc.fit))
		if got := ansi.Strip(m.View()); got != tc.want {
			t.Errorf("fit %d, text %q: got %q, want %q", tc.fit, tc.text, got, tc.want)
		}
	}
}

func TestDrawTextShortAndClippedPaths(t *testing.T) {
	m := canvas.New(3, 1)
	DrawTextOnPoints(&m, nil, "abc", red, WithTextFit(TextRepeat))
	DrawTextCircle(&m, image.Pt(0, 0), 0, "abc", red)
	DrawTextLine(&m, image.Pt(1, 0), image.Pt(1, 0), "xyz", red, WithTextFit(TextStretch))
	DrawTextOnPoints(&m, []canvas.Point{image.Pt(-1, 0), image.Pt(2, 0)}, "abc", blue)
	if got := ansi.Strip(m.View()); got != " xb" {
		t.Errorf("got %q, want %q", got, " xb")
	}
}

func TestDrawTextStretchLongPath(t *testing.T) {
	// The product of the glyph index and spare cells exceeds a 32-bit int.
	pts := make([]canvas.Point, 120_000)
	pts[len(pts)-1] = image.Pt(1, 0)
	m := canvas.New(2, 1)
	DrawTextOnPoints(&m, pts, strings.Repeat("a", 29_999)+"b", red, WithTextFit(TextStretch))
	if got := ansi.Strip(m.View()); got != "ab" {
		t.Errorf("got %q, want %q", got, "ab")
	}
}
