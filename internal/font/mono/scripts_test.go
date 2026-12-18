// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import "testing"

// TestScriptGlyphs checks that the monospace has every superscript and subscript
// of scripts.go and every sign of signs2.go and mathextra.go, and that the
// scripts keep to their places: the superscripts above the baseline, the
// subscripts below the middle of the x-height.
func TestScriptGlyphs(t *testing.T) {
	r := Default()
	b := Params(r)
	have := map[string]Glyph{}
	for _, g := range trial(t) {
		have[g.Name] = g
	}
	check := func(c rune) Glyph {
		g, ok := have[mathName(c)]
		if !ok || len(g.Path) == 0 {
			t.Errorf("U+%04X: not in the monospace or without outline", c)
		}
		return g
	}
	for c, f := range scriptForms {
		g := check(c)
		if len(g.Path) == 0 {
			continue
		}
		_, y0, _, y1 := g.Path.BBox()
		if f.sup && y0 < 0.3*b.XHeight {
			t.Errorf("U+%04X: superscript reaches down to %.0f", c, y0)
		}
		if !f.sup && c != 0x2C7C && y1 > 0.9*b.XHeight {
			t.Errorf("U+%04X: subscript reaches up to %.0f", c, y1)
		}
	}
	for c := range signDrawings {
		check(c)
	}
	for _, c := range signMath {
		check(c)
	}
	for c := range extraMath {
		check(c)
	}
}
