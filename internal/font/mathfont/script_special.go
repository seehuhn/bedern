// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The letters of the symbols font drawn with the pen of the script
// capitals: the black-letter R and I of \Re and \Im, the alef, the
// Weierstrass p and the digamma.

// scriptSpecials are the letters drawn with the pen of the script capitals
// which are not script capitals.
var scriptSpecials = []scriptLetter{
	{0x211C, "", blackR, 60, 40},
	{0x2111, "", blackI, 60, 40},
	{0x2135, "", alef, 60, 40},
	{0x2118, "", weierstrassP, 60, 40},
	{0x03DD, "", digamma, 60, 40},
}

// scriptUpright are the letters drawn upright: they are not sheared, and
// the pen keeps its own angle.
var scriptUpright = map[rune]bool{0x211C: true, 0x2111: true, 0x2135: true}

// scriptLowercase are the letters drawn with the pen of the italic
// lowercase itself.
var scriptLowercase = map[rune]bool{0x03DD: true}

// scriptLowerRoundEnd is the width over the thin of the italic lowercase from
// which the end of a stroke of the lowercase pen may be round.
const scriptLowerRoundEnd = 2.1

// lowercase returns the pen of the italic lowercase, with the parts of the
// italic at their own size.
func (f scriptPen) lowercase() scriptPen {
	lo := f.lo
	f.nib = &stroke.Nib{Major: lo.Curve, Minor: lo.Thin, Angle: f.nib.Angle}
	f.thin, f.thick, f.hair = lo.Thin, lo.Curve, lo.Thin
	f.roundMin = scriptLowerRoundEnd * lo.Thin
	f.sc, f.stem = 1, 2*math.Round(lo.Stem/2)
	return f
}

// blackR draws ℜ: a stem which comes in from a ball at the upper left
// over a hook and ends in a point at the baseline; the bowl, broken into a
// hairline which rises from the stem to a point, a thick stroke which falls
// from there to a point at the right and a hairline back to the stem; and
// the leg, which falls from the stem to a point at the baseline, from which
// a hairline flicks up.
func blackR(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	b := H * 0.5
	return []stroke.Stroke{
		f.st(f.ball(-specialDepth), scRound,
			f.stalk(45, H-140, 65),
			f.n(130, H+O-t/2, 0),
			f.n(200, H-110, 270),
			f.n(195, 140, 270),
			f.h(160, 0, 235),
		),
		f.st(scHidden, scRound, f.h(200, H-130, 45), f.h(360, H, 40)),
		f.st(scRound, scRound, f.h(363, H-f.hair/2, -40), f.n(462, H-135, -80), f.h(460, b+20+f.hair/2, -95)),
		f.st(scRound, scHidden, f.h(460, b+20, 200), f.h(205, b, 185)),
		f.st(scHidden, scRound, f.h(230, b, -40), f.n(360, b-150, -60), f.h(468, f.hair/2, -60)),
		f.st(scRound, scCut, f.h(470, 0, 40), f.hairEnd(540, 60, 50)),
	}
}

// blackI draws ℑ: the waved top, which comes in from a ball at the left,
// and the stem, which starts inside it, falls to the baseline and turns
// back to the left into a ball.
func blackI(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(f.ball(-specialDepth), scCut,
			f.stalk(45, H-140, 65),
			f.n(150, H+O-t/2, 0),
			f.ns(300, H-70, -20),
			f.n(430, H-60, 30),
			f.hairEnd(500, H-10, 60),
		),
		f.st(scRound, f.ball(specialDepth),
			f.n(300, H-80, 272),
			f.n(320, H*0.55, 270),
			f.n(300, 150, 260),
			f.n(255, t/2-2, 200),
			f.n(160, 30, 168),
			f.stalk(85, 105, 110),
		),
	}
}

// alef draws ℵ, upright, in the three strokes of the Hebrew letter: the
// heavy diagonal, which starts at the upper left in a small round head
// turned down and runs straight to the lower right, where it stands on the
// baseline; the arm at the upper right, a head which curls from a round
// tip at the cap height down to a point, with a thin stroke from its foot
// down to the diagonal below its middle; and the leg, which leaves the
// diagonal above its middle, swings out to the left and back and runs out
// to the left in a flat foot on the baseline.
func alef(f scriptPen) []stroke.Stroke {
	H := f.H
	dw := alefDiagonal * f.stem // the diagonal
	aw := alefArm * dw          // the stroke of the arm
	lw := alefLeg * dw          // the thickest part of the leg
	fw := alefFoot * dw         // the foot of the leg
	nd := func(x, y, dir, w float64) stroke.Node {
		return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: w, DW: stroke.Auto}
	}
	ns := func(x, y, dir, w float64) stroke.Node {
		n := nd(x, y, dir, w)
		n.K, n.DW = 0, 0
		return n
	}
	// the centre line of the straight part of the diagonal
	// A heavier pen narrows the drawing, so that the letter grows less than the
	// pen does.
	s := math.Min(1, math.Sqrt(alefNarrowFrom/lw))
	x0, y0, x1, y1 := 110.0*s, H-170, 340.0*s, 160.0
	dd := math.Atan2(y1-y0, x1-x0) * 180 / math.Pi
	at := func(s float64) (float64, float64) { return x0 + s*(x1-x0), y0 + s*(y1-y0) }
	ax, ay := at(0.64)
	// the leg grows sideways with the pen, and its middle rises with it
	e, g := lw-alefLegRef, lw/alefLegRef
	gx := g * s
	lx, ly := at(0.22 - 0.0015*e)
	head := 0.4 * dw
	hx, hy := 385.0*s, H-120
	da := math.Atan2(ay-hy, ax-hx) * 180 / math.Pi
	return []stroke.Stroke{
		{Start: scRound, End: stroke.End{Kind: stroke.Cut, Line: true},
			Nodes: []stroke.Node{
				nd(35, H-head/2, -75, head),
				nd(x0, y0, dd, dw),
				ns(x1, y1, dd, dw),
				nd(x1+45*s, 0, dd-3, dw),
			}},
		{Start: scRound, End: stroke.End{Kind: stroke.Wedge, Length: 0.35 * dw},
			Nodes: []stroke.Node{
				nd(330*s, H-head/2, -35, head),
				nd(390*s, H-125, -86, 0.7*dw),
			}},
		{Start: scHidden, End: scHidden,
			Nodes: []stroke.Node{
				ns(hx, hy, da, aw),
				ns(ax, ay, da, aw),
			}},
		{Start: scHidden, End: stroke.End{Kind: stroke.Cut},
			Nodes: []stroke.Node{
				nd(lx, ly, stretch(235, g, 1), 0.6*lw),
				nd(lx-97*gx, H*0.42+1.2*e, stretch(265, g, 1), lw),
				nd(lx-48*gx, 1.5*lw, stretch(-55, g, 1), 0.85*lw),
				nd(lx-78*gx, fw/2, 180, fw),
				nd(lx-78*gx-alefFootLength*s, fw/2, 180, fw),
			}},
	}
}

// The strokes of ℵ: the thickness of the diagonal over the stem, and those
// of the arm, of the thickest part of the leg and of its foot over the
// diagonal; alefLegRef is the thickness of the leg for which its shape is
// drawn.
const (
	// the thickness of the leg from which the letter narrows
	alefNarrowFrom = 80.0
	alefLegRef     = 74.0
	alefDiagonal   = 1.15
	alefArm        = 0.35
	alefLeg        = 0.8
	alefFoot       = 0.45
	// the length of the flat foot beyond the curve of the leg
	alefFootLength = 94.0
)

// weierstrassP draws ℘ at the size of a lowercase letter, in one stroke:
// from a ball under a hook at the upper left it runs down the left side
// and on to the lower right, round a loop in the descender, back up across
// itself in a hairline and over into a bowl on the right, which turns back
// at the baseline and ends in a ball inside.
func weierstrassP(f scriptPen) []stroke.Stroke {
	X, D, O, t := f.X, f.D, f.O, f.thin
	// the loop, the hook and the bowl grow with the pen; the hook ends 50
	// degrees round a circle of the radius hook from its top, at the same
	// place
	g := f.thick / 88
	hook := 60 * g
	return []stroke.Stroke{
		f.st(f.ball(wpEntry), f.ball(wpDepth),
			f.stalk(120-0.23*hook, X+25-t/2-0.36*hook, 130),
			f.n(120-hook, X+25-t/2, 180),
			f.n(-30-15*g, 330, 268),
			f.n(110, 110, -48),
			f.n(155+40*g, -60, 265),
			f.n(110, -D-15+t/2, 185),
			f.h(85-35*g, -100, 90),
			f.h(115, 165, 70),
			f.n(345, X+O-t/2, 0),
			f.n(485+60*(g-1), 220, 270),
			f.n(370+30*(g-1), -O+t/2, 180),
			f.stalk(245, 110, 110),
		),
	}
}

// wpEntry and wpDepth are the depths of the balls of ℘ in radii at its
// start and its end, specialDepth that of the other letters.
const (
	wpEntry      = 1.4
	wpDepth      = 1.8
	specialDepth = 2.0
)

// digamma draws ϝ with the pen of the lowercase: one stroke from a ball at
// the right end of the top arm along the x-height to the left, round into
// the stem, down into the descender and round to the left into a ball, and
// a hairline arm across the middle.
func digamma(f scriptPen) []stroke.Stroke {
	X, D, t := f.X, f.D, f.thin
	c := 170.0
	return []stroke.Stroke{
		f.st(f.ball(specialDepth), f.ball(specialDepth),
			f.stalk(430, X-105, 95),
			f.n(300, X-t/2, 180),
			f.n(c, X-135, 268),
			f.stemNode(c, 0),
			f.n(c-15, -D+110, 255),
			f.n(c-80, -D+15, 190),
			f.stalk(c-150, -D+60, 130),
		),
		f.st(scCut, scCut, f.hairEnd(c-20, X*0.45, 5), f.hairEnd(c+150, X*0.47, 5)),
	}
}

// stretch returns the direction dir after a stretch of the plane by the
// factor gx sideways and gy upwards.
func stretch(dir, gx, gy float64) float64 {
	r := dir * math.Pi / 180
	return math.Atan2(gy*math.Sin(r), gx*math.Cos(r)) * 180 / math.Pi
}
