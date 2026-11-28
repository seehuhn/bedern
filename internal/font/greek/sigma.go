// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['σ'] = sigma }

// σ: one stroke, from the tip of the outstroke at the top right, left
// along the top, round the bowl anticlockwise and up its right side, where
// it turns clockwise into the underside of the outstroke.
func sigma(c *ctx) letter {
	cx, cy, a, b := omicronBowl(c)
	const wide = 1.04
	cx += (wide - 1) * a // keep the left of the ink where the bowl of ο has it
	a *= wide
	topEdge := c.x + c.o // the top of the ink
	tipX := cx + a + 125.0
	tipW := 70.0
	nodes := []stroke.Node{
		s(tipX, topEdge-tipW/2, 180, tipW),
	}
	for _, phi := range []float64{90, 180, 270, 315, 345} {
		nd := tiltAt(cx, cy, a, b, omicronTilt, phi, true)
		if phi == 90 { // the top of the bowl is the top of the bar
			nd.P.Y = topEdge - penWidth(c.pen, 180)/2 + 1.5
			nd.Dir = 180
		}
		nodes = append(nodes, nd)
	}
	// the right side rises and turns clockwise into the bar
	const r = 85.0
	ey := topEdge - tipW/2
	mx := cx + a + 3
	nodes = append(nodes, n(mx, ey-r, 90, auto))
	end := n(mx+r, ey, -5, tipW)
	end.DW = 0
	nodes = append(nodes, end)
	return letter{adv: tipX + 20, strokes: []stroke.Stroke{{Nodes: nodes, Start: cut, End: hidden}}}
}
