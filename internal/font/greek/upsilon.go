// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['υ'] = upsilon }

// υ: one stroke with its entry: the flag of ν at the top left, which turns
// through 90 degrees into the sloping left stem, then round the bowl and up the
// right to a cut end leaning to the left.
func upsilon(c *ctx) letter {
	nodes, rx, _ := cupNodes(c, 260, 5, 92)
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
	// the entry hook and the left stem, as of γ and ν, which end at the left
	// of the bowl
	b := 150.0
	by := yb + b
	const lx = 178.0 // the centre line of the left stem
	rx = 180 + width
	// the bowl swells out to the left of the stem, below its middle
	const swell = 22.0
	a := (rx - lx + swell) / 2
	bx = lx - swell + a
	// the stem runs from the hook straight into the bowl, which leans a little
	const tilt = -3.0
	left := tiltAt(bx, by, a, b, tilt, 177, true)
	stem := dgStemTo(c, yt, left.P.X, left.P.Y, left.Dir, -5)
	// the stem bends sharper into the bowl, which swings out to the left of its end
	stem[len(stem)-2].K *= 1.2
	// a slight belly at the lower left of the bowl: a node of the bowl
	// moved outwards
	belly := tiltAt(bx, by, a, b, tilt, 215, true)
	out := (belly.Dir - 90) * math.Pi / 180
	belly.P.X += 12 * math.Cos(out)
	belly.P.Y += 12 * math.Sin(out)
	nodes = append(stem[:len(stem)-1:len(stem)-1],
		belly,
		tiltAt(bx, by, a, b, tilt, 270, true),
		tiltAt(bx, by, a, b, tilt, 352, true),
		n(rx-reach, x+o-14, dir, auto),
	)
	nodes[len(nodes)-2].K = auto
	nodes[0].DW = 0
	nodes[len(nodes)-1].DW = 0
	return nodes, rx, bx + swell/2
}
