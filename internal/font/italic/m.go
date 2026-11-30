// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// m draws the m: the n with a second arch.  The entry and the left stem
// end in a plain foot, the first arch runs into the middle stem, which ends
// in a plain foot, and the second arch runs into the right stem, which ends
// in the exit; both arches are the arch of n between stems MCounter apart.
func m(p Params) letter {
	e1 := p.SideStemLeft
	e2 := e1 + p.Stem + p.MCounter
	e3 := e2 + p.Stem + p.MCounter - p.MLegIn
	q := p
	q.Shoulder += p.MShoulder
	q.ShoulderTop += p.MShoulder
	return letter{
		strokes: []stroke.Stroke{p.stem(e1, p.XHeight, false), evenArch(p, q.arch(e1, e2, false)), evenArch(p, q.arch(e2, e3, true))},
		advance: e3 + p.Stem + p.SideStemRight,
	}
}

// MBranchRise is the factor of Branch for the arches of m.
const MBranchRise = 1.4

// evenArch starts the arch of m a little left of and above the start of the arch of n and
// fixes the thickness of the peak of an arch of m at what the pen
// gives there, so that the rules do not add the pen's second derivative to
// it and the thickness runs evenly from the start to the shoulder.
func evenArch(p Params, s stroke.Stroke) stroke.Stroke {
	s.Nodes[0].P.X -= p.ArchStartBack * 0.18
	s.Nodes[0].P.Y += p.ArchStartBack * 0.12
	s.Nodes[1].W = p.nibWidth(0)
	s.Nodes[2].W = p.across(p.Stem)
	s.Nodes[2].DW, s.Nodes[3].DW = 0, 0
	return s
}
