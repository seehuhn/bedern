// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['λ'] = lambda }

// λ: a long stroke from the entry hook at the top left, down to the right
// and into a short exit at the baseline, and a leg from the baseline at the
// left which joins it from below.
func lambda(c *ctx) letter {
	pen := c.pen
	// the long stroke: hook, a straight backbone to p1, turn; the backbone
	// ends a little steeper than its chord, which keeps it straight below
	// the hook
	p1 := pt(396, 84)
	nodes := dgStemTo(c, c.asc+14-penWidth(pen, 0)/2, p1.X, p1.Y, -70, 0)
	dl := nodes[len(nodes)-1].Dir
	nodes = nodes[:len(nodes)-1]
	// the backbone leaves the hook with half its curvature and keeps the
	// width it has there
	nodes[len(nodes)-1].K *= 0.5
	nodes[len(nodes)-1].DW = 0
	a2, b2 := 110.0, 110.0
	yb := -c.o + penWidth(pen, 0)/2
	cy2 := yb + b2
	cx2 := 0.0
	for range 50 {
		p := stroke.EllipseNode(cx2, cy2, a2, b2, dl, true).P
		cx2 += dgLineX(p1.X, p1.Y, dl, p.Y) - p.X
	}
	qq := stroke.EllipseNode(cx2, cy2, a2, b2, dl, true).P
	qx, qy := qq.X, qq.Y
	nodes = append(nodes,
		s(qx, qy, dl, auto),
		stroke.EllipseNode(cx2, cy2, a2, b2, 0, true),
		stroke.EllipseNode(cx2, cy2, a2, b2, exitDir, true),
	)
	nodes[len(nodes)-1].DW = 0
	nodes[len(nodes)-1].K = 0
	ex := nodes[len(nodes)-1].P
	// the leg: its foot is cut flat
	jy := 395.0
	jx := dgLineX(p1.X, p1.Y, dl, jy)
	lx, ly := 100.0, 14.0
	dleg := math.Atan2(jy-ly, jx-lx) * 180 / math.Pi
	leg := []stroke.Node{
		e(lx, ly, dleg, auto),
		e(jx, jy, dleg, auto),
	}
	leg[0].Skew = -penWidth(pen, dleg) / 2 / math.Tan(dleg*math.Pi/180)
	return letter{adv: ex.X + penWidth(pen, exitDir)/2 + 25, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: exitEnd},
		{Nodes: leg, Start: cut, End: hidden},
	}}
}
