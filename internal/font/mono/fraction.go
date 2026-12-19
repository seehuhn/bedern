// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The fractions and the per mille signs have the form of a numerator, a
// steep slash and a denominator side by side in one cell: the numerator
// stands at the cap height on the left, the denominator on the baseline on
// the right, both made of the figures of the regular scaled down by one
// factor, which a search sets so that the ink fills the cell as the capitals
// do.  The strokes of the figures are drawn heavier beforehand by the
// weight over the scale, so that they keep SignWeight stems after the
// scaling.  The slash leans SlashLean degrees from the vertical and has the
// thickness SlashStems stems; SlashGap is the white between the slash and
// the figures.
const (
	FractionInk = CellInk
	SlashLean   = 9.0
	SlashStems  = 0.72
	SlashGap    = 22.0
	// FigureGap is the white between two figures of the denominator.
	FigureGap = 12.0
)

// A fractionForm names the figures of the numerator and of the denominator
// of a glyph and the weight of its figures in stems.
type fractionForm struct {
	num, den []string
	weight   float64
}

var fractionForms = map[string]fractionForm{
	"onequarter":    {[]string{"one"}, []string{"four"}, 0.55},
	"onehalf":       {[]string{"one"}, []string{"two"}, 0.55},
	"threequarters": {[]string{"three"}, []string{"four"}, 0.55},
	"perthousand":   {[]string{"zero"}, []string{"zero", "zero"}, 0.42},
	"uni2031":       {[]string{"zero"}, []string{"zero", "zero", "zero"}, 0.42},
}

// scaledFigure returns the figure of the regular with the strokes of the
// monospace's figures times weight over s, scaled by s, with its ink's left
// edge at 0 and its baseline at 0.  The beak of 2 keeps the clearance floor
// from the diagonal (beakWhite), and RoundSlack beyond it: where it would
// come closer, it rises less, down to the rise at which the white is within
// BeakSlack of that of a beak which does not rise.
func scaledFigure(fig string, b design.Params, weight, s float64) (outline.Path, error) {
	path, err := scaledFigureAt(fig, b, weight, s)
	if fig != "two" || err != nil {
		return path, err
	}
	want := design.ClearanceFloor(b) + RoundSlack
	if beakWhite(path) >= want {
		return path, nil
	}
	q := b
	q.Figures.TwoRise = 0
	if p, err := scaledFigureAt(fig, q, weight, s); err == nil {
		want = math.Min(want, beakWhite(p)-BeakSlack)
	}
	lo, hi := 0.0, b.Figures.TwoRise
	for range 20 {
		q.Figures.TwoRise = (lo + hi) / 2
		if p, err := scaledFigureAt(fig, q, weight, s); err == nil && beakWhite(p) >= want {
			lo = q.Figures.TwoRise
		} else {
			hi = q.Figures.TwoRise
		}
	}
	q.Figures.TwoRise = whole(math.Floor(lo))
	return scaledFigureAt(fig, q, weight, s)
}

// beakWhite returns the narrowest white of the right half of the figure 2:
// that between its beak and its diagonal.
func beakWhite(two outline.Path) float64 {
	x0, _, x1, _ := two.BBox()
	mid := (x0 + x1) / 2
	d, _, _ := two.MinDistanceExcept(design.SlitRatio, func(a0, a1, b0, b1 outline.Point) bool {
		return math.Min(a0.X, a1.X) < mid || math.Min(b0.X, b1.X) < mid
	})
	return d
}

// scaledFigureAt is scaledFigure without the limit of the beak of 2.
func scaledFigureAt(fig string, b design.Params, weight, s float64) (outline.Path, error) {
	q := b
	f := &q.Figures
	k := weight / s
	if fig == "three" {
		f.Thin = math.Min(f.Thin, 50/k)
	}
	for _, v := range []*float64{&f.Stem, &f.Round, &f.Thin, &f.Heavy, &f.Bowl, &f.OneFlagThick,
		&f.TwoNeckThick, &f.TwoSerifThick, &f.ThreeUpperBowl, &f.FourDiag, &f.FourBar,
		&f.SevenTopThick, &f.SevenSerifThick, &f.FiveStroke, &f.SixStemThick} {
		*v = whole(*v * k)
	}
	if fig == "one" {
		oneTweak(&q, Rules{})
	}
	path, _, err := draw(fig, q)
	if err != nil {
		return nil, err
	}
	path = scaleXY(path, s)
	x0, _, _, _ := path.BBox()
	return moveXY(path, -x0, 0), nil
}

// BeakSlack is how much narrower the white beside the beak of 2 may be
// than beside a beak which does not rise (scaledFigure).
const BeakSlack = 0.1

// RoundSlack is the white which a construction which keeps the clearance
// floor adds to it for the rounding of the outline to whole units.
const RoundSlack = 1.0

// fraction draws the glyph name of the form f at the scale s, returning
// the path before it is centred.
func fraction(b design.Params, f fractionForm, s float64) (outline.Path, error) {
	p := b
	top := p.CapHeight
	t := whole(SlashStems * p.Stem)
	lean := math.Tan(SlashLean * math.Pi / 180)
	var num, den outline.Path
	nx := 0.0
	for _, g := range f.num {
		path, err := scaledFigure(g, b, f.weight, s)
		if err != nil {
			return nil, err
		}
		_, _, x1, _ := path.BBox()
		num = append(num, moveXY(path, nx, 0)...)
		nx += x1 + FigureGap
	}
	nx -= FigureGap
	_, ny0, _, ny1 := num.BBox()
	num = moveXY(num, 0, top-ny1)
	nBase := ny0 + top - ny1
	// The centre line of the slash is x(y) = xc + lean*(y - top/2); it
	// keeps SlashGap from the right edge of the numerator at its foot and
	// from the left edge of the denominator at its top.
	xc := nx + SlashGap + t/2/math.Cos(math.Atan(lean)) - lean*(nBase-top/2)
	dx := 0.0
	var dtop float64
	first := true
	for _, g := range f.den {
		path, err := scaledFigure(g, b, f.weight, s)
		if err != nil {
			return nil, err
		}
		_, _, x1, y1 := path.BBox()
		if first {
			dtop = y1
			first = false
		}
		den = append(den, moveXY(path, dx, 0)...)
		dx += x1 + FigureGap
	}
	left := xc + lean*(dtop-top/2) + t/2/math.Cos(math.Atan(lean)) + SlashGap
	den = moveXY(den, left, 0)
	h := t / 2 / math.Cos(math.Atan(lean))
	bottom, topY := -p.OvershootUpper, top+p.OvershootUpper
	xb, xt := xc+lean*(bottom-top/2), xc+lean*(topY-top/2)
	var bar outline.Path
	bar.MoveTo(xb-h, bottom)
	bar.LineTo(xb+h, bottom)
	bar.LineTo(xt+h, topY)
	bar.LineTo(xt-h, topY)
	return append(append(append(outline.Path{}, num...), bar...), den...), nil
}

// fitFraction builds the glyph name of the form f: the scale is searched so
// that the ink is FractionInk wide.
func fitFraction(name string, f fractionForm, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Target: FractionInk, Params: b}
	lo, hi := 0.2, 0.9
	var path outline.Path
	for range 14 {
		mid := (lo + hi) / 2
		p, err := fraction(b, f, mid)
		if err != nil {
			hi = mid
			continue
		}
		path = p
		if inkWidth(path.Round()) < FractionInk {
			lo = mid
		} else {
			hi = mid
		}
	}
	path, err := fraction(b, f, lo)
	if err != nil {
		out.Err = err
		return out
	}
	if path, err = unionSafe(path.Round()); err != nil {
		out.Err = err
		return out
	}
	out.Ink = inkWidth(path)
	x0, _, x1, _ := path.BBox()
	out.Path = shift(path, math.Round((r.Advance-x0-x1)/2))
	return out
}
