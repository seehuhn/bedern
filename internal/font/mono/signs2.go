// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/outline"
)

// The signs which Bedern Math does not have yet, drawn here from the
// glyphs of the monospace and from simple strokes: the arrows with a bar
// and the white and wave arrows, the roots, the proportion, the brackets of
// Lean, and the other small signs.  A sign made from another glyph of the
// monospace takes its weights from it; a sign made of strokes has the
// thickness of the bar of the plus sign (the strokes of the arrows that of
// the shaft of the arrow of the monospace).

// signMath lists the code points of Bedern Math's glyphs which the maths
// route (more.go) fits to the cell and which this file adds to its list.
var signMath = []rune{0x2197, 0x2198, 0x224D, 0x228E, 0x2293, 0x2294, 0x22A2, 0x22C0, 0x2A06, 0x2B1D}

// signDrawings lists the signs drawn here by their code points.
var signDrawings = map[rune]func(b design.Params, r Rules) (outline.Path, error){
	0x21A5:  barredArrowUp,
	0x21E8:  whiteArrow,
	0x2206:  func(b design.Params, r Rules) (outline.Path, error) { return placed("uni0394", b, r) },
	0x220E:  endOfProof,
	0x221B:  func(b design.Params, r Rules) (outline.Path, error) { return root("three", b, r) },
	0x221C:  func(b design.Params, r Rules) (outline.Path, error) { return root("four", b, r) },
	0x2237:  proportion,
	0x226A:  func(b design.Params, r Rules) (outline.Path, error) { return chevrons("less", 2, b, r) },
	0x226B:  func(b design.Params, r Rules) (outline.Path, error) { return chevrons("greater", 2, b, r) },
	0x22D9:  func(b design.Params, r Rules) (outline.Path, error) { return chevrons("greater", 3, b, r) },
	0x22D6:  lessDot,
	0x224C:  allEqual,
	0x225F:  questionedEqual,
	0x22BD:  nor,
	0x25B8:  smallTriangle,
	0x2717:  ballotX,
	0x27EA:  func(b design.Params, r Rules) (outline.Path, error) { return doubleAngle("uni27E8", b, r) },
	0x27EB:  func(b design.Params, r Rules) (outline.Path, error) { return doubleAngle("uni27E9", b, r) },
	0x2933:  waveArrow,
	0x2964:  harpoons,
	0x2983:  func(b design.Params, r Rules) (outline.Path, error) { return whiteBrace("braceleft", b, r) },
	0x2984:  func(b design.Params, r Rules) (outline.Path, error) { return whiteBrace("braceright", b, r) },
	0x298B:  func(b design.Params, r Rules) (outline.Path, error) { return underbarBracket("bracketleft", b, r) },
	0x298C:  func(b design.Params, r Rules) (outline.Path, error) { return underbarBracket("bracketright", b, r) },
	0x29F8:  bigSolidus,
	0x2A05:  func(b design.Params, r Rules) (outline.Path, error) { return flipped("uni2A06", b, r) },
	0x2A2F:  crossProduct,
	0x215F:  numeratorOne,
	0x1D7ED: sansOne,
	0x1D516: frakturS,
	0x212F:  scriptE,
}

func init() {
	mathRunes = append(mathRunes, signMath...)
	for c, f := range signDrawings {
		mathRunes = append(mathRunes, c)
		name := mathName(c)
		drawings[name] = func(b design.Params, r Rules) Glyph { return signGlyph(name, f, b, r) }
	}
}

// signGlyph draws the sign name with f, joins its parts and centres it in
// the cell.
func signGlyph(name string, f func(b design.Params, r Rules) (outline.Path, error), b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Params: b}
	path, err := f(b, r)
	if err != nil {
		out.Err = err
		return out
	}
	path, err = unionSafe(path.Round())
	if err != nil {
		out.Err = err
		return out
	}
	out.Path = centred(path.Round(), r)
	out.Ink = inkWidth(out.Path)
	return out
}

// placed returns the outline of the glyph name of the monospace.
func placed(name string, b design.Params, r Rules) (outline.Path, error) {
	g := place(name, b, r)
	if g.Err != nil && !(r.Draft && checkOnly(g)) {
		return nil, g.Err
	}
	return g.Path, nil
}

// reverseContour returns the contour run the other way round, so that a
// reflection does not turn a filled contour into a hole.
func reverseContour(c outline.Contour) outline.Contour {
	v := []pt{c.Start}
	for _, s := range c.Segs {
		v = append(v, s.P3)
	}
	n := len(c.Segs)
	out := outline.Contour{Start: v[n]}
	for i := n; i >= 1; i-- {
		s := c.Segs[i-1]
		out.Segs = append(out.Segs, outline.Segment{IsCurve: s.IsCurve, P1: s.P2, P2: s.P1, P3: v[i-1]})
	}
	return out
}

// reflected returns the path with every point moved by f, which must be a
// reflection, and every contour reversed.
func reflected(path outline.Path, f func(pt) pt) outline.Path {
	out := mapPath(path, f)
	for i, c := range out {
		out[i] = reverseContour(c)
	}
	return out
}

// pt is a point.
type pt = outline.Point

// polygon returns the closed polygon with the points as a contour of
// positive orientation if ccw, else of negative.
func polygon(ccw bool, pts ...pt) outline.Path {
	if (polyArea(pts) > 0) != ccw {
		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
	}
	var p outline.Path
	p.MoveTo(pts[0].X, pts[0].Y)
	for _, q := range pts[1:] {
		p.LineTo(q.X, q.Y)
	}
	return p
}

func polyArea(pts []pt) float64 {
	a := 0.0
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		a += p.X*q.Y - q.X*p.Y
	}
	return a / 2
}

// offsetLine returns the points of the polyline pts moved by d to its left,
// with mitred corners; a corner sharper than the miter limit is bevelled.
// A closed polyline has a corner at each point.
func offsetLine(pts []pt, d float64, closed bool) []pt {
	n := len(pts)
	norm := func(a, b pt) (float64, float64) {
		dx, dy := b.X-a.X, b.Y-a.Y
		l := math.Hypot(dx, dy)
		return -dy / l, dx / l
	}
	var out []pt
	for i, p := range pts {
		var prev, next int
		first, last := false, false
		prev, next = i-1, i+1
		if closed {
			prev, next = (i+n-1)%n, (i+1)%n
		} else {
			first, last = i == 0, i == n-1
		}
		switch {
		case first:
			nx, ny := norm(p, pts[next])
			out = append(out, pt{X: p.X + d*nx, Y: p.Y + d*ny})
		case last:
			nx, ny := norm(pts[prev], p)
			out = append(out, pt{X: p.X + d*nx, Y: p.Y + d*ny})
		default:
			ax, ay := norm(pts[prev], p)
			bx, by := norm(p, pts[next])
			den := 1 + ax*bx + ay*by
			if den < 0.25 {
				out = append(out, pt{X: p.X + d*ax, Y: p.Y + d*ay}, pt{X: p.X + d*bx, Y: p.Y + d*by})
			} else {
				out = append(out, pt{X: p.X + d*(ax+bx)/den, Y: p.Y + d*(ay+by)/den})
			}
		}
	}
	return out
}

// strokeLine returns the polyline pts drawn with the thickness t and flat
// ends.
func strokeLine(t float64, pts ...pt) outline.Path {
	left := offsetLine(pts, t/2, false)
	right := offsetLine(pts, -t/2, false)
	for i, j := 0, len(right)-1; i < j; i, j = i+1, j-1 {
		right[i], right[j] = right[j], right[i]
	}
	return polygon(true, append(left, right...)...)
}

// strokeRing returns the closed polygon pts drawn with the thickness t about
// its centre line.
func strokeRing(t float64, pts ...pt) outline.Path {
	if polyArea(pts) < 0 {
		for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
			pts[i], pts[j] = pts[j], pts[i]
		}
	}
	outer := offsetLine(pts, -t/2, true)
	inner := offsetLine(pts, t/2, true)
	return append(polygon(true, outer...), polygon(false, inner...)...)
}

// signThick returns the thickness of the strokes of the signs of the
// monospace, that of the bar of the plus sign.
func signThick(b design.Params, r Rules) float64 {
	p := place("plus", b, r)
	if t := barThickness(p.Path); t > 0 {
		return t
	}
	return b.Punct.MathThick
}

// flipped returns the glyph name turned over about its middle height.
func flipped(name string, b design.Params, r Rules) (outline.Path, error) {
	p, err := placed(name, b, r)
	if err != nil {
		return nil, err
	}
	_, y0, _, y1 := p.BBox()
	return reflected(p, func(q pt) pt { return pt{X: q.X, Y: y0 + y1 - q.Y} }), nil
}

// barredArrowUp draws ↥: the up arrow of the monospace with a bar under its
// foot.
func barredArrowUp(b design.Params, r Rules) (outline.Path, error) {
	a, err := placed("arrowup", b, r)
	if err != nil {
		return nil, err
	}
	t := signThick(b, r)
	x0, y0, x1, y1 := a.BBox()
	gap := math.Round(0.8 * t)
	low := y0 + t + gap
	k := (y1 - low) / (y1 - y0)
	a = mapPath(a, func(q pt) pt { return pt{X: q.X, Y: y1 + (q.Y-y1)*k} })
	bar := math.Round(0.62 * (x1 - x0))
	cx := (x0 + x1) / 2
	return append(a, rectPath(cx-bar/2, y0, cx+bar/2, y0+t)...), nil
}

// whiteArrow draws ⇨: the outline of a block arrow in the rule of the signs,
// its head SmallHead of that of the arrows of the cell.
func whiteArrow(b design.Params, r Rules) (outline.Path, error) {
	t := signThick(b, r)
	a := b.Punct.MathAxis
	tail, tip := r.MinSide+t/2, r.Advance-r.MinSide-t
	hh := SmallHead * ArrowHead
	neck := tip - math.Round(SmallHead*ArrowHeadLength)
	head, shaft := 0.65*hh, 0.3*hh
	return strokeRing(t,
		pt{X: tail, Y: a - shaft}, pt{X: neck, Y: a - shaft}, pt{X: neck, Y: a - head}, pt{X: tip, Y: a},
		pt{X: neck, Y: a + head}, pt{X: neck, Y: a + shaft}, pt{X: tail, Y: a + shaft}), nil
}

// endOfProof draws ∎: a filled square standing on the baseline.
func endOfProof(b design.Params, r Rules) (outline.Path, error) {
	s := math.Round(0.56 * b.CapHeight)
	return rectPath(0, 0, s, s), nil
}

// RootFigure is the size of the figure of the cube and fourth roots over
// the figures of the monospace; RootFigureWeight is the weight of its
// strokes in stems.
const (
	RootFigure       = 0.40
	RootFigureWeight = 0.55
)

// root draws ∛ and ∜: the root sign of the monospace, narrowed and moved to
// the right, with a small figure over its foot at the left.
func root(fig string, b design.Params, r Rules) (outline.Path, error) {
	// The figure three is drawn only for some weights of its thin
	// strokes: the next lighter or heavier stands in for the weight.
	var f outline.Path
	var err error
	for _, w := range []float64{RootFigureWeight, 0.6, 0.5, 0.65, 0.7} {
		if f, err = scaledFigure(fig, b, w, RootFigure); err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	// The figure is joined at its own place and moved by whole units, so
	// that the rounding of the sign does not change it.
	if f, err = unionSafe(f.Round()); err != nil {
		return nil, err
	}
	fx0, fy0, fx1, fy1 := f.BBox()
	// The root keeps its height; its width gives way to the figure, which
	// stands in the angle at the left, above the short stroke,
	// RootFigureAt up the root, and RootGap stems clear of the long stroke.
	room := r.Advance - 2*r.MinSide
	rad := fitSqueeze("radical", squeeze{math.Round(room - 0.55*fx1), heavier, ""}, b, r)
	if rad.Err != nil {
		return nil, rad.Err
	}
	_, ry0, rx1, ry1 := rad.Path.BBox()
	path := shift(rad.Path, r.Advance-r.MinSide-rx1)
	// Where the long stroke leans over the figure (in the bold), the
	// figure climbs it until it is clear.
	y := math.Round(ry0 + RootFigureAt*(ry1-ry0))
	for y+fy1 < ry1 && rootOverlap(path, r.MinSide+(fx0+fx1)/2, r.MinSide+fx1+RootGap*b.Stem, y+fy0, y+fy1) > 0 {
		y++
	}
	return append(path, moveXY(f, r.MinSide, y)...), nil
}

// RootFigureAt is the height of the baseline of the figure of ∛ and ∜ over
// the height of the root, and RootGap the least white between the figure
// and the long stroke of the root, in stems.
const (
	RootFigureAt = 0.62
	RootGap      = 0.5
)

// rootOverlap returns how far the right x1 reaches past the left edge of the
// long stroke of the root path, the first edge right of xm, between the
// heights y0 and y1.
func rootOverlap(path outline.Path, xm, x1, y0, y1 float64) float64 {
	over := math.Inf(-1)
	for i := range 17 {
		y := y0 + float64(i)/16*(y1-y0)
		for _, x := range path.CrossingsX(y) {
			if x > xm {
				over = math.Max(over, x1-x)
				break
			}
		}
	}
	return over
}

// proportion draws ∷: two colons side by side, with dots as small as those
// of the ellipsis, as close as the cell allows but no closer than 2.3 dots.
func proportion(b design.Params, r Rules) (outline.Path, error) {
	c, err := placed("colon", b, r)
	if err != nil {
		return nil, err
	}
	var dots []outline.Path
	for _, k := range c {
		x0, y0, x1, y1 := outline.Path{k}.BBox()
		cx, cy := (x0+x1)/2, (y0+y1)/2
		dots = append(dots, moveXY(scaleXY(moveXY(outline.Path{k}, -cx, -cy), ellipsisScale(x1-x0, r)), cx, cy))
	}
	x0, _, x1, _ := c.BBox()
	cc := (x0 + x1) / 2
	dx0, _, dx1, _ := dots[0].BBox()
	dw := dx1 - dx0
	pitch := math.Min(math.Round((r.Advance-2*r.MinSide-dw)/2), math.Round(2.3*dw))
	var out outline.Path
	for _, side := range []float64{-1, 1} {
		for _, d := range dots {
			out = append(out, moveXY(d, side*pitch/2+(r.Advance/2-cc), 0)...)
		}
	}
	return out, nil
}

// allEqual draws ≌: the approximately-equal sign with its tilde reversed.
func allEqual(b design.Params, r Rules) (outline.Path, error) {
	p, err := placed("uni2245", b, r)
	if err != nil {
		return nil, err
	}
	top, topY := 0, math.Inf(-1)
	for i, c := range p {
		_, y0, _, y1 := outline.Path{c}.BBox()
		if y := (y0 + y1) / 2; y > topY {
			top, topY = i, y
		}
	}
	x0, _, x1, _ := outline.Path{p[top]}.BBox()
	out := append(outline.Path{}, p...)
	out[top] = reflected(outline.Path{p[top]}, func(q pt) pt { return pt{X: x0 + x1 - q.X, Y: q.Y} })[0]
	return out, nil
}

// QuestionedScale is the size of the question mark of ≟ over that of the
// monospace.
const QuestionedScale = 0.42

// questionedEqual draws ≟: the equals sign with a small question mark over
// it.
func questionedEqual(b design.Params, r Rules) (outline.Path, error) {
	eq, err := placed("equal", b, r)
	if err != nil {
		return nil, err
	}
	q, err := smallGlyph("question", QuestionedScale, b, r)
	if err != nil {
		return nil, err
	}
	ex0, _, ex1, ey1 := eq.BBox()
	qx0, qy0, qx1, _ := q.BBox()
	gap := 36.0
	q = moveXY(q, (ex0+ex1)/2-(qx0+qx1)/2, ey1+gap-qy0)
	return append(append(outline.Path{}, eq...), q...), nil
}

// nor draws ⊽: the logical or with a bar over it.
func nor(b design.Params, r Rules) (outline.Path, error) {
	v, err := placed("uni2228", b, r)
	if err != nil {
		return nil, err
	}
	x0, _, x1, y1 := v.BBox()
	t := signThick(b, r)
	gap := math.Round(0.6 * t)
	return append(append(outline.Path{}, v...), rectPath(x0, y1+gap, x1, y1+gap+t)...), nil
}

// SmallTriangle is the size of ▸ over that of the white triangle ▷.
const SmallTriangle = 0.72

// smallTriangle draws ▸: the white triangle filled and made smaller.
func smallTriangle(b design.Params, r Rules) (outline.Path, error) {
	t, err := placed("uni25B7", b, r)
	if err != nil {
		return nil, err
	}
	t = outermost(t)
	x0, y0, x1, y1 := t.BBox()
	cx, cy := (x0+x1)/2, (y0+y1)/2
	return moveXY(scaleXY(moveXY(t, -cx, -cy), SmallTriangle), cx, cy), nil
}

// ballotX draws ✗: two strokes across as heavy as those of the check mark.
func ballotX(b design.Params, r Rules) (outline.Path, error) {
	c, err := placed("uni2713", b, r)
	if err != nil {
		return nil, err
	}
	x0, y0, x1, y1 := c.BBox()
	t := math.Round(BallotStroke * b.Stem)
	cx := (x0 + x1) / 2
	hw, hh := 0.42*(x1-x0), 0.5*(y1-y0)
	cy := (y0 + y1) / 2
	// The stroke from the upper left is the longer, the other leaves the
	// foot a little above the baseline of the first.
	cross := func(hw float64) outline.Path {
		return append(
			strokeLine(t, pt{X: cx - hw, Y: cy + hh}, pt{X: cx + hw, Y: cy - hh}),
			strokeLine(t, pt{X: cx - hw*0.92, Y: cy - hh*0.9}, pt{X: cx + hw*0.92, Y: cy + hh*0.9})...)
	}
	path := cross(hw)
	// The heavy strokes of the bold carry the ends past the cell: the
	// cross is narrowed by as much, a unit under it for the rounding.
	room := r.Advance - 2*r.MinSide - 1
	for range 3 {
		if w := inkWidth(path); w > room {
			hw -= (w - room) / 2
			path = cross(hw)
		}
	}
	return path, nil
}

// doubleAngle draws ⟪ and ⟫: the angle bracket of the monospace twice, the
// second moved by the stem and a white.
func doubleAngle(name string, b design.Params, r Rules) (outline.Path, error) {
	a, err := placed(name, b, r)
	if err != nil {
		return nil, err
	}
	pitch := math.Round(DoubleAnglePitch * b.Stem)
	if room := r.Advance - 2*r.MinSide - pitch; inkWidth(a) > room {
		// The bold angle leaves no room for the second.
		a = scaledTo(a, room, true).Round()
	}
	return append(append(outline.Path{}, a...), shift(a, pitch)...), nil
}

// WhiteBraceHeight is the height of the inner brace of ⦃ and ⦄ over that of
// the outer one, and WhiteBracePitch the distance of the two over the stem.
const (
	WhiteBraceHeight = 0.74
	WhiteBracePitch  = 1.55
)

// BallotStroke is the stroke of ✗ over the stem, and DoubleAnglePitch the
// distance of the two angles of ⟪ and ⟫ over the stem.
const (
	BallotStroke     = 0.95
	DoubleAnglePitch = 1.6
)

// whiteBrace draws ⦃ and ⦄: the brace of the monospace with a second, lower
// brace inside it.
func whiteBrace(name string, b design.Params, r Rules) (outline.Path, error) {
	a, err := placed(name, b, r)
	if err != nil {
		return nil, err
	}
	pitch := math.Round(WhiteBracePitch * b.Stem)
	if room := r.Advance - 2*r.MinSide - pitch; inkWidth(a) > room {
		// The bold brace leaves no room for the inner one.
		a = scaledTo(a, room, true).Round()
	}
	_, y0, _, y1 := a.BBox()
	cy := (y0 + y1) / 2
	in := mapPath(a, func(q pt) pt { return pt{X: q.X, Y: cy + (q.Y-cy)*WhiteBraceHeight} })
	if name == "braceleft" {
		in = shift(in, pitch)
	} else {
		in = shift(in, -pitch)
	}
	return append(append(outline.Path{}, a...), in...), nil
}

// underbarBracket draws ⦋ and ⦌: the square bracket of the monospace, made
// shorter, with a bar under its lower end.
func underbarBracket(name string, b design.Params, r Rules) (outline.Path, error) {
	a, err := placed(name, b, r)
	if err != nil {
		return nil, err
	}
	t := signThick(b, r)
	x0, y0, x1, y1 := a.BBox()
	gap := math.Round(0.8 * t)
	k := (y1 - y0 - t - gap) / (y1 - y0)
	a = mapPath(a, func(q pt) pt { return pt{X: q.X, Y: y1 + (q.Y-y1)*k} })
	return append(a, rectPath(x0, y0, x1, y0+t)...), nil
}

// BigSolidus is the stretch of ⧸ over the slash of the monospace.
const BigSolidus = 1.1

// bigSolidus draws ⧸: the slash of the monospace, taller.
func bigSolidus(b design.Params, r Rules) (outline.Path, error) {
	s, err := placed("slash", b, r)
	if err != nil {
		return nil, err
	}
	_, y0, _, y1 := s.BBox()
	cy := (y0 + y1) / 2
	return mapPath(s, func(q pt) pt { return pt{X: q.X, Y: cy + (q.Y-cy)*BigSolidus} }), nil
}

// CrossWeight is the stroke of ⨯ over that of the multiplication sign.
const CrossWeight = 1.3

// crossProduct draws ⨯: the multiplication sign drawn with heavier strokes.
func crossProduct(b design.Params, r Rules) (outline.Path, error) {
	q := b
	q.Punct.MathThick = whole(q.Punct.MathThick * CrossWeight)
	g := Fit("multiply", q, r)
	if g.Err != nil {
		return nil, g.Err
	}
	return g.Path, nil
}

// The heads of ⤳ and ⇨ are SmallHead of the head of the arrows of the
// cell, which leaves their shafts their length; WaveHeight is the height of
// the waves of ⤳ over its head, and WaveCount the number of its waves.
const (
	SmallHead  = 0.8
	WaveHeight = 0.14
	WaveCount  = 1
)

// waveArrow draws ⤳: the head of the arrows of the cell on a stub of their
// shaft, and a shaft of the rule which runs in waves to the stub.
func waveArrow(b design.Params, r Rules) (outline.Path, error) {
	cm := cellOf(b, r)
	t := cm.p.Punct.MathThick
	a := cm.p.Punct.MathAxis
	hh, hl := math.Round(SmallHead*ArrowHead), math.Round(SmallHead*ArrowHeadLength)
	stub := mathfont.NewUpright(cm.p, &mathfont.Cell{Arrow: hl + t/2, LongArrow: LongArrowInk,
		HeadHeight: hh, HeadLength: hl})
	head, err := stub.Glyph(0x2192)
	if err != nil {
		return nil, err
	}
	hx0, _, hx1, _ := head.Path.BBox()
	tip := r.Advance - r.MinSide
	path := moveXY(head.Path, tip-hx1, 0)
	// The waves run from the left of the ink to the start of the stub,
	// crossing the axis at the slope of the waves.
	left, right := r.MinSide+t/2, hx0+tip-hx1+t/2
	h := WaveHeight * hh
	n := 2 * WaveCount
	step := (right - left) / float64(2*n)
	// The slope of a sine wave where it crosses its axis.
	slope := math.Atan2(math.Pi*h, 2*step) * 180 / math.Pi
	var sts []glyphs.Station
	for j := 0; j <= 2*n; j++ {
		st := glyphs.Station{X: left + float64(j)*step, Y: a, W: t}
		switch {
		case j%2 == 1:
			st.Y = a + h
			if j%4 == 3 {
				st.Y = a - h
			}
		default:
			st.Dir = -slope
			if j%4 == 0 {
				st.Dir = slope
			}
		}
		sts = append(sts, st)
	}
	sts[0].Flat = true
	return unionSafe(path, glyphs.Stroke(sts))
}

// harpoons draws ⥤: the harpoon ⇀ above the axis, and below it the harpoon
// with its barb down, the shafts HarpoonPitch heads apart and the barbs
// HarpoonHead of those of the arrows of the cell, so that the two tips stand
// apart and do not read as the head of ⇒.
func harpoons(b design.Params, r Rules) (outline.Path, error) {
	cm := cellOf(b, r)
	hh, hl := SmallHead*ArrowHead, SmallHead*ArrowHeadLength
	u := mathfont.NewUpright(cm.p, &mathfont.Cell{Arrow: ArrowInk, LongArrow: LongArrowInk,
		HeadHeight: math.Round(HarpoonHead * hh), HeadLength: math.Round(HarpoonHead * hl)})
	h, err := u.Glyph(0x21C0)
	if err != nil {
		return nil, err
	}
	a := cm.p.Punct.MathAxis
	d := math.Round(HarpoonPitch * hh / 2)
	down := reflected(h.Path, func(q pt) pt { return pt{X: q.X, Y: 2*a - q.Y} })
	return append(moveXY(h.Path, 0, d), moveXY(down, 0, -d)...), nil
}

// HarpoonPitch is the distance of the shafts of ⥤ over the height of the
// small head (SmallHead), and HarpoonHead the size of its barbs over that
// of the small head.
const (
	HarpoonPitch = 0.6
	HarpoonHead  = 0.6
)

// fractionScaleOf returns the scale of the figures of the fractions.
func fractionScaleOf(b design.Params) float64 {
	f := fractionForms["onehalf"]
	lo, hi := 0.2, 0.9
	for range 14 {
		mid := (lo + hi) / 2
		p, err := fraction(b, f, mid)
		if err != nil {
			hi = mid
			continue
		}
		if inkWidth(p.Round()) < FractionInk {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

// numeratorOne draws ⅟: the numerator one and the slash of the fractions.
func numeratorOne(b design.Params, r Rules) (outline.Path, error) {
	return fraction(b, fractionForm{num: []string{"one"}, weight: 0.55}, fractionScaleOf(b))
}

// sansOne draws the bold sans-serif figure one: a heavy stem with a flag, no
// foot.
func sansOne(b design.Params, r Rules) (outline.Path, error) {
	one, err := placed("one", b, r)
	if err != nil {
		return nil, err
	}
	_, _, _, h := one.BBox()
	w := math.Round(1.25 * b.Figures.Stem)
	sx := 40.0
	stem := rectPath(sx-w/2, 0, sx+w/2, h)
	flag := polygon(true, pt{X: sx, Y: h - 2}, pt{X: sx - 190, Y: h - 190},
		pt{X: sx - 190, Y: h - 190 - 0.8*w}, pt{X: sx, Y: h - 0.9*w - 40})
	return append(stem, flag...), nil
}

// A pen is a broad nib: Width wide, held at Angle degrees, so that a stroke
// running in the direction d is Width·|sin(d − Angle)| thick, and no thinner
// than Hair.
type pen struct{ Width, Angle, Hair float64 }

// penAt is a point of the centre line of a stroke of a pen: the point, the
// direction of the stroke there and a factor of the width of the nib, 1 if
// zero, by which a stroke swells or tapers.
type penAt struct{ X, Y, Dir, K float64 }

// thick returns the thickness of a stroke of the pen in the direction d.
func (n pen) thick(d float64) float64 {
	return math.Max(n.Hair, n.Width*math.Abs(math.Sin((d-n.Angle)*math.Pi/180)))
}

// stroke returns the stroke of the pen through the points: at each point
// the stroke is as thick as the pen makes it in the direction of the point,
// times the factor of the point, and its edges run between the points
// without jumps of curvature (glyphs.Stroke).
func (n pen) stroke(pts ...penAt) (outline.Path, error) {
	sts := make([]glyphs.Station, len(pts))
	for i, q := range pts {
		k := q.K
		if k == 0 {
			k = 1
		}
		sts[i] = glyphs.Station{X: q.X, Y: q.Y, Dir: q.Dir, W: n.thick(q.Dir) * k}
	}
	return unionSafe(glyphs.Stroke(sts))
}

// The pen of 𝔖 and ℯ is FrakPen capital stems wide, held at FrakAngle
// degrees, and its hairline is FrakHair thin strokes of the capitals.
const (
	FrakPen   = 1.2
	FrakAngle = 35.0
	FrakHair  = 0.55
)

// FrakInk is the ink width of 𝔖.
const FrakInk = 440.0

// inBox returns the points, given in a box from (0, 0) to (1, 1) with
// directions in that box, carried to the box from (x0, y0) to (x1, y1).
func inBox(x0, y0, x1, y1 float64, pts ...penAt) []penAt {
	out := make([]penAt, len(pts))
	for i, q := range pts {
		d := q.Dir * math.Pi / 180
		out[i] = penAt{X: x0 + q.X*(x1-x0), Y: y0 + q.Y*(y1-y0),
			Dir: math.Atan2((y1-y0)*math.Sin(d), (x1-x0)*math.Cos(d)) * 180 / math.Pi, K: q.K}
	}
	return out
}

// frakturS draws 𝔖 at the cap height with the pen of the capitals: one
// stroke which runs from the top of a round bowl down its left side, along
// the foot and up the right into a smaller bowl, whose top turns back to the
// left in a wave and curls up inside the large bowl; and on the top of the
// large bowl a tilde, which falls to the right and rises in a hairline to a
// point.
func frakturS(b design.Params, r Rules) (outline.Path, error) {
	n := pen{Width: whole(FrakPen * b.Caps.Stem), Angle: FrakAngle, Hair: whole(FrakHair * b.Caps.RoundThin)}
	h, o, w := b.CapHeight, b.OvershootUpper, FrakInk
	x0, x1 := n.thick(270)/2, w-n.thick(90)/2
	y0, y1 := -o+n.thick(0)/2, h+o-n.thick(180)/2
	body, err := n.stroke(inBox(x0, y0, x1, y1,
		penAt{X: 0.62, Y: 0.88, Dir: 140},
		penAt{X: 0.40, Y: 1, Dir: 185},
		penAt{X: 0.10, Y: 0.78, Dir: 245},
		penAt{X: 0, Y: 0.45, Dir: 270},
		penAt{X: 0.12, Y: 0.08, Dir: 310},
		penAt{X: 0.46, Y: 0, Dir: 0},
		penAt{X: 0.86, Y: 0.10, Dir: 50},
		penAt{X: 1, Y: 0.36, Dir: 90},
		penAt{X: 0.84, Y: 0.57, Dir: 165},
		penAt{X: 0.52, Y: 0.52, Dir: 190},
		penAt{X: 0.30, Y: 0.47, Dir: 175, K: 0.85},
		penAt{X: 0.21, Y: 0.59, Dir: 90, K: 0.65},
		penAt{X: 0.36, Y: 0.72, Dir: 0, K: 0.5},
	)...)
	if err != nil {
		return nil, err
	}
	horn, err := n.stroke(inBox(x0, y0, x1, y1,
		penAt{X: 0.40, Y: 0.97, Dir: -25},
		penAt{X: 0.76, Y: 0.80, Dir: -15},
		penAt{X: 1.02, Y: 0.96, Dir: 60, K: 0.7},
	)...)
	if err != nil {
		return nil, err
	}
	return unionSafe(body, horn)
}

// scriptE draws ℯ: a looped e of the pen of 𝔖 at the x-height, its entry
// rising from the left into the loop, which turns back over the eye and
// falls round the bowl to an exit on the right.
func scriptE(b design.Params, r Rules) (outline.Path, error) {
	n := pen{Width: whole(FrakPen * b.Stem), Angle: FrakAngle, Hair: whole(FrakHair * b.ThinLower)}
	x, o := b.XHeight, b.OvershootLower
	w := 400.0
	return n.stroke(
		penAt{X: 0.02 * w, Y: 0.28 * x, Dir: 20, K: 0.7},
		penAt{X: 0.50 * w, Y: 0.48 * x, Dir: 35},
		penAt{X: 0.80 * w, Y: 0.80 * x, Dir: 100},
		penAt{X: 0.55 * w, Y: x + o - 0.3*n.Width, Dir: 180},
		penAt{X: 0.22 * w, Y: 0.62 * x, Dir: 255},
		penAt{X: 0.20 * w, Y: 0.25 * x, Dir: 290},
		penAt{X: 0.48 * w, Y: -o + 0.3*n.Width, Dir: 0},
		penAt{X: 0.80 * w, Y: 0.12 * x, Dir: 40},
		penAt{X: 0.98 * w, Y: 0.26 * x, Dir: 50, K: 0.6},
	)
}

// ChevronWidth is the ink of one chevron of ≪, ≫ and ⋙ over the ink of the
// cell, for two and for three chevrons: the rest is the pitch of the
// chevrons, which keeps a white between their arms at small sizes.
var ChevronWidth = map[int]float64{2: 0.58, 3: 0.42}

// chevrons draws ≪, ≫ or ⋙: n chevrons as high as the sign name of the
// monospace, in the rule of the signs, set side by side.  The chevrons keep
// the clearance floor apart, and RoundSlack beyond it: where they would come
// closer, they are narrower, down to ChevronNarrowest of their width.
func chevrons(name string, n int, b design.Params, r Rules) (outline.Path, error) {
	a, err := placed(name, b, r)
	if err != nil {
		return nil, err
	}
	_, y0, _, y1 := a.BBox()
	room := r.Advance - 2*r.MinSide
	at := func(w float64) outline.Path {
		c := chevron(w, y1-y0, b.Punct.MathThick, b.Punct.MathVertexFlat)
		if name == "greater" {
			c = reflected(c, func(q pt) pt { return pt{X: w - q.X, Y: q.Y} })
		}
		pitch := math.Floor((room - w) / float64(n-1))
		var out outline.Path
		for i := range n {
			out = append(out, moveXY(c, r.MinSide+float64(i)*pitch, math.Round((y0+y1)/2))...)
		}
		return out
	}
	apart := func(path outline.Path) float64 {
		d := math.Inf(1)
		for i := 1; i < len(path); i++ {
			d = math.Min(d, inkGap(path[i-1:i], path[i:i+1]))
		}
		return d
	}
	w := math.Round(ChevronWidth[n] * room)
	if want := design.ClearanceFloor(b) + RoundSlack; apart(at(w)) < want {
		lo, hi := ChevronNarrowest*w, w
		if apart(at(lo)) >= want {
			for range 30 {
				if m := (lo + hi) / 2; apart(at(m)) >= want {
					lo = m
				} else {
					hi = m
				}
			}
			w = math.Floor(lo)
		}
	}
	return at(w), nil
}

// ChevronNarrowest is the share of their width down to which the chevrons
// of ≪, ≫ and ⋙ are narrowed to keep their white (chevrons).
const ChevronNarrowest = 0.5

// chevron returns the outline of <, w wide and h high, with its tip on the
// level 0 at the left: two arms of the rule t, the tip cut flat by f and the
// ends of the arms cut upright.
func chevron(w, h, t, f float64) outline.Path {
	th := math.Atan2(h/2-f/2, w)
	u, v := math.Round(t/math.Sin(th)), math.Round(t/math.Cos(th))
	return polygon(true,
		pt{X: 0, Y: -f / 2}, pt{X: w, Y: -h / 2}, pt{X: w, Y: -h/2 + v},
		pt{X: u, Y: 0}, pt{X: w, Y: h/2 - v}, pt{X: w, Y: h / 2}, pt{X: 0, Y: f / 2})
}

// LessDotAt is the place of the middle of the dot of ⋖ from the tip of the
// less-than sign to the ends of its arms.
const LessDotAt = 0.8

// lessDot draws ⋖: the less-than sign of the monospace with a dot as small as
// those of the ellipsis in its opening.  The dot keeps the clearance floor
// from the arms, and RoundSlack beyond it: where it would come closer, it is
// smaller.
func lessDot(b design.Params, r Rules) (outline.Path, error) {
	a, err := placed("less", b, r)
	if err != nil {
		return nil, err
	}
	p, err := placed("period", b, r)
	if err != nil {
		return nil, err
	}
	px0, py0, px1, py1 := p.BBox()
	x0, _, x1, _ := a.BBox()
	cx, cy := math.Round(x0+LessDotAt*(x1-x0)), b.Punct.MathAxis
	at := func(k float64) outline.Path {
		return moveXY(scaleXY(moveXY(p, -(px0+px1)/2, -(py0+py1)/2), k), cx, cy)
	}
	k := EllipsisDot
	if want := design.ClearanceFloor(b) + RoundSlack; inkGap(at(k), a) < want {
		lo, hi := 0.0, k
		for range 30 {
			if m := (lo + hi) / 2; inkGap(at(m), a) >= want {
				lo = m
			} else {
				hi = m
			}
		}
		k = lo
	}
	return append(append(outline.Path{}, a...), at(k)...), nil
}
