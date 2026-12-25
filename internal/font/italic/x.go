// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// x draws the x as two strokes which cross at the middle of the letter, at
// half the x-height and XWidth/2 across.  Each stroke is the same after a
// half turn about the crossing.
//
// The thick stroke runs from the upper left to the lower right.  Where it
// crosses the other it runs at the angle XThickAngle from the horizontal in
// the italic, and it runs straight and XThickW stems thick, measured
// horizontally, from XStraight below the crossing to XStraight above it.  Below it
// ends in the exit of the other letters, whose turn at the baseline lies
// XLowRun right of where the line of the crossing meets the baseline and
// whose end lies XExitRun further; above it ends in that exit turned half a
// turn about the crossing.  Between the straight piece and the turns its
// curvature is left to the rules.
//
// The thin stroke is a hairline from a ball at the lower left up to a ball at
// the upper right.  It crosses at the angle XThinAngle in the italic; the
// centres of its ends lie on that line XThinReach below and above the
// crossing, where the stroke turns XThinBend from the line into balls of
// the italic, set XBallDepth times their radius off the stroke.
func x(p Params) letter {
	return letter{strokes: []stroke.Stroke{xThick(p), xThin(p)}, advance: p.XWidth}
}

// xCentre returns the crossing of the strokes of x, upright.
func (p Params) xCentre() Point { return pt(p.XWidth/2, p.XHeight/2) }

// xThickDir returns the direction, upright, of the thick stroke of x where
// it crosses the thin one.
func (p Params) xThickDir() float64 { return italicDir(p, -p.XThickAngle) }

// xThickAt returns the abscissa, upright, of the line of the crossing of the
// thick stroke of x at the height y.
func (p Params) xThickAt(y float64) float64 {
	d := p.xThickDir() * math.Pi / 180
	return p.XWidth/2 + (y-p.XHeight/2)*math.Cos(d)/math.Sin(d)
}

// xThick returns the thick stroke of x: its lower half, from the straight
// piece to the end of the exit, and before it that half turned half a turn
// about the crossing and travelled the other way.
func xThick(p Params) stroke.Stroke {
	d := p.xThickDir()
	w := p.XThickW * p.Stem * math.Sin(-d*math.Pi/180)
	ex := p.exit(p.xThickAt(0) - p.Stem/2)
	lo := p.XHeight/2 - p.XStraight
	low := []stroke.Node{
		{P: pt(p.xThickAt(lo), lo), Dir: d, K: 0, W: w, DW: 0},
		movedNode(ex[2], p.XLowRun), movedNode(ex[3], p.XLowRun+p.XExitRun),
	}
	c := p.xCentre()
	var nodes []stroke.Node
	for i := len(low) - 1; i >= 0; i-- {
		nodes = append(nodes, turned(low[i], c))
	}
	return stroke.Stroke{Start: round, End: round, Nodes: append(nodes, low...)}
}

// turned returns the node turned half a turn about c, for a stroke which is
// travelled the other way: the place is mirrored through c, and the
// direction stays; the curvature and the change of the thickness change
// their signs.
func turned(n stroke.Node, c Point) stroke.Node {
	n.P = pt(2*c.X-n.P.X, 2*c.Y-n.P.Y)
	if !math.IsNaN(n.K) {
		n.K = -n.K
	}
	if !math.IsNaN(n.DW) {
		n.DW = -n.DW
	}
	return n
}

// xThin returns the thin stroke of x.
func xThin(p Params) stroke.Stroke {
	d := italicDir(p, p.XThinAngle)
	cot := math.Cos(d*math.Pi/180) / math.Sin(d*math.Pi/180)
	mid := p.xCentre()
	r := p.XThinReach
	ball := p.ballAtDepth(p.XBallDepth * p.Ball / 2)
	return stroke.Stroke{Start: ball, End: ball, Nodes: []stroke.Node{
		{P: pt(mid.X-r*cot, mid.Y-r), Dir: d + p.XThinBend, K: auto, W: p.BallStalk, DW: 0},
		{P: mid, Dir: d, K: auto, W: p.Hair, DW: auto},
		{P: pt(mid.X+r*cot, mid.Y+r), Dir: d + p.XThinBend, K: auto, W: p.BallStalk, DW: 0},
	}}
}

// italicDir returns the direction, upright, in degrees, of a line which
// runs at the angle a (degrees from the horizontal, rising to the right if
// positive) in the italic.
func italicDir(p Params, a float64) float64 {
	t := math.Tan(math.Abs(a) * math.Pi / 180)
	sign := math.Copysign(1, a)
	return sign * degrees(math.Atan2(t, 1-sign*p.slant()*t))
}

// widenX widens the x by 2d: the set width grows by 2d, and both strokes
// turn so that each reaches d further out at the x-height and at the
// baseline, the thin one at the heights of its ends.
func (p *Params) widenX(d float64) {
	p.XWidth += 2 * d
	tilt := func(a, h float64) float64 {
		cot := 1/math.Tan(a*math.Pi/180) + 2*d/h
		return degrees(math.Atan(1 / cot))
	}
	p.XThickAngle = tilt(p.XThickAngle, p.XHeight)
	p.XThinAngle = tilt(p.XThinAngle, 2*p.XThinReach)
}

// movedNode returns the node moved right by dx.
func movedNode(n stroke.Node, dx float64) stroke.Node { n.P.X += dx; return n }
