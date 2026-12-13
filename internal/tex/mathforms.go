// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"fmt"
	"math"
	"reflect"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/outline"
)

// MathPFB is the name of the font program of the fonts of mathematics, and
// BoldMathPFB that of the bold fonts of mathematics.
const (
	MathPFB     = mathfont.PostScript + ".pfb"
	BoldMathPFB = mathfont.BoldPostScript + ".pfb"
)

// MathStyle returns the style of the font program of the fonts of
// mathematics, that of Bedern Math.
func MathStyle() design.Style { return mathfont.Style() }

// BoldMathStyle returns the style of the font program of the bold fonts of
// mathematics, that of the bold of Bedern Math.
func BoldMathStyle() design.Style { return mathfont.BoldStyle() }

// MathTFM returns the name of the metric file of the font of mathematics in
// the encoding e, without the ending.  The fonts of the AMS encodings are
// named bedern-msam and bedern-msbm, as the fonts they replace are named
// msam10 and msbm10.
func MathTFM(e *Encoding) string {
	if e.isAMS() {
		return amsFont(e)
	}
	return Family + "-math-" + e.Tag()
}

// BoldMathTFM returns the name of the metric file of the bold font of
// mathematics in the encoding e, without the ending.
func BoldMathTFM(e *Encoding) string { return Family + "-mathbold-" + e.Tag() }

// MathItalicCapitals returns the glyphs of Bedern Math at the positions of
// the Greek capitals of OT1Italic, the italic capitals which the font
// programs of the italic text fonts carry for \mathit.
func MathItalicCapitals(math []mathfont.Glyph) []glyphs.Glyph {
	var out []glyphs.Glyph
	for c := range ot1ItalicGreek {
		r := OT1Italic.Slots[c].Rune
		for _, g := range math {
			if g.Rune == r {
				out = append(out, glyphs.Glyph{Name: g.Name, Rune: g.Rune, Advance: g.Advance, Path: g.Path.Round()})
				break
			}
		}
	}
	return out
}

// accentBaseHeight returns the height of a base up to which the accents of
// Bedern Math are not raised, the constant AccentBaseHeight of the MATH
// table.  The accents are drawn for a base of this height, and parameter 5
// of the metric files which hold accents (OT1, OML and OMX) takes it, since
// TeX raises an accent by the height of its base above parameter 5 of the
// font of the accent.
func accentBaseHeight(p design.Params) float64 {
	return float64(mathfont.Constants(p).AccentBaseHeight.V)
}

// MathFonts holds the fonts of mathematics for pdfTeX in one weight: one
// font program, the TeX forms of the glyphs of Bedern Math and of the glyphs
// of the text font of the weight which OT1 needs, and the metrics of each
// encoding of MathEncodings, or of BoldMathEncodings for the bold.
//
// The TeX form of a glyph is the glyph placed and spaced as TeX needs it.
// The advance of every form is the width of its character in the metric
// file.  The forms are these.
//
//   - OT1: the glyphs as they are, from Bedern Math or, where Bedern Math
//     lacks a glyph, from the regular.  The heights and the depths are those
//     of the text fonts (see nominal), and the italic correction is the
//     extent of the ink beyond the advance.
//   - OML and OMS: the glyphs as they are, with the italics correction of
//     the MATH table.  A letter with a math kern at its bottom right is
//     narrower by the kern at the lowest of its heights and has an italics
//     correction larger by it: TeX sets a superscript and the next
//     character after the width with the correction and a subscript after
//     the width alone.  The radical of OMS hangs below the rule thickness of
//     the radical, which TeX takes from its height, and the delimiters of
//     OMS have the exact extent of their ink.
//   - OMX: TeX centres every delimiter and operator on the axis itself, so
//     that only the sum of height and depth of these characters counts, and
//     their places are chosen to share few heights and depths.  The sizes of
//     the delimiters and of the radical hang below the rule thickness, with
//     the box equal to the ink.  TeX stacks the parts of a recipe without
//     overlap.  An extender stands with its top on the baseline, with a box
//     as long as its stroke, and its stroke is longer at each end by half
//     the least connector overlap of the MATH table, so that two extenders
//     overlap by that amount.  Any other part of a recipe hangs below the
//     rule thickness with a box shorter than its ink by half of each
//     connector which it has in the assembly of Bedern Math, so that its ink
//     reaches half a connector into the box of its neighbour.  Two ends meet
//     with the full connector as overlap, as the assembly does at its least
//     length, and each extender adds the length of its stroke.  A part of
//     an assembly whose extender is not the one of its recipes (the right
//     brace, whose recipes have the extender of the left one) moves
//     sideways so that its stroke meets that extender.  Each operator has
//     the depth of the integral ∫ of its size, text or display, and moves
//     up or down so that its box is its ink, and an operator with an
//     italics correction (an integral) is narrower by the correction, since
//     TeX sets the superscript of an operator after the width with the
//     correction and LuaTeX after the advance.  The wide accents stand as
//     they are drawn, with the depth zero; since only the width and the
//     depth of an accent place it, its height may be rounded to fit the
//     table of heights.  The four tips of the horizontal
//     braces are placed so that the straight stroke of the brace runs from
//     the baseline to their height, which the kernel gives to the rules
//     between the tips.
type MathFonts struct {
	// Glyphs holds the glyphs of the font program; the first is .notdef.
	Glyphs []glyphs.Glyph

	// Reports holds a report for each metric file, in the order of
	// Encodings.
	Reports []Report

	bold    bool
	p       design.Params
	space   float64
	layouts map[*Encoding]*mathLayout
}

// A mathLayout holds the characters of one encoding of the fonts of
// mathematics.  The fields Glyph of the characters are indices into
// MathFonts.Glyphs.
type mathLayout struct {
	*Metrics

	// attach is the top accent attachment of each character with ink, where
	// hasAttach is set.
	attach    [256]float64
	hasAttach [256]bool

	// regular is the index of the glyph of a character of OT1 in the glyph
	// list of the regular, where the character is the glyph of the regular
	// as it is, and -1 otherwise.
	regular [256]int

	// fixed marks the characters whose height and depth the reduction of
	// the tables keeps.
	fixed [256]bool
}

// A connectors entry gives the connectors of a part of a vertical assembly.
type connectors struct {
	start, end float64
	extender   bool
}

// NewMathFonts returns the fonts of mathematics made from the glyphs of
// Bedern Math, the glyphs reg of the regular, whose first is .notdef, and
// the kerns of the regular, for the parameters p of the regular.
func NewMathFonts(p design.Params, math []mathfont.Glyph, reg []glyphs.Glyph, kern KernFunc) (*MathFonts, error) {
	return newMathFonts(p, math, reg, kern, false)
}

// NewBoldMathFonts returns the bold fonts of mathematics, in the encodings
// BoldMathEncodings, made from the glyphs of Bedern Math built for the
// parameters p of the bold and from the glyphs reg and the kerns of the bold.
func NewBoldMathFonts(p design.Params, math []mathfont.Glyph, reg []glyphs.Glyph, kern KernFunc) (*MathFonts, error) {
	return newMathFonts(p, math, reg, kern, true)
}

// Encodings returns the encodings of the metric files of m.
func (m *MathFonts) Encodings() []*Encoding {
	if m.bold {
		return BoldMathEncodings
	}
	return MathEncodings
}

// TFMName returns the name of the metric file of m in the encoding e,
// without the ending.
func (m *MathFonts) TFMName(e *Encoding) string {
	if m.bold {
		return BoldMathTFM(e)
	}
	return MathTFM(e)
}

// PFB returns the name of the font program of m.
func (m *MathFonts) PFB() string {
	if m.bold {
		return BoldMathPFB
	}
	return MathPFB
}

// Style returns the style of the font program of m.
func (m *MathFonts) Style() design.Style {
	if m.bold {
		return BoldMathStyle()
	}
	return MathStyle()
}

// Series returns the series of m in LaTeX: m, or b for the bold.
func (m *MathFonts) Series() string {
	if m.bold {
		return "b"
	}
	return "m"
}

func newMathFonts(p design.Params, math []mathfont.Glyph, reg []glyphs.Glyph, kern KernFunc, bold bool) (*MathFonts, error) {
	if len(math) == 0 || math[0].Name != ".notdef" {
		return nil, fmt.Errorf("the first glyph of Bedern Math must be .notdef")
	}
	b := &formBuilder{
		p:       p,
		math:    math,
		reg:     reg,
		byName:  make(map[string]int),
		conns:   make(map[string]connectors),
		hconns:  make(map[string]connectors),
		strokes: make(map[string][2]float64),
		mf: &MathFonts{
			bold:    bold,
			p:       p,
			layouts: make(map[*Encoding]*mathLayout),
		},
	}
	if err := b.assemblies(); err != nil {
		return nil, err
	}
	nd := math[0]
	if _, err := b.add(glyphs.Glyph{Name: nd.Name, Advance: nd.Advance, Path: nd.Path.Round()}); err != nil {
		return nil, err
	}
	for _, g := range reg {
		if g.Name == "space" {
			b.mf.space = g.Advance
		}
	}
	mathByName, mathByRune := indexMath(math)
	regByName, regByRune := indexGlyphs(reg)
	b.regByName = regByName
	b.integralDepths(mathByName, mathByRune)
	for _, e := range b.mf.Encodings() {
		l := &mathLayout{Metrics: &Metrics{Encoding: e}}
		for c := range l.regular {
			l.regular[c] = -1
		}
		var missing []int
		for c, s := range e.Slots {
			if !s.used() {
				continue
			}
			if i, ok := lookup(s, mathByName, mathByRune); ok {
				if err := b.mathForm(l, c, math[i]); err != nil {
					return nil, fmt.Errorf("%s, position %#02x: %w", e.Name, c, err)
				}
				continue
			}
			// The regular gives OT1 what Bedern Math lacks, and OML its
			// old-style figures, which are named forms without a code point.
			if e == OT1 || e == OML && s.Rune == 0 {
				if i, ok := lookup(s, regByName, regByRune); ok {
					if err := b.regularForm(l, c, i); err != nil {
						return nil, fmt.Errorf("%s, position %#02x: %w", e.Name, c, err)
					}
					continue
				}
			}
			missing = append(missing, c)
		}
		b.mf.layouts[e] = l
		b.mf.Reports = append(b.mf.Reports, Report{TFM: b.mf.TFMName(e), Missing: missing})
	}
	b.mf.Glyphs = b.out
	if err := b.mf.metrics(kern); err != nil {
		return nil, err
	}
	return b.mf, nil
}

// indexMath returns the indices of the glyphs of Bedern Math by name and by
// code point, leaving out .notdef.
func indexMath(gs []mathfont.Glyph) (byName map[string]int, byRune map[rune]int) {
	byName, byRune = make(map[string]int), make(map[rune]int)
	for i, g := range gs[1:] {
		byName[g.Name] = i + 1
		if g.Rune != 0 {
			byRune[g.Rune] = i + 1
		}
	}
	return byName, byRune
}

// indexGlyphs returns the indices of the glyphs by name and by code point,
// leaving out the first, .notdef.
func indexGlyphs(gs []glyphs.Glyph) (byName map[string]int, byRune map[rune]int) {
	byName, byRune = make(map[string]int), make(map[rune]int)
	for i, g := range gs {
		if i == 0 {
			continue
		}
		byName[g.Name] = i
		if g.Rune != 0 {
			byRune[g.Rune] = i
		}
	}
	return byName, byRune
}

// lookup returns the index of the glyph of the slot s, by name first and by
// code point otherwise, as Encoding.Resolve does.
func lookup(s Slot, byName map[string]int, byRune map[rune]int) (int, bool) {
	if i, ok := byName[s.Name]; ok && s.Name != "" {
		return i, true
	}
	if s.Rune == 0 {
		return 0, false
	}
	i, ok := byRune[s.Rune]
	return i, ok
}

// A formBuilder collects the TeX forms of the glyphs.
type formBuilder struct {
	p    design.Params
	math []mathfont.Glyph
	reg  []glyphs.Glyph
	mf   *MathFonts

	out    []glyphs.Glyph
	byName map[string]int

	// regByName gives the index of each glyph of the regular by name.
	regByName map[string]int

	// conns gives the connectors of each part of a vertical assembly, and
	// hconns those of a horizontal one; strokes gives the bottom and the top
	// of the straight stroke of the horizontal assembly which each tip of a
	// horizontal brace ends.
	conns   map[string]connectors
	hconns  map[string]connectors
	strokes map[string][2]float64

	// ownExt names the extender of the vertical assembly of each other
	// part, and inkLeft gives the left end of the ink of each glyph of
	// Bedern Math with ink.
	ownExt  map[string]string
	inkLeft map[string]float64

	// opDepth gives the depth of the operators of OMX in text style and in
	// display style, that of the integral, where hasOpDepth is set.
	opDepth    [2]float64
	hasOpDepth bool
}

// assemblies reads the connectors of the parts of the vertical assemblies
// and the strokes of the horizontal braces from the glyphs of Bedern Math.
func (b *formBuilder) assemblies() error {
	byName := make(map[string]mathfont.Glyph, len(b.math))
	b.ownExt = make(map[string]string)
	b.inkLeft = make(map[string]float64)
	for _, g := range b.math {
		byName[g.Name] = g
		if len(g.Path) > 0 {
			x0, _, _, _ := g.Path.Round().BBox()
			b.inkLeft[g.Name] = x0
		}
	}
	for _, g := range b.math {
		if g.Horizontal {
			for _, pt := range g.Parts {
				b.hconns[pt.Name] = connectors{start: pt.StartConn, end: pt.EndConn, extender: pt.Extender}
			}
			for _, pt := range g.Parts {
				if !pt.Extender {
					continue
				}
				ext, ok := byName[pt.Name]
				if !ok || len(ext.Path) == 0 {
					continue
				}
				_, y0, _, y1 := ext.Path.Round().BBox()
				for _, q := range g.Parts {
					if !q.Extender {
						b.strokes[q.Name] = [2]float64{y0, y1}
					}
				}
				break
			}
			continue
		}
		ext := ""
		for _, pt := range g.Parts {
			c := connectors{start: pt.StartConn, end: pt.EndConn, extender: pt.Extender}
			if old, ok := b.conns[pt.Name]; ok && old != c {
				return fmt.Errorf("the part %s has two sets of connectors", pt.Name)
			}
			b.conns[pt.Name] = c
			if pt.Extender {
				ext = pt.Name
			}
		}
		for _, pt := range g.Parts {
			if !pt.Extender && ext != "" {
				b.ownExt[pt.Name] = ext
			}
		}
	}
	return nil
}

// integralDepths sets the depths of the operators of OMX: those of the two
// sizes of the integral, if Bedern Math has both.
func (b *formBuilder) integralDepths(byName map[string]int, byRune map[rune]int) {
	for _, l := range omxOperators {
		if l[0] != omxIntegral {
			continue
		}
		for k, c := range l {
			i, ok := lookup(OMX.Slots[c], byName, byRune)
			if !ok || len(b.math[i].Path) == 0 {
				return
			}
			_, y0, _, _ := b.math[i].Path.Round().BBox()
			b.opDepth[k] = math.Max(0, -y0)
		}
		b.hasOpDepth = true
	}
}

// add adds the form g to the glyphs of the font program and returns its
// index.  A form which is already there is not added again; a second form of
// another shape under the same name gets the name with the suffix suffix.
func (b *formBuilder) add(g glyphs.Glyph, suffix ...string) (int, error) {
	if i, ok := b.byName[g.Name]; ok {
		o := b.out[i]
		if o.Advance == g.Advance && reflect.DeepEqual(o.Path, g.Path) {
			return i, nil
		}
		if len(suffix) == 0 {
			return 0, fmt.Errorf("two forms of the glyph %s", g.Name)
		}
		g.Name += "." + suffix[0]
		return b.add(g, suffix[1:]...)
	}
	b.byName[g.Name] = len(b.out)
	b.out = append(b.out, g)
	return len(b.out) - 1, nil
}

// regularForm enters the glyph with the index i in the glyph list of the
// regular at the position c of the layout.
func (b *formBuilder) regularForm(l *mathLayout, c, i int) error {
	g := b.reg[i]
	form := glyphs.Glyph{Name: g.Name, Rune: g.Rune, Advance: g.Advance, Path: g.Path, Parts: g.Parts}
	k, err := b.add(form, l.Encoding.Tag())
	if err != nil {
		return err
	}
	ch := &Char{Glyph: k, Width: g.Advance}
	if len(g.Path) > 0 {
		_, y0, x1, y1 := g.Path.BBox()
		ch.Height, ch.Depth = nominal(b.p, y1, y0)
		ch.Italic = math.Max(0, x1-g.Advance)
	}
	l.Chars[c] = ch
	l.regular[c] = i
	return nil
}

// The roles of the positions of OMX.
type omxRole int

const (
	roleSize omxRole = iota
	rolePart
	roleExtender
	roleOperator
	roleAccent
	roleTip
	roleBase
)

// omxRoleOf returns the role of the position c of OMX.
func omxRoleOf(c int) omxRole {
	u := uint8(c)
	for _, r := range omxRecipes {
		if r.Rep == u {
			return roleExtender
		}
	}
	for _, r := range omxRecipes {
		if r.Top == u || r.Mid == u || r.Bot == u {
			return rolePart
		}
	}
	for _, l := range omxOperators {
		for _, d := range l {
			if d == c {
				return roleOperator
			}
		}
	}
	for _, l := range omxAccents {
		for _, d := range l {
			if d == c {
				return roleAccent
			}
		}
	}
	for _, d := range omxTips {
		if d == c {
			return roleTip
		}
	}
	if c == omxLgroup || c == omxRgroup {
		return roleBase
	}
	return roleSize
}

// omxOperatorSize returns 0 for an operator of OMX in its size for text style
// and 1 for one in its size for display style.
func omxOperatorSize(c int) int {
	for _, l := range omxOperators {
		if l[1] == c {
			return 1
		}
	}
	return 0
}

// mathForm enters the glyph g of Bedern Math at the position c of the
// layout l.
func (b *formBuilder) mathForm(l *mathLayout, c int, g mathfont.Glyph) error {
	e := l.Encoding
	path := g.Path.Round()
	adv := g.Advance
	ch := &Char{Width: adv, Italic: g.Italic}
	var x0, y0, x1, y1 float64
	ink := len(path) > 0
	if ink {
		x0, y0, x1, y1 = path.BBox()
	}
	hang := float64(mathfont.Constants(b.p).RadicalRuleThickness.V)
	dx, dy := 0.0, 0.0
	switch {
	case e == OT1:
		ch.Italic = 0
		if ink {
			ch.Height, ch.Depth = nominal(b.p, y1, y0)
			ch.Italic = math.Max(0, x1-adv)
		}
	case e == OMS && c == omsRadical:
		dy = math.Round(hang - y1)
		ch.Height, ch.Depth = hang, y1-y0-hang
		l.fixed[c] = true
	case e == OMS && isDelimiter(g):
		ch.Height, ch.Depth = math.Max(0, y1), math.Max(0, -y0)
		l.fixed[c] = true
	case e == MSB && c >= 0x5B && c <= 0x5E:
		l.fixed[c] = false
		ch.Height, ch.Depth = math.Max(0, y1), 0
	case e == OML || e == OMS || e == MSA || e == MSB || e == BB:
		if ink {
			ch.Height, ch.Depth = nominal(b.p, y1, y0)
		}
		if g.Kern != nil && g.Kern.BottomRight != nil && len(g.Kern.BottomRight.Kerns) > 0 {
			k := float64(g.Kern.BottomRight.Kerns[0].V)
			ch.Width += k
			ch.Italic -= k
			if ch.Italic < 0 {
				return fmt.Errorf("%s: the math kern %g gives a negative italics correction", g.Name, k)
			}
		}
	case e == OMX:
		l.fixed[c] = true
		switch omxRoleOf(c) {
		case roleSize:
			dy = math.Round(hang - y1)
			ch.Height, ch.Depth = hang, y1-y0-hang+sizeMargin
		case rolePart:
			cn := b.conns[g.Name]
			top, bottom := y1-cn.end/2, y0+cn.start/2
			dy = math.Round(hang - top)
			ch.Height, ch.Depth = hang, top-bottom-hang+sizeMargin
			var err error
			if dx, err = b.alignment(c, g); err != nil {
				return err
			}
		case roleExtender:
			dy = -y1
			ch.Height, ch.Depth = 0, y1-y0
			path = lengthened(path, math.Round(mathfont.MinConnectorOverlap(b.p)/2))
		case roleOperator:
			ch.Width = adv - g.Italic
			ch.Height, ch.Depth = math.Max(0, y1), math.Max(0, -y0)
			if b.hasOpDepth {
				d := b.opDepth[omxOperatorSize(c)]
				dy = ch.Depth - d
				ch.Height, ch.Depth = ch.Height+ch.Depth-d, d
				if ch.Height < 0 {
					return fmt.Errorf("%s: shorter than the depth %g of the integral", g.Name, d)
				}
			}
		case roleAccent:
			l.fixed[c] = false
			ch.Height, ch.Depth = math.Max(0, y1), 0
		case roleBase:
			// The base of ⟮ and ⟯ stands as in the regular, since TeX
			// sets it unmoved where it is no delimiter.  A metric file
			// holds no more depths, so the box takes the depth of the
			// extender and is as much higher, centred on the ink.
			d := math.Max(0, -y0)
			for _, pt := range g.Parts {
				if pt.Extender && pt.FullAdvance > d {
					d = pt.FullAdvance
				}
			}
			ch.Height, ch.Depth = y1+d+y0, d
		case roleTip:
			s, ok := b.strokes[g.Name]
			if !ok {
				return fmt.Errorf("%s: no horizontal brace ends in the tip", g.Name)
			}
			dy = -s[0]
			ch.Height, ch.Depth = s[1]-s[0], 0
			cn := b.hconns[g.Name]
			path = reachedOut(path, math.Round(mathfont.MinConnectorOverlap(b.p)/2), cn.start > 0, cn.end > 0)
		}
	}
	if dx != 0 || dy != 0 {
		path = shifted(path, dx, dy)
	}
	form := glyphs.Glyph{Name: g.Name, Rune: g.Rune, Advance: ch.Width, Path: path}
	k, err := b.add(form, e.Tag())
	if err != nil {
		return err
	}
	ch.Glyph = k
	l.Chars[c] = ch
	if ink && e != OMX {
		l.hasAttach[c] = true
		l.attach[c] = (x0 + x1) / 2
		if g.Attached {
			l.attach[c] = g.Attach
		}
	}
	if e == OT1 {
		if i, ok := b.regularOf(g); ok {
			l.regular[c] = i
		}
	}
	return nil
}

// regularOf returns the index of the glyph of the regular of which the glyph
// g of Bedern Math is a copy: the glyph with the same name and advance.
func (b *formBuilder) regularOf(g mathfont.Glyph) (int, bool) {
	i, ok := b.regByName[g.Name]
	return i, ok && b.reg[i].Advance == g.Advance
}

// omsRadical is the position of the radical in OMS.
const omsRadical = 0x70

// isDelimiter says whether g is a delimiter which grows vertically.
func isDelimiter(g mathfont.Glyph) bool {
	return !g.Horizontal && (len(g.Variants) > 0 || len(g.Parts) > 0)
}

// alignment returns how far the part g at the position c of OMX moves to
// the right in its TeX form: a part of an assembly whose extender is not the
// extender of the recipes in which the part stands (the right brace, whose
// recipe has the extender of the left one) moves by the distance between
// the ink of the two extenders, so that its stroke meets that of the
// extender of the recipe.
func (b *formBuilder) alignment(c int, g mathfont.Glyph) (float64, error) {
	own, ok := b.ownExt[g.Name]
	if !ok {
		return 0, nil
	}
	u := uint8(c)
	dx, found := 0.0, false
	for _, r := range omxRecipes {
		if r.Top != u && r.Mid != u && r.Bot != u {
			continue
		}
		rep := OMX.Slots[r.Rep].Name
		x, okRep := b.inkLeft[rep]
		x0, okOwn := b.inkLeft[own]
		if !okRep || !okOwn {
			continue
		}
		if found && x-x0 != dx {
			return 0, fmt.Errorf("%s: the recipes need two places of the part", g.Name)
		}
		dx, found = x-x0, true
	}
	return dx, nil
}

// reachedOut returns the path with the points at the left end of its ink
// moved left by d if left is set, and those at the right end moved right by
// d if right is set: a tip of a horizontal brace whose straight stroke ends
// there reaches d into the rule beside it.  The points are those on the edge
// of the box of the path; the control points of a curved end, which lie
// beyond the extreme of the curve, stay, so that the function is for straight
// ends.
func reachedOut(p outline.Path, d float64, left, right bool) outline.Path {
	x0, _, x1, _ := p.BBox()
	move := func(pt outline.Point) outline.Point {
		switch {
		case left && math.Abs(pt.X-x0) < 0.5:
			pt.X -= d
		case right && math.Abs(pt.X-x1) < 0.5:
			pt.X += d
		}
		return pt
	}
	out := make(outline.Path, len(p))
	for k, c := range p {
		e := outline.Contour{Start: move(c.Start), Segs: make([]outline.Segment, len(c.Segs))}
		for j, s := range c.Segs {
			e.Segs[j] = outline.Segment{IsCurve: s.IsCurve, P1: move(s.P1), P2: move(s.P2), P3: move(s.P3)}
		}
		out[k] = e
	}
	return out
}

// sizeMargin is added to the depth of the sizes and the parts of OMX, in
// units: TeX rounds the dimensions of a metric file down to the scaled
// point, and a size whose height and depth fall short of its nominal height
// by a scaled point is passed over for a delimiter of exactly that height.
// The margin covers the rounding of the metric file and of TeX down to a
// font size of 4 pt.
const sizeMargin = 0.01

// lengthened returns the path of a straight vertical stroke made longer by d
// at both ends: the points above its middle move up by d, the others down.
func lengthened(p outline.Path, d float64) outline.Path {
	_, y0, _, y1 := p.BBox()
	mid := (y0 + y1) / 2
	move := func(pt outline.Point) outline.Point {
		if pt.Y > mid {
			return outline.Point{X: pt.X, Y: pt.Y + d}
		}
		return outline.Point{X: pt.X, Y: pt.Y - d}
	}
	out := make(outline.Path, len(p))
	for k, c := range p {
		e := outline.Contour{Start: move(c.Start), Segs: make([]outline.Segment, len(c.Segs))}
		for j, s := range c.Segs {
			e.Segs[j] = outline.Segment{IsCurve: s.IsCurve, P1: move(s.P1), P2: move(s.P2), P3: move(s.P3)}
		}
		out[k] = e
	}
	return out
}

// shifted returns the path moved right by dx and up by dy.
func shifted(p outline.Path, dx, dy float64) outline.Path {
	move := func(pt outline.Point) outline.Point { return outline.Point{X: pt.X + dx, Y: pt.Y + dy} }
	out := make(outline.Path, len(p))
	for k, c := range p {
		d := outline.Contour{Start: move(c.Start), Segs: make([]outline.Segment, len(c.Segs))}
		for j, s := range c.Segs {
			d.Segs[j] = outline.Segment{IsCurve: s.IsCurve, P1: move(s.P1), P2: move(s.P2), P3: move(s.P3)}
		}
		out[k] = d
	}
	return out
}
