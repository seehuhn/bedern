// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// d draws the d: the bowl and the stem of a, with the stem carried up to the
// ascender with the wedge of l.
func d(p Params) letter {
	e := p.bowlStemEdge()
	s, w := p.ascStem(e, p.XHeight+p.AscenderEntryRise, true)
	return letter{
		strokes: []stroke.Stroke{p.bowl(e), s},
		advance: e + p.Stem + p.SideStemRight,
		top:     w,
	}
}
