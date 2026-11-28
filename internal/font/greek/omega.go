// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['ω'] = omega }

// ω: one stroke.  It comes down from the top left, rounds the left bowl and
// rises into a small loop in the middle, turns at its top and falls again,
// rounds the right bowl and runs up to the top right.
func omega(c *ctx) letter {
	pen := c.pen
	x, o := c.x, c.o
	left := 25.0
	yb := -o + penWidth(pen, 180)/2
	lx := left + penWidth(pen, 90)/2
	a, b := 136.0, 192.0
	by := yb + b
	cx := lx + 1.82*a - 4 // the middle, where the half-bowls meet
	lbx := lx + a
	rbx := cx - 8 + a
	reach, dir := 78.0, 114.0 // the arms at the top
	yp := 0.72 * x            // the top of the loop
	// the loop in the middle: the stroke rises, turns at the top and falls
	top := ellipseNode(cx+4, yp-42, 42, 42, 0, false)
	top.W = 50
	loopUp := []stroke.Node{
		ellipseNode(cx+4, yp-42, 42, 42, 90, false),
		top,
	}
	ra := a - 30
	rcx := rbx + 30
	right := []stroke.Node{
		ellipseNode(rcx, by, ra, b, -90, true),
		ellipseNode(rcx, by, ra, b, 0, true),
		ellipseNode(rcx, by, ra, b, 90, true),
		n(rbx+a-reach, x+o-14, dir, auto),
	}
	right[len(right)-1].DW = 0
	nodes := []stroke.Node{
		n(lx+reach+16, x+o-14, -dir, auto),
		ellipseNode(lbx, by, a, b, -90, true),
		ellipseNode(lbx, by, a, b, 0, true),
		ellipseAt(lbx, by, a, b, 312, true),
	}
	nodes[0].DW = 0
	nodes = append(nodes, loopUp...)
	nodes = append(nodes, right...)
	rx := rbx + a
	return letter{adv: rx + penWidth(pen, 90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
	}}
}
