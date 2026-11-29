// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"
	"slices"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The helpers of the signs of the slots of the maths encodings (slotarrows.go,
// slotrelations.go, slotsymbols.go): splitting curves at their extremes after
// a turn by an angle which is not a quarter, stacking signs above each other,
// and rings, arcs and stroked polygons.

// withExtremes returns the path with every curve cut at the points where it
// runs more than half a unit beyond both of its ends in x or in y, so that
// each extreme of the outline is a node.
func withExtremes(p outline.Path) outline.Path {
	out := make(outline.Path, 0, len(p))
	for _, c := range p {
		n := outline.Contour{Start: c.Start}
		cur := c.Start
		for _, s := range c.Segs {
			if !s.IsCurve {
				n.Segs = append(n.Segs, s)
				cur = s.P3
				continue
			}
			q := [4]outline.Point{cur, s.P1, s.P2, s.P3}
			var ts []float64
			for _, axis := range []func(outline.Point) float64{
				func(a outline.Point) float64 { return a.X }, func(a outline.Point) float64 { return a.Y }} {
				v0, v3 := axis(q[0]), axis(q[3])
				for _, t := range outline.CubicExtrema(axis(q[0]), axis(q[1]), axis(q[2]), axis(q[3])) {
					v := axis(bezierAt(q, t))
					if v > math.Max(v0, v3)+0.3 || v < math.Min(v0, v3)-0.3 {
						ts = append(ts, t)
					}
				}
			}
			slices.Sort(ts)
			prev := 0.0
			rest := q
			for _, t := range ts {
				u := (t - prev) / (1 - prev)
				a, b := splitBezier(rest, u)
				n.Segs = append(n.Segs, outline.Segment{IsCurve: true, P1: a[1], P2: a[2], P3: a[3]})
				rest, prev = b, t
			}
			n.Segs = append(n.Segs, outline.Segment{IsCurve: true, P1: rest[1], P2: rest[2], P3: rest[3]})
			cur = s.P3
		}
		out = append(out, n)
	}
	return out
}

func bezierAt(q [4]outline.Point, t float64) outline.Point {
	u := 1 - t
	return pt(u*u*u*q[0].X+3*u*u*t*q[1].X+3*u*t*t*q[2].X+t*t*t*q[3].X,
		u*u*u*q[0].Y+3*u*u*t*q[1].Y+3*u*t*t*q[2].Y+t*t*t*q[3].Y)
}

func lerp(a, b outline.Point, t float64) outline.Point {
	return pt(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t)
}

// splitBezier cuts the cubic curve at t.
func splitBezier(q [4]outline.Point, t float64) (a, b [4]outline.Point) {
	p01, p12, p23 := lerp(q[0], q[1], t), lerp(q[1], q[2], t), lerp(q[2], q[3], t)
	p012, p123 := lerp(p01, p12, t), lerp(p12, p23, t)
	m := lerp(p012, p123, t)
	return [4]outline.Point{q[0], p01, p012, m}, [4]outline.Point{m, p123, p23, q[3]}
}

// turnedBy returns the path turned counter-clockwise by the angle a (radians)
// about the origin, with its curves cut at their new extremes.
func turnedBy(p outline.Path, a float64) outline.Path {
	return withExtremes(rotated(p, pt(0, 0), a))
}

// centredX returns the path moved sideways to put the middle of its ink at x.
func centredX(p outline.Path, x float64) outline.Path {
	x0, _, x1, _ := p.BBox()
	return shifted(p, x-(x0+x1)/2, 0)
}

// stacked returns the paths placed above each other from the top down, the
// middles of their ink on one upright line and the white gap between the ink
// of neighbours, the whole centred on y = 0.
func stacked(gap float64, parts ...outline.Path) outline.Path {
	var out outline.Path
	y := 0.0
	for _, p := range parts {
		_, _, _, y1 := p.BBox()
		_, y0, _, _ := p.BBox()
		q := shifted(centredX(p, 0), 0, y-y1)
		out = join(out, q)
		y -= y1 - y0 + gap
	}
	_, y0, _, y1 := out.BBox()
	return shifted(out, 0, -(y0+y1)/2)
}

// ruleBar returns a level bar of the rule w wide, centred on (0, 0).
func ruleBar(r *roman, w float64) outline.Path {
	t := r.p.Punct.MathThick
	return outline.Path{box(-w/2, -t/2, w/2, t/2)}
}

// inkWidth returns the width of the ink of the path.
func inkWidth(p outline.Path) float64 {
	x0, _, x1, _ := p.BBox()
	return x1 - x0
}

// arcBand returns the band between the circles about c of the radii r0 < r1
// from the position angle a0 to a1 (radians, counter-clockwise), its ends
// cut along the radii, as one counter-clockwise contour.
func arcBand(c outline.Point, r0, r1, a0, a1 float64) outline.Path {
	segs := arcSegs(c, r1, a0, a1)
	segs = append(segs, outline.Segment{P3: pt(c.X+r0*math.Cos(a1), c.Y+r0*math.Sin(a1))})
	segs = append(segs, arcSegs(c, r0, a1, a0)...)
	segs = append(segs, outline.Segment{P3: pt(c.X+r1*math.Cos(a0), c.Y+r1*math.Sin(a0))})
	return withExtremes(outline.Path{{Start: pt(c.X+r1*math.Cos(a0), c.Y+r1*math.Sin(a0)), Segs: segs}})
}

// insetPolygon returns the polygon whose edges lie d inside those of the
// convex counter-clockwise polygon pts.
func insetPolygon(pts []outline.Point, d float64) []outline.Point {
	n := len(pts)
	type line struct{ a, u outline.Point }
	ls := make([]line, n)
	for i := range pts {
		a, b := pts[i], pts[(i+1)%n]
		l := math.Hypot(b.X-a.X, b.Y-a.Y)
		u := pt((b.X-a.X)/l, (b.Y-a.Y)/l)
		nrm := pt(-u.Y, u.X) // inwards for a counter-clockwise polygon
		ls[i] = line{pt(a.X+d*nrm.X, a.Y+d*nrm.Y), u}
	}
	out := make([]outline.Point, n)
	for i := range pts {
		prev := ls[(i+n-1)%n]
		out[i] = meet(prev.a, prev.u, ls[i].a, ls[i].u)
	}
	return out
}

// framePolygon returns the outline of the convex counter-clockwise polygon
// pts drawn with a stroke t thick inside its edges, or filled if t is zero.
func framePolygon(pts []outline.Point, t float64) outline.Path {
	outer := polygon(pts...)
	if t == 0 {
		return outline.Path{outer}
	}
	return outline.Path{outer, reversed(polygon(insetPolygon(pts, t)...))}
}

// unionOf returns the union of the paths, with the extremes of its curves
// as nodes.
func unionOf(ps ...outline.Path) outline.Path {
	return withExtremes(glyphs.Union(ps...))
}

// negatedClear returns the sign drawn by draw crossed by the solidus of the
// negations (negationOver), moved sideways by the least number of units, at
// most 40, which leaves no segment shorter than minSeg and no white
// narrower than the clearance floor and a unit.
func negatedClear(draw func(r *roman) outline.Path) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		path := draw(r)
		neg := negationOver(r, path)
		floor := design.ClearanceFloor(r.p) + 1
		var first outline.Path
		for i := 0; i <= 80; i++ {
			dx := float64((i + 1) / 2)
			if i%2 == 1 {
				dx = -dx
			}
			u := glyphs.Union(path, shifted(neg, dx, 0))
			if i == 0 {
				first = u
			}
			ur := u.Round()
			if d, _, _ := ur.MinDistance(design.SlitRatio); !hasShortSeg(ur) && d >= floor {
				return u
			}
		}
		return first
	}
}

// counterClockwise returns the path with each contour turned to run
// counter-clockwise.
func counterClockwise(p outline.Path) outline.Path {
	out := make(outline.Path, len(p))
	for i, c := range p {
		if c.SignedArea() < 0 {
			c = reversed(c)
		}
		out[i] = c
	}
	return out
}

// negatedShift returns the sign drawn by draw crossed by the solidus of the
// negations (negationOver) moved dx to the right.
func negatedShift(draw func(r *roman) outline.Path, dx float64) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		path := draw(r)
		return glyphs.Union(path, shifted(negationOver(r, path), dx, 0))
	}
}
