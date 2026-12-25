// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

// Package assembly puts the italic together into one font: the lowercase of
// italic, the capitals, figures, signs and ampersand of italic/upper, the
// dotless i and j, the marks and the composed letters, with the side spaces
// of the fit table and the kerning of the roman's model.
//
// The font is marked as an italic through the italic bits of OS/2
// fsSelection and head macStyle, the italic angle of post and CFF, and the
// caret slope of hhea.
package assembly

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"seehuhn.de/go/sfnt"

	"seehuhn.de/go/bedern/internal/build"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/kern"
	"seehuhn.de/go/bedern/internal/outline"

	"seehuhn.de/go/bedern/internal/font/italic"
	"seehuhn.de/go/bedern/internal/font/italic/upper"
)

// File is the name of the file of the italic.
const File = "Bedern-Italic.otf"

// BoldFile is the name of the file of the bold italic.
const BoldFile = "Bedern-BoldItalic.otf"

// Style is the style of the italic.
func Style() design.Style { return design.ItalicStyle() }

// Params are the parameters of the assembly.
type Params struct {
	Lower italic.Params // the lowercase
	Upper upper.Params  // the figures and the signs
	Caps  upper.Params  // the capitals and the ampersand
	// Figures, if it is not nil, gives the parameters of the figures and the
	// dashes in place of Upper.
	Figures *upper.Params
	Fit     bool    // apply the fit table
	Space   float64 // the advance of the word space and the no-break space

	Design design.Params    // the upright font which supplies the signs, the spaces and the marks
	Kern   design.Params    // the parameters of the kerning
	Style  design.Style     // the style of the font
	File   string           // the name of the font file
	Fits   map[string]Sides // the side spaces of the glyphs which are not composed

	// Heavy, if it is not nil, gives the parameters of the lowercase with
	// the stem given, for the letters of ª and º, in place of Lower.WithStem.
	Heavy func(stem float64) italic.Params
}

// CapStem is the stem of the capitals, horizontally.  It makes a line of
// capitals a little darker than a line of the lowercase, as in the roman.
const CapStem = 92

// CapWeight is the weight of the capitals over that of the roman capitals,
// at right angles to the strokes: the stem CapStem at the slant over the
// stem of the roman capitals.
const CapWeight = CapStem * 0.970143 / 96

// CapWidth is the ink width of the capitals over that of the roman
// capitals: they are narrowed by this factor, with their side spaces.
const CapWidth = 0.91

// WordSpace is the advance of the word space: 340, which makes the white
// between two italic words 0.97 of the roman's.
const WordSpace = 340

// BoldWordSpace is the advance of the word space of the bold italic: that of
// the italic widened as the word space of the bold is over the roman's.
const BoldWordSpace = 376

// KernFloor is the floor of the kerning of the italic: the least distance
// between the outlines of two glyphs set with their kern.
const KernFloor = 30

// Kerning returns the parameters with which the italic is kerned: those of
// the roman with the floor of the italic, the approach limit of 0.6 of the
// closest approach of HH and the allowance of 10 for two capitals.
// KernTable adds the rules of the lowercase.
func Kerning() design.Params {
	rp := design.Regular()
	rp.Kern.Floor = KernFloor
	rp.Kern.Approach = 0.6
	rp.Kern.AllowanceUpper = 10
	return rp
}

// Default returns the parameters of the italic.
func Default() Params {
	c := upper.Default()
	c.Weight = CapWeight
	c.CapStem = CapStem
	c.Width = CapWidth
	return Params{Lower: italic.Default(), Upper: upper.Default(), Caps: c, Fit: true, Space: WordSpace,
		Design: design.Regular(), Kern: Kerning(), Style: Style(), File: File, Fits: fitTable}
}

// The shape of the bold italic: the stem of its capitals, horizontally; the
// ink width of its capitals and of Z over those of the bold upright; and the
// hook of J, which is wider than that of the bold upright and whose ball is
// turned so that the tail rises into it.
const (
	BoldCapStem  = 141
	BoldCapWidth = 0.91
	boldZWide    = 1.10
	boldJReach   = 300
	boldJOuter   = 280
	boldJInner   = 250
	boldJTurn    = -10
	boldJZone    = 2.5
)

// BoldKerning returns the parameters with which the bold italic is kerned:
// those of the bold with the floor of the italic, the approach limit and the
// allowance for two capitals of the kerning of the italic.
func BoldKerning() design.Params {
	rp := design.Bold()
	rp.Kern.Floor = KernFloor
	rp.Kern.Approach = 0.6
	rp.Kern.AllowanceUpper = 10
	return rp
}

// Bold returns the parameters of the bold italic: the lowercase of
// italic.Bold, the capitals, the figures and the signs made from those of
// the bold upright as the capitals of the italic are made from the roman's,
// the signs, spaces and marks of the bold, and the fit table of the bold
// italic.
func Bold() Params {
	rp := design.Bold()
	up := upper.Default()
	up.BallZone = map[string]float64{"J": boldJZone}
	up.Base = func() design.Params {
		r := design.Bold()
		g := &r.Caps.CGSJQ
		g.JReach, g.JOuterDrop, g.JInnerDrop, g.JBallTurn = boldJReach, boldJOuter, boldJInner, boldJTurn
		r.CapDiag.ZInk *= boldZWide
		r.CapDiag.ZInkTop *= boldZWide
		return r
	}
	up.Amp = upper.BoldAmp()
	up.CapStem = BoldCapStem
	up.Weight = BoldCapStem * 0.970143 / rp.Caps.Stem
	up.FigStem = math.Round(up.FigStem * rp.Figures.Stem / design.Regular().Figures.Stem)
	// The capitals are narrowed as the bold's own; the figures and the
	// dashes keep the width of the italic's, so that they fill their cells
	// and run as long as the bold's do.
	fig := up
	up.Width = BoldCapWidth
	return Params{Lower: italic.Bold(italic.BoldDefault()), Upper: up, Caps: up, Figures: &fig, Fit: true, Space: BoldWordSpace,
		Design: rp, Kern: BoldKerning(), Style: BoldStyle(), File: BoldFile, Fits: fitTableBold,
		Heavy: func(stem float64) italic.Params {
			f := italic.BoldDefault()
			f.Stem = math.Round(stem)
			return italic.Bold(f)
		}}
}

// BoldStyle is the style of the bold italic.
func BoldStyle() design.Style {
	return design.Style{
		Family:     "Bedern",
		Subfamily:  "Bold Italic",
		PostScript: "Bedern-BoldItalic",
		Weight:     700,
		Italic:     true,
		Bold:       true,
	}
}

// slant returns the tangent of the slant.
func (p Params) slant() float64 { return float64(p.Lower.SlantNum) / float64(p.Lower.SlantDen) }

// ItalicAngle returns the italic angle in degrees, counterclockwise from the
// vertical, as the post table has it: negative for a slant to the right.
func (p Params) ItalicAngle() float64 {
	return -math.Atan(p.slant()) * 180 / math.Pi
}

// isFigure says whether the glyph of the upper package is a figure or a dash,
// which take the parameters Figures where it is set.
func isFigure(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	switch base {
	case "zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
		"hyphen", "uni2010", "uni2011", "endash", "emdash", "figuredash", "uni2015",
		"twelveudash", "threequartersemdash":
		return true
	}
	return false
}

// isCap says whether the glyph of the upper package is drawn with the weight
// of the capitals.
func isCap(name string) bool {
	return len(name) == 1 && name[0] >= 'A' && name[0] <= 'Z' || name == "ampersand"
}

// bases returns the glyphs which are not composed: the .notdef and the space
// of the roman, the lowercase, the dotless i and j and the glyphs of the
// upper package, unfitted and without anchors.
func bases(p Params) ([]glyphs.Glyph, error) {
	rp := p.Design
	var out []glyphs.Glyph
	for _, name := range []string{".notdef", "space"} {
		path, adv, _ := glyphs.Outline(name, rp)
		r := rune(0)
		if name == "space" {
			r = ' '
		}
		if name == "space" && p.Space > 0 {
			adv = p.Space
		}
		out = append(out, glyphs.Glyph{Name: name, Rune: r, Advance: adv, Path: path.Round()})
	}
	lower, err := italic.Glyphs(p.Lower)
	if err != nil {
		return nil, err
	}
	for _, g := range lower {
		out = append(out, glyphs.Glyph{Name: italic.GlyphName(g.Name), Rune: g.Rune, Advance: g.Advance, Path: g.Path})
	}
	for _, d := range []struct{ name, from string }{{"dotlessi", "i"}, {"uni0237", "j"}} {
		i := slices.IndexFunc(out, func(g glyphs.Glyph) bool { return g.Name == d.from })
		path, _ := withoutDot(out[i].Path, rp.XHeight)
		r := 'ı'
		if d.name == "uni0237" {
			r = 'ȷ'
		}
		out = append(out, glyphs.Glyph{Name: d.name, Rune: r, Advance: out[i].Advance, Path: path})
	}
	names := upper.Names()
	ups := make([]*upper.Glyph, len(names))
	errs := make([]error, len(names))
	gate := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			defer func() {
				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("%s: %v", n, r)
				}
			}()
			up := p.Upper
			if isCap(n) {
				up = p.Caps
			} else if p.Figures != nil && isFigure(n) {
				up = *p.Figures
			}
			ups[i], errs[i] = upper.Build(up, n)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	for _, g := range ups {
		out = append(out, glyphs.Glyph{Name: g.Name, Rune: g.Rune, Advance: g.Advance, Path: g.Path})
	}
	out = p.addSigns(out)
	out = p.addSpaces(out)
	out, err = p.addOrdinals(out)
	if err != nil {
		return nil, err
	}
	return p.addBarred(out)
}

// withoutDot returns the outline without the contours which lie wholly above
// the x-height and a little more, the dot of i and j, and the dot.
func withoutDot(path outline.Path, xh float64) (outline.Path, outline.Path) {
	var keep, dot outline.Path
	for _, c := range path {
		_, y0, _, _ := outline.Path{c}.BBox()
		if y0 > xh+40 {
			dot = append(dot, c)
		} else {
			keep = append(keep, c)
		}
	}
	return keep, dot
}

// Table returns the glyphs of the font: the bases with the side spaces of the
// fit table, then the spacing accents, the combining marks and the composed
// letters, with the anchors of the bases and the fields Base, Like and Marks
// of the composed letters.
func Table(p Params) ([]glyphs.Glyph, error) {
	gs, shift, err := p.fittedBases()
	if err != nil {
		return nil, err
	}
	gs = derived(gs)
	gs, err = p.addLigatures(gs, shift)
	if err != nil {
		return nil, err
	}
	gs, err = compose(p, gs)
	if err != nil {
		return nil, err
	}
	return finish(gs), nil
}

// fittedBases returns the bases with the side spaces of the fit table, and
// how far the fit moved each of them, by name.
func (p Params) fittedBases() ([]glyphs.Glyph, map[string]float64, error) {
	gs, err := bases(p)
	if err != nil {
		return nil, nil, err
	}
	shift := map[string]float64{}
	if p.Fit {
		for i := range gs {
			if s, ok := p.Fits[gs[i].Name]; ok {
				shift[gs[i].Name] = fitShift(gs[i], s)
				gs[i] = fitted(gs[i], s)
			}
		}
	}
	return gs, shift, nil
}

// finish gives the glyphs which are made of others, and are not composed, the
// anchors of the glyph they are made of and the kerning of the glyph they take
// it from.
func finish(gs []glyphs.Glyph) []glyphs.Glyph {
	by := map[string]int{}
	for i, g := range gs {
		by[g.Name] = i
	}
	for i, g := range gs {
		if l, ok := likeOf[g.Name]; ok {
			gs[i].Like = l
		}
	}
	gs[by["i.loclTRK"]].Anchors = gs[by["i"]].Anchors
	return gs
}

// Font builds the font, with the kerning of the model.
func Font(p Params, now time.Time) (f *sfnt.Font, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("assembly: %v", r)
		}
	}()
	gs, err := Table(p)
	if err != nil {
		return nil, err
	}
	return FontOf(p, gs, p.KernTable(gs), now)
}

// FontOf is Font for the glyphs gs and their kerns kt, as Table and
// KernTable compute them for p, for a caller which has these already.  If kt
// is nil, the font has no kerning.
func FontOf(p Params, gs []glyphs.Glyph, kt *kern.Table, now time.Time) (f *sfnt.Font, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("assembly: %v", r)
		}
	}()
	f, err = build.FontWith(p.Kern, p.Style, gs, now, build.Options{Kern: kt, NoKern: kt == nil})
	if err != nil {
		return nil, err
	}
	f.ItalicAngle = p.ItalicAngle()
	return f, nil
}

// kind returns the group of a glyph for the tables: "lower", "upper",
// "figure", "mark", "composed" or "sign".
func kind(g glyphs.Glyph) string {
	switch {
	case g.Base != "":
		return "composed"
	case len(g.Parts) > 0:
		return "ligature"
	case g.Rune == 0 || g.Rune == ' ':
		return "other"
	case unicode.Is(unicode.Mn, g.Rune) || unicode.Is(unicode.Lm, g.Rune) || unicode.Is(unicode.Sk, g.Rune):
		return "mark"
	case unicode.IsUpper(g.Rune):
		return "upper"
	case unicode.IsLetter(g.Rune):
		return "lower"
	case unicode.IsDigit(g.Rune):
		return "figure"
	}
	return "sign"
}
