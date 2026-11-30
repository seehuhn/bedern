// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"seehuhn.de/go/bedern/internal/stroke"
)

// v draws the v: one stroke from the entry down the stem, which turns round
// at the bottom as the turn of u does, rises round the free side, light
// against the stem, and ends at the top in a teardrop which points upwards.
func v(p Params) letter {
	e := p.SideStemLeft
	s := stroke.Stroke{Nib: p.nib(), Nodes: p.entry(e, p.XHeight), Start: round}
	nodes, end := p.vTurn(e+p.Stem/2, p.VWidth)
	s.Nodes = append(s.Nodes, nodes...)
	s.End = end
	return letter{strokes: []stroke.Stroke{s}, advance: p.VWidth}
}

// vTurn returns the nodes of the turn and the free side of v and w at the
// foot of the stem whose centre line stands at c, the letter's set width
// being adv, and the end of the stroke: the stem straight down to VTurn, the
// node where the turn runs vertically in the italic, its edges turning with
// the curvatures VVertOut and VVertIn, the lowest node, as thick as the pen is
// there but without the pen's swelling on either side of it, the free side,
// its outer edge VSideX inside the set width and VSideW of the pen's weight
// there, and the teardrop at its top: the stroke widens to
// VDropW, its outer edge VDropIn left of that of the free side and its top
// at the x-height raised by TopLift, and ends in a round cap.  The edges of
// the drop meet the cap with the curvatures VDropOut and VDropInner.  The pen
// gives the thickness at the turn; from the lowest node to the drop the
// thickness grows steadily.
func (p Params) vTurn(c, adv float64) ([]stroke.Node, stroke.End) {
	wv, wh := p.nibWidth(90), p.nibWidth(0)
	if p.VBottomW != 0 {
		wh = p.VBottomW
	}
	free := adv - p.VSideX
	side := pt(free-p.VSideW*wv/2-oSide[1], p.VSideY*p.XHeight)
	r := p.VDropW / 2
	drop := pt(side.X+p.VSideW*wv/2-r-p.VDropIn, p.XHeight+p.TopLift-r)
	vert := p.vertNode(c, p.VTurn, p.VVert, p.vVertW())
	vert.Edge = &stroke.EdgeK{Right: p.VVertOut, Left: p.VVertIn}
	return []stroke.Node{
		p.stemNode(c, p.VTurn),
		vert,
		{P: pt(c+p.VBottom*(free-c), -p.Overshoot+wh/2), Dir: 0, K: auto, W: wh, DW: 0},
		{P: side, Dir: 90, K: auto, W: p.VSideW * wv, DW: auto},
		{P: drop, Dir: p.VDropDir, K: auto, W: p.VDropW, DW: 0,
			Edge: &stroke.EdgeK{Right: p.VDropOut / r, Left: -p.VDropInner / r}},
	}, stroke.End{Kind: stroke.Round}
}

// vVertW returns the thickness of the turn of v and w where it runs
// vertically in the italic.
func (p Params) vVertW() float64 {
	if p.VVertW != 0 {
		return p.VVertW
	}
	return p.ShoulderW
}
