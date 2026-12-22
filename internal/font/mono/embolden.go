// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// Letters which the monospace narrows to the cell keep the weight of their
// drawing: their outline is moved outwards by the same distance everywhere
// (embolden).

// strokeWeight returns the mean thickness of the strokes of path: twice its
// area over the length of its edges.
func strokeWeight(path outline.Path) float64 {
	a, l := 0.0, 0.0
	for _, c := range path {
		a += c.SignedArea()
		pts := c.Flatten()
		for i, p := range pts {
			q := pts[(i+1)%len(pts)]
			l += math.Hypot(q.X-p.X, q.Y-p.Y)
		}
	}
	if l == 0 {
		return 0
	}
	return 2 * math.Abs(a) / l
}

// embolden returns the path with its outline moved outwards by d, away from
// the ink: each curve keeps its directions at its ends, and its handles
// grow or shrink with the curvature there, as those of a curve parallel to
// it; at a corner the two edges are carried on until they meet, or, at a
// corner sharper than allows that within EmboldenMiter times d, carried on
// that far and joined by a straight line.  A notch which the move makes
// sharper than a slit is cut flat, just wide enough for its sides to keep
// floor apart (notchFlat).  The parts which the outward move makes overlap
// are joined (glyphs.Union).
func embolden(path outline.Path, d, floor float64) (outline.Path, error) {
	if d == 0 || len(path) == 0 {
		return path, nil
	}
	out, err := unionSafe(emboldened(path, d, EmboldenTiny))
	if err != nil {
		return nil, err
	}
	return flatNotches(out, floor), nil
}

// closeSlits returns the outline out, which is the outline s moved outwards,
// with the slits of white filled which the move leaves: where the narrowest
// white of out is narrower than floor and than that of s, out is closed,
// moved outwards by e and back by e, for the least e of closeSteps after
// which its narrowest white is as wide as that of s or floor, which keeps
// its contours and adds no more ink than SlitFill of it.  The white which
// the move leaves as it was is kept: the wedges of the joins which the
// drawing makes narrower than floor stay as they are.  A white smaller than
// the square of floor, which the joins of the move leave, is filled.  A
// move which leaves more contours than s has, but for the counters of eyes
// curls which it joins to the strokes they face (a counter broken into
// specks of white, or a curl closed round a speck), or a slit which no
// closing fills, is too heavy for the letter: an error.
func closeSlits(s, out outline.Path, floor float64, eyes int) (outline.Path, error) {
	out = withoutSpecks(out, floor*floor)
	if len(out) > len(s)+eyes {
		return nil, fmt.Errorf("mono: the move leaves specks of white: %d contours from %d", len(out), len(s))
	}
	want := math.Min(floor, minWhite(s))
	w, at, _ := out.MinDistance(design.SlitRatio)
	if w >= want-SlitSlack {
		return out, nil
	}
	ink := inkArea(out)
	for _, e := range closeSteps {
		big, err := embolden(out, e, floor)
		if err != nil {
			continue
		}
		c, err := embolden(big, -e, floor)
		if err != nil {
			continue
		}
		if minWhite(c) >= want-SlitSlack && len(c) == len(out) && inkArea(c)-ink <= SlitFill*ink {
			return c, nil
		}
	}
	return nil, fmt.Errorf("mono: the move leaves a slit of white %.1f wide at (%.0f, %.0f), which no closing fills", w, at.X, at.Y)
}

// keptOpen returns an error where out, the outline s moved outwards, has
// lost a counter of s or has a white narrower than least.
func keptOpen(s, out outline.Path, least float64) error {
	if len(out) != len(s) {
		return fmt.Errorf("mono: the move leaves %d contours from %d", len(out), len(s))
	}
	if w, at, _ := out.MinDistance(design.SlitRatio); w < least {
		return fmt.Errorf("mono: the move leaves a white %.1f wide at (%.0f, %.0f), less than %.1f", w, at.X, at.Y, least)
	}
	return nil
}

// withoutSpecks returns the path without its whites of less area than least.
func withoutSpecks(path outline.Path, least float64) outline.Path {
	sigma, big := 1.0, 0.0
	for _, c := range path {
		if a := c.SignedArea(); math.Abs(a) > big {
			big = math.Abs(a)
			sigma = math.Copysign(1, a)
		}
	}
	var out outline.Path
	for _, c := range path {
		if a := sigma * c.SignedArea(); a < 0 && -a < least {
			continue
		}
		out = append(out, c)
	}
	return out
}

// inkArea returns the area of the ink of the path, whose contours do not
// overlap.
func inkArea(path outline.Path) float64 {
	a := 0.0
	for _, c := range path {
		a += c.SignedArea()
	}
	return math.Abs(a)
}

// inkGap returns the least distance between the points of the flattened
// outlines of a and b.
func inkGap(a, b outline.Path) float64 {
	d := math.Inf(1)
	for _, ca := range a {
		pa := densePoints(ca.Flatten(), 2)
		for _, cb := range b {
			pb := cb.Flatten()
			for _, p := range pa {
				for i, q := range pb {
					d = math.Min(d, segDist(p, q, pb[(i+1)%len(pb)]))
				}
			}
		}
	}
	return d
}

// minWhite returns the narrowest white of the path: the least distance of
// two parts of its outline which are not neighbours (design.SlitRatio).
func minWhite(path outline.Path) float64 {
	d, _, _ := path.MinDistance(design.SlitRatio)
	return d
}

// SlitSlack is how much narrower than before the narrowest white of a moved
// outline may be; closeSteps are the distances by which closeSlits moves
// the outline out and back, the least first.
const SlitSlack = 1.0

// SlitFill is the most ink, over the ink of the letter, which the closing of
// a slit may add.
const SlitFill = 0.03

var closeSteps = []float64{3, 4, 5, 6, 8, 10}

// emboldened returns the contours of the path moved outwards by d, not
// joined.
func emboldened(path outline.Path, d, tiny float64) outline.Path {
	// The ink lies on the left of the contours if the largest runs
	// counter-clockwise.
	sigma, big := 1.0, 0.0
	for _, c := range path {
		if a := c.SignedArea(); math.Abs(a) > big {
			big = math.Abs(a)
			sigma = math.Copysign(1, a)
		}
	}
	out := make(outline.Path, 0, len(path))
	for _, c := range path {
		out = append(out, emboldenContour(c, sigma*d, tiny))
	}
	return out
}

// The handles of a moved curve shrink to no less than HandleLeast of their
// length; two moved segments whose directions differ by less than
// SmoothJoin degrees meet halfway; crossing looks for the meeting of two
// moved segments on CrossingSteps straight pieces of each.
const (
	HandleLeast   = 0.1
	SmoothJoin    = 2.0
	CrossingSteps = 48
)

// CrossJoin is the turn in degrees of a corner into the ink under which the
// moved edges meet where their directions at the corner meet.
const CrossJoin = 10.0

// EmboldenMiter is the farthest a corner of an emboldened outline lies from
// the corner it is moved from, over the distance of the move.
const EmboldenMiter = 3.0

// EmboldenTiny is the length of the control polygon under which a segment of
// a contour is left out before the move.
const EmboldenTiny = 3.0

// pieceLen returns the length of the control polygon of the segment s, which
// starts at p.
func pieceLen(p pt, s outline.Segment) float64 {
	if !s.IsCurve {
		return math.Hypot(s.P3.X-p.X, s.P3.Y-p.Y)
	}
	return math.Hypot(s.P1.X-p.X, s.P1.Y-p.Y) + math.Hypot(s.P2.X-s.P1.X, s.P2.Y-s.P1.Y) + math.Hypot(s.P3.X-s.P2.X, s.P3.Y-s.P2.Y)
}

// ShortBend is the length, over the move, under which a moved curve which
// turns both ways becomes straight.
const ShortBend = 2.0

// EmboldenSkip is the number of segments after a sharp corner which the
// moved edge may cut away whole, to cross the next.
const EmboldenSkip = 4

// offsetSeg is a segment of a contour moved outwards, with the directions
// at its ends.
type offsetSeg struct {
	curve          bool
	p0, p1, p2, p3 pt
	t0, t1         pt
}

func emboldenContour(c outline.Contour, h, tiny float64) outline.Contour {
	segs := closedSegs(c)
	var ss []offsetSeg
	prev := c.Start
	for _, s := range segs {
		if s.P3 == prev && (!s.IsCurve || (s.P1 == prev && s.P2 == prev)) {
			continue
		}
		// A piece which the move would only make a tangle of, between two
		// segments which meet at a corner, goes.
		if pieceLen(prev, s) < tiny {
			continue
		}
		o := offsetSeg{curve: s.IsCurve, p0: prev, p3: s.P3}
		if s.IsCurve {
			o.p1, o.p2 = s.P1, s.P2
		}
		o.t0, o.t1 = segDirs(o)
		ss = append(ss, o)
		prev = s.P3
	}
	// A line which runs back along the line before it is a spike without
	// area, which the move would open: both go, also where the contour
	// closes.
	spike := func(a, b offsetSeg) bool {
		return !a.curve && !b.curve && math.Hypot(b.p3.X-a.p0.X, b.p3.Y-a.p0.Y) < 0.01
	}
	for i := 0; i+1 < len(ss); {
		if spike(ss[i], ss[i+1]) {
			ss = append(ss[:i], ss[i+2:]...)
			if i > 0 {
				i--
			}
			continue
		}
		i++
	}
	for len(ss) > 2 && spike(ss[len(ss)-1], ss[0]) {
		ss = ss[1 : len(ss)-1]
	}
	if len(ss) == 0 {
		return c
	}
	// The outward normal of a direction t: on the right of the stroke
	// for h > 0, where the ink lies on the left.
	norm := func(t pt) pt { return pt{X: t.Y, Y: -t.X} }
	add := func(a, b pt, k float64) pt { return pt{X: a.X + k*b.X, Y: a.Y + k*b.Y} }
	moved := make([]offsetSeg, len(ss))
	for i, o := range ss {
		m := o
		m.p0 = add(o.p0, norm(o.t0), h)
		m.p3 = add(o.p3, norm(o.t1), h)
		if o.curve {
			k0, k1 := endCurvatures(o)
			f0, f1 := math.Max(HandleLeast, 1+h*k0), math.Max(HandleLeast, 1+h*k1)
			m.p1 = add(m.p0, pt{X: o.p1.X - o.p0.X, Y: o.p1.Y - o.p0.Y}, f0)
			m.p2 = add(m.p3, pt{X: o.p2.X - o.p3.X, Y: o.p2.Y - o.p3.Y}, f1)
		}
		moved[i] = m
	}
	// The joins.  Each moved segment keeps the part of it from the
	// parameter t0 to t1, and its ends may move to a meeting point.
	n := len(moved)
	t0s, t1s := make([]float64, n), make([]float64, n)
	start, end := make([]pt, n), make([]pt, n)
	bevel := make([]bool, n) // a line from the end of i to the start of i+1
	gone := make([]bool, n)  // a segment which a corner cuts away whole
	for i := range moved {
		t1s[i] = 1
		start[i], end[i] = moved[i].p0, moved[i].p3
	}
joins:
	for i := range moved {
		if gone[i] {
			continue
		}
		j := (i + 1) % n
		a, b := moved[i], moved[j]
		ta, tb := a.t1, b.t0
		corner := ss[i].p3
		if ta.X*tb.X+ta.Y*tb.Y > math.Cos(SmoothJoin*math.Pi/180) {
			mid := pt{X: (a.p3.X + b.p0.X) / 2, Y: (a.p3.Y + b.p0.Y) / 2}
			end[i], start[j] = mid, mid
			continue
		}
		den := ta.X*tb.Y - ta.Y*tb.X
		if den*h < 0 && ta.X*tb.X+ta.Y*tb.Y < math.Cos(CrossJoin*math.Pi/180) {
			// A corner which turns into the ink: the moved edges cross,
			// and each is cut where they do.  At a corner which turns
			// by less than CrossJoin degrees they run along each other
			// and cross where their directions are no longer those of
			// the corner: they meet where their directions there meet.
			if sa, sb, q, ok := crossing(a, b); ok {
				t1s[i], t0s[j] = sa, sb
				end[i], start[j] = q, q
				continue
			}
			// Short segments after a sharp corner: the moved edge crosses
			// one of the next, and those between go.
			for m := 1; m <= EmboldenSkip && m+1 < n; m++ {
				k := (j + m) % n
				if k == i || gone[k] {
					break
				}
				if sa, sb, q, ok := crossing(a, moved[k]); ok {
					for x := 0; x < m; x++ {
						gone[(j+x)%n] = true
					}
					t1s[i], t0s[k] = sa, sb
					end[i], start[k] = q, q
					continue joins
				}
			}
		}
		// The meeting point of the two edges carried on in their
		// directions, within the miter limit.
		if math.Abs(den) < 1e-9 {
			bevel[i] = true
			continue
		}
		dx, dy := b.p0.X-a.p3.X, b.p0.Y-a.p3.Y
		m := add(a.p3, ta, (dx*tb.Y-dy*tb.X)/den)
		if l := math.Hypot(m.X-corner.X, m.Y-corner.Y); l > EmboldenMiter*math.Abs(h) {
			// A corner too sharp for the miter is cut square to the line
			// through the corner and the meeting point, EmboldenMiter
			// times the move beyond the corner: the point keeps its
			// direction and stays a point as nearly as the limit lets it.
			bevel[i] = true
			u := pt{X: (m.X - corner.X) / l, Y: (m.Y - corner.Y) / l}
			c := add(corner, u, EmboldenMiter*math.Abs(h))
			dot := func(p, q pt) float64 { return p.X*q.X + p.Y*q.Y }
			if ua, ub := dot(ta, u), dot(tb, u); ua > 1e-9 && ub < -1e-9 {
				end[i] = add(a.p3, ta, dot(pt{X: c.X - a.p3.X, Y: c.Y - a.p3.Y}, u)/ua)
				start[j] = add(b.p0, tb, dot(pt{X: c.X - b.p0.X, Y: c.Y - b.p0.Y}, u)/ub)
			}
			continue
		}
		end[i], start[j] = m, m
	}
	var res outline.Contour
	for i, m := range moved {
		if gone[i] {
			continue
		}
		m = m.part(t0s[i], t1s[i])
		// A moved curve which turns both ways within ShortBend times the
		// move is straight: the move makes a hook of its turns.
		if m.curve && math.Hypot(end[i].X-start[i].X, end[i].Y-start[i].Y) < ShortBend*math.Abs(h) {
			if k0, k1 := endCurvatures(m); k0*k1 < 0 {
				m.curve = false
			}
		}
		d0 := pt{X: start[i].X - m.p0.X, Y: start[i].Y - m.p0.Y}
		d3 := pt{X: end[i].X - m.p3.X, Y: end[i].Y - m.p3.Y}
		if len(res.Segs) == 0 {
			res.Start = start[i]
		}
		if m.curve {
			res.Segs = append(res.Segs, outline.Segment{IsCurve: true,
				P1: add(m.p1, d0, 1), P2: add(m.p2, d3, 1), P3: end[i]})
		} else {
			res.Segs = append(res.Segs, outline.Segment{P3: end[i]})
		}
		if bevel[i] {
			res.Segs = append(res.Segs, outline.Segment{P3: start[(i+1)%n]})
		}
	}
	return res
}

// flatNotches returns the path with each notch of white whose sides meet at
// an angle at which design.SlitRatio counts them as a slit cut flat where
// its sides are as far apart as makes them, as straight lines, floor apart
// where they are counted; the flat cuts both sides at the same distance
// from the notch, at most NotchReach clearances, within NotchSegs segments
// on each side.
func flatNotches(path outline.Path, floor float64) outline.Path {
	sigma, big := 1.0, 0.0
	for _, c := range path {
		if a := c.SignedArea(); math.Abs(a) > big {
			big = math.Abs(a)
			sigma = math.Copysign(1, a)
		}
	}
	out := make(outline.Path, len(path))
	for ci, c := range path {
		out[ci] = flatContour(c, sigma, floor)
	}
	return out
}

// NotchReach is the farthest, in clearances, that the flat of a notch lies
// from it; NotchSegs the number of segments on each side of a notch which
// its flat may cut away; notchSamples the points of a segment at which the
// distance from the notch is taken; NotchSnap the longest end of a side, in
// clearances, which the flat leaves standing beyond it: a longer one stays,
// a shorter one is cut away with the flat.
const (
	NotchReach   = 4.0
	NotchSegs    = 4
	NotchSnap    = 0.25
	notchSamples = 32
)

// flatContour returns the contour c, whose ink lies on its left if sigma is
// positive, with its notches cut flat (flatNotches).
func flatContour(c outline.Contour, sigma, floor float64) outline.Contour {
	segs := closedSegs(c)
	n := len(segs)
	seg := func(j int) offsetSeg {
		j = ((j % n) + n) % n
		p0 := c.Start
		if j > 0 {
			p0 = segs[j-1].P3
		}
		s := segs[j]
		o := offsetSeg{curve: s.IsCurve, p0: p0, p3: s.P3}
		if s.IsCurve {
			o.p1, o.p2 = s.P1, s.P2
		}
		return o
	}
	// A place on the contour: the segment and the parameter on it.
	type place struct {
		j int
		t float64
	}
	// along returns the first place, from the notch at the end of segment
	// j backwards (dir -1) or from the start of segment j+1 forwards, at
	// least l from q.
	along := func(j, dir int, q pt, l float64) (place, bool) {
		for m := 0; m < NotchSegs; m++ {
			k := j - m
			if dir > 0 {
				k = j + 1 + m
			}
			o := seg(k)
			for i := 1; i <= notchSamples; i++ {
				t := float64(i) / notchSamples
				if dir < 0 {
					t = 1 - t
				}
				p := o.at(t)
				if math.Hypot(p.X-q.X, p.Y-q.Y) >= l {
					return place{((k % n) + n) % n, t}, true
				}
			}
		}
		return place{}, false
	}
	chord := func(pa, pb place) float64 {
		u, v := seg(pa.j).at(pa.t), seg(pb.j).at(pb.t)
		return math.Hypot(u.X-v.X, u.Y-v.Y)
	}
	type flat struct{ from, to place }
	var flats []flat
	cut := make([]bool, n) // the segments which a flat cuts away or into
	for j := range n {
		a, b := seg(j), seg(j+1)
		q := a.p3
		da, db := a.dirAt(1), b.dirAt(0)
		if sigma*(da.X*db.Y-da.Y*db.X) >= 0 {
			continue
		}
		s := math.Sqrt(math.Max(0, (1+da.X*db.X+da.Y*db.Y)/2)) // the sine of half the opening
		if s >= 1/design.SlitRatio {
			continue
		}
		w := floor * (1 - design.SlitRatio*s) / (1 - s)
		// The least distance from q at which the sides are w apart.
		lo, hi := 0.0, NotchReach*floor
		pa, okA := along(j, -1, q, hi)
		pb, okB := along(j, 1, q, hi)
		if !okA || !okB || chord(pa, pb) < w {
			continue
		}
		for range 30 {
			l := (lo + hi) / 2
			qa, _ := along(j, -1, q, l)
			qb, _ := along(j, 1, q, l)
			if chord(qa, qb) >= w {
				hi, pa, pb = l, qa, qb
			} else {
				lo = l
			}
		}
		// A flat which ends just short of the end of a side would leave a
		// step: it reaches the end.
		if o := seg(pa.j); pa.t > 0 && math.Hypot(o.at(pa.t).X-o.p0.X, o.at(pa.t).Y-o.p0.Y) < NotchSnap*floor {
			pa = place{((pa.j-1)%n + n) % n, 1}
		}
		if o := seg(pb.j); pb.t < 1 && math.Hypot(o.at(pb.t).X-o.p3.X, o.at(pb.t).Y-o.p3.Y) < NotchSnap*floor {
			pb = place{(pb.j + 1) % n, 0}
		}
		// The segments from pa to pb, which no other flat may cut.
		var span []int
		for k := pa.j; ; k = (k + 1) % n {
			span = append(span, k)
			if k == pb.j || len(span) > 2*NotchSegs {
				break
			}
		}
		free := pa.j != pb.j
		for _, k := range span {
			free = free && !cut[k]
		}
		if !free {
			continue
		}
		for _, k := range span {
			cut[k] = true
		}
		flats = append(flats, flat{pa, pb})
	}
	if len(flats) == 0 {
		return c
	}
	// The kept part of each segment, from t0 to t1, and the flat which
	// leaves the end of the part.
	t0, t1 := make([]float64, n), make([]float64, n)
	gone := make([]bool, n)
	flatTo := make([]*place, n)
	for k := range n {
		t1[k] = 1
	}
	for i := range flats {
		f := &flats[i]
		t1[f.from.j] = f.from.t
		t0[f.to.j] = f.to.t
		for k := (f.from.j + 1) % n; k != f.to.j; k = (k + 1) % n {
			gone[k] = true
		}
		flatTo[f.from.j] = &f.to
	}
	var res outline.Contour
	started := false
	for k := range n {
		if gone[k] {
			continue
		}
		m := seg(k).part(t0[k], t1[k])
		if !started {
			res.Start, started = m.p0, true
		}
		if m.curve {
			res.Segs = append(res.Segs, outline.Segment{IsCurve: true, P1: m.p1, P2: m.p2, P3: m.p3})
		} else {
			res.Segs = append(res.Segs, outline.Segment{P3: m.p3})
		}
		if to := flatTo[k]; to != nil {
			res.Segs = append(res.Segs, outline.Segment{P3: seg(to.j).at(to.t)})
		}
	}
	return res
}

// dirAt returns the unit direction of the segment at the parameter t.
func (o offsetSeg) dirAt(t float64) pt {
	d := pt{X: o.p3.X - o.p0.X, Y: o.p3.Y - o.p0.Y}
	if o.curve {
		u := 1 - t
		d = pt{X: 3*u*u*(o.p1.X-o.p0.X) + 6*u*t*(o.p2.X-o.p1.X) + 3*t*t*(o.p3.X-o.p2.X),
			Y: 3*u*u*(o.p1.Y-o.p0.Y) + 6*u*t*(o.p2.Y-o.p1.Y) + 3*t*t*(o.p3.Y-o.p2.Y)}
	}
	l := math.Hypot(d.X, d.Y)
	if l == 0 {
		return pt{}
	}
	return pt{X: d.X / l, Y: d.Y / l}
}

// at returns the point of the segment at the parameter t.
func (o offsetSeg) at(t float64) pt {
	if !o.curve {
		return pt{X: o.p0.X + t*(o.p3.X-o.p0.X), Y: o.p0.Y + t*(o.p3.Y-o.p0.Y)}
	}
	u := 1 - t
	return pt{X: u*u*u*o.p0.X + 3*u*u*t*o.p1.X + 3*u*t*t*o.p2.X + t*t*t*o.p3.X,
		Y: u*u*u*o.p0.Y + 3*u*u*t*o.p1.Y + 3*u*t*t*o.p2.Y + t*t*t*o.p3.Y}
}

// part returns the part of the segment from the parameter a to b.
func (o offsetSeg) part(a, b float64) offsetSeg {
	if a == 0 && b == 1 {
		return o
	}
	out := o
	out.p0, out.p3 = o.at(a), o.at(b)
	if o.curve {
		// The derivative at a parameter, scaled to the length of the part.
		der := func(t float64) pt {
			u := 1 - t
			return pt{X: 3*u*u*(o.p1.X-o.p0.X) + 6*u*t*(o.p2.X-o.p1.X) + 3*t*t*(o.p3.X-o.p2.X),
				Y: 3*u*u*(o.p1.Y-o.p0.Y) + 6*u*t*(o.p2.Y-o.p1.Y) + 3*t*t*(o.p3.Y-o.p2.Y)}
		}
		k := (b - a) / 3
		da, db := der(a), der(b)
		out.p1 = pt{X: out.p0.X + k*da.X, Y: out.p0.Y + k*da.Y}
		out.p2 = pt{X: out.p3.X - k*db.X, Y: out.p3.Y - k*db.Y}
	}
	return out
}

// crossing returns where the segment a, near its end, crosses the segment b,
// near its start: the parameters on both and the point.  Where they cross
// more than once, the crossing is the one nearest the end of a, which is
// the corner.
func crossing(a, b offsetSeg) (float64, float64, pt, bool) {
	const steps = CrossingSteps
	pa := make([]pt, steps+1)
	pb := make([]pt, steps+1)
	for k := range steps + 1 {
		pa[k] = a.at(float64(k) / steps)
		pb[k] = b.at(float64(k) / steps)
	}
	for i := steps - 1; i >= 0; i-- {
		for j := 0; j < steps; j++ {
			if s, u, ok := segCross(pa[i], pa[i+1], pb[j], pb[j+1]); ok {
				sa, sb := (float64(i)+s)/steps, (float64(j)+u)/steps
				q := pt{X: pa[i].X + s*(pa[i+1].X-pa[i].X), Y: pa[i].Y + s*(pa[i+1].Y-pa[i].Y)}
				return sa, sb, q, true
			}
		}
	}
	return 0, 0, pt{}, false
}

// segCross returns where the line from p to q crosses that from r to s, as
// the parameters on both.
func segCross(p, q, r, s pt) (float64, float64, bool) {
	dx1, dy1 := q.X-p.X, q.Y-p.Y
	dx2, dy2 := s.X-r.X, s.Y-r.Y
	den := dx1*dy2 - dy1*dx2
	if math.Abs(den) < 1e-12 {
		return 0, 0, false
	}
	t := ((r.X-p.X)*dy2 - (r.Y-p.Y)*dx2) / den
	u := ((r.X-p.X)*dy1 - (r.Y-p.Y)*dx1) / den
	if t < 0 || t > 1 || u < 0 || u > 1 {
		return 0, 0, false
	}
	return t, u, true
}

// segDirs returns the unit directions of the segment at its ends.
func segDirs(o offsetSeg) (pt, pt) {
	unit := func(a, b pt) pt {
		l := math.Hypot(b.X-a.X, b.Y-a.Y)
		if l == 0 {
			return pt{}
		}
		return pt{X: (b.X - a.X) / l, Y: (b.Y - a.Y) / l}
	}
	if !o.curve {
		t := unit(o.p0, o.p3)
		return t, t
	}
	t0 := unit(o.p0, o.p1)
	if t0 == (pt{}) {
		t0 = unit(o.p0, o.p2)
	}
	if t0 == (pt{}) {
		t0 = unit(o.p0, o.p3)
	}
	t1 := unit(o.p2, o.p3)
	if t1 == (pt{}) {
		t1 = unit(o.p1, o.p3)
	}
	if t1 == (pt{}) {
		t1 = unit(o.p0, o.p3)
	}
	return t0, t1
}

// endCurvatures returns the curvatures of the cubic at its ends, positive
// where it turns to the left, or 0 where a handle has no length.
func endCurvatures(o offsetSeg) (float64, float64) {
	k := func(d1, d2 pt) float64 {
		l := math.Hypot(d1.X, d1.Y)
		if l < 1e-9 {
			return 0
		}
		return (d1.X*d2.Y - d1.Y*d2.X) / (l * l * l)
	}
	sub := func(a, b pt) pt { return pt{X: a.X - b.X, Y: a.Y - b.Y} }
	d10 := pt{X: 3 * (o.p1.X - o.p0.X), Y: 3 * (o.p1.Y - o.p0.Y)}
	d20 := sub(pt{X: 6 * o.p2.X, Y: 6 * o.p2.Y}, pt{X: 12*o.p1.X - 6*o.p0.X, Y: 12*o.p1.Y - 6*o.p0.Y})
	d11 := pt{X: 3 * (o.p3.X - o.p2.X), Y: 3 * (o.p3.Y - o.p2.Y)}
	d21 := sub(pt{X: 6 * o.p3.X, Y: 6 * o.p3.Y}, pt{X: 12*o.p2.X - 6*o.p1.X, Y: 12*o.p2.Y - 6*o.p1.Y})
	return k(d10, d20), k(d11, d21)
}

// letterFit returns the letter path, drawn for a font whose letters are
// fromHeight high, in the cell: scaled to the heights of the monospace by
// height/fromHeight about the baseline, narrowed further where it is wider
// than the ink of the cell, and emboldened so that its strokes are weight
// thick; the result is centred in the cell.  The result keeps the heights
// of the scaled letter: after the move it is made lower again, by as much
// as the move raised its top and lowered its bottom (keptHeights).  The
// move may join eyes curls to the strokes they face, which closes their
// white to a counter (closeSlits).
// Where least is above 0, the move closes nothing: a counter which it
// closes, or a white which it leaves narrower than least, is an error.
func letterFit(path outline.Path, height, fromHeight, weight float64, eyes int, least float64, r Rules) (outline.Path, error) {
	ky := height / fromHeight
	limit := r.Advance - 2*r.MinSide - 1
	x0, y0, x1, y1 := path.BBox()
	y0, y1 = y0*ky, y1*ky
	cx := (x0 + x1) / 2
	at := func(kx float64) outline.Path {
		return mapPath(path, func(q pt) pt { return pt{X: cx + (q.X-cx)*kx, Y: q.Y * ky} })
	}
	kx := math.Min(ky, limit/(x1-x0))
	floor := design.ClearanceFloor(paramsOf(r))
	var out outline.Path
	for range 4 {
		var d, moved float64
		var s outline.Path
		var err error
		// Where edges of the moved outline touch, the union fails: a
		// move a little further or a little less, or a narrowing a
		// little further, makes them cross.
		for j := 0; j < EmboldenNarrowings; j++ {
			if j > 0 {
				kx *= EmboldenNarrowing
			}
			s = at(kx)
			d = math.Max(0, (weight-strokeWeight(s))/2)
			for _, dd := range emboldenNudges {
				moved = math.Max(0, d+dd)
				if out, err = embolden(s, moved, floor); err == nil {
					break
				}
			}
			if err == nil {
				break
			}
		}
		if err == nil {
			// The slits which the move leaves are filled; a pocket is
			// an error.
			if err = pocket(s, out, moved); err == nil && least > 0 {
				err = keptOpen(s, out, least)
			} else if err == nil {
				out, err = closeSlits(s, out, floor, eyes)
			}
		}
		if err != nil {
			return nil, err
		}
		w := inkWidth(out)
		if w <= limit {
			break
		}
		kx *= (limit - 2*d) / (w - 2*d)
	}
	return centred(keptHeights(out, y0, y1).Round(), r), nil
}

// keptHeights returns the path scaled upright and moved up or down so that
// its ink runs from y0 to y1.
func keptHeights(path outline.Path, y0, y1 float64) outline.Path {
	_, b0, _, b1 := path.BBox()
	if b1-b0 <= 0 {
		return path
	}
	k := (y1 - y0) / (b1 - b0)
	return mapPath(path, func(q pt) pt { return pt{X: q.X, Y: y0 + (q.Y-b0)*k} })
}

// Where the union of an emboldened outline fails, the move is nudged by
// emboldenNudges in turn, and the letter narrowed by the factor
// EmboldenNarrowing, up to EmboldenNarrowings times.
const (
	EmboldenNarrowings = 3
	EmboldenNarrowing  = 0.997
)

var emboldenNudges = func() []float64 {
	out := []float64{0}
	for k := 1; k <= 8; k++ {
		out = append(out, -0.5*float64(k), 0.5*float64(k))
	}
	return out
}()

// boldened returns the glyph g of the bold, drawn with strokes as heavy as
// in the regular, with its strokes made heavier by as much as the stems of
// the signs of the bold monospace are than those of the regular, within the
// cell.
func boldened(g Glyph, b design.Params, r Rules) Glyph {
	if !r.Bold || g.Err != nil || len(g.Path) == 0 {
		return g
	}
	if s, ok := r.signs(); ok {
		b = paramsOf(s)
	}
	k := b.Stem / Params(Default()).Stem
	path, err := letterFit(g.Path, 1, 1, strokeWeight(g.Path)*k, 0, 0, r)
	if err != nil {
		g.Err = err
		return g
	}
	g.Path = path
	g.Ink = inkWidth(path)
	return g
}

func init() {
	// The fraction slash and the star operator are drawn as heavy in the
	// regular and the bold.
	drawings["fraction"] = func(b design.Params, r Rules) Glyph { return boldened(Fit("fraction", b, r), b, r) }
	drawings["uni22C6"] = func(b design.Params, r Rules) Glyph {
		return boldened(mathGlyph(&memo{}, "uni22C6", 0x22C6, b, r), b, r)
	}
}

// pocket returns an error where the outline out, the outline s moved
// outwards by d, has a pocket of white which lies nearer the ink of s than
// d.  Where the move closes the white of s, the joins of the moved edges can
// leave such a pocket, which a true move does not leave: its edges lie
// nearer s than d, by more than PocketSlack, along a run which encloses
// PocketLeast or more with the line between its ends, its mouth, and is
// PocketMouth times as long as its mouth or longer.
func pocket(s, out outline.Path, d float64) error {
	near := newPocketEdges(s, d).near
	for _, c := range out {
		pts := densePoints(c.Flatten(), PocketStep)
		n := len(pts)
		isNear := make([]bool, n)
		first := -1
		for i, p := range pts {
			isNear[i] = near(p)
			if !isNear[i] && first < 0 {
				first = i
			}
		}
		if first < 0 {
			continue
		}
		for k := 0; k < n; {
			if !isNear[(first+k)%n] {
				k++
				continue
			}
			var run []outline.Point
			for k < n && isNear[(first+k)%n] {
				run = append(run, pts[(first+k)%n])
				k++
			}
			a, l := 0.0, 0.0
			for i, p := range run {
				q := run[(i+1)%len(run)]
				a += p.X*q.Y - q.X*p.Y
				if i+1 < len(run) {
					l += math.Hypot(q.X-p.X, q.Y-p.Y)
				}
			}
			p, q := run[0], run[len(run)-1]
			if math.Abs(a)/2 >= PocketLeast && math.Hypot(q.X-p.X, q.Y-p.Y) < l/PocketMouth {
				return fmt.Errorf("mono: the move leaves a pocket of white at (%.0f, %.0f)", run[len(run)/2].X, run[len(run)/2].Y)
			}
		}
	}
	return nil
}

// pocketEdges holds the edges of the flattened contours of an outline for
// near: by the rows of height cell whose heights they span, and by the cells
// of the grid of that side within d of which they come.
type pocketEdges struct {
	a, b    []outline.Point
	d, cell float64
	x0, y0  float64 // the lower left corner of the grid
	nx, ny  int
	rows    [][]int32
	cells   [][]int32
}

// newPocketEdges returns the edges of the outline s for the move d.
func newPocketEdges(s outline.Path, d float64) *pocketEdges {
	e := &pocketEdges{d: d, cell: math.Max(d, pocketCell)}
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := math.Inf(-1), math.Inf(-1)
	for _, c := range s {
		poly := c.Flatten()
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			e.a, e.b = append(e.a, a), append(e.b, b)
			x0, x1 = math.Min(x0, math.Min(a.X, b.X)), math.Max(x1, math.Max(a.X, b.X))
			y0, y1 = math.Min(y0, math.Min(a.Y, b.Y)), math.Max(y1, math.Max(a.Y, b.Y))
		}
	}
	if len(e.a) == 0 {
		return e
	}
	e.x0, e.y0 = x0-d-e.cell, y0-d-e.cell
	e.nx = int((x1+d+e.cell-e.x0)/e.cell) + 1
	e.ny = int((y1+d+e.cell-e.y0)/e.cell) + 1
	e.rows = make([][]int32, e.ny)
	e.cells = make([][]int32, e.nx*e.ny)
	for k := range e.a {
		a, b := e.a[k], e.b[k]
		r0, r1 := e.row(math.Min(a.Y, b.Y)), e.row(math.Max(a.Y, b.Y))
		for r := r0; r <= r1; r++ {
			e.rows[r] = append(e.rows[r], int32(k))
		}
		c0, c1 := e.col(math.Min(a.X, b.X)-d), e.col(math.Max(a.X, b.X)+d)
		r0, r1 = e.row(math.Min(a.Y, b.Y)-d), e.row(math.Max(a.Y, b.Y)+d)
		for r := r0; r <= r1; r++ {
			for c := c0; c <= c1; c++ {
				e.cells[r*e.nx+c] = append(e.cells[r*e.nx+c], int32(k))
			}
		}
	}
	return e
}

// pocketCell is the least side of the cells of pocketEdges.
const pocketCell = 8.0

func (e *pocketEdges) row(y float64) int {
	return min(max(int(math.Floor((y-e.y0)/e.cell)), 0), e.ny-1)
}

func (e *pocketEdges) col(x float64) int {
	return min(max(int(math.Floor((x-e.x0)/e.cell)), 0), e.nx-1)
}

// near says whether the point p lies inside the contours or nearer an edge
// than d less PocketSlack.  Only the edges which span the height of p can
// cross the ray from p to the right, and only those which come within d of
// the cell of p can lie nearer it than d.
func (e *pocketEdges) near(p outline.Point) bool {
	if len(e.a) == 0 {
		return false
	}
	if c, r := int(math.Floor((p.X-e.x0)/e.cell)), int(math.Floor((p.Y-e.y0)/e.cell)); c >= 0 && c < e.nx && r >= 0 && r < e.ny {
		for _, k := range e.cells[r*e.nx+c] {
			if segDist(p, e.a[k], e.b[k]) < e.d-PocketSlack {
				return true
			}
		}
	}
	in := false
	if r := int(math.Floor((p.Y - e.y0) / e.cell)); r >= 0 && r < e.ny {
		for _, k := range e.rows[r] {
			a, b := e.a[k], e.b[k]
			if (a.Y > p.Y) != (b.Y > p.Y) && p.X < a.X+(p.Y-a.Y)*(b.X-a.X)/(b.Y-a.Y) {
				in = !in
			}
		}
	}
	return in
}

// PocketSlack is how much nearer the moved outline than the move its edges
// may lie before they are the edges of a pocket; PocketStep is the distance
// of the points at which they are measured; PocketLeast is the least area
// of a pocket.
const (
	PocketSlack = 1.5
	PocketStep  = 2.0
	PocketLeast = 4.0
	PocketMouth = 3.0
)

// segDist returns the distance of the point p from the line from a to b.
func segDist(p, a, b outline.Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l))
	}
	return math.Hypot(p.X-a.X-t*dx, p.Y-a.Y-t*dy)
}

// densePoints returns points of the closed polygon pts, about step apart.
func densePoints(pts []outline.Point, step float64) []outline.Point {
	var out []outline.Point
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		m := max(1, int(math.Ceil(math.Hypot(b.X-a.X, b.Y-a.Y)/step)))
		for j := 0; j < m; j++ {
			t := float64(j) / float64(m)
			p := outline.Point{X: a.X + t*(b.X-a.X), Y: a.Y + t*(b.Y-a.Y)}
			if k := len(out); k > 0 && math.Hypot(p.X-out[k-1].X, p.Y-out[k-1].Y) < step/2 {
				continue
			}
			out = append(out, p)
		}
	}
	return out
}
