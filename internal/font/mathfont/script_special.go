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
	{0x2135, "", alef, 60, 62},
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
// diagonal, which starts at the upper left in a round tip turned up,
// swells in a bend to its full weight, keeps it with parallel edges along
// its straight middle almost to the baseline, and there bends down and
// narrows into a round tip turned down; the arm, a short stroke drawn in
// the same way, which starts at the cap height in a round tip turned up,
// runs parallel to the diagonal with a short straight body of constant
// weight and narrows into a tail which turns down and back, with a stem
// from the body down into the diagonal below its middle which widens on
// its way down; and the leg, which leaves the diagonal above its middle,
// swings out to the left and back and runs out to the left on the
// baseline, narrowing to a cut end.
func alef(f scriptPen) []stroke.Stroke {
	H := f.H
	dw := alefDiagonal * f.stem // the weight from which the others follow
	bw := alefBar * dw          // the diagonal
	nib := alefNib * f.hair     // the round tips of the diagonal and the arm
	aw := alefArm * dw          // the stem of the arm, at its lower end
	lw := alefLeg * dw          // the thickest part of the leg
	fw := alefFoot * dw         // the foot of the leg
	hw := alefPoint * f.hair    // the end of the foot
	nd := func(x, y, dir, w float64) stroke.Node {
		return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: w, DW: stroke.Auto}
	}
	// a node where the thickness does not change: along the foot of the
	// leg, whose underside then stays on the baseline, and where the
	// diagonal begins to narrow
	nf := func(x, y, dir, w float64) stroke.Node {
		n := nd(x, y, dir, w)
		n.DW = 0
		return n
	}
	// a round tip
	tip := func(x, y, dir float64) stroke.Node { return nd(x, y, dir, nib) }
	// a node of a straight part of constant thickness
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
	qx, qy := at(alefSwellFrom)
	sx, sy := at(alefStemAt)
	rx, ry := at(alefToeFrom)
	// chord returns how far across a curve runs which falls by dy and turns
	// from the direction a to the direction b
	chord := func(dy, a, b float64) float64 {
		c := (a + b) / 2 * math.Pi / 180
		return dy * math.Cos(c) / -math.Sin(c)
	}
	// the tip of the toe, on the baseline, and the tip at the top
	ex := rx + chord(ry-nib/2, dd, alefToeDir)
	topx := qx - chord(H-nib/2-qy, alefTipDir, dd)
	// the leg grows sideways with the pen, and its middle rises with it
	e, g := lw-alefLegRef, lw/alefLegRef
	gx := g * s
	lx, ly := at(0.22 - 0.0015*e)
	// the arm: its start, its head and the end of its tail; a heavier head
	// makes the arm longer
	ah := alefArmHead * bw
	as := math.Max(1, alefArmHead*dw/alefArmRef)
	ax := 285.0 * s
	ux, uy := ax+60*s*as, H-95*as
	// the body of the arm, straight and of constant thickness, parallel to
	// the diagonal and centred on (ux, uy)
	bl := alefArmBody * as / 2
	cd, sd := math.Cos(dd*math.Pi/180), math.Sin(dd*math.Pi/180)
	vx, vy := ax+100*s*as, H-200*as
	// the tip of the arm at the top
	b0x, b0y := ux-bl*cd, uy-bl*sd
	tx, ty := b0x-chord(H-nib/2-b0y, alefTipDir, dd), H-nib/2
	ds := math.Atan2(sy-uy, sx-ux) * 180 / math.Pi
	return []stroke.Stroke{
		{Start: scRound, End: scRound,
			Nodes: []stroke.Node{
				tip(topx, H-nib/2, alefTipDir),
				ns(qx, qy, dd, bw),
				nf(rx, ry, dd, bw),
				tip(ex, nib/2, alefToeDir),
			}},
		{Start: scRound, End: scRound,
			Nodes: []stroke.Node{
				tip(tx, ty, alefTipDir),
				ns(b0x, b0y, dd, ah),
				ns(ux+bl*cd, uy+bl*sd, dd, ah),
				tip(vx, vy, alefTailDir),
			}},
		{Start: scHidden, End: scHidden,
			Nodes: []stroke.Node{
				nd(ux, uy, ds, alefStemTop*aw),
				nd(sx+alefStemPast*dw*math.Cos(ds*math.Pi/180), sy+alefStemPast*dw*math.Sin(ds*math.Pi/180), ds, aw),
			}},
		{Start: scHidden, End: scCut,
			Nodes: []stroke.Node{
				nd(lx, ly, stretch(235, g, 1), 0.6*lw),
				nd(lx-97*gx, H*0.42+1.2*e, stretch(265, g, 1), lw),
				nd(lx-48*gx, 1.5*lw, stretch(-55, g, 1), 0.85*lw),
				nf(lx-78*gx, fw/2, 180, fw),
				nf(lx-78*gx-alefFootLength*s, hw/2, 180, hw),
			}},
	}
}

// The strokes of ℵ: the thickness of the diagonal over the stem, and those
// of the stem of the arm, of the thickest part of the leg and of its foot
// over the diagonal; alefLegRef is the thickness of the leg for which its
// shape is drawn.
const (
	// the thickness of the leg from which the letter narrows
	alefNarrowFrom = 80.0
	alefLegRef     = 74.0
	alefDiagonal   = 1.15
	alefArm        = 0.35
	alefLeg        = 0.8
	alefFoot       = 0.45
	// the length of the foot beyond the curve of the leg
	alefFootLength = 94.0
	// the thickness of the end of the foot over the hairline
	alefPoint = 0.5
	// where the diagonal reaches its full weight, as a fraction of its
	// straight part from the top
	alefSwellFrom = 0.08
	// where the diagonal begins to narrow into its toe, as a fraction of
	// its straight part from the top
	alefToeFrom = 1.08
	// the weight of the diagonal over the weight from which the others
	// follow, the width of the round tips of the diagonal and the arm over
	// the hairline, the direction of the centre line at the tips at the top
	// and at the toe, and at the tail of the arm
	alefBar     = 0.93
	alefNib     = 1.0
	alefTipDir  = -88.0
	alefToeDir  = -78.0
	alefTailDir = -100.0
	// the head of the arm over the diagonal, the thickness of the head for
	// which the arm is drawn, and the stem at the head over the stem at the
	// diagonal
	alefArmHead = 0.8
	alefArmRef  = 70.0
	// the length of the straight body of the arm
	alefArmBody = 50.0
	alefStemTop = 0.75
	// where the stem of the arm meets the centre line of the diagonal, as
	// a fraction of its length from the top
	alefStemAt = 0.72
	// how far the stem runs on past the centre line of the diagonal, over
	// the diagonal
	alefStemPast = 0.2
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
