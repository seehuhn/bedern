// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// l draws the l: the stem from the wedge at the ascender down into the
// exit.
func l(p Params) letter {
	e := p.SideStemLeft
	s, w := p.ascStem(e, p.XHeight+p.AscenderEntryRise, true)
	return letter{
		strokes: []stroke.Stroke{s},
		advance: e + p.Stem + p.SideStemRight,
		top:     w,
	}
}
