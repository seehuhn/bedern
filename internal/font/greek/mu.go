// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['μ'] = mu }

// μ: a stem which descends in a gentle sway, tapering a little, a bowl from
// it to the right stem, which leans in and bends into the exit.
func mu(c *ctx) letter {
	sx := 30 + penWidth(c.pen, -90)/2
	rx := 335.0
	yb := -c.o + penWidth(c.pen, 180)/2
	left := stroke.Stroke{Nodes: []stroke.Node{
		stemTopA(c, sx, 2.5),
		n(sx+3, 100, -95, auto),
		e(sx-12, c.desc-20, -98, 50),
	}, Start: topA, End: cut}
	cy := 190.0
	a := (rx + 6 - sx) / 1.966
	b := cy - yb
	// The bowl leaves the stem along its centre line.
	bx := stroke.CentreX(left.Nodes, cy)
	p := stroke.EllipseAt(bx+a, cy, a, b, 188, true)
	bowl := stroke.Stroke{Nodes: []stroke.Node{
		seedA(p, 30), p,
		stroke.EllipseNode(bx+a, cy, a, b, 0, true),
		stroke.EllipseAt(bx+a, cy, a, b, 335, true),
	}, Start: hidden, End: hidden}
	// The right stem leans in towards the bowl and bends into the exit,
	// a quarter ellipse reaching the baseline d to the right.
	ey0, d := 150.0, 100.0
	eb := ey0 - yb
	nodes := []stroke.Node{
		e(rx+16, c.x, -95, auto),
		stroke.EllipseAt(rx+d, ey0, d, eb, 200, true),
		stroke.EllipseNode(rx+d, ey0, d, eb, -30, true),
		stroke.EllipseNode(rx+d, ey0, d, eb, 55, true),
	}
	nodes[len(nodes)-1].DW = 0
	return letter{adv: advA(c, nodes[len(nodes)-1]), strokes: []stroke.Stroke{
		left, bowl, {Nodes: nodes, Start: topA, End: cut},
	}}
}
