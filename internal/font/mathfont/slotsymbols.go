// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The ordinary symbols of the slots of the maths encodings: the turned
// capitals, three Hebrew letters, angles, corners, triangles, diamonds and
// lozenges, the large circle, the large star, the card suits, the musical
// signs, the check mark and the Maltese cross, the circled R and S, the
// diagonals and the large solidi.  They are drawn with the rule of the signs
// as their stroke, the Hebrew letters and the bars of the sharp with the stem
// of the capitals.
const (
	// bethWidth, gimelWidth and dalethWidth are the ink widths of ℶ, ℷ and ℸ
	// over the cap height and hebJut the reach of their bars beyond the
	// upright, over the cap height; their
	// heavy strokes are the capital stem, their light ones the rule.
	bethWidth, gimelWidth, dalethWidth = 0.66, 0.46, 0.62
	hebJut                             = 0.10
	// gimelFoot is the level run of the foot of ℷ over the capital stem and
	// gimelRise the height at which it meets the upright over the cap height.
	gimelFoot = 1.3
	gimelRise = 0.55
	// angleArc is the outer radius of the arc of ∡ over its width.
	angleArc = 0.62
	// cornerArm is the length of the arms of ⌜ ⌝ ⌞ ⌟ over the cap height.
	cornerArm = 0.38
	// diagonalSpan is the height and width of ╱ and ╲, which reach
	// diagonalDrop below the baseline.
	diagonalSpan = 900.0
	diagonalDrop = 200.0
	// diamondShare is the half diagonal of ⋄ over the width of the plus;
	// lozengeWidth and lozengeHeight the half diagonals of ◊ and ⧫, and
	// suitWidth and suitHeight those of ♢.
	diamondShare                = 0.55
	lozengeWidth, lozengeHeight = 0.30, 0.58
	suitWidth, suitHeight       = 0.38, 0.50
	// bigCircle is the outer diameter of ○ over the width of the plus.
	bigCircle = 1.3
	// bigStar is the width of ★ over that of the plus.
	bigStar = 0.95
	// heartRadius, heartSpread and heartDepth shape ♡: the radius of its
	// lobes, the distance of their centres from the middle and of the point
	// below them, over the width of the plus.
	heartRadius = 0.33
	heartSpread = 0.17
	heartDepth  = 0.59
	// heartSide is the radius of the lower edges of ♡ over the width of
	// the plus.
	heartSide = 0.60
	// spadeRadius, spadeSpread, spadeDepth and spadeSide shape the body of
	// ♠ as the heart* constants shape ♡.
	spadeRadius = 0.27
	spadeSpread = 0.17
	spadeDepth  = 0.62
	spadeSide   = 0.62
	// musicHeight is the height of ♯ and ♮ over the cap height.
	musicHeight = 1.2
	// maltese is the width of ✠ over that of the plus.
	maltese = 0.95
	// bigSlash is the height of the first larger sizes of the slash and the
	// backslash.
	bigSlash = 1200.0
)

// symbolSides places a drawing with MathSide on each side.
func symbolSides(r *roman, path outline.Path) (outline.Path, float64) {
	return withSides(path, r.p.Punct.MathSide, r.p.Punct.MathSide)
}

// onBaseline returns the construction moved to stand on the baseline, with
// MathSide on each side.
func onBaseline(draw func(r *roman) outline.Path) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		path := draw(r)
		_, y0, _, _ := path.BBox()
		return symbolSides(r, shifted(path, 0, -y0))
	}
}

// axisSymbol returns the construction with its ink centred on the axis, with
// MathSide on each side.
func axisSymbol(draw func(r *roman) outline.Path) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) { return symbolSides(r, onAxisPath(r, draw(r))) }
}

// turnedCapital draws Ⅎ or ⅁: the capital of the regular turned through
// half a turn, standing on the baseline, with the side spaces of the capital
// exchanged.
func turnedCapital(name string) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		path, adv := r.get(name)
		x0, y0, x1, y1 := path.BBox()
		t := turned(path, (x0+x1)/2, (y0+y1)/2)
		_, ty0, _, _ := t.BBox()
		return withSides(shifted(t, 0, -ty0), adv-x1, x0)
	}
}

// backEpsilon draws ϶: ∋ of the height of the x-height of the regular,
// standing on the baseline.
func backEpsilon(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	h := r.p.XHeight
	w := math.Round(0.8 * h)
	bar := outline.Path{box(t/2, -t/2, w-t, t/2)}
	return mirroredX(glyphs.Union(subsetOf(r, h, w), bar), 0)
}

// beth draws ℶ: a heavy top and bottom bar, the bottom one jutting to the
// right, joined by a light upright on the right.
func beth(r *roman) outline.Path {
	p := r.p
	h, th, sv := p.CapHeight, p.Caps.Stem, p.Punct.MathThick
	w := math.Round(bethWidth * h)
	j := math.Round(hebJut * h)
	return outline.Path{polygon(pt(0, 0), pt(w+j, 0), pt(w+j, th), pt(w, th), pt(w, h), pt(0, h),
		pt(0, h-th), pt(w-sv, h-th), pt(w-sv, th), pt(0, th))}
}

// daleth draws ℸ: a heavy top bar and a light upright down from near its
// right end.
func daleth(r *roman) outline.Path {
	p := r.p
	h, th, sv := p.CapHeight, p.Caps.Stem, p.Punct.MathThick
	w := math.Round(dalethWidth * h)
	j := math.Round(hebJut * h)
	return outline.Path{polygon(pt(w-j-sv, 0), pt(w-j, 0), pt(w-j, h-th), pt(w, h-th), pt(w, h),
		pt(0, h), pt(0, h-th), pt(w-j-sv, h-th))}
}

// gimel draws ℷ: a heavy top bar and a light upright down from its right
// end, as ℸ, and a heavy foot rising from the baseline at the left into the
// lower half of the upright, its foot cut level.
func gimel(r *roman) outline.Path {
	p := r.p
	h, th, sv := p.CapHeight, p.Caps.Stem, p.Punct.MathThick
	w := math.Round(gimelWidth * h)
	top := outline.Path{polygon(pt(w-sv, 0), pt(w, 0), pt(w, h), pt(0, h), pt(0, h-th), pt(w-sv, h-th))}
	run := gimelFoot * th
	xm := w - sv/2 // the foot ends in the middle of the upright
	ya := gimelRise * h
	yb := ya * (xm - run) / xm
	foot := outline.Path{polygon(pt(0, 0), pt(run, 0), pt(xm, yb), pt(xm, ya))}
	return glyphs.Union(top, foot)
}

// measuredAngle draws ∡: the angle of a level bar and a diagonal of the
// rule, as wide and as high as the ink of <, meeting at the bottom left, and
// an arc of the rule about their meeting point inside the angle, its ends in
// the middle of the two strokes.
func measuredAngle(r *roman) outline.Path {
	angle, w, a := angleStrokes(r)
	t := r.p.Punct.MathThick
	rad := angleArc * w
	e := math.Asin(t / 2 / rad)
	arc := arcBand(pt(0, 0), rad-t, rad, e, a-e)
	return glyphs.Union(angle, arc)
}

// angleStrokes returns the level bar and the diagonal of ∠ and ∡ with the
// width of the ink and the angle of the diagonal.
func angleStrokes(r *roman) (path outline.Path, w, a float64) {
	t := r.p.Punct.MathThick
	less, _ := r.get("less")
	lx0, ly0, lx1, ly1 := less.BBox()
	w, h := lx1-lx0, ly1-ly0
	a = math.Atan2(h, w)
	a = math.Atan2(h, w-t/math.Sin(a)) // the diagonal ends at the right edge
	run := t / math.Sin(a)
	xt := h / math.Tan(a)
	return outline.Path{polygon(pt(0, 0), pt(w, 0), pt(w, t), pt(run+t/math.Tan(a), t),
		pt(xt+run, h), pt(xt, h))}, w, a
}

// sphericalAngle draws ∢: the < of the regular with an arc of the rule
// about its vertex across both strokes.
func sphericalAngle(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	less, _ := r.get("less")
	x0, y0, x1, y1 := less.BBox()
	ym := (y0 + y1) / 2
	a := math.Atan2((y1-y0)/2, x1-x0)
	rad := 0.55 * (x1 - x0)
	return glyphs.Union(less, arcBand(pt(x0, ym), rad-t, rad, -a-0.3, a+0.3))
}

// corner draws ⌜ (top false: ⌞), the corner of two arms of the rule at the top
// left, at the cap height (on the baseline).
func corner(top bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		t := r.p.Punct.MathThick
		l := math.Round(cornerArm * r.p.CapHeight)
		path := outline.Path{polygon(pt(0, -l), pt(t, -l), pt(t, -t), pt(l, -t), pt(l, 0), pt(0, 0))}
		if top {
			return shifted(path, 0, r.p.CapHeight)
		}
		return mirroredY(path, 0)
	}
}

// cornerSign places the corner without moving it up or down.
func cornerSign(top, right bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		path := corner(top)(r)
		if right {
			path = mirroredX(path, 0)
		}
		return symbolSides(r, path)
	}
}

// diagonalLine draws ╱: a stroke of the rule with level ends across a
// square diagonalSpan wide, from diagonalDrop below the baseline.
func diagonalLine(r *roman) outline.Path {
	return outline.Path{diagonal(r, pt(0, -diagonalDrop), pt(diagonalSpan, diagonalSpan-diagonalDrop))}
}

// rhombus returns the construction of the rhombus with the half diagonals
// w and h, framed with the rule or filled.
func rhombus(w, h float64, filled bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		t := r.p.Punct.MathThick
		if filled {
			t = 0
		}
		return framePolygon([]outline.Point{pt(0, -h), pt(w, 0), pt(0, h), pt(-w, 0)}, t)
	}
}

// widthShare returns a length as a share of the width of the plus.
func widthShare(r *roman, s float64) float64 { return math.Round(s * r.p.Punct.MathWidth) }

// bigCircleDraw draws ○: a ring of the rule bigCircle as wide as the plus.
func bigCircleDraw(r *roman) outline.Path {
	return ring(pt(0, 0), widthShare(r, bigCircle)/2, r.p.Punct.MathThick)
}

// bigStarSign draws ★: the star of ⋆ bigStar as wide as the plus, the centre
// of its points on the axis.
func bigStarSign(r *roman) (outline.Path, float64) {
	return symbolSides(r, shifted(starOf(bigStar*r.p.Punct.MathWidth), 0, r.p.Punct.MathAxis))
}

// heartContour returns the outline of a heart: two lobes of the radius rad
// about (±d, 0) and, below them, two arcs of the radius side, each touching
// a lobe, which meet in a point on x = 0 depth below the centres; as one
// counter-clockwise contour.  The arc touches the lobe at the position angle
// th, which is returned for the inner edge.
func heartContour(rad, side, d, depth float64) (outline.Contour, float64) {
	c := pt(d, 0)
	// the centre of the side arc lies on the radius of the lobe through the
	// point of touch, side - rad further in
	at := func(th float64) (outline.Point, float64) {
		cs := pt(c.X-(side-rad)*math.Cos(th), c.Y-(side-rad)*math.Sin(th))
		y := cs.Y - math.Sqrt(side*side-cs.X*cs.X)
		return cs, y
	}
	lo, hi := -math.Pi/2, 0.0
	for range 60 {
		th := (lo + hi) / 2
		if _, y := at(th); y < -depth {
			hi = th
		} else {
			lo = th
		}
	}
	return heartWith(rad, side, d, lo)
}

// heartWith returns the heart of heartContour whose side arcs touch the lobes
// at the position angle th.
func heartWith(rad, side, d, th float64) (outline.Contour, float64) {
	c := pt(d, 0)
	cs := pt(c.X-(side-rad)*math.Cos(th), c.Y-(side-rad)*math.Sin(th))
	py := cs.Y - math.Sqrt(side*side-cs.X*cs.X)
	p := pt(0, py)
	ap := math.Atan2(p.Y-cs.Y, p.X-cs.X)
	yi := math.Sqrt(rad*rad - d*d)
	ti := math.Atan2(yi, -d) // the meeting of the lobes, from the right centre
	var segs []outline.Segment
	segs = append(segs, arcSegs(cs, side, ap, th)...)
	segs = append(segs, arcSegs(c, rad, th, ti)...)
	cl := pt(-d, 0)
	csl := pt(-cs.X, cs.Y)
	segs = append(segs, arcSegs(cl, rad, math.Pi-ti, math.Pi-th)...)
	segs = append(segs, arcSegs(csl, side, math.Pi-th, math.Pi-ap)...)
	segs[len(segs)-1].P3 = p
	return outline.Contour{Start: p, Segs: segs}, th
}

// heart draws ♡ (filled: the filled heart of ♠): its edges are circular arcs,
// the inner edge of ♡ concentric with the outer, the rule inside it.
func heart(filled bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		t := r.p.Punct.MathThick
		rad, d, depth := widthShare(r, heartRadius), widthShare(r, heartSpread), widthShare(r, heartDepth)
		side := heartSide * r.p.Punct.MathWidth
		outer, th := heartContour(rad, side, d, depth)
		if filled {
			return withExtremes(outline.Path{outer})
		}
		inner, _ := heartWith(rad-t, side-t, d, th)
		return withExtremes(outline.Path{outer, reversed(inner)})
	}
}

// suitStem returns the stem of ♠ and ♣: t wide from y = 0 down to y =
// -s*h, then flaring to the width w at y = -h.
func suitStem(t, w, h, s float64) outline.Path {
	if s == 0 {
		return outline.Path{polygon(pt(-w/2, -h), pt(w/2, -h), pt(t/2, 0), pt(-t/2, 0))}
	}
	return outline.Path{polygon(pt(-w/2, -h), pt(w/2, -h), pt(t/2, -s*h), pt(t/2, 0), pt(-t/2, 0), pt(-t/2, -s*h))}
}

// spade draws ♠: a heart of its own proportions turned upside down, with
// two distinct lobes and a point, on the stem of ♣, which flares only below
// the lobes.
func spade(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	rad, d, depth := widthShare(r, spadeRadius), widthShare(r, spadeSpread), widthShare(r, spadeDepth)
	body, _ := heartContour(rad, spadeSide*r.p.Punct.MathWidth, d, depth)
	h := mirroredY(withExtremes(outline.Path{body}), 0)
	return unionOf(h, suitStem(t, 1.5*rad, 1.75*rad, 0.6))
}

// club draws ♣: three discs and the stem of ♠.
func club(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	rad := widthShare(r, heartRadius) * 0.9
	o := 0.9 * rad
	disc := func(x, y float64) outline.Path { return outline.Path{circle(pt(x, y), rad, false)} }
	return unionOf(disc(0, o), disc(-o, -0.35*o), disc(o, -0.35*o), outline.Path{box(-t/2, -0.4*o, t/2, 0.4*o)},
		shifted(suitStem(t, 2*rad, 1.4*rad, 0), 0, -0.2*o))
}

// sharp draws ♯: two upright stems of the rule and two bars of the capital
// stem rising to the right across them.
func sharp(r *roman) outline.Path {
	p := r.p
	t, th := p.Punct.MathThick, p.Caps.Stem
	h := musicHeight * p.CapHeight / 2
	sx, bw, rise := 0.16*p.Punct.MathWidth, 0.3*p.Punct.MathWidth, 0.06*p.CapHeight
	bar := func(yc float64) outline.Path {
		return outline.Path{polygon(pt(-bw, yc-rise-th/2), pt(bw, yc+rise-th/2), pt(bw, yc+rise+th/2), pt(-bw, yc-rise+th/2))}
	}
	yb := 0.2 * p.CapHeight
	return glyphs.Union(outline.Path{box(-sx-t/2, -h, -sx+t/2, h-2*rise)}, outline.Path{box(sx-t/2, -h+2*rise, sx+t/2, h)},
		bar(yb), bar(-yb))
}

// natural draws ♮: the left stem of the rule from the top down to the lower
// bar, the right stem from the upper bar down to the bottom, and two parallel
// bars of the capital stem rising to the right between them, as one outline
// with the counter between the bars; the ends of the stems are cut along the
// outer edges of the bars.
func natural(r *roman) outline.Path {
	p := r.p
	t, th := p.Punct.MathThick, p.Caps.Stem
	h := musicHeight * p.CapHeight / 2
	sx, rise := 0.13*p.Punct.MathWidth, 0.04*p.CapHeight
	yb := 0.17 * p.CapHeight
	s := rise / sx
	// the lower and upper edges of the bar about yc
	lo := func(yc, x float64) float64 { return yc - th/2 + s*x }
	hi := func(yc, x float64) float64 { return yc + th/2 + s*x }
	xl0, xl1, xr0, xr1 := -sx-t/2, -sx+t/2, sx-t/2, sx+t/2
	outer := polygon(pt(xl0, h), pt(xl0, lo(-yb, xl0)), pt(xr0, lo(-yb, xr0)), pt(xr0, -h),
		pt(xr1, -h), pt(xr1, hi(yb, xr1)), pt(xl1, hi(yb, xl1)), pt(xl1, h))
	counter := polygon(pt(xl1, hi(-yb, xl1)), pt(xl1, lo(yb, xl1)), pt(xr0, lo(yb, xr0)), pt(xr0, hi(-yb, xr0)))
	return outline.Path{outer, counter}
}

// flat draws ♭: an upright stem of the rule from the baseline to the top of
// ♮ and a
// bowl of the rule from its middle round to the right and back to its foot.
func flat(r *roman) outline.Path {
	p := r.p
	t := p.Punct.MathThick
	h := p.Punct.MathAxis + musicHeight*p.CapHeight/2 // the top of ♮ and ♯
	stemPath := outline.Path{box(0, 0, t, h)}
	rad := 0.17 * h
	yc := 0.25 * h
	bowl := glyphs.Stroke([]glyphs.Station{
		{X: t / 2, Y: yc + rad, Dir: 0, W: t, K: -1 / rad},
		{X: t/2 + rad, Y: yc, Dir: 270, W: t, K: -1 / rad},
		{X: t / 2, Y: yc - rad, Dir: 180, W: t, K: -1 / rad},
	})
	return glyphs.Union(stemPath, bowl)
}

// check draws ✓: a short and a long stroke of the rule meeting at the
// bottom.
func check(r *roman) outline.Path {
	t := 1.2 * r.p.Punct.MathThick
	w := r.p.Punct.MathWidth
	v := pt(0.35*w, t/2)
	return glyphs.Union(outline.Path{slab(pt(0, 0.45*w), v, t)}, outline.Path{slab(v, pt(w, 1.05*w), t)})
}

// malteseCross draws ✠: four arms widening from the middle, each notched at
// its end, maltese as wide as the plus, as one contour.
func malteseCross(r *roman) outline.Path {
	rad := maltese * r.p.Punct.MathWidth / 2
	a, b, n := 0.6*r.p.Punct.MathThick, 0.42*rad, 0.22*rad
	arm := []outline.Point{pt(rad, -b), pt(rad-n, 0), pt(rad, b), pt(a, a)}
	var pts []outline.Point
	for k := range 4 {
		pts = append(pts, turnPoints(arm, k)...)
	}
	return outline.Path{polygon(pts...)}
}

// circledCapital draws Ⓡ or Ⓢ: the capital in the ring of ® of the
// regular (glyphs.CircledCapital).
func circledCapital(name string) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) { return glyphs.CircledCapital(r.p, name) }
}

// bigSolidus draws the first larger size of the slash: the solidus of the slash, bigSlash high, centred on
// the axis, with the side spaces of the slash.
func bigSolidus(r *roman) (outline.Path, float64) { return solidusSize(r, bigSlash, false) }

// bigBackslash draws the first larger size of the backslash: bigSolidus
// mirrored.
func bigBackslash(r *roman) (outline.Path, float64) { return solidusSize(r, bigSlash, true) }

// solidusSize draws the solidus of the slash h high, centred on the axis, its
// stroke grown with the height by the law of the delimiters (weightPower)
// from bigSlash, mirrored for the backslash, with the side spaces of the
// slash or of the backslash.
func solidusSize(r *roman, h float64, backslash bool) (outline.Path, float64) {
	p := r.p
	a := p.Punct.SlashAngle * math.Pi / 180
	w := p.Punct.SlashThick * math.Pow(h/bigSlash, weightPower) / math.Cos(a)
	run := h * math.Tan(a)
	y0 := p.Punct.MathAxis - h/2
	path := outline.Path{polygon(pt(0, y0), pt(w, y0), pt(run+w, y0+h), pt(run, y0+h))}
	if backslash {
		return withSides(mirroredX(path, 0), p.Punct.Backslash.Left, p.Punct.Backslash.Right)
	}
	return withSides(path, p.Punct.Slash.Left, p.Punct.Slash.Right)
}

// halfRing draws the hook of ↪ alone, open to the right, at the
// height at which ↪ has it: its lower arm on the axis.
func halfRing(r *roman) (outline.Path, float64) {
	t := r.p.Punct.MathThick
	h := hookTop + t/2
	path := subsetOf(r, h, h/2+t)
	_, y0, _, _ := path.BBox()
	return symbolSides(r, shifted(path, 0, r.p.Punct.MathAxis-t/2-y0))
}

func halfRingRight(r *roman) (outline.Path, float64) {
	path, _ := halfRing(r)
	return symbolSides(r, mirroredX(path, 0))
}

// backprime draws ‵: the prime mirrored, with its side spaces exchanged.
func backprime(r *roman) (outline.Path, float64) {
	path, adv := r.get("minute")
	x0, _, x1, _ := path.BBox()
	return withSides(mirroredX(path, 0), adv-x1, x0)
}

// tie draws the tie: ⌢ with its ink starting at the x-height.
func tie(r *roman) (outline.Path, float64) {
	path := frown(r)
	_, y0, _, _ := path.BBox()
	return symbolSides(r, shifted(path, 0, r.p.XHeight-y0))
}

// slotSymbolDerivations are the ordinary symbols of the slots, in the order
// of the font.
var slotSymbolDerivations = []derivation{
	{"arrowhookleft", ArrowHookLeftRune, Ord, "plus", halfRing},
	{"arrowhookright", ArrowHookRightRune, Ord, "plus", halfRingRight},
	{"uni03F6", 0x03F6, Ord, "plus", onBaseline(backEpsilon)},
	{"uni2035", 0x2035, Ord, "minute", backprime},
	{"tieaccentlowercase", TieAccentLowercaseRune, Ord, "plus", tie},
	{"uni2132", 0x2132, Ord, "F", turnedCapital("F")},
	{"uni2141", 0x2141, Ord, "G", turnedCapital("G")},
	{"uni2136", 0x2136, Ord, "plus", onBaseline(beth)},
	{"uni2137", 0x2137, Ord, "plus", onBaseline(gimel)},
	{"uni2138", 0x2138, Ord, "plus", onBaseline(daleth)},
	{"uni2221", 0x2221, Ord, "plus", onBaseline(measuredAngle)},
	{"uni2222", 0x2222, Ord, "plus", axisSymbol(sphericalAngle)},
	{"uni231C", 0x231C, Ord, "plus", cornerSign(true, false)},
	{"uni231D", 0x231D, Ord, "plus", cornerSign(true, true)},
	{"uni231E", 0x231E, Ord, "plus", cornerSign(false, false)},
	{"uni231F", 0x231F, Ord, "plus", cornerSign(false, true)},
	{"uni27CB", 0x27CB, Ord, "plus", func(r *roman) (outline.Path, float64) { return symbolSides(r, diagonalLine(r)) }},
	{"uni27CD", 0x27CD, Ord, "plus", func(r *roman) (outline.Path, float64) {
		return symbolSides(r, mirroredX(diagonalLine(r), 0))
	}},
	{"uni25B5", 0x25B5, Ord, "plus", axisSymbol(tri(triSmall*setHeight*0.866, triSmall*setHeight, 3, false))},
	{"uni25BF", 0x25BF, Ord, "plus", axisSymbol(tri(triSmall*setHeight*0.866, triSmall*setHeight, 1, false))},
	{"uni25B4", 0x25B4, Ord, "plus", axisSymbol(tri(triSmall*setHeight*0.866, triSmall*setHeight, 3, true))},
	{"uni25BE", 0x25BE, Ord, "plus", axisSymbol(tri(triSmall*setHeight*0.866, triSmall*setHeight, 1, true))},
	{"uni25C0", 0x25C0, Ord, "plus", axisSymbol(tri(triRelWidth*triBinShare*setHeight, triBinShare*setHeight, 0, true))},
	{"uni25B6", 0x25B6, Ord, "plus", axisSymbol(tri(triRelWidth*triBinShare*setHeight, triBinShare*setHeight, 2, true))},
	{"uni25BD", 0x25BD, Bin, "plus", axisSymbol(func(r *roman) outline.Path {
		w := widthShare(r, triBig)
		return tri(w*0.866, w, 1, false)(r)
	})},
	{"uni22C4", 0x22C4, Bin, "plus", axisSymbol(func(r *roman) outline.Path {
		d := widthShare(r, diamondShare)
		return rhombus(d, d, false)(r)
	})},
	{"uni25CA", 0x25CA, Ord, "plus", axisSymbol(func(r *roman) outline.Path {
		return rhombus(widthShare(r, lozengeWidth), widthShare(r, lozengeHeight), false)(r)
	})},
	{"uni29EB", 0x29EB, Ord, "plus", axisSymbol(func(r *roman) outline.Path {
		return rhombus(widthShare(r, lozengeWidth), widthShare(r, lozengeHeight), true)(r)
	})},
	{"uni2662", 0x2662, Ord, "plus", axisSymbol(func(r *roman) outline.Path {
		return rhombus(widthShare(r, suitWidth), widthShare(r, suitHeight), false)(r)
	})},
	{"uni25CB", 0x25CB, Bin, "plus", axisSymbol(bigCircleDraw)},
	{"uni2605", 0x2605, Ord, "plus", bigStarSign},
	{"uni2661", 0x2661, Ord, "plus", axisSymbol(heart(false))},
	{"uni2660", 0x2660, Ord, "plus", axisSymbol(spade)},
	{"uni2663", 0x2663, Ord, "plus", axisSymbol(club)},
	{"uni266D", 0x266D, Ord, "plus", onBaseline(flat)},
	{"uni266E", 0x266E, Ord, "plus", axisSymbol(natural)},
	{"uni266F", 0x266F, Ord, "plus", axisSymbol(sharp)},
	{"uni2713", 0x2713, Ord, "plus", onBaseline(check)},
	{"uni2720", 0x2720, Ord, "plus", axisSymbol(malteseCross)},
	{"uni24C7", 0x24C7, Ord, "registered", circledCapital("R")},
	{"uni24C8", 0x24C8, Ord, "registered", circledCapital("S")},
	{"slash.v1", 0, Ord, "slash", bigSolidus},
	{"backslash.v1", 0, Ord, "backslash", bigBackslash},
}

func init() {
	derivations = append(derivations, slotArrowDerivations...)
	derivations = append(derivations, slotRelationDerivations...)
	derivations = append(derivations, slotSymbolDerivations...)
}

func init() {
	mirrorLike["uni2132"] = true
	mirrorLike["uni2141"] = true
}
