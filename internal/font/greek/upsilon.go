// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['υ'] = upsilon }

// υ: one stroke with its entry: a short flag at the top left which turns
// through 90 degrees into the left stem, then round the bowl and up the
// right to a cut end leaning to the left.
func upsilon(c *ctx) letter {
	nodes, rx, _ := cupNodes(c, 244, 5, 91)
	return letter{adv: rx + penWidth(c.pen, 90)/2 + 30, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
	}}
}

// cupNodes returns the nodes of the cup of υ and ψ, whose centre lines are
// width apart at the two sides, whose right arm ends reach to the left of its side, and the right side and the middle of the cup.
func cupNodes(c *ctx, width, reach, dir float64) (nodes []stroke.Node, rx, bx float64) {
	pen := c.pen
	x, o := c.x, c.o
	yt := x + o - penWidth(pen, 0)/2
	yb := -o + penWidth(pen, 180)/2
	// the entry hook, a short flag which turns through dgTurn degrees and
	// leaves in the direction th, a little to the right of straight down
	const ha, hb, th = 64.0, 64.0, -72.0
	hook := dgHook(25, yt, ha, hb, th+dgTurn, th)
	last := hook[len(hook)-1]
	h := last.P
	// the bowl, whose left side the stem reaches by a circular arc
	b := 218.0
	by := yb + b
	lx := h.X + (h.Y-by)*math.Tan((th+90)/2*math.Pi/180) // the left stem
	rx = lx + width
	a := (rx - lx) / 2
	bx = lx + a
	a0 := n(h.X, h.Y, th, auto)
	a0.K = 0.25 * last.K
	nodes = append(hook[:len(hook)-1:len(hook)-1], a0,
		ellipseNode(bx, by, a, b, -90, true),
		ellipseNode(bx, by, a, b, 0, true),
		ellipseNode(bx, by, a, b, 90, true),
		n(rx-reach, x+o-14, dir, auto),
	)
	nodes[0].DW = 0
	nodes[len(nodes)-1].DW = 0
	return nodes, rx, bx
}
