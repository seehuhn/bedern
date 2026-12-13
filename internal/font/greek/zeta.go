// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The top of ζ and ξ (the bar at the top right and the ear) is turned
// clockwise by topAngle degrees about (topPivotX, topPivotY).
const (
	topAngle  = 10.0
	topPivotX = 190.0
	topPivotY = 580.0
)

func init() { draw['ζ'] = zeta }

func rad(d float64) float64 { return d * math.Pi / 180 }

// turnTop turns the node nd with the top.
func turnTop(nd stroke.Node) stroke.Node {
	dx, dy := nd.P.X-topPivotX, nd.P.Y-topPivotY
	co, si := math.Cos(rad(-topAngle)), math.Sin(rad(-topAngle))
	nd.P = pt(topPivotX+dx*co-dy*si, topPivotY+dx*si+dy*co)
	nd.Dir -= topAngle
	return nd
}

// zetaBar returns the node at the right end of the bar at the top of ζ and
// ξ, where the stroke begins.
func zetaBar() stroke.Node { return turnTop(n(350, 644, -136, auto)) }

// zetaHead returns the two strokes of the head of ζ: the spine, which begins
// at the top right with a short bar running to the left and falls in one
// arc to the left extreme (lx, ly) of the belly, and the small ear at the top
// left, which curls round and runs into the spine near the top.  The spine
// ends with the node at the left extreme.
func zetaHead(c *ctx, lx, ly float64) (diag []stroke.Node, ear stroke.Stroke) {
	b := zetaBar()
	diag = dgArc(b.P.X, b.P.Y, lx-b.P.X, ly-b.P.Y, b.Dir, -90, true)
	return diag, zetaEar(c, diag, -25, auto)
}

// ζ: the head and the outstroke.
func zeta(c *ctx) letter {
	pen := c.pen
	lx := 20 + penWidth(pen, 90)/2
	ly := 190.0
	nodes, ear := zetaHead(c, lx, ly)
	nodes = append(nodes, outstroke(c, lx, ly)...)
	return letter{adv: outRight + penWidth(pen, -90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: outEnd},
		ear,
	}}
}

// zetaEar returns the ear at the top left of ζ and ξ: a small hook which
// begins at its left, cut nearly level, runs down and along its bottom, and
// ends hidden in the stroke whose centre line has the nodes host, a little
// below the first node of the host, travelling in the direction endDir, with
// the thickness endW.
func zetaEar(c *ctx, host []stroke.Node, endDir, endW float64) stroke.Stroke {
	r := c.inner(62)
	ex, ey := 140.0, 590+r // the bottom of the hook stays above the bar
	bottom := turnTop(stroke.EllipseNode(ex, ey, r, r, 0, true))
	endY := host[0].P.Y - 30 // close to the beginning of the host
	return stroke.Stroke{
		Nodes: []stroke.Node{
			turnTop(stroke.EllipseAt(ex, ey, r, r, 170, true)),
			bottom,
			n(stroke.CentreX(host, endY), endY, endDir, endW),
		},
		Start: cut, End: hidden,
	}
}
