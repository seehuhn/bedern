// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// The pieces of the delimiters, of the radical and of the long arrows which
// the slots of OMX hold under code points of their own: copies of the parts of
// the assemblies (delims.go, radical.go, horizontal.go) and the extender of
// the integral, which has no assembly.

// slotParts are the code points of the pieces and the parts they copy.
var slotParts = []struct {
	r    rune
	part string
}{
	{0x239B, "parenleft.top"}, {0x239C, "parenleft.ext"}, {0x239D, "parenleft.bot"},
	{0x239E, "parenright.top"}, {0x239F, "parenright.ext"}, {0x23A0, "parenright.bot"},
	{0x23A1, "bracketleft.top"}, {0x23A2, "bracketleft.ext"}, {0x23A3, "bracketleft.bot"},
	{0x23A4, "bracketright.top"}, {0x23A5, "bracketright.ext"}, {0x23A6, "bracketright.bot"},
	{0x23A7, "braceleft.top"}, {0x23A8, "braceleft.mid"}, {0x23A9, "braceleft.bot"},
	{0x23AA, "braceleft.ext"},
	{0x23AB, "braceright.top"}, {0x23AC, "braceright.mid"}, {0x23AD, "braceright.bot"},
	{0x23AF, "minus.ext"}, {0x23B7, "uni221A.bot"}, {0x23B8, "bar.ext"},
}

// slotPartGlyphs returns the pieces of slotParts, copied from the glyphs,
// and the extender of the integral: an upright bar of the stem of the integral
// at text size, as high as the extender of the parenthesis, in the middle of
// an advance of the stem and MathSide on each side.
func slotPartGlyphs(p design.Params, gs []Glyph) []Glyph {
	byName := map[string]Glyph{}
	for _, g := range gs {
		byName[g.Name] = g
	}
	var out []Glyph
	for _, sp := range slotParts {
		g, ok := byName[sp.part]
		if !ok {
			panic("mathfont: no part " + sp.part)
		}
		out = append(out, Glyph{Name: convName(sp.r), Rune: sp.r, Advance: g.Advance, Path: g.Path, Class: Ord, Like: g.Like})
	}
	ext := byName["parenleft.ext"]
	_, y0, _, y1 := ext.Path.BBox()
	stem := math.Round(intWeight * p.Caps.Stem * math.Pow(intTextHeight/p.CapHeight, opPower))
	path, adv := withSides(outline.Path{box(0, y0, stem, y1)}, p.Punct.MathSide, p.Punct.MathSide)
	out = append(out, Glyph{Name: "uni23AE", Rune: 0x23AE, Advance: adv, Path: path, Class: Ord, Like: "bar"})
	return out
}

// convName returns the name uniXXXX of the code point.
func convName(r rune) string {
	const hex = "0123456789ABCDEF"
	b := []byte("uni0000")
	for i := 0; i < 4; i++ {
		b[6-i] = hex[(r>>(4*i))&0xF]
	}
	return string(b)
}
