// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"slices"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// oblique returns the outline of the glyph g slanted by the tangent r.Slant
// about half the x-height, so that a letter keeps its place in the cell.
// The dots stay round: a contour which stands alone, outside every other,
// and is about as wide as high and no larger than DotRound times the dot,
// is moved to where the slant takes its centre, unslanted.  The round signs
// and the mathematical signs (uprightSign) stay upright as a whole, moved to
// where the slant takes the middle of their ink, and the rings of the
// circled letters and of the ring accent stay round.  The slant moves the
// extremes of the curves off their nodes: the curves are split there
// (withExtremes).
func oblique(g Glyph, b design.Params, r Rules) outline.Path {
	k, y0 := r.Slant, b.XHeight/2
	slide := func(c outline.Contour) outline.Contour {
		_, lo, _, hi := outline.Path{c}.BBox()
		return moveXY(outline.Path{c}, math.Round(k*((lo+hi)/2-y0)), 0)[0]
	}
	if roundSigns[g.Name] || uprightSign(g.Rune) {
		_, lo, _, hi := g.Path.BBox()
		return moveXY(g.Path, math.Round(k*((lo+hi)/2-y0)), 0).Round()
	}
	shear := func(q outline.Point) outline.Point { return outline.Point{X: q.X + k*(q.Y-y0), Y: q.Y} }
	out := make(outline.Path, len(g.Path))
	// The accent is moved as one, its counter with its ring.
	accent := func(c outline.Contour) bool {
		_, bottom, _, _ := outline.Path{c}.BBox()
		if g.Name == "uni2103" {
			return bottom >= b.XHeight/2
		}
		return ringMarks[g.Name] && bottom >= b.XHeight
	}
	alo, ahi := math.Inf(1), math.Inf(-1)
	for _, c := range g.Path {
		if accent(c) {
			_, lo, _, hi := outline.Path{c}.BBox()
			alo, ahi = math.Min(alo, lo), math.Max(ahi, hi)
		}
	}
	for i, c := range g.Path {
		switch {
		case accent(c):
			out[i] = moveXY(outline.Path{c}, math.Round(k*((alo+ahi)/2-y0)), 0)[0]
			continue
		case isDot(g.Path, i, b) || (ringSigns[g.Name] && isRing(c, RingLeast)):
			out[i] = slide(c)
			continue
		}
		out[i] = mapPath(outline.Path{c}, shear)[0]
	}
	return withExtremes(out).Round()
}

// ExtremeNear is the distance within which a node stands for an extreme of
// a curve: withExtremes splits no curve nearer its ends.
const ExtremeNear = 2.0

// withExtremes returns the path with each curve split where it is
// leftmost, rightmost, highest or lowest between its ends, so that every
// extreme of the outline is a node.
func withExtremes(path outline.Path) outline.Path {
	out := make(outline.Path, len(path))
	for i, c := range path {
		d := outline.Contour{Start: c.Start}
		p0 := c.Start
		for _, s := range c.Segs {
			if !s.IsCurve {
				d.Segs = append(d.Segs, s)
				p0 = s.P3
				continue
			}
			q := [4]pt{p0, s.P1, s.P2, s.P3}
			ts := append(outline.CubicExtrema(q[0].X, q[1].X, q[2].X, q[3].X),
				outline.CubicExtrema(q[0].Y, q[1].Y, q[2].Y, q[3].Y)...)
			slices.Sort(ts)
			last, done := p0, 0.0
			for _, t := range ts {
				at := cubicAt(q, t)
				if near(at, last) || near(at, s.P3) {
					continue
				}
				// Split the rest, from done to 1, at t.
				var l [4]pt
				l, q = splitCubic(q, (t-done)/(1-done))
				d.Segs = append(d.Segs, outline.Segment{IsCurve: true, P1: l[1], P2: l[2], P3: l[3]})
				last, done = l[3], t
			}
			d.Segs = append(d.Segs, outline.Segment{IsCurve: true, P1: q[1], P2: q[2], P3: q[3]})
			p0 = s.P3
		}
		out[i] = d
	}
	return out
}

func near(a, b pt) bool { return math.Hypot(a.X-b.X, a.Y-b.Y) <= ExtremeNear }

// cubicAt returns the point of the cubic q at t.
func cubicAt(q [4]pt, t float64) pt {
	l, _ := splitCubic(q, t)
	return l[3]
}

// splitCubic splits the cubic q at t (de Casteljau).
func splitCubic(q [4]pt, t float64) (l, r [4]pt) {
	lerp := func(a, b pt) pt { return pt{X: a.X + t*(b.X-a.X), Y: a.Y + t*(b.Y-a.Y)} }
	a, b, c := lerp(q[0], q[1]), lerp(q[1], q[2]), lerp(q[2], q[3])
	d, e := lerp(a, b), lerp(b, c)
	f := lerp(d, e)
	return [4]pt{q[0], a, d, f}, [4]pt{f, e, c, q[3]}
}

// roundSigns names the signs beyond those of uprightSign which the slant
// moves but does not shear: the degree, the bullets, the star and the rings
// of the marriage and the divorce.
var roundSigns = map[string]bool{
	"degree": true, "bullet": true, "openbullet": true,
	"born": true, "uni26AD": true, "uni26AE": true,
}

// The rule of the slant: what is mathematics stands upright, what is text
// leans.  A mathematical sign stands: an operator, an arrow, a geometric
// shape, a delimiter of mathematics (the angle brackets, the floors and
// ceilings, the white and the other fancy brackets) and a double-struck
// letter; the letters, the figures and the punctuation, the ASCII brackets
// and bars among them, lean.  The ranges are in uprightBlocks.
var uprightBlocks = [][2]rune{
	// The mathematical operators and the supplemental operators, the
	// miscellaneous mathematical symbols A and B.
	{0x2200, 0x22FF}, {0x2A00, 0x2AFF}, {0x27C0, 0x27EF}, {0x2980, 0x29FF},
	// The arrows, the supplemental arrows A, B and C.
	{0x2190, 0x21FF}, {0x27F0, 0x27FF}, {0x2900, 0x297F}, {0x1F800, 0x1F8FF},
	// The geometric shapes.
	{0x25A0, 0x25FF},
	// The delimiters: the floors and the ceilings, the square brackets
	// with a quill.
	{0x2308, 0x230B}, {0x2045, 0x2046},
	// The double-struck letters of the letterlike symbols, and those of
	// the mathematical alphanumeric symbols with their figures.
	{0x2102, 0x2102}, {0x210D, 0x210D}, {0x2115, 0x2115}, {0x2119, 0x211A}, {0x211D, 0x211D},
	{0x2124, 0x2124}, {0x213C, 0x2140}, {0x2145, 0x2149},
	{0x1D538, 0x1D56B}, {0x1D7D8, 0x1D7E1},
}

// uprightSign says whether the oblique keeps the sign c upright: a sign of
// uprightBlocks, or one of + < = > ± × ÷ ¬.
func uprightSign(c rune) bool {
	switch c {
	case '+', '<', '=', '>', '±', '×', '÷', '¬':
		return true
	}
	for _, b := range uprightBlocks {
		if c >= b[0] && c <= b[1] {
			return true
		}
	}
	return false
}

// ringSigns names the signs of letters in or beside a ring: the ring stays
// round, moved by the slant, and the letters are sloped.
var ringSigns = map[string]bool{"copyright": true, "registered": true, "uni2117": true, "u1F12F": true}

// ringMarks names the ring accent, the letters which carry it and the ring of
// ℃: whatever stands above the x-height stays round.
var ringMarks = map[string]bool{
	"ring": true, "uni030A": true, "ring.case": true, "uni030A.case": true,
	"uni2103": true, "Aring": true, "aring": true, "Uring": true, "uring": true,
}

// isRing says whether the contour c is as wide as high, within RingSlack,
// and at least minW wide: the ring of a circled sign.
func isRing(c outline.Contour, minW float64) bool {
	x0, y0, x1, y1 := outline.Path{c}.BBox()
	return x1-x0 >= minW && math.Abs((x1-x0)-(y1-y0)) <= RingSlack
}

// The ring of a circled sign is at least RingLeast wide, and its width and
// its height differ by RingSlack at most.
const (
	RingLeast = 100.0
	RingSlack = 2.0
)

// DotRound is the largest size of a dot kept round by the slant, over the
// dot of i, and DotAspect the most by which its width and height differ,
// as a factor.
const (
	DotRound  = 1.5
	DotAspect = 1.25
)

// isDot says whether the contour i of path is a dot.
func isDot(path outline.Path, i int, b design.Params) bool {
	x0, y0, x1, y1 := outline.Path{path[i]}.BBox()
	w, h := x1-x0, y1-y0
	if w == 0 || h == 0 || w > DotRound*b.DotDiameter || h > DotRound*b.DotDiameter {
		return false
	}
	if q := w / h; q < 1/DotAspect || q > DotAspect {
		return false
	}
	for j, c := range path {
		if j == i {
			continue
		}
		a0, b0, a1, b1 := outline.Path{c}.BBox()
		if a0 <= x0 && b0 <= y0 && a1 >= x1 && b1 >= y1 {
			return false
		}
		if a0 < x1 && a1 > x0 && b0 < y1 && b1 > y0 {
			// Dots which touch one another are dots still.
			if q := (a1 - a0) / (b1 - b0); b1 > b0 && q >= 1/DotAspect && q <= DotAspect && a1-a0 <= DotRound*b.DotDiameter && b1-b0 <= DotRound*b.DotDiameter {
				continue
			}
			return false
		}
	}
	return true
}
