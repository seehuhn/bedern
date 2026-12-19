// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"testing"
	"time"

	"seehuhn.de/go/sfnt/opentype/gdef"

	"seehuhn.de/go/bedern/internal/font/design"
)

// TestCombiningMarks requires of both maths fonts that every combining mark
// in the character map has no advance and the glyph class of a mark in GDEF,
// and that the wide glyphs which the metric files of TeX use keep their
// advance, without a code point.
func TestCombiningMarks(t *testing.T) {
	for _, tc := range []struct {
		name   string
		p      design.Params
		style  design.Style
		glyphs func() ([]Glyph, error)
	}{{"regular", design.Regular(), Style(), regularGlyphs}, {"bold", design.Bold(), BoldStyle(), boldFontGlyphs}} {
		if testing.Short() {
			t.Skip("the fonts are built in the full tier")
		}
		if tc.name == "bold" && !boldInRoutine() {
			continue
		}
		gs, err := tc.glyphs()
		if err != nil {
			t.Fatal(err)
		}
		f, err := Font(tc.p, tc.style, gs, time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		cm, err := f.CMapTable.GetBest()
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, g := range gs {
			if !isCombining(g.Rune) || len(g.Path) == 0 {
				continue
			}
			n++
			id := cm.Lookup(g.Rune)
			if id == 0 {
				t.Errorf("%s: %U has no glyph", tc.name, g.Rune)
				continue
			}
			if w := f.GlyphWidth(id); w != 0 {
				t.Errorf("%s: %U has the advance %v", tc.name, g.Rune, w)
			}
			if c := f.Gdef.GlyphClass[id]; c != gdef.GlyphClassMark {
				t.Errorf("%s: %U has the glyph class %d, want %d", tc.name, g.Rune, c, gdef.GlyphClassMark)
			}
			if g.Advance <= 0 {
				t.Errorf("%s: the wide glyph %s has the advance %v", tc.name, g.Name, g.Advance)
			}
		}
		if n == 0 {
			t.Errorf("%s: no combining marks", tc.name)
		}
	}
}
