// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"reflect"
	"sync"
	"testing"
	"unicode"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

var boldFontGlyphs = sync.OnceValues(func() ([]Glyph, error) { return Glyphs(design.Bold()) })

// boldInRoutine says whether the bold weight is built: building it costs more
// than the rest of the package together, so the routine tier checks the
// regular weight only.
func boldInRoutine() bool { return !testing.Short() }

// byRune returns the glyphs with a code point by it.
func byRune(gs []Glyph) map[rune]Glyph {
	m := map[rune]Glyph{}
	for _, g := range gs {
		if g.Rune != 0 {
			m[g.Rune] = g
		}
	}
	return m
}

// TestBoldAlphabets checks the code points of the bold alphabets in both
// fonts: U+1D400 + i is the bold form of the letter i, the digits follow
// U+1D7CE, the bold Greek capitals U+1D6A8, and U+1D468 + i is the bold
// italic, which is the letter of the maths italic of the bold (the italic
// letters of Bedern Math Bold are those of the bold italic).
func TestBoldAlphabets(t *testing.T) {
	if testing.Short() {
		t.Skip("the bold alphabets are built in the full tier")
	}
	reg, err := regularGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	rb := newRoman(design.Bold())
	weights := map[string][]Glyph{"regular": reg}
	var model map[rune]Glyph
	if boldInRoutine() {
		bold, err := boldFontGlyphs()
		if err != nil {
			t.Fatal(err)
		}
		model = byRune(bold)
		weights["bold"] = bold
	}
	for name, gs := range weights {
		m := byRune(gs)
		same := func(what string, got Glyph, want Glyph) {
			t.Helper()
			if got.Name == "" || got.Advance != want.Advance || !reflect.DeepEqual(got.Path.Round(), want.Path.Round()) {
				t.Errorf("%s: %s differs from its model", name, what)
			}
		}
		for i := range 26 {
			p, adv := rb.get(string(rune('A' + i)))
			same("bold "+string(rune('A'+i)), m[0x1D400+rune(i)], Glyph{Name: "x", Advance: adv, Path: p})
			p, adv = rb.get(string(rune('a' + i)))
			same("bold "+string(rune('a'+i)), m[0x1D41A+rune(i)], Glyph{Name: "x", Advance: adv, Path: p})
			if model == nil {
				continue
			}
			same("bold italic "+string(rune('A'+i)), m[0x1D468+rune(i)], model[0x1D434+rune(i)])
			small := 0x1D44E + rune(i)
			if i == 'h'-'a' {
				small = 0x210E
			}
			same("bold italic "+string(rune('a'+i)), m[0x1D482+rune(i)], model[small])
		}
		for i, n := range []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"} {
			p, adv := rb.get(n)
			same("bold digit "+n, m[0x1D7CE+rune(i)], Glyph{Name: "x", Advance: adv, Path: p})
		}
		if model == nil {
			continue
		}
		// the Greek: capitals A to Ω, ϴ, and the bold italic capitals,
		// lowercase, ∂ and the variant letters
		for r := rune(0x391); r <= 0x3A9; r++ {
			if r == 0x3A2 {
				continue
			}
			same("bold Greek "+string(r), m[0x1D6A8+r-0x391], Glyph{Name: "x", Advance: m[0x1D6A8+r-0x391].Advance, Path: m[0x1D6A8+r-0x391].Path})
			same("bold italic Greek "+string(r), m[0x1D71C+r-0x391], model[0x1D6E2+r-0x391])
		}
		for r := rune(0x1D6FC); r <= 0x1D71B; r++ {
			same("bold italic Greek lowercase", m[r+0x3A], model[r])
		}
		same("bold ∂", m[0x1D74F], model[0x1D715])
		same("bold ϴ", m[0x1D6B9], m[0x1D6AF])
		same("bold italic ϴ", m[0x1D72D], model[0x1D6F3])
		same("upright ϴ", m[0x3F4], m[0x398])
	}
}

// TestUprightItalicCorrection asks f of every maths font, whose hook reaches
// beyond its advance, to carry an italics correction that clears the hook
// of a superscript, in the upright letters and the bold ones.
func TestUprightItalicCorrection(t *testing.T) {
	for name, fn := range mathWeights() {
		gs, err := fn()
		if err != nil {
			t.Fatal(err)
		}
		m := byRune(gs)
		for _, r := range []rune{'f', 0x1D41F} {
			g := m[r]
			if _, _, x1, _ := g.Path.BBox(); x1 > g.Advance && g.Italic < x1-g.Advance {
				t.Errorf("%s: %s overhangs its advance by %.0f with the italics correction %.0f", name, g.Name, x1-g.Advance, g.Italic)
			}
		}
	}
}

// TestUnsizedDelimitersStayOutOfTheRange keeps ⟦ and ⟧, which have no sizes,
// out of the range of the font and asks them to be the glyphs of the
// regular, as the other base delimiters are.
func TestUnsizedDelimitersStayOutOfTheRange(t *testing.T) {
	gs, err := tierGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	m := byRune(gs)
	for _, r := range []rune{0x27E6, 0x27E7} {
		g := m[r]
		if inRange(g) {
			t.Errorf("%s is in the range", g.Name)
		}
		path, adv, _ := glyphs.Outline(g.Name, design.Regular())
		if g.Advance != adv || !reflect.DeepEqual(g.Path.Round(), path.Round()) {
			t.Errorf("%s is not the glyph of the regular", g.Name)
		}
	}
}

// TestEncodedGlyphsHaveInk asks every glyph of both maths fonts which has a
// code point, other than the spaces, and every size and part of one to have
// ink.
func TestEncodedGlyphsHaveInk(t *testing.T) {
	for name, fn := range mathWeights() {
		gs, err := fn()
		if err != nil {
			t.Fatal(err)
		}
		m := byName(gs)
		check := func(n string) {
			g, ok := m[n]
			if !ok {
				t.Errorf("%s: no glyph %s", name, n)
				return
			}
			if len(g.Path) == 0 {
				t.Errorf("%s: %s has no ink", name, n)
				return
			}
			if x0, y0, x1, y1 := g.Path.Round().BBox(); x1 <= x0 || y1 <= y0 {
				t.Errorf("%s: %s has no ink", name, n)
			}
		}
		for _, g := range gs {
			if g.Rune == 0 || unicode.Is(unicode.Zs, g.Rune) {
				continue
			}
			check(g.Name)
			for _, v := range g.Variants {
				check(v)
			}
			for _, pt := range g.Parts {
				check(pt.Name)
			}
		}
	}
}

// mathWeights returns the builds of the glyphs of the weights which the tier
// tests.
func mathWeights() map[string]func() ([]Glyph, error) {
	m := map[string]func() ([]Glyph, error){"regular": tierGlyphs}
	if boldInRoutine() {
		m["bold"] = boldFontGlyphs
	}
	return m
}
