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
func omega(c *ctx) letter { return omegaAt(c, 25, c.x+c.o-14) }

// omegaAt draws ω with its left side of the ink at left and the ends of its
// arms at the height top.
func omegaAt(c *ctx, left, top float64) letter {
	pen := c.pen
	o := c.o
	yb := -o + penWidth(pen, 180)/2
	lx := left + penWidth(pen, 90)/2
	a, b := 136.0, 192.0
	by := yb + b
	cx := lx + 1.82*a - 4 // the middle, where the half-bowls meet
	lbx := lx + a
	rbx := cx - 8 + a
	reach, dir := 78.0, 114.0           // the arms at the top
	lx0, ly0, ll := cx+10, 160.0, 140.0 // the crossing of the loop and its length
	loop := narrowLoop(lx0, ly0, ll, 6, c.width(44), 22, 30, 30, false)
	// the eye of the loop is filled, so that the loop is flat
	fill := []stroke.Node{n(lx0, ly0+40, 90, c.width(20)), n(lx0, ly0+ll-20, 90, c.width(20))}
	nodes := []stroke.Node{
		n(lx+reach+16, top, -dir, auto),
		stroke.EllipseNode(lbx, by, a, b, -90, true),
		stroke.EllipseNode(lbx, by, a, b, 0, true),
	}
	nodes[0].DW = 0
	nodes = append(nodes, loop...)
	nodes = append(nodes,
		stroke.EllipseNode(rbx, by, a, b, 0, true),
		stroke.EllipseNode(rbx, by, a, b, 90, true),
		n(rbx+a-reach, top, dir, auto),
	)
	nodes[len(nodes)-1].DW = 0
	rx := rbx + a
	return letter{adv: rx + penWidth(pen, 90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
		{Nodes: fill, Start: hidden, End: hidden},
	}}
}

// narrowLoop returns the nodes of an upright loop with a narrow eye whose
// centre lines cross at (x, y).  The stroke arrives from the lower left,
// rises on the right, turns anticlockwise length above the crossing, falls
// on the left and leaves to the lower right.  The strands are wh+eye apart
// at the turn, where the stroke is thinner than wh, as the pen cannot turn
// so tightly at its full width; they meet the crossing at the angle cross
// from the vertical, and the first and last nodes lie in and out along
// them from the crossing.  If down is set, the loop is mirrored to hang
// below the crossing: the stroke arrives from the upper left and leaves to
// the upper right.
func narrowLoop(x, y, length, eye, wh, cross, in, out float64, down bool) []stroke.Node {
	r := (wh + eye) / 2
	t := math.Tan(cross * math.Pi / 180)
	node := func(u, v, dir, w float64, hairpin bool) stroke.Node {
		p, d := pt(x-v, y+u), dir+90
		if down {
			p, d = pt(x-v, y-u), -d
		}
		return stroke.Node{P: p, Dir: d, K: auto, W: w, DW: auto, Hairpin: hairpin}
	}
	return []stroke.Node{
		node(in, -in*t, -cross, auto, false),
		node(length-r, -r, 0, 1.6*r, true),
		node(length, 0, 90, 1.5*r, true),
		node(length-r, r, 180, 1.6*r, true),
		node(-out, -out*t, 180+cross, auto, false),
	}
}
