// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
)

// TestGlyphs checks that every letter builds, and that the glyphs hold the
// 25 code points U+03B1 to U+03C9 once each, with outlines and distinct names.
func TestGlyphs(t *testing.T) {
	gs, err := Glyphs(design.Regular())
	if err != nil {
		t.Fatal(err)
	}
	if len(gs) != 25 {
		t.Errorf("%d glyphs, want 25", len(gs))
	}
	runes := map[rune]bool{}
	names := map[string]bool{}
	for _, g := range gs {
		if runes[g.Rune] {
			t.Errorf("%U occurs twice", g.Rune)
		}
		if names[g.Name] {
			t.Errorf("the name %q occurs twice", g.Name)
		}
		runes[g.Rune], names[g.Name] = true, true
		if g.Name == "" || len(g.Path) == 0 || g.Advance <= 0 {
			t.Errorf("%U: name %q, %d segments, advance %g", g.Rune, g.Name, len(g.Path), g.Advance)
		}
	}
	for r := rune(0x3B1); r <= 0x3C9; r++ {
		if !runes[r] {
			t.Errorf("%U is missing", r)
		}
	}
}

// TestVariants checks that the variant letters stand at U+03F5, U+03D1,
// U+03F0, U+03D5, U+03F1 and U+03D6, once each, with outlines.
func TestVariants(t *testing.T) {
	gs, err := VariantGlyphs(design.Regular())
	if err != nil {
		t.Fatal(err)
	}
	got := map[rune]bool{}
	for _, g := range gs {
		got[g.Rune] = true
		if g.Name == "" || len(g.Path) == 0 || g.Advance <= 0 {
			t.Errorf("%U: name %q, %d segments, advance %g", g.Rune, g.Name, len(g.Path), g.Advance)
		}
	}
	for _, r := range []rune{0x3F5, 0x3D1, 0x3F0, 0x3D5, 0x3F1, 0x3D6} {
		if !got[r] {
			t.Errorf("%U is missing", r)
		}
	}
	if len(gs) != 6 {
		t.Errorf("%d variant glyphs, want 6", len(gs))
	}
}

// TestOnePiece checks that every letter of the regular and the bold is one
// piece of ink: its outline has a single outer contour, which runs the other
// way round from its counters.
func TestOnePiece(t *testing.T) {
	for _, p := range []design.Params{design.Regular(), design.Bold()} {
		testOnePiece(t, p)
	}
}

func testOnePiece(t *testing.T, p design.Params) {
	gs, err := Glyphs(p)
	if err != nil {
		t.Fatal(err)
	}
	vs, err := VariantGlyphs(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range append(gs, vs...) {
		var outer float64 // the signed area of the largest contour
		for _, c := range g.Path {
			if a := c.SignedArea(); math.Abs(a) > math.Abs(outer) {
				outer = a
			}
		}
		pieces := 0
		for _, c := range g.Path {
			if c.SignedArea()*outer > 0 {
				pieces++
			}
		}
		if pieces != 1 {
			t.Errorf("%s is in %d pieces", g.Name, pieces)
		}
	}
}

// TestBearings checks that every letter has side bearings and is spaced by
// them: its ink begins at the left side bearing, and its advance ends at the
// right side bearing beyond the ink.
func TestBearings(t *testing.T) {
	ls, err := Letters(design.Regular())
	if err != nil {
		t.Fatal(err)
	}
	vs, err := Variants(design.Regular())
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range append(ls, vs...) {
		sb, ok := bearings[l.Rune]
		if !ok {
			t.Errorf("%c has no side bearings", l.Rune)
			continue
		}
		x0, _, x1, _ := l.Path.BBox()
		if math.Abs(x0-sb[0]) > 0.5 || math.Abs(l.Advance-x1-sb[1]) > 0.5 {
			t.Errorf("%c: side bearings %.1f and %.1f, want %.0f and %.0f", l.Rune, x0, l.Advance-x1, sb[0], sb[1])
		}
	}
}

// TestBoldWeight checks that the bold letters are heavier than the regular
// ones: each has at least the factor Light of the bold times the ink.
func TestBoldWeight(t *testing.T) {
	ink := func(p design.Params) map[rune]float64 {
		ls, err := Letters(p)
		if err != nil {
			t.Fatal(err)
		}
		vs, err := Variants(p)
		if err != nil {
			t.Fatal(err)
		}
		out := map[rune]float64{}
		for _, l := range append(ls, vs...) {
			var a float64
			for _, c := range l.Path {
				a += c.SignedArea()
			}
			out[l.Rune] = math.Abs(a)
		}
		return out
	}
	reg, bold := ink(design.Regular()), ink(design.Bold())
	least := design.BoldDefault().Light
	for r, a := range reg {
		if bold[r] < least*a {
			t.Errorf("%c: the bold has %.2f times the ink of the regular", r, bold[r]/a)
		}
	}
}
