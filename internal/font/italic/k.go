// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/stroke"
)

// kFindings returns the findings of the smoothness check which belong to
// the form of a k which stands dx right of its place in the letter k.
func kFindings(dx float64) []intended {
	leg := "the leg of k bows out from the stem and turns the other way into the exit: each edge inflects once"
	end := "the arm of k thickens steadily to a round end: its edges run straight into the half circle, whose piece up to its highest point is short"
	return []intended{
		{Kind: fair.Inflection, X: 252 + dx, Y: 102, Dir: -72.5, Reason: leg},
		{Kind: fair.Inflection, X: 313 + dx, Y: 88, Dir: 97.4, Reason: leg},
		{Kind: fair.Jump, X: 467 + dx, Y: 405, Dir: 35.2, Reason: end},
		{Kind: fair.Short, X: 448 + dx, Y: 447, Dir: -164.2, Reason: end},
		{Kind: fair.Jump, X: 441 + dx, Y: 444, Dir: -146.3, Reason: end},
	}
}

func init() {
	intendedFindings["k"] = kFindings(0)
}

// k draws the k: the ascender with the entry at its top and a plain foot;
// the arm, one stroke of the pen from inside the stem at KArmY up to a
// round end at the upper right, KArmX right of the stem and touching the
// x-height, which bows a little down and to the right (its ends turn
// KArmBow from the chord) and thickens steadily to its end, KArmEndW of
// the minor axis of the pen thick; and the leg, which leaves the stem where
// the arm does, KLegStartW thick, bows out to the right, passes at KLegMid
// through a node KLegIn left of the centre line of the stem of an exit,
// where it leans out KLegLean from the vertical of the italic, its centre
// line turns with the curvature KLegK and it is KLegW of the stem thick,
// and runs on into the turn and the end of the exit.  The leg is thickest
// before that node and thins at the rate KLegThin there.  Each of its
// edges inflects once on the way.  Its left side is that of h.
func k(p Params) letter {
	e := p.SideStemLeft - p.HLeftLess
	s := pt(e+p.Stem/2, p.KArmY)
	w := p.KArmEndW * p.Thin
	end := pt(e+p.Stem+p.KArmX, p.XHeight-w/2)
	ch := degrees(math.Atan2(end.Y-s.Y, end.X-s.X))
	arm := stroke.Stroke{
		Nib: p.nib(),
		Nodes: []stroke.Node{
			{P: s, Dir: ch - p.KArmBow, K: auto, W: auto, DW: auto},
			{P: end, Dir: ch + p.KArmBow, K: auto, W: w, DW: 0},
		},
		Start: hidden, End: stroke.End{Kind: stroke.Round},
	}
	e2 := e + p.Stem + p.KLegCounter
	c2 := e2 + p.Stem/2
	// The leg leaves the stem in the direction which makes the stretch to
	// its middle node a circular arc.
	start := pt(e+p.Stem/2, p.KLegY)
	mid := stroke.Node{P: pt(c2-p.KLegIn, p.KLegMid), Dir: p.vertical() + p.KLegLean, K: p.KLegK, W: p.KLegW * p.across(p.Stem), DW: -p.KLegThin}
	chord := degrees(math.Atan2(mid.P.Y-start.Y, mid.P.X-start.X))
	leg := stroke.Stroke{
		Nib: p.nib(),
		Nodes: []stroke.Node{
			{P: start, Dir: 2*chord - mid.Dir, K: auto, W: p.KLegStartW, DW: auto},
			mid,
		},
		Start: hidden, End: round,
	}
	tip := p.exit(e2)[2:]
	tip[0].P.X += p.KLegLowShift
	tip[0].DW += p.KLegLowDW
	leg.Nodes = append(leg.Nodes, tip...)
	// The stem begins with the wedge at the ascender, or with the entry
	// where it ends at the x-height (κ).
	stem := p.stem(e, p.XHeight, false)
	var wedge *ascTop
	if p.AscenderEntryRise > 0 {
		stem, wedge = p.ascStem(e, p.XHeight+p.AscenderEntryRise, false)
	}
	return letter{
		strokes: []stroke.Stroke{stem, arm, leg},
		advance: e2 + p.Stem + p.SideStemRight,
		top:     wedge,
	}
}
