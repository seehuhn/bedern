// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// n draws the n: the entry and the left stem down to a plain foot, and the
// arch from the left stem into the right stem, which ends in the exit.
func n(p Params) letter {
	e1 := p.SideStemLeft
	e2 := e1 + p.Stem + p.NCounter
	// The counter is narrower where the stem leans, and the white between two n
	// stays as wide as the counter: the advance is shorter by both the leans.
	return letter{
		strokes: []stroke.Stroke{p.stem(e1, p.XHeight, false), leanFoot(p, p.arch(e1, e2, true))},
		advance: e2 + p.Stem + p.SideStemRight - p.NFootLean - p.NShoulderLean,
	}
}

// leanFoot moves the right stem of the arch of n towards the left: the
// shoulder node by NShoulderLean and everything below it (the stem and its
// exit) by NFootLean.  The peak of the arch stays where it is.
func leanFoot(p Params, s stroke.Stroke) stroke.Stroke {
	s.Nodes[2].P.X -= p.NShoulderLean
	s.Nodes[3].DW = 0
	for i := 3; i < len(s.Nodes); i++ {
		s.Nodes[i].P.X -= p.NFootLean
	}
	return s
}
