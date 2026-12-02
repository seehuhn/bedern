// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"fmt"
	"math"
	"slices"

	"seehuhn.de/go/bedern/internal/outline"
)

// bracket returns the outline with its corner near c (within half a unit),
// where two straight edges meet, rounded: from reach before the corner to reach after it the
// edges give way to a cubic whose two handles stand at the corner, which
// leaves each edge in its direction and without curvature.  Edges made of
// several pieces in a line count as one.
func bracket(path outline.Path, near outline.Point, reach, reachOut float64) (outline.Path, error) {
	const tol = 0.5
	for ci, ct := range path {
		segs := closedSegs(ct)
		n := len(segs)
		at := -1
		for j, s := range segs {
			if dist(s.P3, near) < tol {
				at = j
				break
			}
		}
		if at < 0 {
			continue
		}
		c := segs[at].P3 // the corner of the outline itself
		start := func(j int) outline.Point { return segs[(j-1+n)%n].P3 }
		// Walk back from the corner over the pieces of the incoming edge,
		// and forward over those of the outgoing one, to reach.  The
		// directions of the edges are those of their first pieces longer
		// than tol, as the union leaves tiny pieces at a corner.
		j := at
		for dist(start(j), c) < tol {
			j = (j - 1 + n) % n
		}
		in := unit(sub(c, start(j)))
		j = (at + 1) % n
		for dist(segs[j].P3, c) < tol {
			j = (j + 1) % n
		}
		out := unit(sub(segs[j].P3, c))
		a, ja := c, at
		for {
			if !straightAlong(start(ja), segs[ja], in) {
				return nil, fmt.Errorf("bracket: the edge into the corner at %.1f,%.1f is not straight", c.X, c.Y)
			}
			if d := dist(start(ja), c); d >= reach {
				a = outline.Point{X: c.X - reach*in.X, Y: c.Y - reach*in.Y}
				break
			}
			ja = (ja - 1 + n) % n
			if ja == at {
				return nil, fmt.Errorf("bracket: the edge into the corner at %.1f,%.1f is shorter than %v", c.X, c.Y, reach)
			}
		}
		jb := (at + 1) % n
		var b outline.Point
		for {
			if !straightAlong(start(jb), segs[jb], out) {
				return nil, fmt.Errorf("bracket: the edge out of the corner at %.1f,%.1f is not straight", c.X, c.Y)
			}
			if d := dist(c, segs[jb].P3); d >= reachOut {
				b = outline.Point{X: c.X + reachOut*out.X, Y: c.Y + reachOut*out.Y}
				break
			}
			jb = (jb + 1) % n
			if jb == ja {
				return nil, fmt.Errorf("bracket: the edge out of the corner at %.1f,%.1f is shorter than %v", c.X, c.Y, reachOut)
			}
		}
		// The new contour starts at the end of the piece in which the
		// bracket ends, runs round to the start of the piece in which it
		// begins, and on to a, the bracket and b.
		nc := outline.Contour{Start: segs[jb].P3}
		for j := (jb + 1) % n; j != ja; j = (j + 1) % n {
			nc.Segs = append(nc.Segs, segs[j])
		}
		// The rest of the edge into the corner is drawn as a straight curve,
		// so that rounding may move a together with the handles beside it.
		a0 := start(ja)
		nc.Segs = append(nc.Segs, outline.Segment{IsCurve: true,
			P1: outline.Point{X: a0.X + (a.X-a0.X)/3, Y: a0.Y + (a.Y-a0.Y)/3},
			P2: outline.Point{X: a0.X + 2*(a.X-a0.X)/3, Y: a0.Y + 2*(a.Y-a0.Y)/3},
			P3: a})
		nc.Segs = append(nc.Segs, atExtremes(a, outline.Segment{IsCurve: true, P1: c, P2: c, P3: b})...)
		nc.Segs = append(nc.Segs, outline.Segment{P3: segs[jb].P3})
		out2 := make(outline.Path, len(path))
		copy(out2, path)
		out2[ci] = nc
		return out2, nil
	}
	return nil, fmt.Errorf("bracket: no corner at %.1f,%.1f", near.X, near.Y)
}

// straighten returns the outline with the shorter of its two runs between
// the nodes near a and near b (within half a unit) replaced by a line.
func straighten(path outline.Path, a, b outline.Point) (outline.Path, error) {
	const tol = 0.5
	for ci, ct := range path {
		segs := closedSegs(ct)
		n := len(segs)
		ja, jb := -1, -1
		for j, s := range segs {
			if ja < 0 && dist(s.P3, a) < tol {
				ja = j
			}
			if jb < 0 && dist(s.P3, b) < tol {
				jb = j
			}
		}
		if ja < 0 || jb < 0 {
			continue
		}
		// The run from the node ja forward to the node jb, and its length
		// along the chords.
		runLen := func(from, to int) float64 {
			var l float64
			for j := from; j != to; j = (j + 1) % n {
				l += dist(segs[j].P3, segs[(j+1)%n].P3)
			}
			return l
		}
		if runLen(jb, ja) < runLen(ja, jb) {
			ja, jb = jb, ja
		}
		// Keep the run from jb forward to ja, and close it with the line.
		nc := outline.Contour{Start: segs[jb].P3}
		for j := (jb + 1) % n; j != (ja+1)%n; j = (j + 1) % n {
			nc.Segs = append(nc.Segs, segs[j])
		}
		nc.Segs = append(nc.Segs, outline.Segment{P3: segs[jb].P3})
		out := make(outline.Path, len(path))
		copy(out, path)
		out[ci] = nc
		return out, nil
	}
	return nil, fmt.Errorf("straighten: no nodes at %.1f,%.1f and %.1f,%.1f", a.X, a.Y, b.X, b.Y)
}

// extremeSlack is how far, in font units, the bracket may run beyond its
// ends in x or in y without a node at its extreme.
const extremeSlack = 0.3

// atExtremes returns the cubic from p0 split where it runs furthest in x
// or in y between its ends, so that a node stands at every extreme which
// lies more than extremeSlack beyond the ends.
func atExtremes(p0 outline.Point, s outline.Segment) []outline.Segment {
	var ts []float64
	for _, co := range [][4]float64{{p0.X, s.P1.X, s.P2.X, s.P3.X}, {p0.Y, s.P1.Y, s.P2.Y, s.P3.Y}} {
		// The derivative, divided by 3, is a t^2 + b t + c.
		a := -co[0] + 3*co[1] - 3*co[2] + co[3]
		b := 2 * (co[0] - 2*co[1] + co[2])
		c := co[1] - co[0]
		var roots []float64
		if math.Abs(a) < 1e-12 {
			if b != 0 {
				roots = append(roots, -c/b)
			}
		} else if d := b*b - 4*a*c; d >= 0 {
			q := math.Sqrt(d)
			roots = append(roots, (-b-q)/(2*a), (-b+q)/(2*a))
		}
		for _, t := range roots {
			if t <= 1e-3 || t >= 1-1e-3 {
				continue
			}
			u := 1 - t
			v := u*u*u*co[0] + 3*u*u*t*co[1] + 3*u*t*t*co[2] + t*t*t*co[3]
			lo, hi := min(co[0], co[3]), max(co[0], co[3])
			if v < lo-extremeSlack || v > hi+extremeSlack {
				ts = append(ts, t)
			}
		}
	}
	slices.Sort(ts)
	var out []outline.Segment
	from := 0.0
	for _, t := range ts {
		// Split the remaining piece at the parameter t of the whole, which
		// is (t-from)/(1-from) of the remaining piece.
		u := (t - from) / (1 - from)
		left, right := splitCubic(p0, s, u)
		out = append(out, left)
		p0, s, from = left.P3, right, t
	}
	return append(out, s)
}

// splitCubic splits the cubic from p0 at the parameter t.
func splitCubic(p0 outline.Point, s outline.Segment, t float64) (outline.Segment, outline.Segment) {
	lerp := func(a, b outline.Point) outline.Point {
		return outline.Point{X: a.X + t*(b.X-a.X), Y: a.Y + t*(b.Y-a.Y)}
	}
	p01, p12, p23 := lerp(p0, s.P1), lerp(s.P1, s.P2), lerp(s.P2, s.P3)
	p012, p123 := lerp(p01, p12), lerp(p12, p23)
	m := lerp(p012, p123)
	return outline.Segment{IsCurve: true, P1: p01, P2: p012, P3: m},
		outline.Segment{IsCurve: true, P1: p123, P2: p23, P3: s.P3}
}

// closedSegs returns the segments of the contour with the closing line, if
// the last segment does not end at the start, made explicit.
func closedSegs(ct outline.Contour) []outline.Segment {
	segs := append([]outline.Segment(nil), ct.Segs...)
	if len(segs) == 0 || dist(segs[len(segs)-1].P3, ct.Start) > 1e-9 {
		segs = append(segs, outline.Segment{P3: ct.Start})
	}
	return segs
}

// straightAlong reports whether the segment from p0 runs straight in the
// direction u: its end and, for a curve, its handles lie within a hundredth
// of a unit of the line through p0 in that direction, ahead of p0.  A
// segment shorter than that passes.
func straightAlong(p0 outline.Point, s outline.Segment, u outline.Point) bool {
	off := func(q outline.Point) float64 {
		d := sub(q, p0)
		return math.Abs(d.X*u.Y - d.Y*u.X)
	}
	const eps = 0.01
	if dist(p0, s.P3) < eps {
		return true
	}
	if off(s.P3) > eps || (sub(s.P3, p0).X*u.X+sub(s.P3, p0).Y*u.Y) <= 0 {
		return false
	}
	return !s.IsCurve || off(s.P1) <= eps && off(s.P2) <= eps
}

func sub(a, b outline.Point) outline.Point { return outline.Point{X: a.X - b.X, Y: a.Y - b.Y} }

func dist(a, b outline.Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

func unit(a outline.Point) outline.Point {
	l := math.Hypot(a.X, a.Y)
	return outline.Point{X: a.X / l, Y: a.Y / l}
}
