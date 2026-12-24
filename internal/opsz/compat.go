// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/outline"
)

// Outlines can be interpolated when they are compatible: the same contours in
// the same order, each contour with the same number of points of the same
// kinds in the same order, starting at the corresponding point and running
// in the same direction.

// A Difference says where two outlines stop being compatible.
type Difference struct {
	// Kind is "contours" (the number of contours), "direction" (a contour
	// runs the other way round), "points" (the number of points of a
	// contour), "kinds" (a line where the other outline has a curve), "start"
	// (a contour starts at another point) or "order" (the contours stand in
	// another order).
	Kind string
	// Contour is the index of the first contour which differs; it is -1 for
	// the kind "contours".
	Contour int
	// Seg is the index of the first segment from which the kinds of the
	// segments differ, for "points" and "kinds".
	Seg int
	// A and B are the counts which differ: contours or segments.
	A, B int
	// At is the node of the first outline at which segment Seg starts.
	At outline.Point
	// Extra lists, for "points", the nodes of contour Contour which have no
	// partner in the other outline, when the two contours are laid over each
	// other.
	Extra []ExtraNode
}

// An ExtraNode is a node of one outline without a partner in the other.
type ExtraNode struct {
	At outline.Point
	// InA says whether the node belongs to the first outline.
	InA bool
	// Kind is "extreme" for a node at which one cubic curve is cut in two,
	// "smooth" for another node at which the outline does not turn, and
	// "corner" for a node at which it turns.
	Kind string
}

func (d *Difference) String() string {
	switch d.Kind {
	case "contours":
		return fmt.Sprintf("%d contours against %d", d.A, d.B)
	case "direction":
		return fmt.Sprintf("contour %d runs the other way round", d.Contour)
	case "points":
		t := fmt.Sprintf("contour %d has %d segments against %d; nodes without a partner:", d.Contour, d.A, d.B)
		for _, e := range d.Extra {
			side := "other"
			if e.InA {
				side = "reference"
			}
			t += fmt.Sprintf(" %s (%.0f, %.0f) %s", e.Kind, e.At.X, e.At.Y, side)
		}
		return t
	case "kinds":
		return fmt.Sprintf("contour %d has a line against a curve in segment %d at (%.0f, %.0f)",
			d.Contour, d.Seg, d.At.X, d.At.Y)
	case "start":
		return fmt.Sprintf("contour %d starts at another point", d.Contour)
	case "order":
		return fmt.Sprintf("contour %d stands where contour %d of the other outline is", d.Contour, d.B)
	}
	return d.Kind
}

// Normal returns the contour as the charstring of a font holds it: a last
// straight segment which ends at the start is left out, since the contour is
// closed by a line anyway.
func Normal(c outline.Contour) outline.Contour {
	n := len(c.Segs)
	if n > 0 && !c.Segs[n-1].IsCurve && c.Segs[n-1].P3 == c.Start {
		return outline.Contour{Start: c.Start, Segs: c.Segs[:n-1]}
	}
	return c
}

// normalPath applies Normal to every contour.
func normalPath(p outline.Path) outline.Path {
	out := make(outline.Path, len(p))
	for i, c := range p {
		out[i] = Normal(c)
	}
	return out
}

// Compare returns the first difference which keeps the outlines a and b from
// being interpolated, or nil if they are compatible.
func Compare(a, b outline.Path) *Difference {
	if len(a) != len(b) {
		return &Difference{Kind: "contours", Contour: -1, A: len(a), B: len(b)}
	}
	a, b = normalPath(a), normalPath(b)
	for i := range a {
		ca, cb := a[i], b[i]
		na, nb := len(ca.Segs), len(cb.Segs)
		if na != nb || !sameKinds(ca, cb, 0) {
			j := 0
			for j < na && j < nb && ca.Segs[j].IsCurve == cb.Segs[j].IsCurve {
				j++
			}
			at := ca.Start
			if j > 0 {
				at = ca.Segs[j-1].P3
			}
			switch {
			case na != nb:
				d := &Difference{Kind: "points", Contour: i, Seg: j, A: na, B: nb, At: at}
				d.Extra = unmatched(newFrame(a), ca, newFrame(b), cb)
				return d
			case rotationOf(ca, cb):
				return &Difference{Kind: "start", Contour: i}
			}
			return &Difference{Kind: "kinds", Contour: i, Seg: j, A: na, B: nb, At: at}
		}
		if sa, sb := ca.SignedArea(), cb.SignedArea(); sa*sb < 0 {
			return &Difference{Kind: "direction", Contour: i}
		}
	}
	// The structures agree; the points must also correspond.
	fa, fb := newFrame(a), newFrame(b)
	for i := range a {
		best, bestD := i, math.Inf(1)
		for j := range b {
			if len(b[j].Segs) != len(a[i].Segs) {
				continue
			}
			if d := dist2(fa.centre(a[i]), fb.centre(b[j])); d < bestD {
				best, bestD = j, d
			}
		}
		// Contours about one centre, as the edges of a ring, cannot be told
		// apart by their centres.
		if own := dist2(fa.centre(a[i]), fb.centre(b[i])); best != i && own > 1e-3 && bestD < own/4 {
			return &Difference{Kind: "order", Contour: i, B: best}
		}
	}
	for i := range a {
		ka, kb := cyclicKinds(a[i]), cyclicKinds(b[i])
		own := fa.mismatch(a[i], fb, b[i], 0)
		for r := 1; r < len(ka); r++ {
			if rotated(ka, kb, r) && fa.mismatch(a[i], fb, b[i], r) < own/4 {
				return &Difference{Kind: "start", Contour: i}
			}
		}
	}
	return nil
}

// sameKinds reports whether the segments of a are lines and curves as those
// of b are, where b is taken from its segment r on.
func sameKinds(a, b outline.Contour, r int) bool {
	n := len(a.Segs)
	if n != len(b.Segs) {
		return false
	}
	for j := range a.Segs {
		if a.Segs[j].IsCurve != b.Segs[(j+r)%n].IsCurve {
			return false
		}
	}
	return true
}

// closingLine reports whether the contour is closed by a line which is not
// among its segments.
func closingLine(c outline.Contour) bool {
	n := len(c.Segs)
	return n == 0 || c.Segs[n-1].P3 != c.Start
}

// rotationOf reports whether b has the segments of a from another start.
// The line which closes a contour counts as a segment here.
func rotationOf(a, b outline.Contour) bool {
	ka, kb := cyclicKinds(a), cyclicKinds(b)
	if len(ka) != len(kb) {
		return false
	}
	for r := 1; r < len(ka); r++ {
		if rotated(ka, kb, r) {
			return true
		}
	}
	return false
}

// rotated reports whether the kinds kb, taken from the index r on, are the
// kinds ka.
func rotated(ka, kb []bool, r int) bool {
	n := len(ka)
	if n != len(kb) {
		return false
	}
	for j := range ka {
		if ka[j] != kb[(j+r)%n] {
			return false
		}
	}
	return true
}

// cyclicKinds returns the kinds of the segments of the closed contour, with
// the line which closes it.
func cyclicKinds(c outline.Contour) []bool {
	var ks []bool
	for _, s := range c.Segs {
		ks = append(ks, s.IsCurve)
	}
	if closingLine(c) {
		ks = append(ks, false)
	}
	return ks
}

// A frame maps the points of an outline to the unit square of its bounding
// box, so that outlines of different widths can be laid over each other.
type frame struct{ x0, y0, w, h float64 }

func newFrame(p outline.Path) frame {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range p {
		for _, q := range nodes(c) {
			x0, y0, x1, y1 = math.Min(x0, q.X), math.Min(y0, q.Y), math.Max(x1, q.X), math.Max(y1, q.Y)
		}
	}
	return frame{x0, y0, math.Max(x1-x0, 1), math.Max(y1-y0, 1)}
}

func (f frame) of(q outline.Point) outline.Point {
	return outline.Point{X: (q.X - f.x0) / f.w, Y: (q.Y - f.y0) / f.h}
}

func (f frame) centre(c outline.Contour) outline.Point {
	var s outline.Point
	ns := nodes(c)
	for _, q := range ns {
		q = f.of(q)
		s.X, s.Y = s.X+q.X, s.Y+q.Y
	}
	return outline.Point{X: s.X / float64(len(ns)), Y: s.Y / float64(len(ns))}
}

// mismatch returns the sum of the squared distances between the nodes of a
// and those of b, which is taken from its node r on, each in its frame.
func (f frame) mismatch(a outline.Contour, g frame, b outline.Contour, r int) float64 {
	na, nb := nodes(a), nodes(b)
	if len(na) != len(nb) {
		return math.Inf(1)
	}
	var s float64
	for j := range na {
		s += dist2(f.of(na[j]), g.of(nb[(j+r)%len(nb)]))
	}
	return s
}

// nodes returns the nodes of the contour: its start and the ends of its
// segments, the last of which is left out if it is the start again.
func nodes(c outline.Contour) []outline.Point {
	ns := []outline.Point{c.Start}
	for _, s := range c.Segs {
		ns = append(ns, s.P3)
	}
	if n := len(ns); n > 1 && ns[n-1] == ns[0] {
		ns = ns[:n-1]
	}
	return ns
}

func dist2(a, b outline.Point) float64 {
	return (a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)
}

// gapCost is the cost of a node without a partner in unmatched, as a
// distance in the frame of the outline.
const gapCost = 0.15

// unmatched lays the nodes of a over those of b, each in its frame, in order
// from the start, and returns the nodes which are left without a partner
// when the sum of the distances of the partners and of gapCost for each node
// without one is least.
func unmatched(fa frame, a outline.Contour, fb frame, b outline.Contour) []ExtraNode {
	na, nb := nodes(a), nodes(b)
	n, m := len(na), len(nb)
	pair := func(i, j int) float64 { return math.Sqrt(dist2(fa.of(na[i]), fb.of(nb[j]))) }
	cost := make([][]float64, n+1)
	for i := range cost {
		cost[i] = make([]float64, m+1)
	}
	for i := n; i >= 0; i-- {
		for j := m; j >= 0; j-- {
			switch {
			case i == n && j == m:
			case i == n:
				cost[i][j] = cost[i][j+1] + gapCost
			case j == m:
				cost[i][j] = cost[i+1][j] + gapCost
			default:
				cost[i][j] = math.Min(pair(i, j)+cost[i+1][j+1],
					math.Min(cost[i+1][j], cost[i][j+1])+gapCost)
			}
		}
	}
	var extra []ExtraNode
	for i, j := 0, 0; i < n || j < m; {
		switch {
		case i < n && j < m && cost[i][j] == pair(i, j)+cost[i+1][j+1]:
			i, j = i+1, j+1
		case i < n && cost[i][j] == cost[i+1][j]+gapCost:
			extra = append(extra, ExtraNode{At: na[i], InA: true, Kind: nodeKind(a, i)})
			i++
		default:
			extra = append(extra, ExtraNode{At: nb[j], Kind: nodeKind(b, j)})
			j++
		}
	}
	return extra
}

// nodeKind returns the kind of node i of the contour, see ExtraNode.
func nodeKind(c outline.Contour, i int) string {
	segs := c.Segs
	if closingLine(c) {
		segs = append(segs[:len(segs):len(segs)], outline.Segment{P3: c.Start})
	}
	n := len(segs)
	ns := nodes(c)
	if n != len(ns) {
		return "corner"
	}
	in, out := segs[(i-1+n)%n], segs[i]
	from, at := ns[(i-1+n)%n], ns[i]
	din := outline.Point{X: at.X - from.X, Y: at.Y - from.Y}
	if in.IsCurve && in.P2 != at {
		din = outline.Point{X: at.X - in.P2.X, Y: at.Y - in.P2.Y}
	}
	dout := outline.Point{X: out.P3.X - at.X, Y: out.P3.Y - at.Y}
	if out.IsCurve && out.P1 != at {
		dout = outline.Point{X: out.P1.X - at.X, Y: out.P1.Y - at.Y}
	}
	turn := math.Atan2(din.X*dout.Y-din.Y*dout.X, din.X*dout.X+din.Y*dout.Y) * 180 / math.Pi
	if math.Abs(turn) >= 5 {
		return "corner"
	}
	if in.IsCurve && out.IsCurve && siblings([4]outline.Point{from, in.P1, in.P2, at}, [4]outline.Point{at, out.P1, out.P2, out.P3}) {
		return "extreme"
	}
	return "smooth"
}

// siblings reports whether the cubic curves a and b, which follow each
// other, are the two parts of one cubic curve.
func siblings(a, b [4]outline.Point) bool {
	la := math.Hypot(a[3].X-a[2].X, a[3].Y-a[2].Y)
	lb := math.Hypot(b[1].X-b[0].X, b[1].Y-b[0].Y)
	if la == 0 || lb == 0 {
		return false
	}
	t := la / (la + lb)
	c := [4]outline.Point{
		a[0],
		{X: a[0].X + (a[1].X-a[0].X)/t, Y: a[0].Y + (a[1].Y-a[0].Y)/t},
		{X: b[3].X + (b[2].X-b[3].X)/(1-t), Y: b[3].Y + (b[2].Y-b[3].Y)/(1-t)},
		b[3],
	}
	mix := func(p, q outline.Point) outline.Point {
		return outline.Point{X: p.X + t*(q.X-p.X), Y: p.Y + t*(q.Y-p.Y)}
	}
	bc := mix(c[1], c[2])
	abc, bcd := mix(mix(c[0], c[1]), bc), mix(bc, mix(c[2], c[3]))
	mid := mix(abc, bcd)
	tol := 1e-6
	return math.Hypot(abc.X-a[2].X, abc.Y-a[2].Y) < tol && math.Hypot(bcd.X-b[1].X, bcd.Y-b[1].Y) < tol &&
		math.Hypot(mid.X-a[3].X, mid.Y-a[3].Y) < tol
}
