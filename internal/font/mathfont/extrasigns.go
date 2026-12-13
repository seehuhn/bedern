// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The arrows, relations, binary operators and ordinary symbols of the slots of
// pdfLaTeX which the other files do not make, and the second forms of the
// signs (.alt, .short, .small, .thick and the negations of U+0338), all made
// from the parts of the neighbours (arrows.go, relations.go, slotarrows.go,
// slotrelations.go, slotsymbols.go) with the same strokes, axis and side
// spaces.
const (
	// dashInk and dashGap are the ink width of the dash of the dashed arrows
	// and the white after it.
	dashInk = 190.0
	dashGap = 150.0
	// asympBow is the rise of the middle of the arcs of ≍ over their ends,
	// over the width of the plus.
	asympBow = 0.07
	// ringAbove is the outer diameter of the ring of ≗ and triAbove the
	// width of the triangle of ≜, over the diameter of the full stop; the
	// strokes are aboveStroke of the rule.
	ringAbove    = 3.6
	triAbove     = 4.6
	aboveStroke  = 0.8
	bowtieHeight = 0.9
	bowtieWidth  = 0.62
	// plusInCup is the arm of the plus in ⊎ over the inner width of the cup.
	plusInCup = 0.60
	// dashShare is the length of the dash of ⊝ over the inside of its ring.
	dashShare = 0.55
	// shortBar is the ink height of the bar of ∣ ∥ ∤ ∦ in their short
	// forms over the bar of the regular.
	shortBar = 0.62
	// smallSetminus is the ink height of the small ∖ over that of ∖.
	smallSetminus = 0.62
	// smallFrown is the ink width of ⌢ ⌣ in their small forms over the width
	// of the plus.
	smallFrown = 0.72
	// thickWave is the stroke of ∼ and ≈ in their thick forms over the rule.
	thickWave = 1.55
	// varProptoWidth, varProptoHeight and varProptoLoop are the ink of the
	// second form of ∝ over the width of the plus.
	varProptoWidth  = 0.92
	varProptoHeight = 0.52
	varProptoLoop   = 0.36
	// vertNegOver is how far the upright stroke of the second forms of ≨ ≩ ⊊
	// ⊋ reaches beyond the ink, over the white between the bars.
	vertNegOver = 0.75
	// squareDot is the side of ⬝ over the ink width of the full stop.
	squareDot = 1.15
	// smallIntegral is the height of the small integral.
	smallIntegral = 800.0
)

func init() {
	derivations = append(derivations, extraDerivations...)
	mirrorLike["uni2204"] = true
}

// extraDerivations are the signs of this file, in the order of the font.
var extraDerivations = append([]derivation{
	// arrows
	{"uni2197", 0x2197, Rel, "minus", arrowLike(plain(arrowWidth, false, false), false, math.Pi/4)},
	{"uni2198", 0x2198, Rel, "minus", arrowLike(plain(arrowWidth, false, false), false, -math.Pi/4)},
	{"uni2199", 0x2199, Rel, "minus", arrowLike(plain(arrowWidth, false, false), false, 5*math.Pi/4)},
	{"uni219B", 0x219B, Rel, "minus", arrowLike(negatedClear(plain(arrowWidth, false, false)), false, 0)},
	{"uni21A0", 0x21A0, Rel, "minus", arrowLike(twoHeads, false, 0)},
	{"uni21A9", 0x21A9, Rel, "minus", arrowSign(hookArrow, true, 0)},
	{"uni21C0", 0x21C0, Rel, "minus", shaftOnAxis(harpoon, false)},
	{"uni21C9", 0x21C9, Rel, "minus", arrowLike(pairOf(pairPitch, pairArrow, pairArrow), false, 0)},
	{"uni21CF", 0x21CF, Rel, "minus", arrowLike(negatedClear(plain(arrowWidth, true, false)), false, 0)},
	{"axisshort", ArrowAxisShortRune, Ord, "acutecomb", dashSign},
	// relations and binary operators
	{"uni2224.short", 0, Rel, "plus", barNegationOf(false)},
	{"uni2226.short", 0, Rel, "plus", barNegationOf(true)},
	{"uni2223.short", 0, Rel, "bar", shortBars(false)},
	{"uni2225.short", 0, Rel, "bar", shortBars(true)},
	{"uni224D", 0x224D, Rel, "plus", onBars(asymp)},
	{"uni2250", 0x2250, Rel, "plus", onBars(aboveEquals('d'))},
	{"uni2257", 0x2257, Rel, "plus", onBars(aboveEquals('c'))},
	{"uni225C", 0x225C, Rel, "plus", onBars(aboveEquals('t'))},
	{"uni2272", 0x2272, Rel, "plus", sign(over(gapPM, lessPart, lowWave, false))},
	{"uni2273", 0x2273, Rel, "plus", sign(over(gapPM, mirroredDraw(lessPart), lowWave, false))},
	{"uni2AB7", 0x2AB7, Rel, "plus", sign(over(gapPM, precPart, lowApprox, false))},
	{"uni2AB8", 0x2AB8, Rel, "plus", sign(over(gapPM, mirroredDraw(precPart), lowApprox, false))},
	{"uni228B", 0x228B, Rel, "plus", supsetNeqSign},
	{"uni228E", 0x228E, Bin, "plus", sign(uplus)},
	{"uni2294", 0x2294, Bin, "plus", sign(sqcup)},
	{"uni2293", 0x2293, Bin, "plus", turnedDown(sqcup)},
	{"uni2296", 0x2296, Bin, "plus", sign(circled("minus"))},
	{"uni229D", 0x229D, Bin, "plus", sign(circled("dash"))},
	{"uni22A2", 0x22A2, Rel, "plus", sign(turnstile(1, 1))},
	{"uni22A7", 0x22A7, Rel, "plus", sign(models)},
	{"uni22A8", 0x22A8, Rel, "plus", sign(turnstile(1, 2))},
	{"uni22B2", 0x22B2, Rel, "plus", sign(triRel)},
	{"uni22B3", 0x22B3, Rel, "plus", mirroredSign(triRel)},
	{"uni22C8", 0x22C8, Rel, "plus", sign(bowtie)},
	{"uni2234", 0x2234, Rel, "plus", sign(dotsTriangle(true))},
	{"uni2235", 0x2235, Rel, "plus", sign(dotsTriangle(false))},
	{"uni25B3", 0x25B3, Bin, "plus", axisSymbol(func(r *roman) outline.Path {
		w := widthShare(r, triBig)
		return tri(w*0.866, w, 3, false)(r)
	})},
	{"uni25A0", 0x25A0, Ord, "plus", blackSquare},
	{"uni2B1D", 0x2B1D, Bin, "plus", sign(squareDotPath)},
	// ordinary symbols
	{"uni2201", 0x2201, Ord, "C", copyOf("C")},
	{"uni2204", 0x2204, Ord, "E", existsNegated},
	{"uni2220", 0x2220, Ord, "plus", onBaseline(angleSign)},
	// second forms
	{"uni2205.alt", 0, Ord, "plus", sign(slashedZeroPath)},
	{"uni2216.small", 0, Bin, "backslash", setminusSmall},
	{"uni221D.alt", 0, Rel, "plus", sign(proptoSecond)},
	{"uni223C.thick", 0, Rel, "plus", sign(thickened(wave))},
	{"uni2248.thick", 0, Rel, "plus", sign(thickened(approx))},
	{"uni2322.small", 0, Rel, "plus", sign(frownOf(smallFrown))},
	{"uni2323.small", 0, Rel, "plus", turnedDown(frownOf(smallFrown))},
	// negations of U+0338
	{"uni22660338", 0, Rel, "plus", sign(negated(over(gapPM, lessPart, lowBar2, false)))},
	{"uni22670338", 0, Rel, "plus", sign(negated(mirroredDraw(over(gapPM, lessPart, lowBar2, false))))},
	{"uni2A7D0338", 0, Rel, "plus", sign(negated(leqSlant))},
	{"uni2A7E0338", 0, Rel, "plus", sign(negated(mirroredDraw(leqSlant)))},
	{"uni2AAF0338", 0, Rel, "plus", sign(negatedShift(precEq, precNegShift))},
	{"uni2AB00338", 0, Rel, "plus", sign(negatedClear(mirroredDraw(precEq)))},
	{"uni2AC50338", 0, Rel, "plus", sign(negated(over(gapSubset, subset, lowBar2, false)))},
	{"uni2AC60338", 0, Rel, "plus", sign(negated(mirroredDraw(over(gapSubset, subset, lowBar2, false))))},
	// the forms with the stroke through the whole sign
	{"uni2268.alt", 0, Rel, "plus", sign(overUpright(gapPM, lessPart, lowBar2, false))},
	{"uni2269.alt", 0, Rel, "plus", sign(overUpright(gapPM, lessPart, lowBar2, true))},
	{"uni228A.alt", 0, Rel, "plus", sign(lowerSlash(subsetEq, false))},
	{"uni228B.alt", 0, Rel, "plus", sign(lowerSlash(subsetEq, true))},
	{"uni2ACB.alt", 0, Rel, "plus", sign(lowerSlash(over(gapSubset, subset, lowBar2, false), false))},
	{"uni2ACC.alt", 0, Rel, "plus", sign(lowerSlash(over(gapSubset, subset, lowBar2, false), true))},
}, slashSizes()...)

// ArrowAxisShortRune is the code point of the dash from which pdfLaTeX builds
// \dashrightarrow and \dashleftarrow (arrows.go reserves it).
const ArrowAxisShortRune = 0xE503

// dashSign draws the dash of the dashed arrows: a piece of the shaft of → on
// the axis, dashInk long, with half of dashGap of white on each side.
func dashSign(r *roman) (outline.Path, float64) {
	path := outline.Path{box(0, -r.p.Punct.MathThick/2, dashInk, r.p.Punct.MathThick/2)}
	return withSides(shifted(path, 0, r.p.Punct.MathAxis), dashGap/2, dashGap/2)
}

// frownOf returns the construction of ⌢ with the ink width of the plus
// times share, rising by a quarter of its width.
func frownOf(share float64) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		return arcOf(r, math.Round(share*r.p.Punct.MathWidth), 0.25)
	}
}

// arcOf draws an arc of the rule w wide whose middle rises by rise times w
// over its ends, the ends cut upright, centred on the line through the ends.
func arcOf(r *roman, w, rise float64) outline.Path {
	t := r.p.Punct.MathThick
	s := rise * w
	half := w/2 - t/2
	rad := (half*half + s*s) / (2 * s)
	a := math.Asin(half/rad) * 180 / math.Pi
	return glyphs.Stroke([]glyphs.Station{
		{X: -half, Y: 0, Dir: a, W: t, K: -1 / rad},
		{X: 0, Y: s, Dir: 0, W: t, K: -1 / rad},
		{X: half, Y: 0, Dir: -a, W: t, K: -1 / rad},
	})
}

// asymp draws ≍: an arc of the rule rising by asympBow of the width of the
// plus under its ends over one which falls by as much, the white between
// their middles that of the equals.
func asymp(r *roman) outline.Path {
	p := r.p.Punct
	w := p.MathWidth
	up := arcOf(r, w, asympBow)
	s := asympBow * w // the rise of the centre line
	pitch := p.EqualsGap + p.MathThick
	return join(shifted(mirroredY(up, 0), 0, pitch/2+s), shifted(up, 0, -pitch/2-s))
}

// aboveEquals draws ≐ ("d"), ≗ ("c") or ≜ ("t"): the equals with a dot, a
// small ring or a small triangle above it, the white of ± between them, in
// the middle.
func aboveEquals(kind byte) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		t := p.MathThick
		d := dotRadius(r)
		bars := equalsBars(r)
		y0 := (p.EqualsGap+t)/2 + t/2 + pmGap(r)
		var mark outline.Path
		switch kind {
		case 'd':
			mark = shifted(dotAt(r, 0, 0), 0, y0+d)
		case 'c':
			rad := math.Round(ringAbove * d / 2)
			mark = ring(pt(0, y0+rad), rad, math.Round(aboveStroke*t))
		default:
			w := math.Round(triAbove * d)
			h := math.Round(w * 0.866)
			pts := []outline.Point{pt(-w/2, y0), pt(w/2, y0), pt(0, y0+h)}
			mark = framePolygon(pts, math.Round(aboveStroke*t))
		}
		return join(bars[0], bars[1], mark)
	}
}

// supsetNeq draws ⊋: ⊇ with the solidus of ⊊ across its bar, the lean kept.
func supsetNeq(r *roman) outline.Path {
	t, w := r.p.Punct.MathThick, r.p.Punct.MathWidth
	y := -setHeight/2 - subsetGap - t/2
	return glyphs.Union(mirroredX(subsetEq(r), 0), solidus(r, -w/2, y, t+1.5*subsetGap))
}

// supsetNeqSign places ⊋ where ⊇ stands.
func supsetNeqSign(r *roman) (outline.Path, float64) {
	_, y0, _, y1 := subsetEq(r).BBox()
	return signSides(r, shifted(supsetNeq(r), 0, math.Round(r.p.Punct.MathAxis-(y0+y1)/2)))
}

// sqcup draws ⊔: a stroke of the rule down the left side, along the bottom
// and up the right side with square corners, as wide and as high as ∪.
func sqcup(r *roman) outline.Path { return sqcupOf(r, cupWidth, cupHeight) }

// sqcupOf draws ⊔ with the ink w wide and h high, centred on (0, 0).
func sqcupOf(r *roman, w, h float64) outline.Path {
	t := r.p.Punct.MathThick
	return outline.Path{polygon(
		pt(0, h/2), pt(0, -h/2), pt(w, -h/2), pt(w, h/2),
		pt(w-t, h/2), pt(w-t, -h/2+t), pt(t, -h/2+t), pt(t, h/2))}
}

// uplus draws ⊎: ∪ with a plus of the rule in its bowl, the white of ⊆ from
// the bottom of the bowl.
func uplus(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	c := cup(r)
	_, y0, _, _ := c.BBox()
	half := math.Round(plusInCup * (cupWidth - 2*t) / 2)
	yc := y0 + t + subsetGap + half
	xm := cupWidth / 2
	plus := outline.Path{box(xm-half, yc-t/2, xm+half, yc+t/2), box(xm-t/2, yc-half, xm+t/2, yc+half)}
	return glyphs.Union(c, plus)
}

// models draws ⊧: the bar of ⊢ and the two bars of the equals as long as
// those of ⊨ after the white of the equals, not joined to it.
func models(r *roman) outline.Path {
	p := r.p.Punct
	t, w := p.MathThick, p.MathWidth
	pitch := p.EqualsGap + t
	gap := math.Round(0.6 * p.EqualsGap)
	l := math.Round(perpHeight * w)
	parts := []outline.Path{{box(0, -w/2, t, w/2)}}
	for i := range 2 {
		y := (0.5 - float64(i)) * pitch
		parts = append(parts, outline.Path{box(t+gap, y-t/2, l, y+t/2)})
	}
	return join(parts...)
}

// bowtie draws ⋈: two triangles of ⊲ framed with the rule, pointing at each
// other with their tips on one point, bowtieHeight of ⊂ high.
func bowtie(r *roman) outline.Path {
	h := math.Round(bowtieHeight * setHeight)
	w := math.Round(bowtieWidth * r.p.Punct.MathWidth)
	t := r.p.Punct.MathThick
	pts := triangle(w, h) // pointing left, its tip at -w/2
	// the tips overlap by half the rule, so that the frames join
	left := framePolygon(shiftPoints(turnPoints(pts, 2), -w/2+t/2), t)
	right := framePolygon(shiftPoints(pts, w/2-t/2), t)
	return glyphs.Union(left, right)
}

// shiftPoints returns the points moved dx to the right.
func shiftPoints(pts []outline.Point, dx float64) []outline.Point {
	out := make([]outline.Point, len(pts))
	for i, q := range pts {
		out[i] = pt(q.X+dx, q.Y)
	}
	return out
}

// dotsTriangle draws ∴ (up) or ∵: three full stops at the corners of an
// equilateral triangle whose side is the pitch of the ellipsis.
func dotsTriangle(up bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		pitch := r.p.DotsAdvance()
		h := pitch * math.Sqrt(3) / 2
		s := 1.0
		if !up {
			s = -1
		}
		return join(dotAt(r, 0, s*h/2), dotAt(r, -pitch/2, -s*h/2), dotAt(r, pitch/2, -s*h/2))
	}
}

// angleSign draws ∠: the level bar and the diagonal of ∡ without its arc.
func angleSign(r *roman) outline.Path {
	path, _, _ := angleStrokes(r)
	return path
}

// existsNegated draws ∄: ∃ crossed by the solidus of the negations, which
// reaches beyond ∃ as far as it can without making the ink wider than that
// of ∃, at most as far as the solidus of the other negations; the ink stands
// where that of ∃ stands, with the advance of ∃.
func existsNegated(r *roman) (outline.Path, float64) {
	e, adv := exists(r)
	x0, y0, x1, y1 := e.BBox()
	floor := math.Max(design.ClearanceFloor(r.p)+1, r.p.Punct.MathThick-1)
	// The solidus moves to the left, the least number of units which leaves no
	// white narrower than the stroke of the rule, as the regular has none:
	// where it runs along the stem within a few degrees it would fill the
	// counters.  Where that makes the ink wider than that of ∃ for every
	// length of the solidus, the clear one of the greatest length stands.
	var neg, wide outline.Path
	for over := negOver; over >= 4; over -= 4 {
		n := solidus(r, (x0+x1)/2, (y0+y1)/2, y1-y0+2*over)
		var u outline.Path
		for dx := 0.0; dx >= -80; dx-- {
			c := crossedBy(e, shifted(n, dx, 0))
			if d, _, _ := c.Round().MinDistance(design.SlitRatio); d >= floor {
				u = c
				break
			}
		}
		if u == nil {
			continue
		}
		if wide == nil {
			wide = u
		}
		if n0, _, n1, _ := u.BBox(); n1-n0 <= x1-x0+0.5 {
			neg = u
			break
		}
	}
	if neg == nil {
		neg = wide
	}
	n0, _, n1, _ := neg.BBox()
	return shifted(neg, math.Round((x0+x1-n0-n1)/2), 0), adv
}

// blackSquare draws ■: □ filled.
func blackSquare(r *roman) (outline.Path, float64) {
	p := r.p
	w := p.Punct.MathWidth
	return centredIn(outline.Path{box(0, 0, w, w)}, p.MathAdvance()), p.MathAdvance()
}

// squareDotPath draws ⬝: a square of squareDot of the ink width of the full
// stop, centred on y = 0.
func squareDotPath(r *roman) outline.Path {
	s := math.Round(squareDot * inkWidth(dotAt(r, 0, 0)))
	return outline.Path{box(-s/2, -s/2, s/2, s/2)}
}

// slashedZeroPath draws the second form of ∅: the zero of the figures of the
// regular crossed by the slash of ∅.
func slashedZeroPath(r *roman) outline.Path {
	p := r.p
	zero, _ := r.get("zero")
	x0, y0, x1, y1 := zero.BBox()
	zero = shifted(zero, -(x0+x1)/2, -(y0+y1)/2)
	t := p.Punct.MathThick
	a := emptySlash * math.Pi / 180
	sw := math.Round(emptySlashWeight*t) / math.Cos(a)
	h := (y1-y0)/2 + emptyReach
	run := h * math.Tan(a)
	slash := outline.Path{polygon(pt(-run-sw/2, -h), pt(-run+sw/2, -h), pt(run+sw/2, h), pt(run-sw/2, h))}
	return glyphs.Union(zero, slash)
}

// setminusSmall draws the second form of ∖: the backslash of ∖
// smallSetminus as high, on the axis, with the side spaces of the backslash.
func setminusSmall(r *roman) (outline.Path, float64) {
	p := r.p
	h := math.Round(smallSetminus * setminusHeight)
	a := p.Punct.SlashAngle * math.Pi / 180
	w := p.Punct.SlashThick / math.Cos(a)
	run := h * math.Tan(a)
	y0, y1 := p.Punct.MathAxis-h/2, p.Punct.MathAxis+h/2
	slash := outline.Path{polygon(pt(0, y0), pt(w, y0), pt(run+w, y1), pt(run, y1))}
	return withSides(mirroredX(slash, 0), p.Punct.Backslash.Left, p.Punct.Backslash.Right)
}

// proptoSecond draws the second form of ∝: the construction of ∝ lower, wider
// in the loop.
func proptoSecond(r *roman) outline.Path {
	return proptoOf(r, varProptoWidth, varProptoHeight, varProptoLoop)
}

// thickened returns the construction run with the rule thickWave times as
// thick.
func thickened(draw func(r *roman) outline.Path) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		q := r.p
		q.Punct.MathThick = math.Round(thickWave * q.Punct.MathThick)
		return draw(newRoman(q))
	}
}

// shortBars draws the second form of ∣ (or of ∥, with parallel set): the bar
// of the regular shortBar as high, centred on the axis, with its side
// spaces.
func shortBars(parallelBars bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		path, adv := r.get("bar")
		if parallelBars {
			path, adv = parallel(r)
		}
		x0, y0, x1, y1 := path.BBox()
		h := math.Round(shortBar * (y1 - y0))
		yc := r.p.Punct.MathAxis
		out := outline.Path{}
		for _, ct := range path {
			cx0, _, cx1, _ := outline.Path{ct}.BBox()
			out = append(out, box(cx0, yc-h/2, cx1, yc+h/2))
		}
		return withSides(out, x0, adv-x1)
	}
}

// barNegationOf is barNegation with short bars.
func barNegationOf(parallelBars bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		bars, _ := shortBars(parallelBars)(r)
		x0, _, x1, _ := bars.BBox()
		sl := solidus(r, 0, 0, x1-x0+2*negOver)
		sl = mapPoints(sl, func(q outline.Point) outline.Point { return pt(q.Y, q.X) })
		for i := range sl {
			sl[i] = reversed(sl[i])
		}
		path := glyphs.Union(bars, shifted(sl, (x0+x1)/2, r.p.Punct.MathAxis))
		return withSides(path, r.p.Punct.MathSide, r.p.Punct.MathSide)
	}
}

// overUpright is over with an upright stroke of the rule through the bars of
// the lower part instead of the solidus, as for ≨ (or, with mirror set, ≩),
// reaching 0.75 of subsetGap beyond them, as the solidus of ≨ does, and
// never touching the upper part.
func overUpright(gap func(r *roman) float64, top func(r *roman) outline.Path, low func(r *roman, top outline.Path) outline.Path, mirror bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		tp := top(r)
		lp := low(r, tp)
		g := gap(r)
		_, ty0, _, _ := tp.BBox()
		_, _, _, ly1 := lp.BBox()
		tp = shifted(centredX(tp, 0), 0, -ty0+g/2)
		lp = shifted(centredX(lp, 0), 0, -ly1-g/2)
		x0, y0, x1, y1 := lp.BBox()
		t := r.p.Punct.MathThick
		xm := (x0 + x1) / 2
		reach := math.Min(1.5*subsetGap/2, g/2-r.p.Punct.MathThick/4)
		path := join(tp, glyphs.Union(lp, outline.Path{box(xm-t/2, y0-reach, xm+t/2, y1+reach)}))
		if mirror {
			path = mirroredX(path, 0)
		}
		return path
	}
}

// lowerSlash returns the sign drawn by draw (mirrored if mirror is set) with
// the solidus of the negations across its bars and its lower arm, from
// vertNegOver of the white between the bars below the lowest bar up to the
// middle of its ink, the axis, as the second forms of ⊊ ⊋ ⫋ ⫌; the lean
// stays when the sign is mirrored.
func lowerSlash(draw func(r *roman) outline.Path, mirror bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		path := draw(r)
		if mirror {
			path = mirroredX(path, 0)
		}
		x0, y0, x1, y1 := path.BBox()
		ym := (y0 + y1) / 2
		lo := y0 - math.Round(vertNegOver*subsetGap)
		return crossedBy(path, solidus(r, (x0+x1)/2, (lo+ym)/2, ym-lo))
	}
}
