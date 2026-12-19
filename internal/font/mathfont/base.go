// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"fmt"
	"math"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	upright "seehuhn.de/go/bedern/internal/font/greek"
	"seehuhn.de/go/bedern/internal/outline"
)

// The building blocks of the upright glyphs, which Glyphs puts together for
// the maths font and which Upright gives one at a time, for the fonts which
// fit single glyphs to a cell of their own.

// uprightRoman returns the glyph name of the roman as the maths font has it:
// a combining accent without side spaces, a letter with the italics
// correction of the upright letters.
func uprightRoman(r *roman, name string, c rune) Glyph {
	path, adv := r.get(name)
	g := Glyph{Name: name, Rune: c, Advance: math.Round(adv), Path: path, Class: Ord, Like: name}
	if accentNames[name] {
		g.Path, g.Advance = withSides(path.Round(), 0, 0)
		g.Class = Accent
	}
	if len(name) == 1 {
		g = uprightCorrection(g)
	}
	return g
}

// romanGlyphs returns .notdef, the space and the glyphs of the roman which
// the maths font has, with their code points.
func romanGlyphs(r *roman) []Glyph {
	runes := map[string]rune{}
	for _, e := range glyphTable() {
		runes[e.name] = e.r
	}
	names := append([]string{".notdef", "space"}, romanNames()...)
	out := make([]Glyph, len(names))
	var wg sync.WaitGroup
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = uprightRoman(r, n, runes[n])
		}()
	}
	wg.Wait()
	return out
}

// sizeDelimiters gives the delimiters among gs their larger sizes and their
// assemblies and returns the larger sizes.
func sizeDelimiters(gs []Glyph, p design.Params) ([]Glyph, error) {
	sizes, variants, parts, err := delimGlyphs(p)
	if err != nil {
		return nil, err
	}
	for _, base := range []string{"slash", "backslash"} {
		for k := range delimSizes {
			variants[base] = append(variants[base], fmt.Sprintf("%s.v%d", base, k+1))
		}
	}
	for i := range gs {
		gs[i].Variants = variants[gs[i].Name]
		gs[i].Parts = parts[gs[i].Name]
	}
	return sizes, nil
}

// greekGlyph returns a letter of the upright Greek lowercase as the maths
// font has it.
func greekGlyph(g glyphs.Glyph) Glyph {
	return Glyph{Name: fmt.Sprintf("uni%04X", g.Rune), Rune: g.Rune, Advance: g.Advance, Path: g.Path, Class: Ord}
}

// A Cell gives the sizes of the glyphs drawn for a cell narrower than the
// glyphs of the maths font: the ink widths of the arrows and of the long
// arrows, the height and the length of the heads, the line and the white
// of the double-struck letters, the ink width of Υ and the top of its
// straight stem as a share of the cap height, and the top of the hook of ↪
// above the axis.  A size which is zero is that of the maths font.  The
// other glyphs take their widths from the parameters.
type Cell struct {
	Arrow, LongArrow        float64
	HeadHeight, HeadLength  float64
	DSLine, DSGap           float64
	UpsilonInk, UpsilonFork float64
	HookTop                 float64
}

// Upright draws single upright glyphs of the maths font for one set of
// parameters, each by the construction which draws it in the maths font and
// without the others.  The glyphs of one Upright share the outlines of the
// roman which they are made from.
type Upright struct {
	r *roman
}

// NewUpright returns the upright glyphs for the parameters p, with the arrows
// drawn in the sizes of cell if it is not nil, and the Greek lowercase drawn
// with the weights of p.
func NewUpright(p design.Params, cell *Cell) *Upright {
	r := newRoman(p)
	r.cell = cell
	return &Upright{r: r}
}

// uprightSource says where the upright glyph of a code point comes from.
type uprightSource struct {
	roman string      // a glyph of the roman
	deriv *derivation // a derived sign or a Greek capital
	greek bool        // a letter of the Greek lowercase
	op    *bigOp      // a big operator, at its text size
	ds    int         // a double-struck letter: its index in dsLetters, plus one
}

// uprightIndex holds the source of each code point, the first of the order
// of Glyphs where two give the same code point.
var uprightIndex = sync.OnceValue(func() map[rune]uprightSource {
	out := map[rune]uprightSource{}
	add := func(c rune, s uprightSource) {
		if _, ok := out[c]; !ok && c != 0 {
			out[c] = s
		}
	}
	runes := map[string]rune{}
	for _, e := range glyphTable() {
		runes[e.name] = e.r
	}
	for _, n := range romanNames() {
		add(runes[n], uprightSource{roman: n})
	}
	for i := range derivations {
		add(derivations[i].r, uprightSource{deriv: &derivations[i]})
	}
	for i := range greekCapitals {
		add(greekCapitals[i].r, uprightSource{deriv: &greekCapitals[i]})
	}
	for _, c := range upright.Alphabet + upright.VariantLetters {
		add(c, uprightSource{greek: true})
	}
	for i := range bigOps {
		add(bigOps[i].r, uprightSource{op: &bigOps[i]})
	}
	for i := range bigSetOps {
		add(bigSetOps[i].r, uprightSource{op: &bigSetOps[i]})
	}
	for i, l := range dsLetters {
		add(l.r, uprightSource{ds: i + 1})
	}
	return out
})

// Glyph returns the upright glyph of the maths font for the code point c.
// A construction which fails returns an error and no glyph.
func (u *Upright) Glyph(c rune) (g Glyph, err error) {
	defer func() {
		if e := recover(); e != nil {
			g, err = Glyph{}, fmt.Errorf("mathfont: U+%04X: the construction fails: %v", c, e)
		}
	}()
	s, ok := uprightIndex()[c]
	switch {
	case !ok:
		return Glyph{}, fmt.Errorf("mathfont: no upright glyph for U+%04X", c)
	case s.roman != "":
		return uprightRoman(u.r, s.roman, c), nil
	case s.deriv != nil:
		d := s.deriv
		path, adv := d.draw(u.r)
		return Glyph{Name: d.name, Rune: d.r, Advance: math.Round(adv), Path: path, Class: d.class, Like: d.like, Mirror: mirrorLike[d.name]}, nil
	case s.greek:
		return u.Greek(c, 1)
	case s.op != nil:
		path, adv := s.op.draw(u.r.p, false)
		return Glyph{Name: s.op.base, Rune: s.op.r, Advance: math.Round(adv), Path: path, Class: Ord, Like: "H"}, nil
	default:
		l := dsLetters[s.ds-1]
		rp, radv, ok := glyphs.Outline(l.roman, u.r.p)
		if !ok {
			return Glyph{}, fmt.Errorf("mathfont: the regular has no glyph %s", l.roman)
		}
		return dsLetter(u.r.p, u.r.cell, s.ds-1, rp, radv), nil
	}
}

// Greek returns the letter c of the upright Greek lowercase, drawn with the
// pen grown with the weights of the parameters (greek.BuildFor) and the
// centre lines of its strokes narrowed by the factor narrow.
func (u *Upright) Greek(c rune, narrow float64) (g Glyph, err error) {
	defer func() {
		if e := recover(); e != nil {
			g, err = Glyph{}, fmt.Errorf("mathfont: U+%04X: the construction fails: %v", c, e)
		}
	}()
	ls, err := upright.BuildFor(u.r.p, string(c), narrow)
	if err != nil {
		return Glyph{}, err
	}
	if len(ls) != 1 {
		return Glyph{}, fmt.Errorf("mathfont: no upright Greek letter U+%04X", c)
	}
	l := ls[0]
	return greekGlyph(glyphs.Glyph{Rune: l.Rune, Advance: math.Round(l.Advance), Path: l.Path}), nil
}

// dsLetter returns the double-struck letter dsLetters[i] drawn from the
// outline roman of its capital, which has the advance adv, with the line and
// the white of p, the side spaces of the roman widened.
func dsLetter(p design.Params, cell *Cell, i int, roman outline.Path, adv float64) Glyph {
	l := dsLetters[i]
	d := newDSFrameOf(p, roman, adv)
	if cell != nil && cell.DSLine > 0 {
		d.t = cell.DSLine
	}
	if cell != nil && cell.DSGap > 0 {
		d.g = cell.DSGap
	}
	d.d = 2*d.t + d.g
	d.extra = d.d - p.Caps.Stem
	if w, ok := dsWiden[l.roman]; ok {
		d.wide *= w
	}
	path := d.settled(l.draw(d))
	_, _, x1, _ := d.roman.BBox()
	_, _, ux1, _ := path.BBox()
	return Glyph{Name: l.name, Rune: l.r, Advance: math.Ceil(ux1 + d.x(d.adv-x1)), Path: path, Class: Ord, Like: l.roman}
}

// DoubleStruck returns the double-struck letter for the code point c drawn
// from the outline roman of its capital (or of the figure one), which has the
// advance adv, with the line and the white of the parameters.
func (u *Upright) DoubleStruck(c rune, roman outline.Path, adv float64) (g Glyph, err error) {
	defer func() {
		if e := recover(); e != nil {
			g, err = Glyph{}, fmt.Errorf("mathfont: U+%04X: the construction fails: %v", c, e)
		}
	}()
	s := uprightIndex()[c]
	if s.ds == 0 {
		return Glyph{}, fmt.Errorf("mathfont: no double-struck letter U+%04X", c)
	}
	return dsLetter(u.r.p, u.r.cell, s.ds-1, roman, adv), nil
}

// DoubleStruckRoman returns the name of the glyph of the regular which the
// double-struck letter c is drawn from, or "".
func DoubleStruckRoman(c rune) string {
	for _, l := range dsLetters {
		if l.r == c {
			return l.roman
		}
	}
	return ""
}

// cellOps holds the big operators which BigOperator draws at any size: each
// is drawn h high and w wide on the axis.
var cellOps = map[rune]func(p design.Params, h, w float64) (outline.Path, error){
	0x2211: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := summation(p, h, w/h)
		return path, nil
	},
	0x220F: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := product(p, h, w/h)
		return path, nil
	},
	0x2210: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := product(p, h, w/h)
		return mirroredY(path, p.Punct.MathAxis), nil
	},
	0x22C3: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := cupOp(p, h, w/h)
		return path, nil
	},
	0x22C2: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := cupOp(p, h, w/h)
		return mirroredY(path, p.Punct.MathAxis), nil
	},
	0x22C1: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := veeOp(p, h, w/h)
		return path, nil
	},
	0x22C0: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := veeOp(p, h, w/h)
		return mirroredY(path, p.Punct.MathAxis), nil
	},
	0x2A06: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := sqcupOp(p, h, w/h)
		return path, nil
	},
	0x2A05: func(p design.Params, h, w float64) (outline.Path, error) {
		path, _ := sqcupOp(p, h, w/h)
		return mirroredY(path, p.Punct.MathAxis), nil
	},
	0x2A01: func(p design.Params, h, w float64) (outline.Path, error) {
		return roundOp(p, math.Min(h, w), "plus"), nil
	},
	0x2A02: func(p design.Params, h, w float64) (outline.Path, error) {
		return roundOp(p, math.Min(h, w), "times"), nil
	},
	0x222B: func(p design.Params, h, w float64) (outline.Path, error) {
		// The shape of the regular, without the search of integral.
		path, _, _, err := integralOf(p, h, intShapes[0])
		return path, err
	},
}

// BigOperator returns the outline of the big operator c drawn h high and,
// but for the integral, whose width follows its height, w wide, centred on
// the axis, with the weights which the law of the big operators gives the
// height.
func (u *Upright) BigOperator(c rune, h, w float64) (path outline.Path, err error) {
	defer func() {
		if e := recover(); e != nil {
			path, err = nil, fmt.Errorf("mathfont: U+%04X: the construction fails: %v", c, e)
		}
	}()
	draw, ok := cellOps[c]
	if !ok {
		return nil, fmt.Errorf("mathfont: no big operator U+%04X", c)
	}
	return draw(u.r.p, h, w)
}

// roundOp draws ⨁ (kind "plus") or ⨂ (kind "times") in a circle of the
// diameter d: the ring of circOp, with the bars of circOp across its counter,
// their ends in the middle of the ring, centred on the axis.
func roundOp(p design.Params, d float64, kind string) outline.Path {
	h, w := d, d
	s := newOpSize(p, h)
	t := math.Round(circOpRing * s.thick)
	tb := math.Round(circOpBar * t)
	cy := p.Punct.MathAxis
	a, b := w/2, h/2
	parts := []outline.Path{{
		glyphs.SuperEllipseOutline(-a, cy-b, a, cy+b, ovalSuperness, true)[0],
		glyphs.SuperEllipseOutline(-a+t, cy-b+t, a-t, cy+b-t, ovalSuperness, false)[0],
	}}
	ma, mb := a-t/2, b-t/2
	switch kind {
	case "plus":
		parts = append(parts, outline.Path{box(-ma, cy-tb/2, ma, cy+tb/2)}, outline.Path{box(-tb/2, cy-mb, tb/2, cy+mb)})
	case "times":
		k := math.Sqrt2 / 2
		for _, sg := range []float64{1, -1} {
			parts = append(parts, outline.Path{slab(pt(-ma*k, cy-sg*mb*k), pt(ma*k, cy+sg*mb*k), tb)})
		}
	}
	return glyphs.Union(parts...)
}

// CopyOf returns the name of the glyph of the roman of which the upright
// glyph c is a copy, as the Greek capitals which look like Latin ones are,
// or "".
func (u *Upright) CopyOf(c rune) (name string) {
	defer func() {
		if recover() != nil {
			name = ""
		}
	}()
	s := uprightIndex()[c]
	if s.deriv == nil {
		return ""
	}
	path, _ := s.deriv.draw(u.r)
	own, _ := u.r.get(s.deriv.like)
	if len(path) == 0 || len(path) != len(own) || &path[0] != &own[0] {
		return ""
	}
	return s.deriv.like
}
