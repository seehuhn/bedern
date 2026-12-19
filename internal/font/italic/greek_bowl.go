// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The Greek letters of a bowl with a bar or a stem: θ and ϕ.

func init() {
	addGreek("theta", 'θ', theta)
	addGreek("phi", 'ϕ', phiStroked)
}

// theta draws θ: an oval from the baseline to the ascender with the
// overshoot whose two edges are ellipses about one centre, sheared with the
// letter (ovalNodes), the thick of the pen at the sides and the thin at the
// top and the bottom, and a straight bar of the hairline across its middle,
// whose ends lie inside the sides.
func theta(p Params) letter {
	l := p.SideRoundLeft
	r := l + p.Gk.ThetaWidth
	top, bottom := p.Ascender+p.Overshoot, -p.Overshoot
	wv := p.nibWidth(90)
	y := p.Gk.ThetaBar * p.XHeight
	bar := stroke.Stroke{
		Nodes: []stroke.Node{
			{P: pt(l+wv/2, y), Dir: 0, W: p.Hair},
			{P: pt(r-wv/2, y), Dir: 0, W: p.Hair},
		},
		Start: hidden, End: hidden,
	}
	oval := stroke.Stroke{Closed: true, Nodes: p.ovalNodes(l, r, bottom, top, wv, p.nibWidth(0))}
	return letter{
		strokes: []stroke.Stroke{oval, bar},
		advance: r + p.SideRoundRight,
	}
}

// ovalNodes returns the nodes of a closed stroke, anticlockwise from the
// right side, whose outer edge is the ellipse between the extremes l, r,
// bottom and top and whose inner edge is the ellipse about the same centre
// whose half axes are shorter by the gaps which, after the shear of the
// letter, give the thickness side at the sides and end at the top and the
// bottom (ovalNode), so that the edges have their greatest curvature at the
// top and the bottom only.
func (p Params) ovalNodes(l, r, bottom, top, side, end float64) []stroke.Node {
	var ns []stroke.Node
	for _, dir := range []float64{90, 135, 180, 225, 270, 315, 0, 45} {
		ns = append(ns, p.ovalNode(l, r, bottom, top, side, end, dir))
	}
	return ns
}

// ovalNode returns the node of the oval of ovalNodes at which the stroke,
// anticlockwise, travels in the direction dir: it lies where both ellipses
// have that direction, with the edge points there (W and Skew) and the
// curvatures of the ellipses (Edge).
func (p Params) ovalNode(l, r, bottom, top, side, end, dir float64) stroke.Node {
	k := p.slant()
	cx, cy := (l+r)/2, (top+bottom)/2
	A, B := (r-l)/2, (top-bottom)/2
	a, b := A-side*math.Hypot(1, k), B-end
	shear := func(q Point) Point { return pt(q.X+k*q.Y, q.Y) }
	o := stroke.EllipseNode(cx, cy, A, B, dir, true)
	i := stroke.EllipseNode(cx, cy, a, b, dir, true)
	t := shear(pt(cosd(dir), sind(dir)))
	t = pt(t.X/math.Hypot(t.X, t.Y), t.Y/math.Hypot(t.X, t.Y))
	n := pt(-t.Y, t.X)
	d := shear(pt(o.P.X-i.P.X, o.P.Y-i.P.Y))
	return stroke.Node{
		P:    pt((o.P.X+i.P.X)/2, (o.P.Y+i.P.Y)/2),
		Dir:  dir,
		K:    auto,
		W:    -(d.X*n.X + d.Y*n.Y),
		DW:   0,
		Skew: -(d.X*t.X + d.Y*t.Y) / 2,
		Edge: &stroke.EdgeK{Right: o.K, Left: i.K},
	}
}

// phiStroked draws ϕ, the closed form: the bowl of o, wider, and a straight
// stem through its middle from the height of the ascender less p.Gk.PhiLow
// down to the tails, in flat cuts.
func phiStroked(p Params) letter {
	l := p.SideRoundLeft
	r := l + p.Gk.PhiWidth
	top, bottom := p.XHeight+p.Overshoot, -p.Overshoot
	c := (l + r) / 2
	stem := stroke.Stroke{
		Nodes: []stroke.Node{p.stemNode(c, p.Ascender-p.Gk.PhiLow), p.stemNode(c, -p.TailDepth)},
		Start: flatTop, End: foot,
	}
	return letter{
		strokes: []stroke.Stroke{p.roundBowl(l, r, bottom, top, oTurn), stem},
		advance: r + p.SideRoundRight,
	}
}

// cosd and sind return the cosine and the sine of an angle in degrees.
func cosd(a float64) float64 { return math.Cos(a * math.Pi / 180) }
func sind(a float64) float64 { return math.Sin(a * math.Pi / 180) }
