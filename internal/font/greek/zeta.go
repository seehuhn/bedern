// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The start of the spine of ζ and ξ, at the top right, is turned clockwise
// by topAngle degrees about (topPivotX, topPivotY).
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

// zetaBar returns the first node of the spine of ζ and ξ, at the right end
// of the bar at the top.
func zetaBar() stroke.Node { return turnTop(n(350, 644, -136, auto)) }

// loopTurn is the cut at the right end of a flat loop of ζ and ξ: of the
// head, where the spine begins, and of the waist of ξ, where its upper
// stroke ends.
var loopTurn = stroke.End{Kind: stroke.Cut, Line: true, Angle: zetaBar().Dir + 90}

// upperBow returns the centre and the half axes of the upper bow of ξ, whose
// left extreme lies near x = lx.  The top of the bow is also that of the
// bow of ζ.
func upperBow(c *ctx, lx float64) (ucx, ucy, ua, ub float64) {
	d := 8 + c.drop(0) // the bow is lower in the bolds, to leave room under the head
	ua, ub = 112.0, 112.0-d/2
	return lx + 2 + ua, 462.0 - d/2, ua, ub
}

// zetaHead returns the head of ζ and ξ, a flat loop at the top: a short
// entry falling from the top left curls round into the bar, which swells
// and dips into its end, hidden in the spine just below the top corner of
// the spine's first node.
func zetaHead(c *ctx) stroke.Stroke {
	pen := c.pen
	b := zetaBar()
	wd := penWidth(pen, b.Dir)
	cx := b.P.X + wd/2*math.Cos(rad(b.Dir-90))
	cy := b.P.Y + wd/2*math.Sin(rad(b.Dir-90))
	d := -13.0 // the direction of the bar at its end
	w := 0.75 * penWidth(pen, d)
	tx, ty := cx-0.4, cy-0.4 // the top edge of the end, just inside the corner
	end := n(tx+w/2*math.Sin(rad(d)), ty-w/2*math.Cos(rad(d)), d, w)

	left := 20 + penWidth(pen, 90)/2
	r := 0.76 * penWidth(pen, 0) // the radius of the curl
	x0 := left + 34
	yb := end.P.Y - 16 // the bottom of the curl, below the end of the bar
	ys := yb + 1.3*r
	nodes := dgArc(x0, ys, 1.4*r, yb-ys, -115, 20, true)
	return stroke.Stroke{Nodes: append(nodes, end), Start: cut, End: hidden}
}

// ζ: the head, and the spine, which begins at the top right, runs left
// under the bar, leaves it at its left end in a bow with the top of the
// upper bow of ξ, and runs on in one curve into the bowl of the outstroke.
func zeta(c *ctx) letter {
	pen := c.pen
	lx := 20 + penWidth(pen, 90)/2
	ly := 190.0
	_, ucy, ua, ub := upperBow(c, lx)
	top := ucy + ub
	// the top of the bow of ζ: that of the upper bow of ξ, wider
	ba, bb := 1.5*ua, top-ly
	t := stroke.EllipseAt(lx+2+ba, ly, ba, bb, 100, true)
	nodes := append([]stroke.Node{zetaBar(), t}, outstroke(c, lx, ly)...)
	return letter{adv: outRight + penWidth(pen, -90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: loopTurn, End: outEnd},
		zetaHead(c),
	}}
}
