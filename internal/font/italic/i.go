// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// i draws the i: one stroke from the entry down the stem into the exit, and
// the dot, a circle whose centre lies on the vertical through the centre of
// the stem at the x-height, moved by DotOffset.
func i(p Params) letter {
	e := p.SideStemLeft
	st := p.stem(e, p.XHeight, true)
	c := p.dotCentre(e)
	if d := p.ILean; d != 0 {
		k := len(p.entry(e, p.XHeight))
		st.Nodes = leaning(st.Nodes, k, len(st.Nodes), d, p.ILeanMid, p.ILeanDir, p.ILeanStraight)
		c.X += p.ILeanDot
	}
	return letter{
		strokes: []stroke.Stroke{st},
		dots:    []dot{{C: c, D: p.Dot}},
		advance: e + p.Stem + p.SideStemRight,
	}
}

// dotCentre returns the centre of the dot of a stem with its left edge at e
// (upright, before the shear).  The shear moves a point to the right by the
// slant times its height, so the centre is set back by the slant times its
// distance below the dot, to stand on the vertical through the centre of the
// stem at the x-height, DotOffset to its right.  The long entry stroke weights
// the top of the stem to the left, and the dot moves with it, off the
// slanted axis.
func (p Params) dotCentre(e float64) Point {
	return pt(e+p.Stem/2+p.slant()*(p.XHeight-p.DotCentre)+p.DotOffset, p.DotCentre)
}

// leaning returns the nodes of a stroke whose stem leans further than the
// slant: ns[k-1] and ns[k] are the ends of the straight stem.  The nodes
// above it stand d further right and those below it, up to ns[end], as far
// left.  Between them the stem leans most, turned by dir degrees more than
// the line between the moved ends, and both edges turn from one bend into
// the other: it is straight there over the fraction straight of the length
// between the two ends, about the point up above their middle, and where
// straight is 0 one node takes the place of the two ends.
func leaning(ns []stroke.Node, k, end int, d, up, dir, straight float64) []stroke.Node {
	top, foot := ns[k-1], ns[k]
	top.P.X += d
	foot.P.X -= d
	mid := top
	t := 0.5 + up/(top.P.Y-foot.P.Y)
	mid.P = pt(foot.P.X+t*(top.P.X-foot.P.X), foot.P.Y+t*(top.P.Y-foot.P.Y))
	mid.Dir = math.Atan2(foot.P.Y-top.P.Y, foot.P.X-top.P.X)*180/math.Pi - dir
	stem := []stroke.Node{mid}
	if straight > 0 {
		h := straight * math.Hypot(top.P.X-foot.P.X, top.P.Y-foot.P.Y) / 2
		a := mid.Dir * math.Pi / 180
		hi, lo := mid, mid
		hi.P = pt(mid.P.X-h*math.Cos(a), mid.P.Y-h*math.Sin(a))
		lo.P = pt(mid.P.X+h*math.Cos(a), mid.P.Y+h*math.Sin(a))
		stem = []stroke.Node{hi, lo}
	}
	var out []stroke.Node
	for j, nd := range ns {
		switch {
		case j < k-1:
			nd.P.X += d
		case j == k-1:
			continue
		case j == k:
			out = append(out, stem...)
			continue
		case j < end:
			nd.P.X -= d
		}
		out = append(out, nd)
	}
	return out
}
