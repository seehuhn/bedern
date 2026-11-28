// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['ω'] = omega }

// ω: one stroke.  It comes down from the top left, rounds the left bowl,
// rises into a narrow loop in the middle, crosses itself, rounds the right
// bowl and runs up to the top right.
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
	loop := narrowLoop(cx+(10), 160, 160, 10, 54, 20, 30, 30)
	nodes := []stroke.Node{
		n(lx+reach+16, x+o-14, -dir, auto),
		ellipseNode(lbx, by, a, b, -90, true),
		ellipseNode(lbx, by, a, b, 0, true),
	}
	nodes[0].DW = 0
	nodes = append(nodes, loop...)
	nodes = append(nodes,
		ellipseNode(rbx, by, a, b, 0, true),
		ellipseNode(rbx, by, a, b, 90, true),
		n(rbx+a-reach, x+o-14, dir, auto),
	)
	nodes[len(nodes)-1].DW = 0
	rx := rbx + a
	return letter{adv: rx + penWidth(pen, 90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
	}}
}

// narrowLoop returns the nodes of an upright loop with a narrow eye whose
// centre lines cross at (x, y).  The stroke arrives from the lower left,
// rises on the right, turns anticlockwise length above the crossing, falls
// on the left and leaves to the lower right.  The strands are wh+eye apart
// at the turn, where the stroke is wh thick; they meet the crossing at the
// angle cross from the vertical, and the first and last nodes lie in and
// out along them from the crossing.
func narrowLoop(x, y, length, eye, wh, cross, in, out float64) []stroke.Node {
	r := (wh + eye) / 2
	t := math.Tan(cross * math.Pi / 180)
	node := func(u, v, dir, w float64, hairpin bool) stroke.Node {
		return stroke.Node{P: pt(x-v, y+u), Dir: dir + 90, K: auto, W: w, DW: auto, Hairpin: hairpin}
	}
	return []stroke.Node{
		node(in, -in*t, -cross, auto, false),
		node(length-r, -r, 0, 1.6*r, true),
		node(length, 0, 90, 1.5*r, true),
		node(length-r, r, 180, 1.6*r, true),
		node(-out, -out*t, 180+cross, auto, false),
	}
}
