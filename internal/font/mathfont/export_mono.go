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

// DoubleStruckK returns the double-struck k of the maths font for the
// parameters p, which Upright does not draw.  The left serif of its arm and
// the serifs of its feet keep MonoArmClear clearances apart, so that they
// stay clear where the monospace narrows the letter.
func DoubleStruckK(p design.Params) Glyph {
	return doubleStruckK(p, MonoArmClear*design.ClearanceFloor(p))
}

// FlatParentheses returns the flattened parentheses of the maths font for
// the parameters p, which Upright does not draw.
func FlatParentheses(p design.Params) ([]Glyph, error) {
	return braceHooks(p)
}

// MonoArmClear is the least distance, in clearances, of the left serif of the
// arm of the double-struck k of the monospace from the stem, and of the
// serifs of its feet from each other.
const MonoArmClear = 5
