// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The arrows of the slots of the maths encodings, made from the parts of →
// and ⇒ (arrows.go): turned by an eighth, negated by the solidus, with a
// second head, a tail, a loop, a squiggle or one barb (the harpoons), in
// pairs and threes, and bent round a half or nearly a whole circle.
const (
	// pairPitch is the distance between the shafts of a pair of arrows, as
	// ⇄ and ⇇; their heads are pairHead of the head of → high.
	pairPitch = 300.0
	pairHead  = 0.65
	// twoHeadPitch is the distance between the tips of the heads of ↞ over
	// the length of the head.
	twoHeadPitch = 0.75
	// tripleShare is the white between the shafts of ⇛ over that of the
	// equals.
	tripleShare = 0.82
	// loopTop is the top of the ink of the loop of ↬ over the cap height,
	// and loopWidth the width of the centre line of the loop over its
	// height.
	loopTop   = 0.88
	loopWidth = 1.05
	// curveRadius is the radius of the centre line of ↶ and ↷;
	// circleRadius that of ⥀ and ⥁, whose arc starts circleGap (radians)
	// past the top.
	curveRadius  = 260.0
	circleRadius = 270.0
	circleGap    = 1.25
	// squiggleHalf and squiggleAmp are the half period and the amplitude of
	// the centre line of the squiggle of ↝ and ↭.
	squiggleHalf = 200.0
	squiggleAmp  = 45.0
	// shWidth is the ink width of ↰ and ↱ and shDrop how far the stem
	// reaches below the shaft.
	shWidth = 500.0
	shDrop  = 480.0
	// halfArrowWidth is the ink width of the halfwidth arrows.
	halfArrowWidth = 560.0
)

// pairParts returns the parts of the arrows with the smaller head of the
// pairs.
func pairParts(r *roman) arrowParts {
	a := newArrowParts(r)
	p := r.p.Punct
	h := pairHead * headHeight / 2
	a.single = chevronOfLength(h, pairHead*headLength, barbBend*math.Pi/180, p.MathVertexFlat, math.Round(barbShare*p.MathThick))
	return a
}

// arrowLike wraps a construction of arrows whose shafts lie about y = 0 as
// a glyph: mirrored if mirror is set, turned counter-clockwise by turn
// (radians), its ink centred on the axis, with MathSide on each side.
func arrowLike(draw func(r *roman) outline.Path, mirror bool, turn float64) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		path := draw(r)
		if mirror {
			path = mirroredX(path, 0)
		}
		if turn != 0 {
			path = turnedBy(path, turn)
		}
		return withSides(onAxisPath(r, path), r.p.Punct.MathSide, r.p.Punct.MathSide)
	}
}

// shaftOnAxis wraps a construction of an arrow whose shaft lies about y = 0
// as a glyph: mirrored if mirror is set, the shaft on the axis, with
// MathSide on each side.
func shaftOnAxis(draw func(r *roman) outline.Path, mirror bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		path := draw(r)
		if mirror {
			path = mirroredX(path, 0)
		}
		return withSides(shifted(path, 0, r.p.Punct.MathAxis), r.p.Punct.MathSide, r.p.Punct.MathSide)
	}
}

// plain returns the construction of a plain arrow pointing right.
func plain(width float64, double, both bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path { return newArrowParts(r).arrow(width, double, both) }
}

// flipped returns the construction mirrored in a vertical line.
func flipped(draw func(r *roman) outline.Path) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := draw(r)
		x0, _, x1, _ := p.BBox()
		return mirroredX(p, (x0+x1)/2)
	}
}

// upsideDown returns the construction mirrored in the level line y = 0.
func upsideDown(draw func(r *roman) outline.Path) func(r *roman) outline.Path {
	return func(r *roman) outline.Path { return mirroredY(draw(r), 0) }
}

// twoHeads draws ↠: → with a second head twoHeadPitch of the length of the
// head behind the first.
func twoHeads(r *roman) outline.Path {
	a := newArrowParts(r)
	d := math.Round(twoHeadPitch * headLength)
	return glyphs.Union(a.arrow(arrowWidth, false, false), shifted(a.single.path(), arrowWidth-d, 0))
}

// tailed draws ↣: → with the head repeated at its tail, the tip of the
// tail on the shaft.
func tailed(r *roman) outline.Path {
	a := newArrowParts(r)
	tail := a.single.path()
	x0, _, _, _ := tail.BBox()
	tail = shifted(tail, -x0, 0)
	start := -x0 + a.single.shaftEnd(0, a.t/2)
	shaft := shifted(a.arrow(arrowWidth-start, false, false), start, 0)
	return glyphs.Union(tail, shaft)
}

// looped draws ↬: → as long as →, whose shaft runs back from the head to
// the tail and turns up into a round loop standing on it, its ink reaching
// up to loopTop; the stroke comes down out of the loop straight across the
// shaft and ends level with the lower barb of the head.  The quarter of the
// loop which leaves the shaft is hookStretch times as long as it is high, as
// the bends of the hook of ↪, and the quarter which comes down to the shaft
// runs down to its middle.
func looped(r *roman) outline.Path {
	a := newArrowParts(r)
	t := a.t
	rad := (loopTop*r.p.CapHeight - r.p.Punct.MathAxis - t/2) / 2 // half the height of the centre line of the loop
	xl := t / 2
	xm := xl + loopWidth*rad
	xr := xm + loopWidth*rad
	end := arrowWidth + a.single.shaftEnd(0, t/2)
	loop := glyphs.Stroke([]glyphs.Station{
		{X: end, Y: 0, Dir: 180, W: t, Flat: true},
		{X: xl + hookStretch*rad, Y: 0, Dir: 180, W: t},
		{X: xl, Y: rad, Dir: 90, W: t},
		{X: xm, Y: 2 * rad, Dir: 0, W: t},
		{X: xr, Y: 0, Dir: 270, W: t, Flat: true},
		{X: xr, Y: -a.single.h, Dir: 270, W: t},
	})
	return glyphs.Union(shifted(a.single.path(), arrowWidth, 0), loop)
}

// harpoonPath returns ⇀: a shaft of the rule from x = 0 to the tip at w and
// the upper barb of the head ch, as one contour.
func harpoonPath(ch chevron, t, w float64) outline.Path {
	ri := ch.r + ch.w
	var segs []outline.Segment
	segs = append(segs, outline.Segment{P3: pt(0, -t/2)}, outline.Segment{P3: pt(0, ch.f/2)})
	segs = append(segs, arcSegs(ch.c, ch.r, ch.t0, ch.t1)...)
	segs = append(segs, outline.Segment{P3: pt(ch.c.X+ri*math.Cos(ch.t1), ch.c.Y+ri*math.Sin(ch.t1))})
	segs = append(segs, arcSegs(ch.c, ri, ch.t1, ch.innerAngle(t/2))...)
	segs = append(segs, outline.Segment{P3: pt(-w, t/2)}, outline.Segment{P3: pt(-w, -t/2)})
	return shifted(outline.Path{{Start: pt(-w, -t/2), Segs: segs}}, w, 0)
}

// harpoon draws ⇀, the barb above the shaft, arrowWidth wide.
func harpoon(r *roman) outline.Path {
	a := newArrowParts(r)
	return harpoonPath(a.single, a.t, a.length(arrowWidth))
}

// pairOf returns the construction of two arrows above each other, their
// shafts pitch apart about y = 0.
func pairOf(pitch float64, top, bottom func(r *roman) outline.Path) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		return join(shifted(top(r), 0, pitch/2), shifted(bottom(r), 0, -pitch/2))
	}
}

// pairArrow returns → with the head of the pairs.
func pairArrow(r *roman) outline.Path { return pairParts(r).arrow(arrowWidth, false, false) }

// harpoonPair returns the construction of two harpoons at the pitch of the
// bars of the equals.
func harpoonPair(top, bottom func(r *roman) outline.Path) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		return pairOf(p.EqualsGap+p.MathThick, top, bottom)(r)
	}
}

// triple draws ⇛: three shafts tripleShare of the white of the equals apart,
// with the head of ⇒ grown by as much as the shafts reach further out.
func triple(r *roman) outline.Path {
	a := newArrowParts(r)
	p := r.p.Punct
	t := a.t
	q := math.Round(tripleShare*p.EqualsGap) + t
	grow := q + t/2 - (a.gap/2 + t)
	ch := newChevron(a.double.h+grow, a.single.a0, a.single.a1, p.MathVertexFlat, a.single.w)
	parts := []outline.Path{shifted(ch.path(), arrowWidth, 0)}
	for _, y := range []float64{-q, 0, q} {
		lo, hi := y-t/2, y+t/2
		var end float64
		switch {
		case y > 0:
			end = ch.shaftEnd(lo, hi)
		case y < 0:
			end = ch.shaftEnd(-hi, -lo)
		default:
			end = ch.shaftEnd(0, t/2)
		}
		parts = append(parts, outline.Path{box(0, lo, arrowWidth+end, hi)})
	}
	return glyphs.Union(parts...)
}

// shArrow draws ↱: → shWidth wide whose tail turns down at a right angle
// into a stem of the rule shDrop below the shaft.
func shArrow(r *roman) outline.Path {
	a := newArrowParts(r)
	t := a.t
	xe := shWidth + a.single.shaftEnd(0, t/2)
	ell := outline.Path{polygon(pt(0, -shDrop), pt(t, -shDrop), pt(t, -t/2), pt(xe, -t/2), pt(xe, t/2), pt(0, t/2))}
	return glyphs.Union(shifted(a.single.path(), shWidth, 0), ell)
}

// curved draws ↷: a stroke of the rule round the upper half of a circle
// from the left, into the head of → pointing down at the right.
func curved(r *roman) outline.Path {
	a := newArrowParts(r)
	t, rad := a.t, curveRadius
	// the circle stands on the ends of the barbs, and the stroke runs
	// straight down from it into the head
	yb := 0.6 * headLength
	arc := glyphs.Stroke([]glyphs.Station{
		{X: -rad, Y: yb, Dir: 90, W: t, K: -1 / rad},
		{X: 0, Y: yb + rad, Dir: 0, W: t, K: -1 / rad},
		{X: rad, Y: yb, Dir: 270, W: t, Flat: true},
		{X: rad, Y: 0, Dir: 270, W: t},
	})
	se := a.single.shaftEnd(0, t/2)
	head := shifted(rotated(a.single.path(), pt(0, 0), -math.Pi/2), rad, se)
	return glyphs.Union(arc, head)
}

// circleArrow draws ⥁: a stroke of the rule clockwise round a circle from
// circleGap past the top, nearly a whole turn, ending at the top in the head
// of the pairs pointing right.
func circleArrow(r *roman) outline.Path {
	a := pairParts(r)
	t, rad := a.t, circleRadius
	start := 90 - circleGap*180/math.Pi
	var sts []glyphs.Station
	for _, deg := range []float64{start, 0, -90, -180, -270} {
		th := deg * math.Pi / 180
		sts = append(sts, glyphs.Station{X: rad * math.Cos(th), Y: rad * math.Sin(th), Dir: deg - 90, W: t, K: -1 / rad})
	}
	se := a.single.shaftEnd(0, t/2)
	head := shifted(a.single.path(), -se, rad)
	return glyphs.Union(glyphs.Stroke(sts), head)
}

// squiggleStations returns the stations of a centre line which leaves the
// level at x0, waves through n crests and troughs squiggleHalf apart with
// the amplitude squiggleAmp, and returns to the level n+1 half periods
// later.
func squiggleStations(x0 float64, n int, t float64) []glyphs.Station {
	h, amp := squiggleHalf, squiggleAmp
	k := amp * (math.Pi / h) * (math.Pi / h)
	phi := math.Atan(amp*math.Pi/h) * 180 / math.Pi
	sts := []glyphs.Station{{X: x0, Y: 0, Dir: 0, W: t}}
	sign := 1.0
	for i := 1; i <= n; i++ {
		x := x0 + float64(i)*h
		sts = append(sts, glyphs.Station{X: x, Y: sign * amp, Dir: 0, W: t, K: -sign * k})
		if i < n {
			sts = append(sts, glyphs.Station{X: x + h/2, Y: 0, Dir: -sign * phi, W: t})
		}
		sign = -sign
	}
	return append(sts, glyphs.Station{X: x0 + float64(n+1)*h, Y: 0, Dir: 0, W: t})
}

// squiggled draws ↝ (both false) or ↭: the shaft of → with the squiggle of
// n crests and troughs in its middle.
func squiggled(n int, both bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		a := newArrowParts(r)
		t := a.t
		se := a.single.shaftEnd(0, t/2)
		w := float64(n+1)*squiggleHalf + 2*headLength
		if !both {
			w = float64(n+1)*squiggleHalf + headLength + 2*t
		}
		x0 := 0.0
		start := []glyphs.Station{}
		if both {
			x0 = headLength
			start = []glyphs.Station{{X: -se, Y: 0, Dir: 0, W: t, Flat: true}}
		}
		sts := append(start, squiggleStations(x0, n, t)...)
		sts[len(sts)-1].Flat = true
		sts = append(sts, glyphs.Station{X: w + se, Y: 0, Dir: 0, W: t})
		parts := []outline.Path{glyphs.Stroke(sts), shifted(a.single.path(), w, 0)}
		if both {
			parts = append(parts, mirroredX(a.single.path(), 0))
		}
		return glyphs.Union(parts...)
	}
}

// multimap draws ⊸: a shaft of the rule into the ring of ∘ on its right.
func multimap(r *roman) outline.Path {
	rad := math.Round(circShare*r.p.Punct.MathWidth) / 2
	t := r.p.Punct.MathThick
	w := arrowWidth - 2*rad
	return glyphs.Union(outline.Path{box(0, -t/2, w+t/2, t/2)}, ring(pt(w+rad, 0), rad, t))
}

// lonelyHead draws the head of → pointing up (OMX slot 0x78) or down with the
// stub of its shaft, which reaches from the ends of the barbs to the
// crotch, so that the extender (arrowExt) set below it joins it; the ink
// starts on the baseline.
func lonelyHead(up bool) func(r *roman) (outline.Path, float64) {
	return headPiece(false, up)
}

// doubleHead is lonelyHead for the head of ⇒ with the stubs of its two
// shafts (OMX slots 0x7E and 0x7F).
func doubleHead(up bool) func(r *roman) (outline.Path, float64) {
	return headPiece(true, up)
}

func headPiece(double, up bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		a := newArrowParts(r)
		ch := a.single
		if double {
			ch = a.double
		}
		path := ch.path()
		x0, _, _, _ := path.BBox()
		for _, s := range a.shafts(double) {
			path = glyphs.Union(path, outline.Path{box(x0, s[0], ch.shaftEnd(a.shaftSpan(double)), s[1])})
		}
		turn := math.Pi / 2
		if !up {
			turn = -turn
		}
		path = rotated(path, pt(0, 0), turn)
		// The piece stands on the baseline, as the other parts of the
		// assemblies do, so that the parts of the MATH table stack by their ink.
		_, y0, _, _ := path.BBox()
		return signSides(r, shifted(path, 0, -y0))
	}
}

// arrowExt draws the extender of the vertical arrows: the shaft of ↑ (or the
// two shafts of ⇑ if double is set) extender long, on the same line as the
// shaft of the head piece.
func arrowExt(double bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		head, adv := headPiece(double, true)(r)
		x0, _, x1, _ := head.BBox()
		xm := (x0 + x1) / 2
		a := newArrowParts(r)
		var path outline.Path
		for _, s := range a.shafts(double) {
			path = append(path, box(xm+s[0], 0, xm+s[1], extender))
		}
		return path, adv
	}
}

// shafts returns the edges across of the shafts of an arrow about its axis.
func (a arrowParts) shafts(double bool) [][2]float64 {
	if double {
		return [][2]float64{{-a.gap/2 - a.t, -a.gap / 2}, {a.gap / 2, a.gap/2 + a.t}}
	}
	return [][2]float64{{-a.t / 2, a.t / 2}}
}

// slotArrowDerivations are the arrows of the slots, in the order of the
// font.
var slotArrowDerivations = []derivation{
	{"uni2196", 0x2196, Rel, "minus", arrowLike(plain(arrowWidth, false, false), false, 3*math.Pi/4)},
	{"uni219A", 0x219A, Rel, "minus", arrowLike(negatedClear(flipped(plain(arrowWidth, false, false))), false, 0)},
	{"uni21AE", 0x21AE, Rel, "minus", arrowLike(negatedClear(plain(arrowWidth, false, true)), false, 0)},
	{"uni21CD", 0x21CD, Rel, "minus", arrowLike(negatedClear(flipped(plain(arrowWidth, true, false))), false, 0)},
	{"uni21CE", 0x21CE, Rel, "minus", arrowLike(negatedClear(plain(arrowWidth, true, true)), false, 0)},
	{"uni21D5", 0x21D5, Rel, "minus", arrowSign(plainArrow(arrowWidth, true, true), false, 1)},
	{"uni219E", 0x219E, Rel, "minus", arrowLike(twoHeads, true, 0)},
	{"uni21A3", 0x21A3, Rel, "minus", arrowLike(tailed, false, 0)},
	{"uni21A2", 0x21A2, Rel, "minus", arrowLike(tailed, true, 0)},
	{"uni21AC", 0x21AC, Rel, "minus", shaftOnAxis(looped, false)},
	{"uni21AB", 0x21AB, Rel, "minus", shaftOnAxis(looped, true)},
	{"uni21DD", 0x21DD, Rel, "minus", arrowLike(squiggled(2, false), false, 0)},
	{"uni21AD", 0x21AD, Rel, "minus", arrowLike(squiggled(2, true), false, 0)},
	{"uni21B1", 0x21B1, Rel, "minus", arrowLike(shArrow, false, 0)},
	{"uni21B0", 0x21B0, Rel, "minus", arrowLike(shArrow, true, 0)},
	{"uni21B7", 0x21B7, Rel, "minus", arrowLike(curved, false, 0)},
	{"uni21B6", 0x21B6, Rel, "minus", arrowLike(curved, true, 0)},
	{"uni21BB", 0x21BB, Rel, "minus", arrowLike(circleArrow, false, 0)},
	{"uni21BA", 0x21BA, Rel, "minus", arrowLike(circleArrow, true, 0)},
	{"uni21C1", 0x21C1, Rel, "minus", shaftOnAxis(upsideDown(harpoon), false)},
	{"uni21BC", 0x21BC, Rel, "minus", shaftOnAxis(harpoon, true)},
	{"uni21BD", 0x21BD, Rel, "minus", shaftOnAxis(upsideDown(harpoon), true)},
	{"uni21BE", 0x21BE, Rel, "minus", arrowLike(upsideDown(harpoon), false, math.Pi/2)},
	{"uni21BF", 0x21BF, Rel, "minus", arrowLike(harpoon, false, math.Pi/2)},
	{"uni21C2", 0x21C2, Rel, "minus", arrowLike(harpoon, false, -math.Pi/2)},
	{"uni21C3", 0x21C3, Rel, "minus", arrowLike(upsideDown(harpoon), false, -math.Pi/2)},
	{"uni21CC", 0x21CC, Rel, "minus", arrowLike(harpoonPair(harpoon, flipped(upsideDown(harpoon))), false, 0)},
	{"uni21CB", 0x21CB, Rel, "minus", arrowLike(harpoonPair(flipped(harpoon), upsideDown(harpoon)), false, 0)},
	{"uni21C4", 0x21C4, Rel, "minus", arrowLike(pairOf(pairPitch, pairArrow, flipped(pairArrow)), false, 0)},
	{"uni21C6", 0x21C6, Rel, "minus", arrowLike(pairOf(pairPitch, flipped(pairArrow), pairArrow), false, 0)},
	{"uni21C7", 0x21C7, Rel, "minus", arrowLike(pairOf(pairPitch, pairArrow, pairArrow), true, 0)},
	{"uni21C8", 0x21C8, Rel, "minus", arrowLike(pairOf(pairPitch, pairArrow, pairArrow), false, math.Pi/2)},
	{"uni21CA", 0x21CA, Rel, "minus", arrowLike(pairOf(pairPitch, pairArrow, pairArrow), false, -math.Pi/2)},
	{"uni21DB", 0x21DB, Rel, "minus", arrowLike(triple, false, 0)},
	{"uni21DA", 0x21DA, Rel, "minus", arrowLike(triple, true, 0)},
	{"uni22B8", 0x22B8, Rel, "minus", arrowLike(multimap, false, 0)},
	{"arrowaxisleft", ArrowAxisLeftRune, Ord, "minus", arrowLike(plain(halfArrowWidth, false, false), true, 0)},
	{"arrowaxisright", ArrowAxisRightRune, Ord, "minus", arrowLike(plain(halfArrowWidth, false, false), false, 0)},
	{"uni2191.top", 0, Ord, "minus", lonelyHead(true)},
	{"uni2193.bot", 0, Ord, "minus", lonelyHead(false)},
	{"uni2191.ext", 0, Ord, "minus", arrowExt(false)},
	{"uni21D1.ext", 0, Ord, "minus", arrowExt(true)},
	{"uni21D1.top", 0, Ord, "minus", doubleHead(true)},
	{"uni21D3.bot", 0, Ord, "minus", doubleHead(false)},
}
