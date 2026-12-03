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
	topPivotY = 600.0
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

// zetaHead returns the two strokes of the head of ζ and ξ: the long diagonal, which begins at the top right with a short bar
// running to the left and falls to the left extreme (lx, ly) of the belly, and
// the small ear at the top left, which curls round and runs into the
// diagonal near the top.  The diagonal ends with the node at the left extreme.
func zetaHead(c *ctx, lx, ly float64) (diag []stroke.Node, ear stroke.Stroke) {
	diag = []stroke.Node{
		turnTop(n(350, 664, -136, auto)),
		n(205, 540, -132, auto),
		n(98, 395, -108, auto),
		n(lx, ly, -90, auto),
	}
	ear = zetaEar(262, 584, -30, auto)
	return diag, ear
}

// ζ: the head and the outstroke.
func zeta(c *ctx) letter {
	pen := c.pen
	lx := 20 + penWidth(pen, 90)/2
	ly := 190.0
	nodes, ear := zetaHead(c, lx, ly)
	nodes = append(nodes, outstroke(c, lx, ly)...)
	return letter{adv: outRight + penWidth(pen, -90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
		ear,
	}}
}

// zetaEar returns the ear at the top left of ζ and ξ, which ends hidden in
// the diagonal at (endX, endY) with the thickness endW.
func zetaEar(endX, endY, endDir, endW float64) stroke.Stroke {
	ex, ey, ea, eb := 140.0, 650.0, 62.0, 62.0
	return stroke.Stroke{
		Nodes: []stroke.Node{
			turnTop(stroke.EllipseAt(ex, ey, ea, eb, 125, true)),
			turnTop(stroke.EllipseAt(ex, ey, ea, eb, 200, true)),
			turnTop(stroke.EllipseNode(ex, ey, ea, eb, 0, true)),
			turnTop(n(endX, endY, endDir, endW)),
		},
		Start: cut, End: hidden,
	}
}
