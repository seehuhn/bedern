// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// The letter a.
//
// The a is the two-storey form: a stem on the right, a bowl on its left in the
// lower half, and above the bowl a thin arc which leaves the stem, runs over to
// the left and curls down into the ball terminal (ball.go).  It is one outer
// contour and one counter, that of the bowl.  The outer contour runs
// counter-clockwise from the lower notch of the bowl on the left-hand edge of the
// stem:
//
//	the tail on the right (aTailChain), up the right-hand edge of the stem,
//	straight as far as aOuterDrop below ShoulderStart
//	the arc (aArcChain): the outer edge from the stem, which it leaves vertically,
//	over the crest at the top of the o to the section of the terminal, the
//	terminal, the mirror image of that of r, and the underside back to the
//	left-hand edge of the stem, which it meets vertically aInnerRaise above
//	ShoulderStartInner
//	down the left-hand edge of the stem to the upper notch of the bowl
//	the outer edge of the bowl (bowlOuter), to the lower notch, where the contour
//	closes on its start
//
// and the counter is the counter of the bowl (bowlCounter), bounded by the
// left-hand edge of the stem between the joins.
//
// The arc.  From the crest to the stem both edges are shoulder splines
// (arch.go), as those of the shoulder of n are, which leave the stem vertically
// and with zero curvature, the outer edge aOuterDrop below ShoulderStart and
// the underside aInnerRaise above ShoulderStartInner (below it, since
// aInnerRaise is negative).  The shoulder has its own shape (aShoulderLow,
// aShoulderHigh, aShoulderHandle): the top is a round arch, and the curvature
// of the outer edge grows steadily from the crest to the turn into the stem.
// From the crest to the section of the terminal each edge is one cubic curve which takes the curvature of the
// spline at the crest and that of the stalk at the section.  The stroke keeps
// the thickness of the stalk, BallStalk, over the top and thickens into the stem
// as the shoulder of n does (aArcChain).  The terminal is turned by aBallAngle
// and placed so that its leftmost ink lies AArcReach inside the free extreme of
// the bowl and its centre aBallDrop below the crest, which lies aRise above the top of
// the o; the underside peaks aRise lower below the crest, so that the stroke
// thickens steadily from the stalk to the stem.
//
// The bowl is an oval ABowl.Width wide.  Its free side has the thin part at the
// bottom and the overshoot of the o, and the thickest part ABowl.Thick at
// ABowl.ThickPos of the height.  Its top is at the stem: both edges of the
// upper stroke leave the stem horizontally, the outer edge at the upper edge of
// the bar of e and the counter at its underside (eBar), so that the stroke is
// EBarThick thick there, and each is one quarter of a super-ellipse with the
// squareness aUpperSuperness from the stem down to the free extreme.  The lower
// stroke is one curve on each edge from the extreme at the bottom, aLowerRun
// of the width from the stem, up into the stem (aBowlOuter, aBowlCounter): it bends one way
// only and goes on from the free side at the extreme with its curvature; the
// free side below the free extreme has the squareness aSuperness.  The two
// halves of each edge meet at the free extreme with the same curvature,
// aFreeMeet of the way from that of the upper half to that of the lower.
//
// The left side space is that of the bowl: ASideLeft is measured to the free
// extreme of the bowl, and the ball stands AArcReach further in.  The right
// side is the end of the tail, with the space ATailSideRight.
//
// The tail.  The stem has no foot serif: the contour starts at the lower
// notch of the bowl, runs down the left-hand edge of the stem, which is the
// outer edge of the curve of the tail and leaves the notch vertically, round
// the low point (OvershootLower below the baseline) and up to the tip of the
// tail, and back along the upper edge and the inner curve to the right-hand
// edge of the stem, which it meets 75 above the baseline.  It is the foot of
// t (footChain) with the values ATailReach, ATailTipHeight and ATailTipThick
// and the constants of aTailShape, and its low point lies 42 beyond the stem
// (sideTailA).

// aBowlUpper is the shape of the connection of the bowl of a with its stem.  The
// lower half takes its curves for the free side and for the directions at the
// stem from the bowl drawn with it, and replaces the connection by one curve on
// each edge.
var aBowlUpper = bowlShape{
	OuterStemHandle:    1.0,
	OuterExtremeHandle: 1.0,
	InnerStemHandle:    1.0,
	InnerExtremeHandle: 1.0,
	Parabolic:          true,
}

// aBowlOuter returns the outer edge of the bowl of a, from the upper notch to
// the lower notch: the upper half, one quarter of the outer super-ellipse of
// aUpperHalf from its extreme at the top, the notch, to the free extreme, and
// the lower half (see bowlOuter) with one curve from
// the extreme at the bottom, which it leaves with the curvature of the free side
// there, to the lower notch, which it reaches at the angle at which the stroke
// meets the stem (leaveAngle): the fairest such curve (fairStart).  The two
// quarters of the free side meet with the curvature aFreeMeet (g2OrKeep).
func aBowlOuter(b bowlSpec) chain {
	upShape, _ := aUpperHalf(b).outerShapes()
	top := upShape.cubic(1, true) // from the stem to the free extreme
	low := bowlOuter(aBowlUpper, aLowerHalf(b))
	free := low[2].cubic
	bottom := low[3].cubic
	c, err := fairStart(bottom.P0, outline.Point{X: 1}, free.curvature(1), bottom.P3, bottom.tangent(1))
	if err != nil {
		panic(fmt.Sprintf("glyphs: glyph a: the bottom of the bowl does not reach the lower notch: %v; glyphs.Check reports such parameters", err))
	}
	k := top.curvature(1) + aFreeMeet*(low[2].curvature(0)-top.curvature(1))
	upper, lower := g2OrKeep(top, top.curvature(0), k), g2OrKeep(low[2].cubic, k, low[2].curvature(1))
	return chain{curveSeg(upper), curveSeg(lower), curveSeg(c)}
}

// g2OrKeep returns the curve c redrawn with the curvatures k0 at its start and
// k3 at its end, with its points and directions (g2Cubic), or c where there is
// no such curve.
func g2OrKeep(c cubic, k0, k3 float64) cubic {
	if r, err := g2Cubic(c.P0, c.tangent(0), k0, c.P3, c.tangent(1), k3); err == nil {
		return r
	}
	return c
}

// aBowlCounter returns the counter of the bowl of a, see bowlCounter: the upper
// half one quarter of the inner super-ellipse of aUpperHalf from the free
// extreme to its extreme at the top, the upper join, and below one curve from
// the lower join,
// which it leaves aJoinTurn more steeply than the outer edge meets the stem, to
// the extreme at the bottom, which it reaches with the curvature of the free
// side there: of the curvatures at the join, the one whose curve changes its
// curvature least abruptly (curvatureRate).  The two quarters of the free side
// meet with the curvature aFreeMeet.
func aBowlCounter(b bowlSpec) chain {
	upShape, _ := aUpperHalf(b).innerShapes()
	up := upShape.cubic(2, false) // from the free extreme to the stem
	low := bowlCounter(aBowlUpper, aLowerHalf(b))
	bottom, free := low[1].cubic, low[2].cubic
	k3 := free.curvature(0)
	tj := bottom.tangent(0)
	a := math.Atan2(tj.Y, tj.X) + aJoinTurn*math.Pi/180
	dir := outline.Point{X: math.Cos(a), Y: math.Sin(a)}
	c, best := cubic{}, math.Inf(1)
	for i := 1; i <= 100; i++ {
		cv, err := g2Cubic(bottom.P0, dir, k3*float64(i)/100, bottom.P3, outline.Point{X: -1}, k3)
		if err != nil || !oneWay(cv, -1) {
			continue
		}
		if e := curvatureRate(cv); e < best {
			c, best = cv, e
		}
	}
	if math.IsInf(best, 1) {
		panic("glyphs: glyph a: the bottom of the counter does not reach the lower join; glyphs.Check reports such parameters")
	}
	k := up.curvature(0) + aFreeMeet*(low[2].curvature(1)-up.curvature(0))
	free, top := g2OrKeep(low[2].cubic, low[2].curvature(0), k), g2OrKeep(up, k, up.curvature(1))
	return chain{low[0], curveSeg(c), curveSeg(free), curveSeg(top)}
}

// aLowerHalf returns the bowl from which the lower half of the bowl of a is
// drawn: the bowl with its extreme at the bottom aLowerRun of its width from
// the stem.  The
// upper half has its extreme at the top at the stem.  The two halves meet at
// the free extreme, where both are vertical.
func aLowerHalf(b bowlSpec) bowlSpec {
	b.Half = (b.X - b.Left) * (1 - aLowerRun)
	return b
}

// aUpperHalf returns the bowl from which the upper half of the bowl of a is
// drawn: the bowl with the squareness aUpperSuperness on both edges.  Its
// extreme at the top is at the stem (aBowl).
func aUpperHalf(b bowlSpec) bowlSpec {
	b.SupernessOuter, b.SupernessInner = aUpperSuperness, aUpperSuperness
	return b
}

// aUpperSuperness is the squareness of the upper half of the bowl of a.
const aUpperSuperness = 0.72

// aFreeMeet is where the curvature at which the two halves of each edge of the
// bowl of a meet at the free extreme lies between the curvatures of the
// upper and of the lower half there, as a fraction of the way from the upper.
const aFreeMeet = 0.4

// aJoinTurn is the angle in degrees by which the counter of a leaves the
// stem at the lower join more steeply than the outer edge leaves the notch.
const aJoinTurn = 8.0

// aLowerRun is the distance from the extreme of the bowl of a at the bottom to
// the stem, as a fraction of the width of the bowl.
const aLowerRun = 0.385

// aTailShape is the shape of the tail of a, the foot of t with its constants
// (tFoot) except for these: the outer edge starts at the lower notch of the
// bowl, a corner, the inner guide meets the right-hand edge of the stem 65
// above the baseline, the low point lies 42 beyond the stem and the inner low
// point 12 to the left of it, the radii are 25 at the low point, 20 at the
// inner low point and 15 at the highest point of the tip.
func aTailShape(p design.Params, bowl bowlSpec) tFootShape {
	sh := tFoot
	sh.OuterStart = bowl.NotchLower
	sh.InnerTop = 65
	sh.LowRight = 42
	sh.LowRadius = 25
	sh.InnerShift = 12
	sh.InnerRadius = 20
	sh.OuterCorner = true
	sh.TopRadius = 15
	if k := p.ATailScale; k > 0 {
		sh.TipRound *= k
		sh.RightRadius *= k
		sh.TopRadius *= k
		sh.LowRadius *= k
	}
	return sh
}

// aTailChain returns the tail of a, see footChain: it starts at the lower
// notch of the bowl on the left-hand edge of the stem and ends on the
// right-hand edge.  The left-hand edge of the stem is not straight below the
// notch: it is the outer edge of the curve of the tail, which leaves the notch
// vertically.
func aTailChain(p design.Params, bowl bowlSpec, stem stemSpec) chain {
	return footChain(p, stem.Left, stem.right(), p.ATailReach, p.ATailTipHeight, p.ATailTipThick, aTailShape(p, bowl))
}

// aBowl returns the bowl of a.  Its free side has the thin part, the overshoot
// at the bottom and the squareness of the o, and the thickest part below the
// middle.  Its top is at the stem: the outer edge meets the stem at the upper
// edge of the bar of e and the counter at its underside (eBar), and the
// extreme at the top lies at the stem.
func aBowl(p design.Params) bowlSpec {
	b := bowlFrom(p, p.ABowl, design.AStemLeft(p), p.ASideLeft)
	b.JoinUpper, b.NotchUpper = eBar(p)
	b.Top, b.ThinTop = b.NotchUpper, b.NotchUpper-b.JoinUpper
	b.Half = b.X - b.Left
	b.SupernessOuter, b.SupernessInner = aSuperness, aSuperness
	return b
}

// aSuperness is the squareness of both edges of the lower half of the bowl of a.
const aSuperness = 0.70

// aArcChain returns the arc of a with the ball terminal tb.  From the crest
// to the stem it is a shoulder as that of n, with the height and the width of
// a: the outer edge is a shoulder spline (shoulderSpline) from the right-hand edge of
// the stem, which it leaves aOuterDrop below ShoulderStart, to the crest, and
// the underside is one from the left-hand edge of the stem, which it meets
// aInnerRaise above ShoulderStartInner, to its own highest point, BallStalk
// below the crest.  The corners of their control polygons lie at aShoulderHigh;
// the handle of the outer edge at the crest is aShoulderHandle of the width of
// the shoulder, and that of the underside is the fraction which that of n is
// (nUnderShoulderHandle).  Left of
// the crest each edge is one cubic curve between its highest point, where it
// runs horizontally with the curvature of the spline, and the section of the
// ball, where it takes the direction and the curvature of the stalk (g2Cubic).
// The crest lies at aCrestX or, where no such curve joins it to the ball, as
// little to the left of it as allows one (aCrestSearch); where none does, the
// curvature at the crest is the greatest for which there is one; and where
// that fails as well, the crest lies as little to the right of aCrestX as
// allows one (aCrestAt).
func aArcChain(p design.Params, tb placedBall) chain {
	c, ok := aArcFor(p, tb)
	if !ok {
		panic("glyphs: glyph a: no edge joins the crest to the ball")
	}
	return c
}

// aArcFor returns the arc of a with the ball terminal tb and its crest at
// aCrestAt, and whether there is one.
func aArcFor(p design.Params, tb placedBall) (chain, bool) {
	x, bend := aCrestAt(p, tb)
	return aArc(p, tb, x, bend)
}

// aCrestAt returns the abscissa of the crest of a with the ball terminal tb,
// and whether the curvature at the top of the splines must be lowered, see
// aArcChain: that of aCrestNear or, where it finds none, the crest as little
// to the right of aCrestX as allows an arc, first without and then with the
// curvature lowered.
func aCrestAt(p design.Params, tb placedBall) (float64, bool) {
	if x, bend, ok := aCrestNear(p, tb); ok {
		return x, bend
	}
	x0 := aCrestX(p)
	for _, bend := range []bool{false, true} {
		for dx := 1.0; dx <= aCrestSearch; dx++ {
			if _, ok := aArc(p, tb, x0+dx, bend); ok {
				return x0 + dx, bend
			}
		}
	}
	return x0, true
}

// aCrestNear returns the abscissa of the crest of a with the ball terminal
// tb at aCrestX or as little to the left of it as allows an arc, or, where
// none does, at aCrestX with the curvature at the top of the splines lowered;
// whether the curvature is lowered; and whether there is such an arc.
func aCrestNear(p design.Params, tb placedBall) (float64, bool, bool) {
	return aCrestNearR(p, aRise(p), tb)
}

// aCrestNearR is aCrestNear with the crest rise r.
func aCrestNearR(p design.Params, r float64, tb placedBall) (float64, bool, bool) {
	x0 := aCrestX(p)
	for dx := 0.0; dx <= aCrestSearch; dx++ {
		if _, ok := aArcR(p, r, tb, x0-dx, false); ok {
			return aCrestFair(p, r, tb, x0-dx), false, true
		}
	}
	_, ok := aArcR(p, r, tb, x0, true)
	return x0, true, ok
}

// aCrestFair returns the abscissa of the crest next to the right-most one for which
// there is an arc, x: the right-most one below it for which the bending of the
// arc (bending) is within aCrestBending of the least in the stretch of aCrestSearch
// units below x.  Where the crest is as far right as an arc allows, the curve
// from the crest to the ball has a handle of almost nothing at the ball and its
// curvature jumps there.
func aCrestFair(p design.Params, r float64, tb placedBall, x float64) float64 {
	type try struct{ x, e float64 }
	var ts []try
	least := math.Inf(1)
	for dx := 0.0; dx <= aCrestSearch; dx++ {
		c, ok := aArcR(p, r, tb, x-dx, false)
		if !ok {
			break
		}
		e := 0.0
		for _, pc := range c {
			e += bending(pc.cubic)
		}
		ts = append(ts, try{x - dx, e})
		least = math.Min(least, e)
	}
	for _, t := range ts {
		if t.e <= aCrestBending*least {
			return t.x
		}
	}
	return x
}

// aCrestBending is the factor, over the least bending in the range of crests which
// have an arc, which the arc at the crest of a may have.
const aCrestBending = 1.1

// aCrestSearch is how far, in units, the crest of a may move to either side
// of aCrestX.
const aCrestSearch = 80.0

// aArc returns the arc of a with its crest at the abscissa x, see aArcChain,
// and whether the edges of the stalk join the splines with their curvatures.
// If bend is set, a curvature at the top of a spline which no edge of the
// stalk can take is lowered until one can.
func aArc(p design.Params, tb placedBall, x float64, bend bool) (chain, bool) {
	return aArcR(p, aRise(p), tb, x, bend)
}

// aArcR is aArc with the crest rise r.
func aArcR(p design.Params, r float64, tb placedBall, x float64, bend bool) (chain, bool) {
	left := design.AStemLeft(p)
	right := left + p.Stem
	pt := func(x, y float64) outline.Point { return outline.Point{X: x, Y: y} }
	crest := pt(x, p.XHeight+p.OvershootLower+r)
	inner := aUnderPeak(p, crest, r)
	so := pt(right, p.ShoulderStart-aOuterDrop)
	si := pt(left, aUnderJoin(p))
	ko := shoulderK(so, crest, aShoulderHandle*(so.X-crest.X), aShoulderHigh)
	ki := shoulderK(si, inner, nUnderShoulderHandle(p)*(si.X-inner.X), aShoulderHigh)
	outer, ko, ok1 := aStalkEdge(ko, bend, func(k float64) (chain, error) {
		return aEdge(crest, pt(-1, 0), k, tb.In.At, tb.In.Dir, tb.In.Kappa)
	})
	if !ok1 {
		return nil, false
	}
	under, ki, ok2 := aStalkEdge(ki, bend, func(k float64) (chain, error) {
		return aEdge(tb.Out.At, tb.Out.Dir, tb.Out.Kappa, inner, pt(1, 0), -k)
	})
	if !ok1 || !ok2 {
		return nil, false
	}
	outerShoulder := shoulderSpline(so, crest, shoulderHandle(so, crest, ko, aShoulderHigh), aShoulderLow, aShoulderHigh)
	innerShoulder := shoulderSpline(si, inner, shoulderHandle(si, inner, ki, aShoulderHigh), nArchShape.UnderShoulderLow, aShoulderHigh)
	return join(outerShoulder, outer, tb.Chain, under, innerShoulder.reversed()), true
}

// aStalkEdge returns the edge of the stalk of a between the ball and the
// highest point of the edge, drawn by edge for the curvature k at the highest
// point, if it turns one way only.  If bend is set and there is no such curve,
// it lowers k step by step to a tenth of its value and returns the first curve
// it finds, with its curvature.
func aStalkEdge(k float64, bend bool, edge func(k float64) (chain, error)) (chain, float64, bool) {
	steps := 1
	if bend {
		steps = 90
	}
	for i := 0; i < steps; i++ {
		kk := k * (1 - 0.01*float64(i))
		c, err := edge(kk)
		if err == nil {
			return c, kk, true
		}
	}
	return nil, 0, false
}

var (
	errBothWays = errors.New("glyphs: edge of a turns both ways")
	errHump     = errors.New("glyphs: edge of a has a hump in its curvature")
)

// aEdge returns the edge from p0, leaving in the direction t0 with the
// curvature k0, to p3, arriving in the direction t3 with the curvature k3, as
// one curve which turns one way only.
func aEdge(p0, t0 outline.Point, k0 float64, p3, t3 outline.Point, k3 float64) (chain, error) {
	c, err := g2Cubic(p0, t0, k0, p3, t3, k3)
	if err != nil {
		return nil, err
	}
	// The curve turns one way (oneWay) and its curvature stays between those
	// of the ends: no hump.  Both look at the curvature at the steps of
	// oneWay; the sum of the turn, the dearest part, comes last.
	sign := math.Copysign(1, c.curvature(0.5))
	a, b := math.Abs(k0), math.Abs(k3)
	for i := 0; i <= oneWaySteps; i++ {
		k := c.curvature(float64(i) / oneWaySteps)
		if k*sign < -1e-5 {
			return nil, errBothWays
		}
		if k := math.Abs(k); k > math.Max(a, b)*1.02 || k < math.Min(a, b)*0.9 {
			return nil, errHump
		}
	}
	if !turnsUnderHalf(c) {
		return nil, errBothWays
	}
	return splitAtExtrema(c), nil
}

// aShoulderHigh is the height of the corner of the control polygon of both
// shoulder splines of the arc of a on the line of the edge of the stem, as a
// fraction of the height of the shoulder (see shoulderSpline).  With
// aShoulderLow and aShoulderHandle it makes the top of a a round arch, which
// the shoulder of n, stretched to the width of that of a, is not.
const aShoulderHigh = 0.70

// aShoulderLow is the height of the second control point of the shoulder
// spline of the outer edge of the arc of a, as a fraction like aShoulderHigh;
// that of the underside is the one of n.
const aShoulderLow = 0.20

// aShoulderHandle is the handle at the crest of the shoulder spline of the
// outer edge of the arc of a, as a fraction of the width of the shoulder.
const aShoulderHandle = 0.35

// nUnderShoulderHandle returns the handle at the top of the shoulder spline of
// the underside of the arch of n, as a fraction of the width of its shoulder.
func nUnderShoulderHandle(p design.Params) float64 {
	left := stemSpec{Left: p.SideStemLeft, Width: p.Stem}
	right := stemSpec{Left: left.right() + p.NCounter, Width: p.Stem}
	a := archBetween(p, left, right)
	u := archUnder(nArchShape, a)
	top := u[len(u)-2].cubic // the upper curve of the shoulder of the underside
	return (top.P1.X - top.P0.X) / (a.X2 - u[0].P3.X)
}

// aCrestX returns the abscissa of the crest of a, the highest point of its top:
// the fraction aCrest of the way from the leftmost ink of the ball to the
// right-hand edge of the stem.
func aCrestX(p design.Params) float64 {
	x0 := p.ASideLeft + p.AArcReach
	return x0 + aCrest*(design.AStemLeft(p)+p.Stem-x0)
}

// aCrest is the place of the crest of a between the leftmost ink and the
// right-hand edge of the stem, as a fraction of that distance.
const aCrest = 0.45

// aInnerRaise is the height by which the underside of the arc of a meets the
// left-hand edge of the stem above ShoulderStartInner, the height at which the
// underside of the arch of n meets its right stem.
const aInnerRaise = -15.0

// aUnderJoin returns the height at which the underside of the arc of a meets
// the left-hand edge of the stem: aInnerRaise above ShoulderStartInner, but not
// lower than aJoinClear above the upper notch of the bowl.
func aUnderJoin(p design.Params) float64 {
	_, notch := eBar(p)
	return math.Max(p.ShoulderStartInner+aInnerRaise, notch+aJoinClear)
}

// aJoinClear is the least height of the join of the underside of the arc of a
// with the stem above the upper notch of the bowl.
const aJoinClear = 7.0

// aUnderPeak returns the highest point of the underside of the arc of a for the
// crest of rise r: the thickness of the stalk below the crest, less the rise of the
// crest; at the abscissa of the crest or, where that is further right, at
// aUnderX.
func aUnderPeak(p design.Params, crest outline.Point, r float64) outline.Point {
	return outline.Point{X: math.Min(crest.X, aUnderX(p)), Y: crest.Y - p.BallStalk - r}
}

// aUnderX returns the abscissa of the highest point of the underside of the arc
// of a, the fraction aUnder of the way from the leftmost ink of the ball to the
// right-hand edge of the stem.
func aUnderX(p design.Params) float64 {
	x0 := p.ASideLeft + p.AArcReach
	return x0 + aUnder*(design.AStemLeft(p)+p.Stem-x0)
}

// aUnder is the place of the highest point of the underside of the arc of a, as
// a fraction like aCrest.
const aUnder = 0.42

// aOuterDrop is the distance by which the outer edge of the arc of a leaves the
// right-hand edge of the stem below ShoulderStart, where the outer edge of the
// arch of n leaves its right stem.
const aOuterDrop = 20.0

// aCrestY returns the height of the crest of a: aRise above the top of the o.
func aCrestY(p design.Params) float64 { return p.XHeight + p.OvershootLower + aRise(p) }

// aRise returns the height by which the crest of a stands above the top of the
// o, and by which the underside of the arc lies below the stalk there.  The ball
// stands as far above its place at the top of the o.  It is the fraction
// aCrestRise of BallStalk, or the largest multiple of a hundredth of that
// fraction below it for which an arc joins the crest to the ball turned by
// aBallAngle (aCrestNear) without lowering the curvature of the splines, or zero where there is none.
func aRise(p design.Params) float64 {
	riseMu.Lock()
	defer riseMu.Unlock()
	if r, ok := rises[p]; ok {
		return r
	}
	r := 0.0
	for i := 0; i <= 20; i++ {
		f := aCrestRise - 0.01*float64(i)
		if f < 0 {
			break
		}
		if _, bend, ok := aCrestNearR(p, f*p.BallStalk, aTerminalAtR(p, f*p.BallStalk, aBallAngle)); ok && !bend {
			r = f * p.BallStalk
			break
		}
	}
	rises[p] = r
	return r
}

var (
	riseMu sync.Mutex
	rises  = map[design.Params]float64{}
)

// aCrestRise is aRise as a fraction of BallStalk.
const aCrestRise = 0.12

// aBallDrop returns the distance of the centre of the ball of a below the
// crest: the radius of the ball, the stalk and aBallGap.
func aBallDrop(p design.Params) float64 { return p.BallDiameter/2 + p.BallStalk + aBallGap }

// aBallGap is the distance from the top of the ball of a to the underside of
// the stalk above it.
const aBallGap = 30.0

// aTerminal returns the ball terminal of a, the mirror image of that of r turned
// by aBallAngle: its leftmost ink AArcReach inside the free extreme of the bowl,
// and its centre aBallDrop below the crest.  Where aCrestNear finds no arc
// which joins the crest to this terminal, the terminal is turned
// counter-clockwise by the whole number of degrees, from zero to aBallTurn,
// at which the arc of aArcFor is fairest (bending).
func aTerminal(p design.Params) placedBall {
	tb := aTerminalAt(p, aBallAngle)
	if _, _, ok := aCrestNear(p, tb); ok {
		return tb
	}
	// The turns are tried side by side and compared in their order.
	type try struct {
		t  placedBall
		c  chain
		ok bool
	}
	tries := make([]try, int(aBallTurn)+1)
	sideBySide(len(tries), func(i int) {
		t := aTerminalAt(p, aBallAngle+float64(i)*math.Pi/180)
		c, ok := aArcFor(p, t)
		tries[i] = try{t, c, ok}
	})
	best, bestE := tb, math.Inf(1)
	for _, tr := range tries {
		if !tr.ok {
			continue
		}
		e := 0.0
		for _, pc := range tr.c {
			e += bending(pc.cubic)
		}
		if e < bestE {
			best, bestE = tr.t, e
		}
	}
	return best
}

// sideBySide calls f(0), ..., f(n-1) side by side and returns when all have
// returned.  If calls panic, it panics with the value of the first of them.
func sideBySide(n int, f func(i int)) {
	panics := make([]any, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			defer func() { panics[i] = recover() }()
			f(i)
		})
	}
	wg.Wait()
	for _, v := range panics {
		if v != nil {
			panic(v)
		}
	}
}

// aTerminalAt returns the ball terminal of a turned by the angle a (radians),
// placed as aTerminal places it.
func aTerminalAt(p design.Params, a float64) placedBall {
	return aTerminalAtR(p, aRise(p), a)
}

// aTerminalAtR is aTerminalAt with the crest rise r.
func aTerminalAtR(p design.Params, r, a float64) placedBall {
	b := newBallPart(p)
	pl := ballPlace{Angle: a, Mirror: true}
	x0, _, _, _ := chainBBox(b.place(pl).Chain)
	pl.Centre = outline.Point{X: p.ASideLeft + p.AArcReach - x0, Y: p.XHeight + p.OvershootLower + r - aBallDrop(p)}
	return b.place(pl).snapped()
}

// aBallTurn is the largest angle, in degrees, by which aTerminal turns the
// ball terminal of a beyond aBallAngle.
const aBallTurn = 20.0

// aBallAngle is the angle (radians) by which the mirrored ball terminal of a is
// turned: a little clockwise.
var aBallAngle = -5 * math.Pi / 180

// a draws the lowercase letter a, see the comment above.
func a(p design.Params) (outline.Path, float64) {
	return aOutline(p), design.AAdvance(p)
}

// aArcMemo holds the arcs of aArcOf by the parameters.
var aArcMemo memo[design.Params, chain]

// aArcOf returns the arc of a with its terminal, aArcChain(p, aTerminal(p)),
// computed once for each set of parameters: the letters built on a share it,
// and the search of the monospaced fonts asks for it again.  The chain is
// shared and must not be changed.
func aArcOf(p design.Params) chain {
	return aArcMemo.get(p, func() chain { return aArcChain(p, aTerminal(p)) })
}

// aOutline draws the letter a.
func aOutline(p design.Params) outline.Path {
	stem := stemSpec{
		Left: design.AStemLeft(p), Width: p.Stem,
	}
	bowl := aBowl(p)
	right := stem.right()

	// The tail: the contour starts at the lower notch of the bowl and runs down
	// the left-hand edge of the stem, round the foot and up the right-hand edge,
	// see aTailChain.
	var path outline.Path
	tail := aTailChain(p, bowl, stem)
	path.MoveTo(tail.start().X, tail.start().Y)
	tail.appendTo(&path)
	path.LineTo(right, p.ShoulderStart-aOuterDrop)

	// The arc: the outer edge from the stem, the ball and the underside, down
	// into the left-hand edge of the stem.
	aArcOf(p).appendTo(&path)

	// The stem, with the bowl in its left-hand edge.
	path.LineTo(stem.Left, bowl.NotchUpper)
	aBowlOuter(bowl).appendTo(&path)
	aBowlCounter(bowl).addContour(&path)
	return path
}
