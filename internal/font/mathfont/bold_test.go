// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"reflect"
	"sync"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
)

var boldFontGlyphs = sync.OnceValues(func() ([]Glyph, error) { return Glyphs(design.Bold()) })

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
	reg, err := regularGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	bold, err := boldFontGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	rb := newRoman(design.Bold())
	model := byRune(bold)
	for name, gs := range map[string][]Glyph{"regular": reg, "bold": bold} {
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
	for name, fn := range map[string]func() ([]Glyph, error){"regular": regularGlyphs, "bold": boldFontGlyphs} {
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
// out of the range of the font and asks them to stand on the axis.
func TestUnsizedDelimitersStayOutOfTheRange(t *testing.T) {
	gs, err := regularGlyphs()
	if err != nil {
		t.Fatal(err)
	}
	axis := design.Regular().Punct.MathAxis
	m := byRune(gs)
	for _, r := range []rune{0x27E6, 0x27E7} {
		g := m[r]
		if inRange(g) {
			t.Errorf("%s is in the range", g.Name)
		}
		_, y0, _, y1 := g.Path.Round().BBox()
		if c := (y0 + y1) / 2; c < axis-1 || c > axis+1 {
			t.Errorf("%s is centred at %v, off the axis at %v", g.Name, c, axis)
		}
	}
}
