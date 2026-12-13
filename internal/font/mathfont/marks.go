// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/sfnt/glyph"
	"seehuhn.de/go/sfnt/opentype/classdef"
	"seehuhn.de/go/sfnt/opentype/gdef"
)

// isCombining says whether the code point is a combining mark of the
// combining diacritical marks or of the combining marks for symbols.
func isCombining(r rune) bool {
	return 0x0300 <= r && r <= 0x036F || 0x20D0 <= r && r <= 0x20FF
}

// markSuffix ends the name of the zero-width glyph of a combining mark.
const markSuffix = ".mark"

// withMarks gives every combining mark of the glyphs, which has a code point
// and an outline, a zero-width twin which carries the code point: the same
// outline moved so that its ink is centred over a letter of the width of the
// x, which is what a text shaper draws it over.  The wide glyph, which the
// metric files of TeX use, loses its code point and keeps its MATH data; the
// twin has the MATH data of the wide glyph moved with it.  The result maps
// the names of the twins to those of the wide glyphs.
func withMarks(gs []Glyph) ([]Glyph, map[string]string) {
	marks := map[string]string{}
	centre := 250.0
	for _, g := range gs {
		if g.Name == "x" {
			centre = g.Advance / 2
		}
	}
	out := append([]Glyph(nil), gs...)
	for i, g := range out {
		if !isCombining(g.Rune) || len(g.Path) == 0 {
			continue
		}
		x0, _, x1, _ := g.Path.Round().BBox()
		dx := math.Round(-centre - (x0+x1)/2)
		t := g
		t.Name += markSuffix
		t.Advance = 0
		t.Path = shifted(g.Path.Round(), dx, 0)
		// The attachment is that of the wide glyph, moved by whole units.
		t.Attach, t.Attached = math.Round(attach(g))+dx, true
		t.Italic = 0
		t.Variants, t.Parts = nil, nil
		if len(g.Variants) > 0 || len(g.Parts) > 0 {
			t.Variants = append([]string{g.Name}, g.Variants...)
			t.Parts, t.Horizontal = g.Parts, g.Horizontal
		}
		out[i].Rune = 0
		out = append(out, t)
		marks[t.Name] = g.Name
	}
	return out, marks
}

// attach returns the top accent attachment of the glyph, as the MATH table
// has it before rounding.
func attach(g Glyph) float64 {
	if g.Attached {
		return g.Attach
	}
	return topAccent(g.Path.Round())
}

// markClasses returns the GDEF table which says that the zero-width twins
// are marks, or nil if there are none.
func markClasses(gs []Glyph, marks map[string]string) *gdef.Table {
	if len(marks) == 0 {
		return nil
	}
	cls := classdef.Table{}
	for i, g := range gs {
		if _, ok := marks[g.Name]; ok {
			cls[glyph.ID(i)] = gdef.GlyphClassMark
		}
	}
	return &gdef.Table{GlyphClass: cls}
}
