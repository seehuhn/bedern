// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The variant forms ϖ and ϑ.

func init() {
	addGreek("piVar", 'ϖ', greekC(varpiC, "round", "round"))
	addGreek("thetaVar", 'ϑ', thetaVar)
}

// thetaVar draws ϑ, θ in one stroke of the pen: a hook, the entry of n
// lowered to the middle of the oval of θ, which joins the oval on its left
// side; the oval of θ (ovalNode) down the left side, round the bottom and up
// the right side; the loop, an oval from the bar of θ to the top of θ whose
// top is the top of θ, over the top, down its left side and round to its
// lowest point at the bar; and the tail, which rises a little to the right
// across the right side into the end.
func thetaVar(p Params) letter {
	g := p.Gk
	l := p.SideRoundLeft + g.ThetaVarLeft
	r := l + g.ThetaWidth
	top, bottom := p.Ascender+p.Overshoot, -p.Overshoot
	wv, wh := p.nibWidth(90), p.nibWidth(0)
	cx := (l + r) / 2
	y := g.ThetaBar * p.XHeight
	ov := func(dir float64) stroke.Node { return p.ovalNode(l, r, bottom, top, wv, wh, dir) }
	loop := func(dir float64) stroke.Node {
		return p.ovalNode(cx-g.ThetaVarLoop/2, cx+g.ThetaVarLoop/2, y-wh/2, top, wv, wh, dir)
	}
	// The top is the top of both ovals; the curvatures of its edges lie
	// between theirs.
	tp, lt := ov(180), loop(180)
	tp.Edge = &stroke.EdgeK{Right: (tp.Edge.Right + lt.Edge.Right) / 2, Left: (tp.Edge.Left + lt.Edge.Left) / 2}
	k := p.slant()
	// The arm: the curl of the entry of n, whose top lies left of the line
	// which runs straight down in the italic through the join with the oval.
	join := ov(g.ThetaVarJoin)
	hy := (top+bottom)/2 + g.ThetaVarHookUp
	hx := join.P.X - k*(hy-join.P.Y) - g.ThetaVarHookIn
	hook := p.entry(hx-p.EntryTopShift, hy-p.EntryTop+p.EntryTopW/2+p.XHeight)
	hook[1].K = g.ThetaVarTopK
	s := stroke.Stroke{Nib: p.nib(), Start: round, End: stroke.End{Kind: stroke.Cut}}
	s.Nodes = []stroke.Node{
		hook[0], hook[1],
		join, ov(315), ov(0), ov(45), ov(90), ov(135), tp,
		loop(225), loop(270), loop(315), loop(0),
		{P: pt(cx+g.ThetaVarTail, y+g.ThetaVarTailRise), Dir: g.ThetaVarTailDir, K: auto, W: auto, DW: auto},
		{P: pt(r+g.ThetaVarEnd, y+g.ThetaVarEndY), Dir: g.ThetaVarEndDir, K: auto, W: p.ExitEndW + g.ThetaVarEndW, DW: 0},
	}
	// The thickness grows evenly from the start of the curl to that of the
	// oval at the join, with its rate of change and its second derivative.
	ease := easeWidth(g.ThetaVarHookW, join.W, 0, 1, g.ThetaVarHookEase)
	widthAlong(s.Nodes[:3], ease)
	ls := centreLengths(s.Nodes[:3])
	for i := range 2 {
		const h = 1e-4
		u := ls[i] / ls[2]
		_, d0 := ease(math.Max(u-h, 0))
		_, d1 := ease(u + h)
		s.Nodes[i].DDW = (d1 - d0) / (u + h - math.Max(u-h, 0)) / (ls[2] * ls[2])
	}
	return letter{strokes: []stroke.Stroke{s}, advance: r + g.ThetaVarEnd + p.SideRoundRight}
}
