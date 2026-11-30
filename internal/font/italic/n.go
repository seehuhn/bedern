// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// n draws the n: the entry and the left stem down to a plain foot, and the
// arch from the left stem into the right stem, which ends in the exit.
func n(p Params) letter {
	e1 := p.SideStemLeft
	e2 := e1 + p.Stem + p.NCounter - p.NLegIn
	// The counter is narrower where the stem leans, and the white between two n
	// stays as wide as the counter: the advance is shorter by both the leans.
	return letter{
		strokes: []stroke.Stroke{p.stem(e1, p.XHeight, false), leanFoot(p, thinRise(p, p.arch(e1, e2, true)))},
		advance: e2 + p.Stem + p.SideStemRight - p.NFootLean - p.NShoulderLean,
	}
}

// leanFoot moves the right stem of the arch of n towards the left: the
// shoulder node by NShoulderLean and everything below it (the stem and its
// exit) by NFootLean.  The peak of the arch stays where it is.  The shoulder
// node is thinner than the stem by twice the difference of the two, so that
// its outer edge lies on the line of that of the stem.
func leanFoot(p Params, s stroke.Stroke) stroke.Stroke {
	s.Nodes[2].P.X -= p.NShoulderLean
	s.Nodes[2].W = p.across(p.Stem) - 2*(p.NFootLean-p.NShoulderLean)
	s.Nodes[2].DW, s.Nodes[3].DW = 0, 0
	for i := 3; i < len(s.Nodes); i++ {
		s.Nodes[i].P.X -= p.NFootLean
	}
	return s
}

// thinRise makes the rise of an arch (archNodes) thin: its start lies
// further inside the stem and a little higher and is thicker by a quarter,
// and its peak has the thickness which the pen has there, so that the
// thickness falls evenly from the start to the peak.
func thinRise(p Params, s stroke.Stroke) stroke.Stroke {
	s.Nodes[0].P.X -= p.ArchStartBack * 0.30
	s.Nodes[0].P.Y += p.ArchStartBack * 0.12
	s.Nodes[0].W *= 1.25
	s.Nodes[1].W = p.nibWidth(0)
	return s
}

// evenShoulder gives the shoulder node of an arch the thickness of the stem,
// so that the thickness runs evenly from the peak to the shoulder.
func evenShoulder(p Params, s stroke.Stroke) stroke.Stroke {
	s.Nodes[2].W = p.across(p.Stem)
	s.Nodes[2].DW, s.Nodes[3].DW = 0, 0
	return s
}
