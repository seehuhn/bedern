// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['γ'] = gamma }

// γ: one stroke.  It runs from the entry hook at the top left down to the
// crossing on the baseline, round a narrow loop below it and up the arm to
// the top right.
func gamma(c *ctx) letter {
	pen := c.pen
	top := c.x + c.o - penWidth(pen, 0)/2
	// the leg is a narrow loop hanging from the crossing of the branches
	lx0, ly0 := 290.0, 25.0
	wh := c.width(40)
	ll := ly0 - (c.desc - 4) - 0.75*wh/2 // the turn of the loop is 1.5 wh/2 thick
	loop := narrowLoop(lx0, ly0, ll, 0, wh, 14, 40, 40, true)
	stem := dgStemTo(c, top, loop[0].P.X, loop[0].P.Y, loop[0].Dir, 8)
	nodes := append(stem[:len(stem)-1:len(stem)-1], loop...)
	// the arm is the mirror image of the stem below the hook, about the
	// axis of the loop, and turns out a little at the top, where it is cut
	// level at the height of the hook
	s1 := stem[1]
	mid := n(2*lx0-s1.P.X, s1.P.Y, -s1.Dir, auto)
	yEnd := c.x + c.o
	dy := yEnd - mid.P.Y
	end := n(mid.P.X+dy/math.Tan((mid.Dir+55)/2*math.Pi/180), yEnd, 55, auto)
	end.DW = 0
	nodes = append(nodes, mid, end)
	// the eye of the loop is filled, so that the loop is flat
	fill := []stroke.Node{n(lx0, ly0-40, -90, c.width(20)), n(lx0, ly0-ll+20, -90, c.width(20))}
	return letter{adv: end.P.X + penWidth(pen, 55)/2 + 25, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}},
		{Nodes: fill, Start: hidden, End: hidden},
	}}
}
