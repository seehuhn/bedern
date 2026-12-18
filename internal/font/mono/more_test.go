// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import "testing"

// TestMoreGlyphs checks that the monospace has the combining marks and the forms
// of the regular without code point, the glyphs taken from the maths font and
// the glyphs of the regular which are narrowed to the cell.
func TestMoreGlyphs(t *testing.T) {
	have := map[string]Glyph{}
	for _, g := range trial(t) {
		have[g.Name] = g
	}
	var names []string
	names = append(names, markNamesSorted()...)
	names = append(names, extraNames...)
	names = append(names, mathNames()...)
	for n := range squeezes {
		names = append(names, n)
	}
	for n := range evens {
		names = append(names, n)
	}
	names = append(names, "leaf", "u1F12F", "ellipsis", "Ldot", "uni20A6", "uni20B1", "OE", "oe", "IJ")
	for _, n := range names {
		g, ok := have[n]
		if !ok {
			t.Errorf("%s: not in the monospace", n)
			continue
		}
		if len(g.Path) == 0 {
			t.Errorf("%s: no outline", n)
		}
	}
	for n, c := range mathRuneOf() {
		if g, ok := have[n]; ok && g.Rune != c {
			t.Errorf("%s: code point U+%04X, want U+%04X", n, g.Rune, c)
		}
	}
}
