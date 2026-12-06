// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import "seehuhn.de/go/bedern/internal/font/design"

// ScriptGlyphs returns the script capitals and the letters drawn with their
// pen (the alef among them) for the parameters p, without the rest of the
// maths italic, for the fonts which fit single glyphs to their own cell.
func ScriptGlyphs(p design.Params) ([]Glyph, error) {
	return scriptGlyphs(italicSetOf(p))
}

// DraftGlyphs returns the draft glyphs of the maths font which Upright does
// not draw: the double-struck k and the flattened parentheses.
func DraftGlyphs(p design.Params) ([]Glyph, error) {
	out := []Glyph{doubleStruckK(p)}
	bg, err := braceHooks(p)
	if err != nil {
		return nil, err
	}
	return append(out, bg...), nil
}
