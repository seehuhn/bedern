// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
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
	lx0, ly0 := 205.0, 25.0
	ll := ly0 - (c.desc + 30)
	loop := narrowLoop(lx0, ly0, ll, 6, 54, 20, 40, 40, true)
	stem := dgStemTo(c, top, loop[0].P.X, loop[0].P.Y, loop[0].Dir, 8)
	nodes := append(stem[:len(stem)-1:len(stem)-1], loop...)
	end := n(495, top-12, 65, auto)
	end.DW = 0
	nodes = append(nodes, end)
	// the eye of the loop is filled, so that the loop is flat
	fill := []stroke.Node{n(lx0, ly0-40, -90, 30), n(lx0, ly0-ll+20, -90, 30)}
	return letter{adv: end.P.X + penWidth(pen, 65)/2 + 25, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
		{Nodes: fill, Start: hidden, End: hidden},
	}}
}
