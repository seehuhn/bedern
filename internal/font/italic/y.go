// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/stroke"

// y draws the y: the u whose right stem runs on below the baseline into the
// tail with its ball (tail).  The entry, the left stem, the turn and the
// rise are those of u between stems YCounter apart, the rise meeting the
// right stem in the direction YRiseDir and the left stem straight down to
// XHeight - YShoulder; the right stem starts
// at the x-height in a flat cut.
func y(p Params) letter {
	w := p
	p = p.WithStem(p.Stem * p.YStem)
	p.EntryTopW, p.EndW, p.YTurnW = w.EntryTopW, w.EndW, w.YTurnW
	if p.YEntryVert != 0 {
		p.EntryVert = p.YEntryVert
	}
	if p.YEntryJoin != 0 {
		p.EntryJoin = p.YEntryJoin
	}
	p.TailWider = p.YTailWider
	q := p
	q.NCounter, q.URiseDir, q.Shoulder = p.YCounter, p.YRiseDir, p.YShoulder
	// The turn of y has its own shoulder, rise and bottom.
	q.UShoulder, q.UBottomW = 0, 0
	q.ULean, q.ULeanMid, q.ULeanDir, q.ULeanStraight = p.YLean, p.YLeanMid, p.YLeanDir, p.YLeanStraight
	if p.YShoulderTop != 0 {
		q.UShoulder, q.UShoulderTop, q.UShoulderW = p.YShoulder, p.YShoulderTop, p.YShoulderW
	}
	if p.YRise != 0 {
		q.URise = p.YRise
	}
	if p.YPeak != 0 {
		q.UPeak = p.YPeak
	}
	turn := u(q).strokes[0]
	// The rise ends further inside the right stem than that of u, and the
	// bottom of the turn lies further left and is thicker, so that the outer
	// edge turns upwards before it reaches the right stem and white shows
	// below the join of the turn and the stem.
	turn.Nodes[len(turn.Nodes)-1].P.X += p.YRiseIn
	b := &turn.Nodes[len(turn.Nodes)-2]
	b.P.X -= p.YTurnBack
	if p.YTurnW > 0 {
		b.W, b.DW = p.YTurnW, p.YTurnDW
		b.P.Y = b.W/2 - p.Overshoot
	}
	e2 := p.SideStemLeft + p.Stem + p.YCounter
	right := stroke.Stroke{Nodes: []stroke.Node{p.stemNode(e2+p.Stem/2, p.XHeight)}, Start: flatTop}
	nodes, end := p.tail(e2)
	right.Nodes, right.End = append(right.Nodes, nodes...), end
	return letter{
		strokes: []stroke.Stroke{turn, right},
		advance: e2 + p.Stem + p.YSideRight,
	}
}
