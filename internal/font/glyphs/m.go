// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// m draws the lowercase letter m as one counter-clockwise contour: three stems
// and two arches of n.  The first stem has the head serif and both feet, the
// last one both feet, the middle one the two inner feet; the inner feet are
// those of n, SerifJutInner long, and leave the clear gap MFootGap between the
// tips of neighbouring ones.  Both counters are MCounter wide and the arches use
// the arch of n between the stems they join (archBetween): its handles are
// fractions of the distance to the peak.
//
// The contour is that of n with the middle stem added.  It runs
//
//	the left stem up to the join of the first arch (stemUp)
//	the underside of the first arch to the middle stem (archUnder)
//	the middle stem down its left-hand edge and along its left foot (stemDown),
//	  and up its right-hand foot and edge to the join of the second arch (stemUp)
//	the underside of the second arch to the right stem (archUnder)
//	the right stem down and up again, as in n, to the shoulder of its outer edge
//	the outer edge of the second arch to the notch on the middle stem
//	  (archOuter), and from there the outer edge of the first arch to the notch on
//	  the left stem (archOuter)
//	the top and the left-hand edge of the left stem (stemCap, stemDown)
//
// The two outer edges meet at the notch on the right-hand edge of the middle
// stem.  The outer edge of the second arch ends there at the angle at which it
// leaves the stem, and the first arch starts there, as the right stem of n
// starts at its shoulder, vertically: the first arch leaves the middle stem at
// the height of the notch (ArchNotch) and not at ShoulderStart.  The two edges
// meet at the angle of the notch of n.
//
// If MArchWidth is positive, each arch is instead the arch of n drawn for a
// counter MArchWidth wide and compressed in x to fit the counter of m
// (narrowArch).
func m(p design.Params) (outline.Path, float64) {
	first := stemSpec{
		Left: p.SideStemLeft, Width: p.Stem, Top: p.XHeight,
		FootLeft: p.SerifJut, FootRight: p.SerifJutInner,
		HeadJut: p.SerifJut, HeadDrop: p.HeadSerifDrop,
	}
	middle := stemSpec{
		Left: first.right() + p.MCounter, Width: p.Stem, Top: p.XHeight,
		FootLeft: p.SerifJutInner, FootRight: p.SerifJutInner,
	}
	last := stemSpec{
		Left: middle.right() + p.MCounter, Width: p.Stem, Top: p.XHeight,
		FootLeft: p.SerifJutInner, FootRight: p.SerifJut,
	}
	archL := archBetween(p, first, middle)
	archL.Shoulder = archL.Notch // the first arch ends at the notch of the second
	archL.AtNotch = true
	archR := archBetween(p, middle, last)
	underL, outerL := archUnder(nArchShape, archL), archOuter(nArchShape, archL)
	underR, outerR := archUnder(nArchShape, archR), archOuter(nArchShape, archR)
	if p.MArchWidth > 0 {
		underL, outerL = narrowArch(p, first, middle, true)
		underR, outerR = narrowArch(p, middle, last, false)
	}

	var path outline.Path
	path.MoveTo(first.start())
	stemUp(&path, p, first, archL.Join)
	underL.appendTo(&path)
	stemDown(&path, p, middle)
	stemUp(&path, p, middle, archR.Join)
	underR.appendTo(&path)
	stemDown(&path, p, last)
	stemUp(&path, p, last, archR.Shoulder)
	outerR.appendTo(&path)
	outerL.appendTo(&path)
	stemCap(&path, p, first)
	stemDown(&path, p, first)
	return path, design.MAdvance(p)
}

// narrowArch returns the underside and the outer edge of an arch of m between
// the stems left and right, made from the arch of n of a wider counter.  The
// arch of n is drawn from left to a stem whose left-hand edge lies MArchWidth
// to the right of left and whose width is that of right times
// MArchWidth/MCounter.  Both edges are then compressed in x towards the
// right-hand edge of left by the factor MCounter/MArchWidth, which takes that
// stem onto right: the underside ends on the left-hand edge of right, the
// outer edge on its right-hand edge.  The map is affine in x, so the edges
// stay smooth, and heights and vertical tangents are kept.  If atNotch is set,
// the outer edge ends at the height of the notch in one round curve
// (archSpec.AtNotch).  The outer edge leaves the stem at the notch at the angle
// of the arch before the compression: the handle there is turned back to that
// angle, so that the notch keeps its opening.
func narrowArch(p design.Params, left, right stemSpec, atNotch bool) (under, outer chain) {
	x1 := left.right()
	k := p.MCounter / p.MArchWidth
	wide := right
	wide.Left = x1 + p.MArchWidth
	wide.Width = right.Width / k
	a := archBetween(p, left, wide)
	if atNotch {
		a.Shoulder = a.Notch
		a.AtNotch = true
	}
	squeeze := func(q outline.Point) outline.Point {
		return outline.Point{X: x1 + (q.X-x1)*k, Y: q.Y}
	}
	under = archUnder(nArchShape, a).mapPoints(squeeze)
	outer = archOuter(nArchShape, a).mapPoints(squeeze)
	// The outer edge leaves the stem at the notch along the last handle of
	// the chain; the handle keeps its length and the angle it has before the
	// compression.
	leave := &outer[len(outer)-1]
	dx, dy := leave.P2.X-leave.P3.X, leave.P2.Y-leave.P3.Y
	h, th := math.Hypot(dx, dy), math.Atan2(dy, dx/k)
	leave.P2 = outline.Point{X: leave.P3.X + h*math.Cos(th), Y: leave.P3.Y + h*math.Sin(th)}
	return under, outer
}
