// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// c draws the c: one stroke of the pen from the ball at the top right over
// the top, down the left side and round the bottom into the end of the lower
// stroke (see lowNode and lowEnd).  The ball, placed by the rule of the spiral, has its lowest ink
// CBallLow below the top of the letter and its rightmost ink CBallIn inside
// the end of the lower stroke.
func c(p Params) letter {
	l := p.SideRoundLeft
	cx := l + p.CBowlWidth/2
	top, bottom := p.XHeight+p.Overshoot, -p.Overshoot
	cy := (top + bottom) / 2
	wv := p.nibWidth(90)
	tipX := l + p.CTipInk
	r := p.Ball / 2
	return letter{
		strokes: []stroke.Stroke{{
			Nib: p.nib(),
			Nodes: []stroke.Node{
				{P: pt(cx+cCrest, top-p.BallStalk/2), Dir: 180, K: auto, W: p.BallStalk, DW: 0},
				p.sideNode(l+wv/2+oSide[0], cy),
				p.lowNode(cx-oTurn, bottom),
				p.lowEnd(tipX),
			},
			Start: p.ballAtDepth(p.CBallLow - r),
			End:   round,
		}},
		advance: p.CWidth,
	}
}

// sideNode returns the node at the left side of c and e, with the curvatures
// RoundSideOut of the outer and RoundSideIn of the inner edge.  With these the
// inner edge runs from the side round the lower left of the counter into the
// bottom as one curve.
func (p Params) sideNode(x, y float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: 270, W: auto, DW: 0, Edge: &stroke.EdgeK{Right: p.RoundSideOut, Left: p.RoundSideIn}}
}

// lowNode returns the lowest node of the lower stroke of c and e, whose
// lowest ink lies at the height bottom: RoundLowShift right of x, with the
// thickness RoundLowW, which is more than the pen gives there, and thinning
// at the rate RoundLowThin, so that the stroke thins steadily from the left
// side to its end.
func (p Params) lowNode(x, bottom float64) stroke.Node {
	return stroke.Node{P: pt(x+p.RoundLowShift, bottom+p.RoundLowW/2), Dir: 0, K: auto, W: p.RoundLowW, DW: -p.RoundLowThin}
}

// lowEnd returns the end node of the lower stroke of c and e, whose rightmost
// ink lies at x.
func (p Params) lowEnd(x float64) stroke.Node {
	return stroke.Node{P: pt(x-p.ExitEndW/2, p.RoundTipHeight-p.ExitEndW/2), Dir: p.RoundTipAngle, K: p.ExitEndK, W: p.ExitEndW, DW: -p.RoundTipThin}
}

// exitEnd returns the end node of an exit whose rightmost ink lies at x.
func (p Params) exitEnd(x float64) stroke.Node {
	return stroke.Node{P: pt(x-p.ExitEndW/2, p.ExitTipHeight-p.ExitEndW/2), Dir: p.ExitAngle, K: p.ExitEndK, W: p.ExitEndW, DW: 0}
}

// cCrest places the crest of c, the end node before the ball, right of the
// middle of the round as the top of o lies, so that the rule of the ball
// puts the ball over the end of the lower stroke.
const cCrest = 12.0
