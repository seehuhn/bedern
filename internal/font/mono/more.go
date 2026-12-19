// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The glyphs of the regular and of the maths font beyond those which the fit
// of a letter gives: the combining marks and the other forms of the regular
// which have no code point of their own, and the signs which only the maths
// font has.

// extraNames lists the forms of the regular which have no code point beyond
// the combining marks: the forms of the accents over capitals, the capital
// form of the sharp s, the Turkish i and the narrower ties.
var extraNames = []string{
	"S_S", "i.loclTRK",
	"acute.case", "breve.case", "caron.case", "circumflex.case", "dieresis.case",
	"dotaccent.case", "grave.case", "hungarumlaut.case", "macron.case", "ring.case",
	"tilde.case",
	"acutecomb.case", "gravecomb.case", "tildecomb.case", "uni0302.case", "uni0304.case",
	"uni0306.case", "uni0307.case", "uni0308.case", "uni030A.case", "uni030B.case",
	"uni030C.case",
	"tieaccentcapital.new", "tieaccentlowercase.new",
}

// markRunes holds the combining marks of the regular by name.
var markRunes = sync.OnceValue(func() map[string]rune {
	out := map[string]rune{}
	for _, m := range glyphs.MarkGlyphs() {
		if m.Combining {
			out[m.Name] = m.Rune
		}
	}
	return out
})

// zeroWidth says whether the glyph is a combining mark without advance: it
// stands over the middle of the cell before it.
func zeroWidth(name string) bool {
	if _, ok := markRunes()[name]; ok {
		return true
	}
	base, isCase := strings.CutSuffix(name, ".case")
	_, ok := markRunes()[base]
	return isCase && ok && extraNameSet()[name]
}

// extraNameSet holds extraNames as a set.
var extraNameSet = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, n := range extraNames {
		out[n] = true
	}
	return out
})

// shallowCommas returns the path with every contour which lies wholly below
// the baseline and reaches deeper than the j, the comma below, scaled about
// its top so that it reaches the depth of j.
func shallowCommas(path outline.Path, b design.Params) outline.Path {
	out := make(outline.Path, 0, len(path))
	for _, c := range path {
		x0, y0, x1, y1 := outline.Path{c}.BBox()
		if y1 >= 0 || y0 >= -b.JDepth {
			out = append(out, c)
			continue
		}
		cx, k := (x0+x1)/2, (y1+b.JDepth)/(y1-y0)
		out = append(out, mapPath(outline.Path{c}, func(p outline.Point) outline.Point {
			return outline.Point{X: cx + (p.X-cx)*k, Y: y1 + (p.Y-y1)*k}
		})...)
	}
	return out
}

// markGlyph draws a combining mark of the regular with the weights of the
// monospace, standing over the middle of the cell before its own.
func markGlyph(name string, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name)}}
	path, _, err := draw(name, b)
	if err != nil {
		out.Err = err
		return out
	}
	if err := checkGlyph(b, name); err != nil {
		out.Err = err
	}
	// The regular puts the middle of the ink half the advance of n to the
	// left; the cell is r.Advance wide.
	dx := math.Round(design.NAdvance(b)/2 - r.Advance/2)
	out.Path = shift(shallowCommas(path, b).Round(), dx)
	out.Params = b
	out.Ink = inkWidth(out.Path)
	return out
}

// unionSafe is glyphs.Union with a refusal turned into an error (safely).
func unionSafe(parts ...outline.Path) (out outline.Path, err error) {
	err = safely("mono: union", func() error {
		out = glyphs.Union(parts...)
		return nil
	})
	return out, err
}

// markNamesSorted returns the names of the combining marks of the regular,
// in the order of their code points.
func markNamesSorted() []string {
	var out []string
	for n := range markRunes() {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return markRunes()[out[i]] < markRunes()[out[j]] })
	return out
}

// EllipsisDot is the size of the dots of the ellipsis over the full stop.
const EllipsisDot = 1.0

// EllipsisGap is the least white between two dots of the ellipsis, over the
// dot, and BoldEllipsisGap that of the bold, whose dots are heavier in the
// same cell.
const (
	EllipsisGap     = 0.5
	BoldEllipsisGap = 0.25
)

// ellipsisScale returns the size of the dots of the ellipsis over a dot of
// the width w: EllipsisDot, or less if three dots would then stand closer
// than EllipsisGap (BoldEllipsisGap) dots in the ink of the cell.
func ellipsisScale(w float64, r Rules) float64 {
	gap := EllipsisGap
	if r.Bold {
		gap = BoldEllipsisGap
	}
	return math.Min(EllipsisDot, (r.Advance-2*r.MinSide)/(3+2*gap)/w)
}

// dots draws the three dots of the ellipsis: the full stop of the
// monospace three times, as close as the ink allows, on the height of the
// dot of the glyph at, which is the full stop for the ellipsis and the
// middle dot for the ellipsis on the middle line.
func dots(name, at string) func(b design.Params, r Rules) Glyph {
	return func(b design.Params, r Rules) Glyph {
		out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}}
		d := Fit(at, b, r)
		if d.Err != nil || len(d.Path) == 0 {
			out.Err = d.Err
			return out
		}
		// The dots are smaller than the full stop, so that three of them
		// stand apart in the cell.
		x0, y0, x1, y1 := d.Path.BBox()
		cx, cy := (x0+x1)/2, (y0+y1)/2
		dot := moveXY(scaleXY(moveXY(d.Path, -cx, -cy), ellipsisScale(x1-x0, r)), cx, cy)
		x0, _, x1, _ = dot.BBox()
		pitch := math.Round((r.Advance - 2*r.MinSide - (x1 - x0)) / 2)
		var path outline.Path
		for i := -1; i <= 1; i++ {
			path = append(path, moveXY(dot, float64(i)*pitch, 0)...)
		}
		path = path.Round()
		out.Path = path
		out.Ink = inkWidth(path)
		out.Params = d.Params
		return out
	}
}

// divideSign draws ÷.  The larger dots of the bold (divideTweak) stand as
// far from the bar as those of the regular.
func divideSign(b design.Params, r Rules) Glyph {
	if !r.Bold {
		return Fit("divide", b, r)
	}
	rr := regularOf(r)
	want := dotWhite(Fit("divide", paramsOf(rr), rr).Path)
	return fitBy("divide", "divide", fits["divide"], true, b, r, func(q design.Params) (outline.Path, error) {
		path, _, err := draw("divide", q)
		if err != nil {
			return nil, err
		}
		// The contour which crosses the axis is the bar, the others
		// the dots.
		axis := q.Punct.MathAxis
		var bar outline.Path
		for _, c := range path {
			if _, y0, _, y1 := (outline.Path{c}).BBox(); y0 < axis && axis < y1 {
				bar = outline.Path{c}
			}
		}
		_, b0, _, b1 := bar.BBox()
		out := make(outline.Path, 0, len(path))
		for _, c := range path {
			_, y0, _, y1 := (outline.Path{c}).BBox()
			switch {
			case y0 >= b1:
				out = append(out, moveXY(outline.Path{c}, 0, b1+want-y0)...)
			case y1 <= b0:
				out = append(out, moveXY(outline.Path{c}, 0, b0-want-y1)...)
			default:
				out = append(out, c)
			}
		}
		return out, nil
	}, nil)
}

// dotWhite returns the white between the bar of ÷ and its upper dot.
func dotWhite(path outline.Path) float64 {
	var top []float64
	for _, c := range path {
		_, y0, _, y1 := (outline.Path{c}).BBox()
		top = append(top, y0, y1)
	}
	// The contours of ÷ from the top: the upper dot, the bar, the lower dot.
	_, _, _, ymax := path.BBox()
	var dotBottom, barTop float64 = ymax, -math.MaxFloat64
	for i := 0; i < len(top); i += 2 {
		if top[i+1] == ymax {
			dotBottom = top[i]
		}
	}
	for i := 0; i < len(top); i += 2 {
		if top[i+1] <= dotBottom && top[i+1] > barTop {
			barTop = top[i+1]
		}
	}
	return dotBottom - barTop
}

func init() {
	drawings["divide"] = divideSign
	drawings["ellipsis"] = dots("ellipsis", "period")
	drawings["uni22EF"] = dots("uni22EF", "periodcentered")
	drawings["uni2223"] = divides
	drawings["uni22A4"] = perp(true)
	drawings["uni22A5"] = perp(false)
}

// divides draws ∣: the bar of the monospace, as heavy, but as high as the
// capitals and centred on the axis, so that it differs from the bar.
func divides(b design.Params, r Rules) Glyph {
	g := Fit("bar", b, r)
	g.Name, g.Rune = "uni2223", runeOf("uni2223")
	if g.Err != nil || len(g.Path) == 0 {
		return g
	}
	x0, _, x1, _ := g.Path.BBox()
	h, axis := b.CapHeight/2, b.Punct.MathAxis
	g.Path = rectPath(x0, math.Round(axis-h), x1, math.Round(axis+h))
	return g
}

// perp draws ⊥, or ⊤ if down: a stem of the rule from the baseline to the
// cap height, and a bar of the rule as wide as the plus at its foot, or at
// its head.
func perp(down bool) func(b design.Params, r Rules) Glyph {
	name := "uni22A5"
	if down {
		name = "uni22A4"
	}
	return func(b design.Params, r Rules) Glyph {
		out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Params: b}
		plus := Fit("plus", b, r)
		if plus.Err != nil {
			out.Err = plus.Err
			return out
		}
		x0, _, x1, _ := plus.Path.BBox()
		t, h := b.Punct.MathThick, b.CapHeight
		cx := (x0 + x1) / 2
		// The stem runs into the middle of the bar: edges which lie on
		// one another defeat the union.
		bar, y0, y1 := rectPath(x0, 0, x1, t), math.Round(t/2), h
		if down {
			bar, y0, y1 = rectPath(x0, h-t, x1, h), 0, h-math.Round(t/2)
		}
		path, err := unionSafe(bar, rectPath(math.Round(cx-t/2), y0, math.Round(cx+t/2), y1))
		if err != nil {
			out.Err = err
			return out
		}
		return placedMath(out, path, r)
	}
}

// rectPath returns the rectangle as a counter-clockwise contour.
func rectPath(x0, y0, x1, y1 float64) outline.Path {
	var p outline.Path
	p.MoveTo(x0, y0)
	p.LineTo(x1, y0)
	p.LineTo(x1, y1)
	p.LineTo(x0, y1)
	return p
}

// crossed draws the capital letter of the monospace with horizontal bars
// across it, as long as the cell allows ink, at the heights which bars
// gives from the letter and the bar of its capitals.  The bars keep the
// clearance floor, and RoundSlack beyond it, from the letter, or the
// narrowest white of the letter where that is narrower: where they would
// come closer, they are thinner.
func crossed(name, letter string, bars func(l Glyph, t float64) []float64) func(b design.Params, r Rules) Glyph {
	return func(b design.Params, r Rules) Glyph {
		out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}}
		l := Fit(letter, b, r)
		if l.Err != nil || len(l.Path) == 0 {
			out.Err = l.Err
			return out
		}
		at := func(t float64) (outline.Path, error) {
			parts := []outline.Path{l.Path}
			for _, y := range bars(l, t) {
				parts = append(parts, rectPath(r.MinSide, math.Round(y-t/2), r.Advance-r.MinSide, math.Round(y+t/2)))
			}
			path, err := unionSafe(parts...)
			return path.Round(), err
		}
		t := l.Params.Caps.Bar
		path, err := at(t)
		if err != nil {
			out.Err = err
			return out
		}
		want := math.Min(design.ClearanceFloor(l.Params)+RoundSlack, minWhite(l.Path))
		if minWhite(path) < want {
			lo, hi := 0.0, t
			for range 20 {
				m := (lo + hi) / 2
				if p, err := at(m); err == nil && minWhite(p) >= want {
					lo = m
				} else {
					hi = m
				}
			}
			if p, err := at(math.Floor(lo)); err == nil && lo > 0 {
				path = p
			}
		}
		out.Path = path
		out.Ink = inkWidth(out.Path)
		out.Params = l.Params
		return out
	}
}

func init() {
	drawings["uni20A6"] = crossed("uni20A6", "N", func(l Glyph, t float64) []float64 {
		h := l.Params.CapHeight
		return []float64{0.36 * h, 0.64 * h}
	})
	drawings["uni20B1"] = crossed("uni20B1", "P", func(l Glyph, t float64) []float64 {
		// The bars divide the counter of the bowl into three whites.
		_, y0, _, y1 := l.Path[1:2].BBox()
		white := (y1 - y0 - 2*t) / 3
		return []float64{y0 + white + t/2, y1 - white - t/2}
	})
	drawings["uni20A9"] = crossed("uni20A9", "W", func(l Glyph, t float64) []float64 {
		h := l.Params.CapHeight
		return []float64{0.38 * h, 0.58 * h}
	})
}

func init() {
	// The ball at the foot of the bold ß is placed only for a smaller ball.
	fits["germandbls"] = fit{0, nil, func(p *design.Params, r Rules) {
		if r.Bold {
			p.BallDiameter = whole(p.BallDiameter * 0.9)
		}
	}}
	// The mho is the capital omega upside down.
	drawings["uni2127"] = func(b design.Params, r Rules) Glyph {
		g := place("uni03A9", b, r)
		g.Name, g.Rune = "uni2127", runeOf("uni2127")
		x0, y0, x1, y1 := g.Path.BBox()
		g.Path = mapPath(g.Path, func(q outline.Point) outline.Point {
			return outline.Point{X: x0 + x1 - q.X, Y: y0 + y1 - q.Y}
		})
		return g
	}
	// The ohm sign is the capital omega.
	drawings["Omega"] = func(b design.Params, r Rules) Glyph {
		g := place("uni03A9", b, r)
		g.Name, g.Rune = "Omega", runeOf("Omega")
		return g
	}
}

// etaFromN draws η: the n of the monospace with its right stem carried down
// to the descender without its foot serif.  The η of the pen of the maths
// font turns its entry tighter than the pen of the bold allows, and the
// monospace draws η from its n in every weight.
func etaFromN(b design.Params, r Rules) Glyph {
	n := place("n", b, r)
	out := Glyph{Glyph: glyphs.Glyph{Name: "uni03B7", Rune: 0x03B7, Advance: r.Advance}, Params: n.Params}
	if n.Err != nil {
		out.Err = n.Err
		return out
	}
	c := n.Path.CrossingsX(b.XHeight / 2)
	if len(c) != 4 {
		out.Err = fmt.Errorf("mono: η: the n has %d edges at half the x-height", len(c))
		return out
	}
	// The nodes of the right foot: below a third of the x-height, right
	// of the middle of the counter.
	low, mid, d := b.XHeight/3, (c[1]+c[2])/2, -b.Descender
	var path outline.Path
	for _, k := range n.Path {
		nodes := []pt{k.Start}
		for _, s := range k.Segs {
			nodes = append(nodes, s.P3)
		}
		foot := func(q pt) bool { return q.Y < low && q.X > mid }
		// Start the contour at a node which is not in the foot.
		start := -1
		for i, q := range nodes {
			if !foot(q) {
				start = i
				break
			}
		}
		if start < 0 || !slices.ContainsFunc(nodes, foot) {
			path = append(path, k)
			continue
		}
		k = startAtNode(k, start)
		var segs []outline.Segment
		var prev pt = k.Start
		inFoot := false
		for _, s := range closedSegs(k) {
			switch {
			case foot(s.P3) && !inFoot:
				inFoot = true
				a, z := pt{X: c[3], Y: d}, pt{X: c[2], Y: d}
				if math.Abs(prev.X-c[2]) < math.Abs(prev.X-c[3]) {
					a, z = z, a
				}
				segs = append(segs, outline.Segment{P3: a}, outline.Segment{P3: z})
			case foot(s.P3):
			case inFoot:
				inFoot = false
				segs = append(segs, outline.Segment{P3: s.P3})
			default:
				segs = append(segs, s)
			}
			prev = s.P3
		}
		path = append(path, outline.Contour{Start: k.Start, Segs: segs})
	}
	out.Path = centred(path, r)
	out.Ink = inkWidth(path)
	return out
}

// startAtNode returns the contour started at its node i (0 is the start).
func startAtNode(c outline.Contour, i int) outline.Contour {
	segs := closedSegs(c)
	if i == 0 {
		return outline.Contour{Start: c.Start, Segs: segs}
	}
	return outline.Contour{Start: segs[i-1].P3, Segs: append(append([]outline.Segment{}, segs[i:]...), segs[:i]...)}
}

// closedSegs returns the segments of the contour with the closing line
// written out.
func closedSegs(c outline.Contour) []outline.Segment {
	segs := append([]outline.Segment{}, c.Segs...)
	if n := len(segs); n == 0 || segs[n-1].P3 != c.Start {
		segs = append(segs, outline.Segment{P3: c.Start})
	}
	return segs
}

func init() { drawings["uni03B7"] = etaFromN }
