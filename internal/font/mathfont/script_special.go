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

// lowercase returns the pen of the italic lowercase, with the parts of the
// italic at their own size.
func (f scriptPen) lowercase() scriptPen {
	lo := f.lo
	f.nib = &stroke.Nib{Major: lo.Curve, Minor: lo.Thin, Angle: f.nib.Angle}
	f.thin, f.thick, f.hair = lo.Thin, lo.Curve, lo.Thin
	f.drop = 2.1 * lo.Thin
	f.sc, f.stem = 1, 2*math.Round(lo.Stem/2)
	return f
}

// blackR draws ℜ: a stem which comes in from a teardrop at the upper left
// over a hook and ends in a point at the baseline; the bowl, broken into a
// hairline which rises from the stem to a point, a thick stroke which falls
// from there to a point at the right and a hairline back to the stem; and
// the leg, which falls from the stem to a point at the baseline, from which
// a hairline flicks up.
func blackR(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	b := H * 0.5
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(40, H-150, 70, f.drop),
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

// blackI draws ℑ: the waved top, which comes in from a teardrop at the
// left, and the stem, which starts inside it, falls to the baseline and
// turns back to the left into a teardrop.
func blackI(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(scRound, scCut,
			f.dropStart(40, H-150, 70, f.drop),
			f.n(150, H+O-t/2, 0),
			f.ns(300, H-70, -20),
			f.n(430, H-60, 30),
			f.hairEnd(500, H-10, 60),
		),
		f.st(scRound, scRound,
			f.n(300, H-80, 272),
			f.n(320, H*0.55, 270),
			f.n(300, 150, 260),
			f.n(255, t/2-2, 200),
			f.n(160, 30, 168),
			f.dropEnd(70, 120, 100, f.drop),
		),
	}
}

// alef draws ℵ: the thick diagonal from a teardrop at the upper left down
// to the lower right; the upper arm, which rises from the middle of the
// diagonal to the upper right and hooks over to the left into a teardrop;
// and the lower arm, a stem which falls from the diagonal to the baseline
// and turns to the left into a teardrop.
func alef(f scriptPen) []stroke.Stroke {
	H := f.H
	const d = -54
	x0, y0, x1, y1 := 100.0, H-f.drop/2, 560.0, f.drop/2
	at := func(s float64) (float64, float64) { return x0 + s*(x1-x0), y0 + s*(y1-y0) }
	mx, my := at(0.5)
	ax, ay := at(0.42)
	lx, ly := at(0.6)
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(x0, y0, d, f.drop),
			f.ns(mx, my, d),
			f.dropEnd(x1, y1, d, f.drop),
		),
		f.st(scHidden, scRound,
			f.h(ax, ay, 45),
			f.nw(ax+107, ay+109, 52, 0.55*f.thick),
			f.nw(ax+192, ay+205, 74, 0.5*f.thick),
			f.n(ax+100, H-f.thin/2, 180),
			f.dropEnd(ax+15, H-125, 250, 0.8*f.drop),
		),
		f.st(scHidden, scRound,
			f.h(lx, ly, 245),
			f.n(lx-46, ly-89, 258),
			f.n(lx-56, ly-169, 268),
			f.n(lx-116, f.thin/2+2, 180),
			f.dropEnd(lx-226, 70, 110, 0.8*f.drop),
		),
	}
}

// weierstrassP draws ℘: one stroke from a teardrop at the upper left, over
// a hairline down through the descender, round a loop at the bottom and in
// a hairline up to the right into a bowl at the x-height, which closes on
// the stroke.
func weierstrassP(f scriptPen) []stroke.Stroke {
	X, D, O, t := f.X, f.D, f.O, f.thin
	// the loop grows with the pen about its middle
	g := f.thick / 70
	lx, ly := 110.0, -D+85*g+15
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(40, X-110, 70, f.drop),
			f.h(130, X+12-t/2, 0),
			f.h(200, X-110, 265),
			f.h(175, -D+130, 255),
			f.nw(lx+5*g, ly-85*g, 190, 0.75*f.thick),
			f.nw(lx-80*g, ly-10*g, 95, 0.65*f.thick),
			f.h(lx+5*g, ly+85*g, 15),
			f.h(330, 10, 50),
			f.n(500, X*0.55, 90),
			f.n(410, X+O-t/2, 180),
			f.n(310, X*0.55, 270),
			f.h(372, X*0.15, -60),
		),
	}
}

// digamma draws ϝ with the pen of the lowercase: one stroke from a teardrop
// at the right end of the top arm along the x-height to the left, round
// into the stem, down into the descender and round to the left into a
// teardrop, and a hairline arm across the middle.
func digamma(f scriptPen) []stroke.Stroke {
	X, D, t := f.X, f.D, f.thin
	c := 170.0
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(430, X-95, 100, f.drop),
			f.n(300, X-t/2, 180),
			f.n(c, X-135, 268),
			f.stemNode(c, 0),
			f.n(c-15, -D+110, 255),
			f.n(c-80, -D+15, 190),
			f.dropEnd(c-170, -D+80, 110, f.drop),
		),
		f.st(scCut, scCut, f.hairEnd(c-20, X*0.45, 5), f.hairEnd(c+150, X*0.47, 5)),
	}
}
