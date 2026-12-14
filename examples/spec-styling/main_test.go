// ntcharts - Copyright (c) 2026 Neomantra Corp.

package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func press(m model, key string) model {
	next, _ := m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
	return next.(model)
}

func view(m model) string {
	return ansi.Strip(m.View().Content)
}

func TestAllTabsBuildAndResize(t *testing.T) {
	m := newModel()
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(model)
	if m.w != 98 || m.h != 25 {
		t.Fatalf("fitted size = %dx%d, want 98x25", m.w, m.h)
	}

	for _, key := range []string{"1", "2", "3", "4", "5"} {
		m = press(m, key)
		if m.buildErr != nil {
			t.Fatalf("tab %s failed at %dx%d: %v", key, m.w, m.h, m.buildErr)
		}
		v := view(m)
		if strings.Contains(v, "Build error") {
			t.Fatalf("tab %s rendered error:\n%s", key, v)
		}
		// Step height by 1 row (exercising odd/even plot heights and live Resize).
		m = press(m, "j")
		if m.buildErr != nil {
			t.Fatalf("tab %s failed after height step: %v", key, m.buildErr)
		}
		m = press(m, "f")
	}
}

func TestOptionToggles(t *testing.T) {
	m := newModel()
	// Tab 1: 3-sig-fig SI labels present with show_values on, absent when toggled off.
	v1 := view(m)
	if !strings.Contains(v1, "1.17k") || !strings.Contains(v1, "1.95k") {
		t.Fatalf("bars tab missing 3-sig-fig SI value labels:\n%s", v1)
	}
	m = press(m, "v")
	if strings.Contains(view(m), "1.17k") {
		t.Fatalf("bars tab still shows values after toggling v off:\n%s", view(m))
	}
	m = press(m, "o") // horizontal orientation
	if m.buildErr != nil {
		t.Fatalf("horizontal bars failed: %v", m.buildErr)
	}

	// Tab 2: zero line and nice ticks align on 0.
	m = press(m, "2")
	if !strings.Contains(view(m), "┄") {
		t.Fatalf("tab 2 missing zero line:\n%s", view(m))
	}
	m = press(m, "z")
	if strings.Contains(view(m), "┄") {
		t.Fatalf("tab 2 still has zero line after toggling z off:\n%s", view(m))
	}

	// Tab 5: block vs line candles and volume toggle.
	m = press(m, "5")
	if m.buildErr != nil {
		t.Fatalf("ohlc tab failed: %v", m.buildErr)
	}
	m = press(m, "c")
	if m.buildErr != nil {
		t.Fatalf("line candle toggle failed: %v", m.buildErr)
	}
	m = press(m, "v")
	if m.buildErr != nil {
		t.Fatalf("single-pane ohlc toggle failed: %v", m.buildErr)
	}
}
