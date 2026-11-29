// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The relations and binary operators of the slots of the maths encodings,
// made from the parts of the relations (relations.go): < ≺ ⊂ and the
// triangles over one or two bars, ∼ or ≈, negated by a short solidus across
// the lower part; the turnstiles of bars of the rule; the waves, bumps, dots
// and rings with the equals; the doubled sets; the circled and boxed
// operators; and ∨ ∧ with bars.
const (
	// stackShare is the ink height of each < of ≶ and ⋚ over that of the <
	// of ≤.
	stackShare = 0.8
	// doubleGap is the white between the two strokes of ⋐ and ⋓ over the
	// white of the equals.
	doubleGap = 0.5
	// bumpShare is the outer radius of the bumps of ≎ over the width of the
	// plus.
	bumpShare = 0.22
	// betweenHeight and betweenBow are the ink height of ≬ over that of ⊂
	// and the bow of each of its arcs.
	betweenHeight = 1.3
	betweenBow    = 110.0
	// triRelWidth is the ink width of the triangle of ⊲ ⊴ over its height,
	// which is that of ⊂; triBinShare is the height of ◁ and ▷ over that of
	// ⊂; triSmall the width of ▵ ▿ ▴ ▾ over the height of ⊂; triBig the
	// width of ▽ over that of the plus.
	triRelWidth = 0.86
	triBinShare = 0.8
	triSmall    = 0.8
	triBig      = 1.25
	// smallOpShare is the size of ∨ and ∧ in ⊻ ⊼ ⩞ and of the ink of ⋉ ⋊ ⋋
	// ⋌ and ⨿ over that of ∨.
	smallOpShare = 0.8
	// fork is how far the stem of ⋔ reaches above ∩ over the height of ∩.
	fork = 0.25
	// curlyBend is the turn of the edges of ⋎ and ⋏ in degrees, curlyLength
	// their length from the tip over the height of ∨.
	curlyLength = 0.92
	curlyBend   = 56.0
	// precNegShift moves the solidus of ⊀ off the middle of ≺, towards its
	// open end, clear of the meeting of the inner edges; congNegShift moves
	// that of ≇ off the middle.
	precNegShift = 40.0
	congNegShift = 8.0
	// questCap is the cap height at which the question mark of ⩼ is drawn
	// over that of the regular, and questScale the scale applied to it.
	questCap   = 0.45
	questScale = 0.65
)

// lessPart returns the < of ≤: the construction of < flattened to leave
// room for one bar below it within leqHeight of the height of <.
func lessPart(r *roman) outline.Path {
	p := r.p
	less, _ := r.get("less")
	_, ly0, _, ly1 := less.BBox()
	total := math.Round(leqHeight * (ly1 - ly0))
	return lessWithHeight(p, total-p.Punct.MathThick-pmGap(r))
}

// lessSmall returns the < of ≶, ⋚ and ⪋.
func lessSmall(r *roman) outline.Path {
	_, y0, _, y1 := lessPart(r).BBox()
	return lessWithHeight(r.p, math.Round(stackShare*(y1-y0)))
}

// precPart returns the ≺ of ⪯.
func precPart(r *roman) outline.Path {
	return precOf(r, math.Round(leqHeight*setHeight)-r.p.Punct.MathThick-pmGap(r))
}

// barsOf returns n bars of the rule as wide as the path, the white of ± (pmGap)
// apart.
func barsOf(r *roman, n int, like outline.Path) outline.Path {
	w := inkWidth(like)
	var parts []outline.Path
	for range n {
		parts = append(parts, ruleBar(r, w))
	}
	return stacked(pmGap(r), parts...)
}

// over returns the construction of top over the lower part made by low from
// it, the white gap between them; if neg is set, a short solidus crosses the
// lower part, reaching 0.75 of subsetGap above and below its ink, as that of
// ⊊.
func over(gap func(r *roman) float64, top func(r *roman) outline.Path, low func(r *roman, top outline.Path) outline.Path, neg bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		tp := top(r)
		lp := low(r, tp)
		g := gap(r)
		_, ty0, _, _ := tp.BBox()
		_, _, _, ly1 := lp.BBox()
		tp = shifted(centredX(tp, 0), 0, -ty0+g/2)
		lp = shifted(centredX(lp, 0), 0, -ly1-g/2)
		if !neg {
			return join(tp, lp)
		}
		_, y0, _, y1 := lp.BBox()
		sl := solidus(r, 0, (y0+y1)/2, y1-y0+1.5*subsetGap)
		return join(tp, glyphs.Union(lp, sl))
	}
}

func gapPM(r *roman) float64     { return pmGap(r) }
func gapSubset(r *roman) float64 { return subsetGap }

// lowBars returns the lower part of n bars as wide as the upper part.
func lowBars(n int) func(r *roman, top outline.Path) outline.Path {
	return func(r *roman, top outline.Path) outline.Path { return barsOf(r, n, top) }
}

// lowWave and lowApprox return ∼ and ≈ as lower parts.
func lowWave(r *roman, _ outline.Path) outline.Path   { return wave(r) }
func lowApprox(r *roman, _ outline.Path) outline.Path { return approx(r) }

// lowOf returns a lower part which is the construction draw.
func lowOf(draw func(r *roman) outline.Path) func(r *roman, top outline.Path) outline.Path {
	return func(r *roman, _ outline.Path) outline.Path { return draw(r) }
}

// greaterSmall returns the > of ≶.
func greaterSmall(r *roman) outline.Path { return mirroredX(lessSmall(r), 0) }

// lessGtr draws ≶ (bars 0), ⋚ (one bar) or ⪋ (two bars): the < of ≶ over
// the bars over its mirror image, the white of ± between the parts.
func lessGtr(bars int) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		l := lessSmall(r)
		parts := []outline.Path{l}
		if bars > 0 {
			parts = append(parts, barsOf(r, bars, l))
		}
		parts = append(parts, mirroredX(l, 0))
		return stacked(pmGap(r), parts...)
	}
}

// waveBars returns the construction of waves and bars at the pitch of the
// equals from the top down, the middle of the pitches on y = 0: "wb" is ≂,
// "wwb" is ≊.
func waveBars(kinds string) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		pitch := p.EqualsGap + p.MathThick
		n := len(kinds)
		var path outline.Path
		for i, k := range kinds {
			y := (float64(n-1)/2 - float64(i)) * pitch
			if k == 'w' {
				path = join(path, shifted(wave(r), 0, y))
			} else {
				path = join(path, shifted(ruleBar(r, p.MathWidth), 0, y))
			}
		}
		return path
	}
}

// onBars places a construction whose bars are centred on y = 0 with that
// centre on the axis (as waveSign does).
func onBars(draw func(r *roman) outline.Path) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		return signSides(r, shifted(draw(r), 0, r.p.Punct.MathAxis))
	}
}

// equalsBars returns the two bars of the equals as wide as the plus,
// centred on y = 0.
func equalsBars(r *roman) []outline.Path {
	p := r.p.Punct
	y := (p.EqualsGap + p.MathThick) / 2
	return []outline.Path{shifted(ruleBar(r, p.MathWidth), 0, y), shifted(ruleBar(r, p.MathWidth), 0, -y)}
}

// bumped draws ≎ (both set) or ≏: the bars of the equals, the upper with a
// half ring of the rule bumpShare of the plus wide rising from its middle,
// the lower, for ≎, with the same hanging down.
func bumped(both bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		t := p.MathThick
		rb := math.Round(bumpShare * p.MathWidth)
		y := (p.EqualsGap + t) / 2
		bars := equalsBars(r)
		top := glyphs.Union(bars[0], arcBand(pt(0, y), rb-t, rb, 0, math.Pi))
		low := bars[1]
		if both {
			low = glyphs.Union(low, arcBand(pt(0, -y), rb-t, rb, math.Pi, 2*math.Pi))
		}
		return join(top, low)
	}
}

// dotRadius returns half the ink width of the full stop.
func dotRadius(r *roman) float64 {
	d, _ := r.get("period")
	return inkWidth(d) / 2
}

// dottedEquals draws ≑ ("c"), ≒ ("f") or ≓ ("r"): the equals with a dot
// above and below, the white of ± away, in the middle (≑), or above at the
// left and below at the right (≒) or the other way round (≓).
func dottedEquals(kind byte) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		t := p.MathThick
		d := dotRadius(r)
		y := (p.EqualsGap+t)/2 + t/2 + pmGap(r) + d
		x := p.MathWidth/2 - d
		var xt, xb float64
		switch kind {
		case 'f':
			xt, xb = -x, x
		case 'r':
			xt, xb = x, -x
		}
		bars := equalsBars(r)
		dot := func(x, y float64) outline.Path { return shifted(dotAt(r, 0, 0), x, y) }
		return join(bars[0], bars[1], dot(xt, y), dot(xb, -y))
	}
}

// eqcirc draws ≖: the equals with a ring of the rule between its bars,
// reaching into both.
func eqcirc(r *roman) outline.Path {
	p := r.p.Punct
	bars := equalsBars(r)
	return glyphs.Union(bars[0], bars[1], ring(pt(0, 0), (p.EqualsGap+p.MathThick)/2, p.MathThick))
}

// between draws ≬: two arcs of the rule, each betweenHeight of ⊂ high and
// bowed by betweenBow, crossing each other.
func between(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	h := betweenHeight * setHeight
	s := 2 * betweenBow
	rad := (h*h/4 + s*s) / (2 * s)
	a := math.Asin(h/2/rad) * 180 / math.Pi
	arc := glyphs.Stroke([]glyphs.Station{
		{X: -betweenBow, Y: h/2 - t/2, Dir: -90 + a, W: t, K: -1 / rad},
		{X: betweenBow, Y: 0, Dir: -90, W: t, K: -1 / rad},
		{X: -betweenBow, Y: -h/2 + t/2, Dir: -90 - a, W: t, K: -1 / rad},
	})
	return glyphs.Union(arc, mirroredX(arc, 0))
}

// sqSubset draws ⊏: ⊂ with square corners, of the rule, as wide as the plus.
func sqSubset(r *roman) outline.Path {
	t, w := r.p.Punct.MathThick, r.p.Punct.MathWidth
	h := setHeight / 2
	return outline.Path{polygon(pt(0, -h), pt(w, -h), pt(w, -h+t), pt(t, -h+t), pt(t, h-t), pt(w, h-t), pt(w, h), pt(0, h))}
}

// turnstile draws ⊢ with v upright bars and h level bars: the upright bars
// as high as the plus is wide, at the pitch of ∥, and the level bars perpHeight
// of the plus long from the last upright bar, at the pitch of the equals.
func turnstile(v, h int) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		t, w := p.MathThick, p.MathWidth
		pitch := p.EqualsGap + t
		var parts []outline.Path
		for i := range v {
			x := float64(i) * pitch
			parts = append(parts, outline.Path{box(x, -w/2, x+t, w/2)})
		}
		x0 := float64(v-1) * pitch
		l := math.Round(perpHeight * w)
		for i := range h {
			y := (float64(h-1)/2 - float64(i)) * pitch
			parts = append(parts, outline.Path{box(x0+t/2, y-t/2, x0+l, y+t/2)})
		}
		return glyphs.Union(parts...)
	}
}

// doubleSubset draws ⋐: ⊂ with a smaller ⊂ inside it, doubleGap of the white
// of the equals between them, the ends of the arms level.
func doubleSubset(r *roman) outline.Path {
	p := r.p.Punct
	d := p.MathThick + math.Round(doubleGap*p.EqualsGap)
	outer := subsetOf(r, setHeight, p.MathWidth)
	inner := shifted(subsetOf(r, setHeight-2*d, p.MathWidth-d), d, 0)
	return join(outer, inner)
}

// doubleCup draws ⋓: ∪ with a smaller ∪ inside it, as ⋐.
func doubleCup(r *roman) outline.Path {
	p := r.p.Punct
	d := p.MathThick + math.Round(doubleGap*p.EqualsGap)
	outer := cupOf(r, cupWidth, cupHeight)
	inner := shifted(cupOf(r, cupWidth-2*d, cupHeight-d), d, d/2)
	return join(outer, inner)
}

// pitchfork draws ⋔: ∩ with a stem of the rule up its middle, reaching fork
// of its height above it.
func pitchfork(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	cap := mirroredY(cup(r), 0)
	x0, y0, x1, y1 := cap.BBox()
	xm := (x0 + x1) / 2
	return glyphs.Union(cap, outline.Path{box(xm-t/2, y0, xm+t/2, y1+fork*(y1-y0))})
}

// lessDot draws ⋖: < with the full stop in its opening, on its middle line.
func lessDot(r *roman) outline.Path {
	less, _ := r.get("less")
	x0, y0, x1, y1 := less.BBox()
	return join(less, dotAt(r, x0+0.62*(x1-x0), (y0+y1)/2))
}

// lll draws ⋘: three of <, llPitch of its width apart.
func lll(r *roman) outline.Path {
	less, _ := r.get("less")
	x0, _, x1, _ := less.BBox()
	d := math.Round(llPitch * (x1 - x0))
	return join(less, shifted(less, d, 0), shifted(less, 2*d, 0))
}

// supEqDot draws ⫄: ⊇ with the full stop above it, the white of ± away.
func supEqDot(r *roman) outline.Path {
	s := mirroredX(subsetEq(r), 0)
	x0, _, x1, y1 := s.BBox()
	d := dotRadius(r)
	return join(s, shifted(dotAt(r, 0, 0), (x0+x1)/2, y1+pmGap(r)+d))
}

// revNmid draws ⫮: ∤ mirrored.
func revNmid(r *roman) (outline.Path, float64) {
	path, _ := nmid(r)
	return withSides(mirroredX(path, 0), r.p.Punct.MathSide, r.p.Punct.MathSide)
}

// nhpar draws ⫲: ∥ crossed on the axis by a level bar of the rule which
// reaches negOver beyond the bars on each side.
func nhpar(r *roman) (outline.Path, float64) {
	bars, _ := parallel(r)
	x0, _, x1, _ := bars.BBox()
	t := r.p.Punct.MathThick
	y := r.p.Punct.MathAxis
	path := glyphs.Union(bars, outline.Path{box(x0-negOver, y-t/2, x1+negOver, y+t/2)})
	return withSides(path, r.p.Punct.MathSide, r.p.Punct.MathSide)
}

// precChevron returns the head whose mirror image is ≺ of the height.
func precChevron(r *roman, height float64) chevron {
	p := r.p.Punct
	return chevronOfLength(height/2, math.Round(precWidth*p.MathAngleWidth), precBend*math.Pi/180, precPoint, p.MathThick)
}

// precCurly draws ≼: the ≺ of ⪯ over a copy of its lower barb, the white of
// ± between them taken upright at the middle of the barb.
func precCurly(r *roman) outline.Path {
	h := math.Round(leqHeight*setHeight) - r.p.Punct.MathThick - pmGap(r)
	ch := precChevron(r, h)
	band := arcBand(ch.c, ch.r, ch.r+ch.w, ch.t0, ch.t1)
	band = counterClockwise(mirroredY(band, 0))
	pr := ch.path()
	x0, _, x1, _ := band.BBox()
	xm := (x0 + x1) / 2
	ys := band.CrossingsY(xm)
	thick := 0.0
	if len(ys) >= 2 {
		thick = math.Abs(ys[1] - ys[0])
	}
	low := shifted(band, 0, -(thick + pmGap(r)))
	return mirroredX(join(pr, low), 0)
}

// gtQuest draws ⩼: the > of ≥ below a small question mark, the white of ±
// between: the question mark of the regular drawn to questCap of the cap
// height and scaled by questScale.
func gtQuest(r *roman) outline.Path {
	small := r.p
	small.CapHeight = math.Round(questCap * r.p.CapHeight)
	q, _, _ := glyphs.Outline("question", small)
	q = scaledPath(q, questScale)
	qx0, qy0, qx1, _ := q.BBox()
	gap := pmGap(r)
	gt := mirroredX(lessPart(r), 0)
	x0, _, x1, y1 := gt.BBox()
	q = shifted(q, x0+0.2*(x1-x0)-(qx0+qx1)/2, y1+gap-qy0)
	return join(gt, q)
}

// scaledPath returns the path scaled by s about the origin.
func scaledPath(p outline.Path, s float64) outline.Path {
	return mapPoints(p, func(q outline.Point) outline.Point { return pt(s*q.X, s*q.Y) })
}

// triangle returns the counter-clockwise points of a triangle w wide and h
// high pointing left, its ink centred on (0, 0).
func triangle(w, h float64) []outline.Point {
	return []outline.Point{pt(-w/2, 0), pt(w/2, -h/2), pt(w/2, h/2)}
}

// turnPoints returns the points turned by the quarter turns, counter-clockwise.
func turnPoints(pts []outline.Point, turns int) []outline.Point {
	out := make([]outline.Point, len(pts))
	for i, q := range pts {
		for range (turns%4 + 4) % 4 {
			q = pt(-q.Y, q.X)
		}
		out[i] = q
	}
	return out
}

// tri returns the construction of a triangle pointing left turned by the
// quarter turns: w wide and h high before the turn, framed with the rule or
// filled.
func tri(w, h float64, turns int, filled bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		t := r.p.Punct.MathThick
		if filled {
			t = 0
		}
		return framePolygon(turnPoints(triangle(w, h), turns), t)
	}
}

// triRel is the triangle ⊲ of the relations.
var triRel = tri(triRelWidth*setHeight, setHeight, 0, false)

// circledInner returns what stands inside the ring of the circled operators
// other than ⊕ ⊗ ⊙: the slash of ⊘, the ring of ∘ for ⊚, the asterisk of
// ⊛ and the bars of the equals for ⊜, centred on (0, 0); rad is the outer
// radius of the ring and t its stroke.
func circledInner(r *roman, kind string, rad, t float64) outline.Path {
	p := r.p.Punct
	reach := rad - t/2
	switch kind {
	case "slash":
		bar := outline.Path{box(-reach, -t/2, reach, t/2)}
		return rotated(bar, pt(0, 0), math.Pi/4)
	case "circ":
		return circ(r)
	case "ast":
		path, _ := centredAsterisk(r)
		x0, y0, x1, y1 := path.BBox()
		return shifted(path, -(x0+x1)/2, -(y0+y1)/2)
	case "equal":
		y := (p.EqualsGap + t) / 2
		x := math.Sqrt(reach*reach - y*y)
		return join(outline.Path{box(-x, y-t/2, x, y+t/2)}, outline.Path{box(-x, -y-t/2, x, -y+t/2)})
	}
	panic("mathfont: no circled " + kind)
}

// boxed draws ⊞ ("plus"), ⊟ ("minus"), ⊠ ("times") or ⊡ ("dot"): the
// square □ with the bars of the plus, the bar of the minus, the diagonals
// or the full stop inside, the bars reaching into its sides.
func boxed(kind string) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		p := r.p.Punct
		t, w := p.MathThick, p.MathWidth
		sq := outline.Path{box(-w/2, -w/2, w/2, w/2), reversed(box(-w/2+t, -w/2+t, w/2-t, w/2-t))}
		reach := w/2 - t/2
		level := outline.Path{box(-reach, -t/2, reach, t/2)}
		switch kind {
		case "plus":
			return glyphs.Union(sq, level, outline.Path{box(-t/2, -reach, t/2, reach)})
		case "minus":
			return glyphs.Union(sq, level)
		case "times":
			c := reach
			return glyphs.Union(sq, outline.Path{slab(pt(-c, -c), pt(c, c), t)}, outline.Path{slab(pt(-c, c), pt(c, -c), t)})
		}
		return join(sq, dotAt(r, 0, 0))
	}
}

// veeBars draws ⊻ (n bars below ∨) or, with up set, ⊼ and ⩞ (n bars
// above ∧): ∨ smallOpShare of its size and bars of the rule as wide as it,
// the white of ± apart.
func veeBars(n int, up bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		v := veeOf(r, math.Round(smallOpShare*cupWidth), math.Round(smallOpShare*cupHeight))
		parts := []outline.Path{v}
		for range n {
			parts = append(parts, ruleBar(r, inkWidth(v)))
		}
		path := stacked(pmGap(r), parts...)
		if up {
			path = mirroredY(path, 0)
		}
		return path
	}
}

// curlyVee draws ⋎: a ≺ whose edges turn by curlyBend, so that the arms
// curl outwards at their ends, turned by a quarter to stand on its vertex,
// as high and as wide as ∨.
func curlyVee(r *roman) outline.Path {
	p := r.p.Punct
	ch := chevronOfLength(cupWidth/2, curlyLength*cupHeight, curlyBend*math.Pi/180, p.MathVertexFlat, p.MathThick)
	return turnedBy(mirroredX(ch.path(), 0), math.Pi/2)
}

// diagonal returns the parallelogram of the rule from a to b with level
// ends.
func diagonal(r *roman, a, b outline.Point) outline.Contour {
	t := r.p.Punct.MathThick
	l := math.Hypot(b.X-a.X, b.Y-a.Y)
	w := t * l / math.Abs(b.Y-a.Y) // the run of the stroke along a level line
	if b.Y < a.Y {
		a, b = b, a
	}
	return polygon(pt(a.X-w/2, a.Y), pt(a.X+w/2, a.Y), pt(b.X+w/2, b.Y), pt(b.X-w/2, b.Y))
}

// ltimes draws ⋉: the two diagonals of a square smallOpShare of ∨ high
// and an upright bar of the rule along its left side, or, for ⋋ (three
// false), a diagonal from the top left to the bottom right and a half
// diagonal from its middle to the bottom left.
func ltimes(bar bool) func(r *roman) outline.Path {
	return func(r *roman) outline.Path {
		t := r.p.Punct.MathThick
		s := math.Round(smallOpShare * cupHeight)
		h := s / 2
		d := s/2 - t/2
		if bar {
			// the diagonals end on the left in the middle of the bar, cut
			// upright, and on the right level with its ends
			v := t / math.Sqrt2
			xc := -h + t/2
			up := outline.Path{polygon(pt(xc, -h), pt(xc+2*h, h), pt(xc+2*h-2*v, h), pt(xc, -h+2*v))}
			return glyphs.Union(up, mirroredY(up, 0), outline.Path{box(-h, -h, -h+t, h)})
		}
		return glyphs.Union(
			outline.Path{diagonal(r, pt(-d, h), pt(d, -h))},
			outline.Path{diagonal(r, pt(-d, -h), pt(0, 0))})
	}
}

// divideTimes draws ⋇: the diagonals of a square smallOpShare of ∨ high
// crossed by a level bar of the rule, with the full stop above and below the
// crossing, as ÷ laid over ×.
func divideTimes(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	h := math.Round(smallOpShare*cupHeight) / 2
	bar := outline.Path{box(-h*math.Sqrt2, -t/2, h*math.Sqrt2, t/2)}
	x := glyphs.Union(rotated(bar, pt(0, 0), math.Pi/4), rotated(bar, pt(0, 0), -math.Pi/4))
	level := outline.Path{box(-h*1.1, -t/2, h*1.1, t/2)}
	d := dotRadius(r)
	y := h*0.75 + d
	dot := func(y float64) outline.Path { return shifted(dotAt(r, 0, 0), 0, y) }
	return join(glyphs.Union(x, level), dot(y), dot(-y))
}

// amalg draws ⨿: two upright stems of the rule on a bar of the rule which
// reaches a rule beyond them, smallOpShare of ∨ wide and as high as ∨.
func amalg(r *roman) outline.Path {
	t := r.p.Punct.MathThick
	w, h := math.Round(smallOpShare*cupWidth), cupHeight
	return glyphs.Union(
		outline.Path{box(0, t/2, t, h)}, outline.Path{box(w-t, t/2, w, h)},
		outline.Path{box(-t, 0, w+t, t)})
}

// eqSlant draws ⪕: ⩽ mirrored in a level line, its bar above.
func eqSlant(r *roman) outline.Path { return mirroredY(leqSlant(r), 0) }

// dotPlus draws ∔: the plus with the full stop above it, the white of ±
// away; the plus stays on the axis.
func dotPlus(r *roman) (outline.Path, float64) {
	plus, _ := r.get("plus")
	x0, _, x1, y1 := plus.BBox()
	d := dotRadius(r)
	return signSides(r, join(plus, dotAt(r, (x0+x1)/2, y1+pmGap(r)+d)))
}

var (
	lowBar  = lowBars(1)
	lowBar2 = lowBars(2)
)

// slotRelationDerivations are the relations and binary operators of the
// slots, in the order of the font.
var slotRelationDerivations = []derivation{
	{"uni2266", 0x2266, Rel, "plus", sign(over(gapPM, lessPart, lowBar2, false))},
	{"uni2267", 0x2267, Rel, "plus", mirroredSign(over(gapPM, lessPart, lowBar2, false))},
	{"uni2268", 0x2268, Rel, "plus", sign(over(gapPM, lessPart, lowBar2, true))},
	{"uni2269", 0x2269, Rel, "plus", sign(mirroredDraw(over(gapPM, lessPart, lowBar2, true)))},
	{"uni2A87", 0x2A87, Rel, "plus", sign(over(gapPM, lessPart, lowBar, true))},
	{"uni2A88", 0x2A88, Rel, "plus", sign(mirroredDraw(over(gapPM, lessPart, lowBar, true)))},
	{"uni2A85", 0x2A85, Rel, "plus", sign(over(gapPM, lessPart, lowApprox, false))},
	{"uni2A86", 0x2A86, Rel, "plus", sign(over(gapPM, lessSign("greater"), lowApprox, false))},
	{"uni2A89", 0x2A89, Rel, "plus", sign(over(gapPM, lessPart, lowApprox, true))},
	{"uni2A8A", 0x2A8A, Rel, "plus", sign(over(gapPM, mirroredDraw(lessPart), lowApprox, true))},
	{"uni22E6", 0x22E6, Rel, "plus", sign(over(gapPM, lessPart, lowWave, true))},
	{"uni22E7", 0x22E7, Rel, "plus", sign(over(gapPM, mirroredDraw(lessPart), lowWave, true))},
	{"uni227E", 0x227E, Rel, "plus", sign(over(gapPM, precPart, lowWave, false))},
	{"uni227F", 0x227F, Rel, "plus", sign(over(gapPM, mirroredDraw(precPart), lowWave, false))},
	{"uni22E8", 0x22E8, Rel, "plus", sign(over(gapPM, precPart, lowWave, true))},
	{"uni22E9", 0x22E9, Rel, "plus", sign(over(gapPM, mirroredDraw(precPart), lowWave, true))},
	{"uni2AB3", 0x2AB3, Rel, "plus", sign(over(gapPM, precPart, lowBar2, false))},
	{"uni2AB4", 0x2AB4, Rel, "plus", mirroredSign(over(gapPM, precPart, lowBar2, false))},
	{"uni2AB5", 0x2AB5, Rel, "plus", sign(over(gapPM, precPart, lowBar2, true))},
	{"uni2AB6", 0x2AB6, Rel, "plus", sign(over(gapPM, mirroredDraw(precPart), lowBar2, true))},
	{"uni2AB9", 0x2AB9, Rel, "plus", sign(over(gapPM, precPart, lowApprox, true))},
	{"uni2ABA", 0x2ABA, Rel, "plus", sign(over(gapPM, mirroredDraw(precPart), lowApprox, true))},
	{"uni2AC5", 0x2AC5, Rel, "plus", sign(over(gapSubset, subset, lowBar2, false))},
	{"uni2AC6", 0x2AC6, Rel, "plus", mirroredSign(over(gapSubset, subset, lowBar2, false))},
	{"uni2ACB", 0x2ACB, Rel, "plus", sign(over(gapSubset, subset, lowBar2, true))},
	{"uni2ACC", 0x2ACC, Rel, "plus", sign(over(gapSubset, mirroredDraw(subset), lowBar2, true))},
	{"uni2291", 0x2291, Rel, "plus", sign(over(gapSubset, sqSubset, lowBar, false))},
	{"uni2292", 0x2292, Rel, "plus", mirroredSign(over(gapSubset, sqSubset, lowBar, false))},
	{"uni228F", 0x228F, Rel, "plus", sign(sqSubset)},
	{"uni2290", 0x2290, Rel, "plus", mirroredSign(sqSubset)},
	{"uni22B4", 0x22B4, Rel, "plus", sign(over(gapSubset, triRel, lowBar, false))},
	{"uni22B5", 0x22B5, Rel, "plus", mirroredSign(over(gapSubset, triRel, lowBar, false))},
	{"uni22EA", 0x22EA, Rel, "plus", sign(negatedClear(triRel))},
	{"uni22EB", 0x22EB, Rel, "plus", sign(negatedClear(mirroredDraw(triRel)))},
	{"uni22EC", 0x22EC, Rel, "plus", sign(negatedClear(over(gapSubset, triRel, lowBar, false)))},
	{"uni22ED", 0x22ED, Rel, "plus", sign(negatedClear(mirroredDraw(over(gapSubset, triRel, lowBar, false))))},
	{"uni2276", 0x2276, Rel, "plus", sign(lessGtr(0))},
	{"uni2277", 0x2277, Rel, "plus", mirroredSign(lessGtr(0))},
	{"uni22DA", 0x22DA, Rel, "plus", sign(lessGtr(1))},
	{"uni22DB", 0x22DB, Rel, "plus", mirroredSign(lessGtr(1))},
	{"uni2A8B", 0x2A8B, Rel, "plus", sign(lessGtr(2))},
	{"uni2A8C", 0x2A8C, Rel, "plus", mirroredSign(lessGtr(2))},
	{"uni2A95", 0x2A95, Rel, "plus", sign(eqSlant)},
	{"uni2A96", 0x2A96, Rel, "plus", mirroredSign(eqSlant)},
	{"uni227C", 0x227C, Rel, "plus", sign(precCurly)},
	{"uni227D", 0x227D, Rel, "plus", mirroredSign(precCurly)},
	{"uni22DE", 0x22DE, Rel, "plus", turnedDown(precCurly)},
	{"uni22DF", 0x22DF, Rel, "plus", turnedDown(mirroredDraw(precCurly))},
	{"uni2280", 0x2280, Rel, "plus", sign(negatedShift(prec, precNegShift))},
	{"uni2281", 0x2281, Rel, "plus", sign(negatedShift(mirroredDraw(prec), -precNegShift))},
	{"uni2242", 0x2242, Rel, "plus", onBars(waveBars("bw"))},
	{"uni224A", 0x224A, Rel, "plus", onBars(waveBars("wwb"))},
	{"uni2247", 0x2247, Rel, "plus", onBars(negatedShift(withWaveCentred, congNegShift))},
	{"uni223D", 0x223D, Rel, "plus", mirroredSign(wave)},
	{"uni22CD", 0x22CD, Rel, "plus", onBars(mirroredDraw(withWaveHalf))},
	{"uni2240", 0x2240, Bin, "plus", sign(func(r *roman) outline.Path { return turnedBy(wave(r), math.Pi/2) })},
	{"uni224E", 0x224E, Rel, "plus", onBars(bumped(true))},
	{"uni224F", 0x224F, Rel, "plus", onBars(bumped(false))},
	{"uni2251", 0x2251, Rel, "plus", onBars(dottedEquals('c'))},
	{"uni2252", 0x2252, Rel, "plus", onBars(dottedEquals('f'))},
	{"uni2253", 0x2253, Rel, "plus", onBars(dottedEquals('r'))},
	{"uni2256", 0x2256, Rel, "plus", onBars(eqcirc)},
	{"uni226C", 0x226C, Rel, "plus", sign(between)},
	{"uni22A3", 0x22A3, Rel, "plus", sign(mirroredDraw(turnstile(1, 1)))},
	{"uni22A9", 0x22A9, Rel, "plus", sign(turnstile(2, 1))},
	{"uni22AA", 0x22AA, Rel, "plus", sign(turnstile(3, 1))},
	{"uni22AB", 0x22AB, Rel, "plus", sign(turnstile(2, 2))},
	{"uni22AC", 0x22AC, Rel, "plus", sign(negatedClear(turnstile(1, 1)))},
	{"uni22AD", 0x22AD, Rel, "plus", sign(negatedClear(turnstile(1, 2)))},
	{"uni22AE", 0x22AE, Rel, "plus", sign(negatedClear(turnstile(2, 1)))},
	{"uni22AF", 0x22AF, Rel, "plus", sign(negatedClear(turnstile(2, 2)))},
	{"uni22D0", 0x22D0, Rel, "plus", sign(doubleSubset)},
	{"uni22D1", 0x22D1, Rel, "plus", mirroredSign(doubleSubset)},
	{"uni22D3", 0x22D3, Bin, "plus", sign(doubleCup)},
	{"uni22D2", 0x22D2, Bin, "plus", turnedDown(doubleCup)},
	{"uni22D4", 0x22D4, Rel, "plus", sign(pitchfork)},
	{"uni22D6", 0x22D6, Rel, "plus", sign(lessDot)},
	{"uni22D7", 0x22D7, Rel, "plus", mirroredSign(lessDot)},
	{"uni22D8", 0x22D8, Rel, "plus", sign(lll)},
	{"uni22D9", 0x22D9, Rel, "plus", mirroredSign(lll)},
	{"uni2AC4", 0x2AC4, Rel, "plus", sign(supEqDot)},
	{"uni2AEE", 0x2AEE, Rel, "plus", revNmid},
	{"uni2AF2", 0x2AF2, Rel, "plus", nhpar},
	{"uni2A7C", 0x2A7C, Rel, "plus", sign(gtQuest)},
	{"uni2322", 0x2322, Rel, "plus", sign(frown)},
	{"uni2323", 0x2323, Rel, "plus", turnedDown(frown)},
	{"uni2214", 0x2214, Bin, "plus", dotPlus},
	{"uni2298", 0x2298, Bin, "plus", sign(circled("slash"))},
	{"uni229A", 0x229A, Bin, "plus", sign(circled("circ"))},
	{"uni229B", 0x229B, Bin, "plus", sign(circled("ast"))},
	{"uni229C", 0x229C, Bin, "plus", sign(circled("equal"))},
	{"uni229E", 0x229E, Bin, "plus", sign(boxed("plus"))},
	{"uni229F", 0x229F, Bin, "plus", sign(boxed("minus"))},
	{"uni22A0", 0x22A0, Bin, "plus", sign(boxed("times"))},
	{"uni22A1", 0x22A1, Bin, "plus", sign(boxed("dot"))},
	{"uni22BB", 0x22BB, Bin, "plus", sign(veeBars(1, false))},
	{"uni22BC", 0x22BC, Bin, "plus", sign(veeBars(1, true))},
	{"uni2A5E", 0x2A5E, Bin, "plus", sign(veeBars(2, true))},
	{"uni22CE", 0x22CE, Bin, "plus", sign(curlyVee)},
	{"uni22CF", 0x22CF, Bin, "plus", turnedDown(curlyVee)},
	{"uni22C9", 0x22C9, Bin, "plus", sign(ltimes(true))},
	{"uni22CA", 0x22CA, Bin, "plus", mirroredSign(ltimes(true))},
	{"uni22CB", 0x22CB, Bin, "plus", sign(ltimes(false))},
	{"uni22CC", 0x22CC, Bin, "plus", mirroredSign(ltimes(false))},
	{"uni22C7", 0x22C7, Bin, "plus", sign(divideTimes)},
	{"uni2A3F", 0x2A3F, Bin, "plus", sign(amalg)},
	{"uni25C1", 0x25C1, Bin, "plus", sign(tri(triRelWidth*triBinShare*setHeight, triBinShare*setHeight, 0, false))},
	{"uni25B7", 0x25B7, Bin, "plus", mirroredSign(tri(triRelWidth*triBinShare*setHeight, triBinShare*setHeight, 0, false))},
}

// withWaveCentred returns ≅ with its middle bar on y = 0, and withWaveHalf ≃
// with its bars about y = 0 as the equals.
func withWaveCentred(r *roman) outline.Path { return withWave(2)(r) }
func withWaveHalf(r *roman) outline.Path    { return withWave(1)(r) }

// frown draws ⌢: an arc of the rule as wide as the plus, rising by a quarter
// of its width.
func frown(r *roman) outline.Path {
	t, w := r.p.Punct.MathThick, r.p.Punct.MathWidth
	s := w / 4
	half := w/2 - t/2
	rad := (half*half + s*s) / (2 * s)
	a := math.Asin(half/rad) * 180 / math.Pi
	return glyphs.Stroke([]glyphs.Station{
		{X: -half, Y: 0, Dir: a, W: t, K: -1 / rad},
		{X: 0, Y: s, Dir: 0, W: t, K: -1 / rad},
		{X: half, Y: 0, Dir: -a, W: t, K: -1 / rad},
	})
}
