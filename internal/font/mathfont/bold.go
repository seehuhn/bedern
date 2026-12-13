// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
)

// The bold alphabets of mathematics, which both Bedern Math and its bold
// carry: the mathematical bold letters, digits and upright Greek capitals
// (U+1D400 to U+1D7D7), built from the roman of the parameters of the bold
// (design.Bold), and the bold italic letters and Greek of mathematical bold
// italic, which are the letters of the maths italic of the bold italic set
// (italicSets) at the code points of the bold italic.  The upright letters
// keep the advances of the bold; the italic ones are those of the maths
// italic of the bold, with its italics corrections, top accent attachments
// and math kerns.

// The first code points of the bold alphabets: the capitals and the
// lowercase of bold Latin, the digits, the Greek capitals of bold (the code
// point of alpha, U+0391, goes to boldGreekCap) and the shifts which take
// the code point of a letter of the maths italic (U+1D434 for A, U+1D6E2 for
// the Greek capital alpha) to the same letter of bold italic.
const (
	boldLatinCap   = 0x1D400
	boldLatinSmall = 0x1D41A
	boldDigit      = 0x1D7CE
	boldGreekCap   = 0x1D6A8
	boldScriptCap  = 0x1D4D0
	boldNabla      = 0x1D6C1
	boldGreekSmall = 0x1D6C2
	greekAlpha     = 0x3B1 // the first and the last small letter of the Greek block
	greekOmega     = 0x3C9
	boldPartial    = 0x1D6DB
	boldItalicGap  = 0x1D468 - 0x1D434
	boldItalicGr   = 0x1D71C - 0x1D6E2
)

// boldGreekVariant gives the code points of mathematical bold of the upright
// variant letters ϵ ϑ ϰ ϕ ϱ ϖ, by their code points in the Greek block.
var boldGreekVariant = map[rune]rune{'ϵ': 0x1D6DC, 'ϑ': 0x1D6DD, 'ϰ': 0x1D6DE, 'ϕ': 0x1D6DF, 'ϱ': 0x1D6E0, 'ϖ': 0x1D6E1}

// uprightCorrection returns g with the italics correction which the rule of
// the maths italic gives it (italic.go): the overhang of the ink above half
// the height beyond the advance, plus icPad; zero for the letters which do
// not reach beyond their advance there.
func uprightCorrection(g Glyph) Glyph {
	g.Italic = assembly.ItalicCorrection(glyphs.Glyph{Name: g.Name, Rune: g.Rune, Advance: g.Advance, Path: g.Path}, icPad)
	return g
}

// unsizedDelimiters are the delimiters of the tier-2 signs which have no
// larger sizes yet; a document does not take them from the font (inRange).
var unsizedDelimiters = map[string]bool{"uni27E6": true, "uni27E7": true}

// yenSide is the space on each side of the yen sign, whose ink fills the
// advance of the figures in the text.
const yenSide = 30

// elsewhereSigns are the glyphs of the regular which the formulas take from
// the text: the signs of ASCII, the pound and yen signs, the middle dot, the
// eth, the inverted ohm, the white square brackets and the tabular old-style
// figures, by their names in the regular.
var elsewhereSigns = []string{
	"numbersign", "dollar", "percent", "ampersand", "at", "sterling", "yen",
	"periodcentered", "eth", "uni2127", "uni27E6", "uni27E7",
	"zero.taboldstyle", "one.taboldstyle", "two.taboldstyle", "three.taboldstyle",
	"four.taboldstyle", "five.taboldstyle", "six.taboldstyle", "seven.taboldstyle",
	"eight.taboldstyle", "nine.taboldstyle",
}

// tierTwoGlyphs returns the bold alphabets and the signs of the text for the
// parameters p.
func tierTwoGlyphs(p design.Params) ([]Glyph, error) {
	var out []Glyph
	rg := newRoman(p)
	for _, n := range elsewhereSigns {
		path, adv := rg.get(n)
		switch n {
		case "yen":
			path, adv = withSides(path, yenSide, yenSide)
		}
		out = append(out, Glyph{Name: n, Rune: runeOf(n), Advance: adv, Path: path, Class: Ord, Like: n})
	}

	rb := newRoman(design.Bold())
	upright := func(name string, r rune, like string) {
		path, adv := rb.get(like)
		g := Glyph{Name: name, Rune: r, Advance: adv, Path: path, Class: Ord, Like: like}
		if len(like) == 1 {
			g = uprightCorrection(g)
		}
		out = append(out, g)
	}
	for i := range 26 {
		upright(glyphName(boldLatinCap+rune(i)), boldLatinCap+rune(i), string(rune('A'+i)))
	}
	for i := range 26 {
		upright(glyphName(boldLatinSmall+rune(i)), boldLatinSmall+rune(i), string(rune('a'+i)))
	}
	for i, n := range []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"} {
		upright(glyphName(boldDigit+rune(i)), boldDigit+rune(i), n)
	}
	for _, g := range greekCaps(rb) {
		theta := g.Rune == 0x398
		r := boldGreekCap + g.Rune - 0x391
		g.Name, g.Rune = glyphName(r), r
		out = append(out, g)
		if theta {
			g.Name, g.Rune = glyphName(0x1D6B9), 0x1D6B9
			out = append(out, g)
		}
	}
	out = append(out, upvarTheta(rg))

	// The bold script capitals, nabla, upright Greek lowercase and the
	// partial derivative: the drawings of Bedern Math Bold at the code points
	// of mathematical bold.
	sf, err := scriptFormsBy[1]()
	if err != nil {
		return nil, err
	}
	for i := range scriptLetters {
		g := sf[i].Glyph
		g.Rune = boldScriptCap + rune(i)
		g.Name = glyphName(g.Rune)
		out = append(out, g)
	}
	npath, nadv := nabla(rb)
	out = append(out, Glyph{Name: glyphName(boldNabla), Rune: boldNabla, Advance: math.Round(nadv), Path: npath, Class: Ord, Like: "V"})
	gu, err := greekUpright(design.Bold())
	if err != nil {
		return nil, err
	}
	for _, g := range gu {
		r := boldGreekSmall + g.Rune - greekAlpha
		if g.Rune > greekOmega {
			var ok bool
			if r, ok = boldGreekVariant[g.Rune]; !ok {
				return nil, fmt.Errorf("mathfont: no bold code point for %c", g.Rune)
			}
		}
		g.Name, g.Rune = glyphName(r), r
		out = append(out, g)
	}
	ppath, padv := italicSymbol("uni2202", partialSides)(rb)
	out = append(out, Glyph{Name: glyphName(boldPartial), Rune: boldPartial, Advance: math.Round(padv), Path: ppath, Class: Ord, Like: "o"})

	bs := italicSets[1]()
	it, err := italicGlyphs(bs)
	if err != nil {
		return nil, err
	}
	for _, g := range it {
		if g.Rune < 0x1D434 || g.Rune > 0x1D467 {
			continue // h, the dotless letters and ℏ
		}
		g.Rune += boldItalicGap
		g.Name = glyphName(g.Rune)
		out = append(out, g)
	}
	// h of the bold italic is at U+1D489, not at U+210E
	for _, g := range it {
		if g.Rune == 0x210E {
			g.Rune = 0x1D489
			g.Name = glyphName(g.Rune)
			out = append(out, g)
		}
	}
	gi, err := greekItalicGlyphs(bs)
	if err != nil {
		return nil, err
	}
	gl, err := greekLower(bs)
	if err != nil {
		return nil, err
	}
	for _, g := range append(append(gi, gl...), partialItalic(bs)) {
		g.Rune += boldItalicGr
		g.Name = glyphName(g.Rune)
		out = append(out, g)
	}
	return out, nil
}

// runeOf returns the code point of a glyph of the regular, or 0.
func runeOf(name string) rune {
	for _, e := range glyphTable() {
		if e.name == name {
			return e.r
		}
	}
	return 0
}

// upvarTheta returns the upright theta symbol ϴ U+03F4 for the roman rg: a
// copy of Θ, as the theta symbol of the maths italic is the italic Θ.
func upvarTheta(r *roman) Glyph {
	for _, g := range greekCaps(r) {
		if g.Rune == 0x398 {
			g.Name, g.Rune = "uni03F4", 0x3F4
			return g
		}
	}
	panic("mathfont: no Θ")
}
