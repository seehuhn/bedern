// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The superscripts and subscripts beyond ¹ ² ³ of the regular: the figures,
// the signs and the letters of the modifier letters and the subscript
// letters of Unicode, one system: every glyph is the glyph of the monospace
// scaled by ScriptScale (the scale of the superior figures of the regular)
// with its baseline at ScriptSupBase (superscripts) or at ScriptSubBase
// (subscripts), in figure heights, and centred in the cell.  The strokes
// have the weight of Figures.SupWeight stems: the glyph is drawn heavier
// before the scaling (smallGlyph).
const (
	ScriptScale   = 0.61
	ScriptSupBase = 0.435
	ScriptSubBase = -0.16
)

// ScriptExtraWeight is the weight, in stems, added to the weight of the
// superior figures for the letters: the thin strokes of the monospace's
// letters are lighter than those of its figures.
const ScriptExtraWeight = 0.0

// scriptForm names the source of a script glyph: the glyph of the monospace
// it is made from and the place of its baseline.
type scriptForm struct {
	src string
	sup bool
}

// scriptForms lists the superscripts and subscripts of this file by name.
var scriptForms = map[rune]scriptForm{
	0x2070: {"zero", true}, 0x2071: {"i", true}, 0x207A: {"plus", true},
	0x207B: {"minus", true}, 0x207F: {"n", true},
	0x2080: {"zero", false}, 0x2081: {"one", false}, 0x2082: {"two", false},
	0x2083: {"three", false}, 0x2084: {"four", false}, 0x2085: {"five", false},
	0x2086: {"six", false}, 0x2087: {"seven", false}, 0x2088: {"eight", false},
	0x208A: {"plus", false}, 0x208B: {"minus", false},
	0x2090: {"a", false}, 0x2091: {"e", false}, 0x2092: {"o", false}, 0x2093: {"x", false},
	0x2095: {"h", false}, 0x2096: {"k", false}, 0x2097: {"l", false}, 0x2098: {"m", false},
	0x2099: {"n", false}, 0x209A: {"p", false}, 0x209B: {"s", false}, 0x209C: {"t", false},
	0x1D62: {"i", false}, 0x1D63: {"r", false}, 0x1D64: {"u", false}, 0x1D65: {"v", false},
	0x2C7C: {"j", false},
	0x02B3: {"r", true}, 0x02E2: {"s", true}, 0x02E3: {"x", true},
	0x1D2C: {"A", true}, 0x1D34: {"H", true}, 0x1D38: {"L", true}, 0x1D40: {"T", true},
	0x1D41: {"U", true},
	0x1D43: {"a", true}, 0x1D47: {"b", true}, 0x1D48: {"d", true}, 0x1D49: {"e", true},
	0x1D50: {"m", true}, 0x1D52: {"o", true}, 0x1D56: {"p", true}, 0x1D9C: {"c", true},
	0x1DA0: {"f", true},
	// The superscript perpendicular sign of the orthogonal complement.
	0x15EE: {"uni22A5", true},
}

func init() {
	for c, f := range scriptForms {
		mathRunes = append(mathRunes, c)
		name := mathName(c)
		drawings[name] = func(b design.Params, r Rules) Glyph { return scriptGlyph(name, f, b, r) }
	}
}

// scriptBase returns the height of the baseline of the scripts, rounded.
func scriptBase(sup bool, b design.Params) float64 {
	if sup {
		return math.Round(ScriptSupBase * b.Figures.Height)
	}
	return math.Round(ScriptSubBase * b.Figures.Height)
}

// barThickness returns the thickness of the horizontal bar of a plus sign,
// measured at the abscissae of its points near the middle of the height.
func barThickness(plus outline.Path) float64 {
	_, y0, _, y1 := plus.BBox()
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, c := range plus {
		ys := []float64{c.Start.Y}
		for _, s := range c.Segs {
			ys = append(ys, s.P3.Y)
		}
		for _, y := range ys {
			if y > y0+0.3*(y1-y0) && y < y1-0.3*(y1-y0) {
				lo, hi = math.Min(lo, y), math.Max(hi, y)
			}
		}
	}
	if hi < lo {
		return 0
	}
	return hi - lo
}

// scriptSource returns the outline, at the full size, of the source of a
// script glyph, with the baseline at 0.
func scriptSource(src string, b design.Params, r Rules) (outline.Path, error) {
	if src == "minus" {
		plus := place("plus", b, r)
		if plus.Err != nil {
			return nil, plus.Err
		}
		x0, y0, x1, y1 := plus.Path.BBox()
		t := barThickness(plus.Path)
		cy := math.Round((y0 + y1) / 2)
		return rectPath(x0, cy-math.Round(t/2), x1, cy+math.Round(t/2)), nil
	}
	g := place(src, b, r)
	if g.Err != nil && !(r.Draft && checkOnly(g)) {
		return nil, g.Err
	}
	return g.Path, nil
}

// scriptGlyph draws the script glyph name of the form f.
func scriptGlyph(name string, f scriptForm, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Params: b}
	path, err := smallGlyph(f.src, ScriptScale, b, r)
	if err != nil {
		out.Err = err
		return out
	}
	path = moveXY(path, 0, scriptBase(f.sup, b))
	out.Path = centred(path.Round(), r)
	out.Ink = inkWidth(out.Path)
	return out
}

// smallGlyph returns the glyph src of the monospace scaled by k, drawn
// before the scaling with its stems heavier, so that they have the weight of
// the superior figures (Figures.SupWeight stems, and ScriptExtraWeight
// more), as the figures of the fractions are drawn.  In the bold, where its
// narrowest white is narrower than the clearance floor and than that of the
// small glyph of the regular, less SlitSlack, it is drawn at the heaviest of
// the lighter steps of the rules at which it is not, or else at the step
// which leaves the widest white.
func smallGlyph(src string, k float64, b design.Params, r Rules) (outline.Path, error) {
	path, err := smallGlyphAt(src, k, b, r)
	if err != nil || !r.Bold {
		return path, err
	}
	q := regularOf(r)
	reg, err := smallGlyphAt(src, k, paramsOf(q), q)
	if err != nil {
		return path, nil
	}
	least := math.Min(design.ClearanceFloor(b), minWhite(reg)) - SlitSlack
	best, bestWhite := path, minWhite(path)
	for _, l := range r.lighter() {
		if bestWhite >= least {
			break
		}
		if p, err := smallGlyphAt(src, k, paramsOf(l), l); err == nil {
			if w := minWhite(p); w > bestWhite {
				best, bestWhite = p, w
			}
		}
	}
	return best, nil
}

// smallGlyphAt is smallGlyph at the weights of the rules r.  The ball of a
// small a of the bold keeps the clearance floor from its bowl, and
// RoundSlack beyond it, at the small size: where it would come closer, it
// moves further to the left, by ABallStep at a time, as far as its
// diameter (as the ball of a does at the full size, fitOnce).
func smallGlyphAt(src string, k float64, b design.Params, r Rules) (outline.Path, error) {
	if w := (b.Figures.SupWeight + ScriptExtraWeight) / k; w > 1 {
		heavier(&b, r, 1/w)
	}
	path, err := scriptSource(src, b, r)
	if err != nil {
		return nil, err
	}
	path = scaleXY(path, k)
	if src != "a" || !r.Bold {
		return path, nil
	}
	want := design.ClearanceFloor(b) + RoundSlack
	reach := b.AArcReach
	for move := ABallStep; minWhite(path) < want && move <= b.BallDiameter; move += ABallStep {
		b.AArcReach = reach - move
		if p, err := scriptSource(src, b, r); err == nil {
			path = scaleXY(p, k)
		}
	}
	return path, nil
}

// centred returns the path moved sideways to stand in the middle of the cell.
func centred(path outline.Path, r Rules) outline.Path {
	if len(path) == 0 {
		return path
	}
	x0, _, x1, _ := path.BBox()
	return shift(path, math.Round((r.Advance-x0-x1)/2))
}
