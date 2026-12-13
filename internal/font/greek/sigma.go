// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['σ'] = sigma }

// σ: one stroke, from the tip of the outstroke at the top right, left
// along the top, round the bowl anticlockwise and up its right side, and
// ends tapered inside its own beginning.
func sigma(c *ctx) letter {
	cx, cy, a, b := omicronBowl(c)
	const wide = 1.04
	cx += (wide - 1) * a // keep the left of the ink where the bowl of ο has it
	a *= wide
	topEdge := c.x // the top of the ink: the bar is flat on the x-height
	tipX := cx + a + 125.0
	tipW := c.width(70)
	nodes := []stroke.Node{
		s(tipX, topEdge-tipW/2, 180, tipW),
	}
	for _, phi := range []float64{90, 180, 270, 315, 345, 395, 425, 440} {
		nd := tiltAt(cx, cy, a, b, omicronTilt, phi, true)
		if phi == 90 { // the top of the bowl is the top of the bar
			nd.P.Y = topEdge - penWidth(c.pen, 180)/2 + 1.5
			nd.Dir = 180
		}
		nodes = append(nodes, nd)
	}
	nodes[len(nodes)-1].W = c.width(50)
	nodes[len(nodes)-1].DW = 0
	return letter{adv: tipX + 20, strokes: []stroke.Stroke{{Nodes: nodes, Start: cut, End: hidden}}}
}
