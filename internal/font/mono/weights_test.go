// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"reflect"
	"testing"
	"unicode"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// The tests of this file compare the regular with the bold, or check both.

// both returns the glyphs of the regular and of the bold by name.
func both(t *testing.T) (reg, bold map[string]Glyph) {
	reg, bold = map[string]Glyph{}, map[string]Glyph{}
	for _, g := range trial(t) {
		reg[g.Name] = g
	}
	for _, g := range boldGlyphs() {
		bold[g.Name] = g
	}
	return reg, bold
}

// TestJoinedFeet checks that two feet closer than the floor become one.
func TestJoinedFeet(t *testing.T) {
	path := append(rectPath(0, 0, 100, 300), rectPath(101, 0, 200, 60)...)
	out, err := joinedFeet(path, 20)
	if err != nil {
		t.Fatal(err)
	}
	if _, y0, _, _ := out.BBox(); len(out) != 1 || y0 != 0 {
		t.Errorf("%d contours from the lowest ink %v, want one from 0", len(out), y0)
	}
	apart := append(rectPath(0, 0, 100, 300), rectPath(130, 0, 200, 60)...)
	if out, _ := joinedFeet(apart, 20); len(out) != 2 {
		t.Errorf("feet 30 apart: %d contours, want 2", len(out))
	}
}

// TestFeetApart checks that the feet on the baseline of every glyph, in
// both weights, stand at least the clearance floor apart or are joined.
// The script forms, scaled down from glyphs which pass, are left out.
func TestFeetApart(t *testing.T) {
	reg, bold := both(t)
	for _, gs := range []map[string]Glyph{reg, bold} {
		for _, g := range gs {
			_, y0, _, _ := g.Path.BBox()
			if _, script := scriptForms[g.Rune]; len(g.Path) == 0 || isBox(g.Name) || g.Placeholder || script || y0 != 0 {
				continue
			}
			floor := design.ClearanceFloor(g.Params)
			xs := g.Path.CrossingsX(y0 + 0.5)
			for i := 1; i+1 < len(xs); i += 2 {
				if w := xs[i+1] - xs[i]; w < floor-1 {
					t.Errorf("%s (stem %v): feet %.1f apart at %.0f, want at least %v", g.Name, g.Params.Stem, w, xs[i], floor)
				}
			}
		}
	}
}

// TestGreekCapitalsOpen checks the Greek capitals which the cell crowds, in
// both weights: Θ has a bar from side to side of its counter, Θ and Φ two
// counters, the bars of Ξ keep the clearance floor apart, and the heads of
// Ψ as well (their feet and those of Ω: TestFeetApart).
func TestGreekCapitalsOpen(t *testing.T) {
	reg, bold := both(t)
	counters := func(p outline.Path) int {
		n := 0
		for _, c := range p {
			if c.SignedArea() < 0 {
				n++
			}
		}
		return n
	}
	for _, gs := range []map[string]Glyph{reg, bold} {
		theta, phi, xi, psi := gs["uni0398"], gs["uni03A6"], gs["uni039E"], gs["uni03A8"]
		floor := design.ClearanceFloor(theta.Params)
		y0, y1 := math.Inf(1), math.Inf(-1)
		for _, c := range theta.Path {
			if c.SignedArea() < 0 {
				_, a, _, b := outline.Path{c}.BBox()
				y0, y1 = math.Min(y0, a), math.Max(y1, b)
			}
		}
		bar := 0
		for y := y0; y < y1; y++ {
			if len(theta.Path.CrossingsX(y+0.5)) == 2 {
				bar++
			}
		}
		if bar < 30 || counters(theta.Path) != 2 {
			t.Errorf("Θ (stem %v): a bar across the counter %d high, %d counters", theta.Params.Stem, bar, counters(theta.Path))
		}
		if n := counters(phi.Path); n != 2 {
			t.Errorf("Φ (stem %v): %d counters, want 2", phi.Params.Stem, n)
		}
		for i := range xi.Path {
			for j := range i {
				if d := inkGap(outline.Path{xi.Path[i]}, outline.Path{xi.Path[j]}); d < floor-1 {
					t.Errorf("Ξ (stem %v): bars %.1f apart, want %v", xi.Params.Stem, d, floor)
				}
			}
		}
		_, _, _, top := psi.Path.BBox()
		xs := psi.Path.CrossingsX(top - 0.5)
		if len(xs) != 6 {
			t.Errorf("Ψ (stem %v): %d heads, want 3", psi.Params.Stem, len(xs)/2)
		}
		for i := 1; i+1 < len(xs); i += 2 {
			if xs[i+1]-xs[i] < floor-1 {
				t.Errorf("Ψ (stem %v): heads %.1f apart", psi.Params.Stem, xs[i+1]-xs[i])
			}
		}
	}
}

// inkGap returns the least distance between the points of the flattened
// outlines of a and b.
func inkGap(a, b outline.Path) float64 {
	d := math.Inf(1)
	for _, ca := range a {
		pa := densePoints(ca.Flatten(), 2)
		for _, cb := range b {
			pb := cb.Flatten()
			for _, p := range pa {
				for i, q := range pb {
					d = math.Min(d, segDist(p, q, pb[(i+1)%len(pb)]))
				}
			}
		}
	}
	return d
}

// TestZeroDot checks that the dot of the zero, in both weights, has at
// least the area of a round dot ZeroDotLeast across and keeps the
// clearance floor from the ring.
func TestZeroDot(t *testing.T) {
	reg, bold := both(t)
	for _, g := range []Glyph{reg["zero"], bold["zero"]} {
		if len(g.Path) != 3 {
			t.Fatalf("zero (stem %v): %d contours, want ring, counter and dot", g.Params.Stem, len(g.Path))
		}
		dot := g.Path[2]
		if a, want := math.Abs(dot.SignedArea()), math.Pi*ZeroDotLeast*ZeroDotLeast/4; a < 0.95*want {
			t.Errorf("zero (stem %v): a dot of %.0f, want at least %.0f", g.Params.Stem, a, want)
		}
		if d := inkGap(outline.Path{dot}, outline.Path{g.Path[1]}); d < design.ClearanceFloor(g.Params)-0.5 {
			t.Errorf("zero (stem %v): the dot %.1f from the ring", g.Params.Stem, d)
		}
	}
}

// TestBoldGreekHeight checks that no letter of the Greek lowercase of the
// bold reaches higher than the regular's by more than GreekRise.
func TestBoldGreekHeight(t *testing.T) {
	reg, bold := both(t)
	for name, b := range bold {
		if !unicode.Is(unicode.Greek, b.Rune) || !unicode.IsLower(b.Rune) || len(b.Path) == 0 {
			continue
		}
		_, _, _, rt := reg[name].Path.BBox()
		if _, _, _, bt := b.Path.BBox(); bt > rt+GreekRise+1 {
			t.Errorf("%c: the bold reaches %v, the regular %v", b.Rune, bt, rt)
		}
	}
}

// centreExceptions lists the signs whose ink is not centred on the same
// height in both weights: the dots which stand on the baseline or the
// x-height and the quotes and the degree sign which hang from the cap
// height grow from there, as do the low line, the cedilla and the ogonek
// from their tops; ⊽ is ∨ with a bar at its own white above it.
var centreExceptions = map[string]bool{
	"period": true, "comma": true, "colon": true, "semicolon": true, "ellipsis": true,
	"exclam": true, "exclamdown": true, "question": true, "questiondown": true,
	"quoteleft": true, "quoteright": true, "quotedblleft": true, "quotedblright": true,
	"quotesinglbase": true, "quotedblbase": true, "degree": true,
	"underscore": true, "uni0332": true, "cedilla": true, "uni0327": true,
	"ogonek": true, "uni0328": true, "uni22BD": true,
}

// TestSignCentres checks that every sign and mark which is not a letter,
// a figure or a box drawing stands centred, within CentreSlack, at the
// same height in the regular and the bold, and that the bars of = and ≡
// keep their middle lines.
func TestSignCentres(t *testing.T) {
	const CentreSlack = 6.0
	reg, bold := both(t)
	for name, r := range reg {
		b, ok := bold[name]
		c := r.Rune
		if !ok || len(r.Path) == 0 || len(b.Path) == 0 || isBox(name) || centreExceptions[name] ||
			unicode.IsLetter(c) || unicode.IsDigit(c) || c == 0 && !zeroWidth(name) {
			continue
		}
		_, r0, _, r1 := r.Path.BBox()
		_, b0, _, b1 := b.Path.BBox()
		if d := (b0 + b1 - r0 - r1) / 2; math.Abs(d) > CentreSlack {
			t.Errorf("%s: the bold stands %.1f higher", name, d)
		}
	}
	for _, name := range []string{"equal", "uni2261"} {
		r, b := reg[name].Path, bold[name].Path
		if len(r) != len(b) {
			t.Fatalf("%s: %d bars in the regular, %d in the bold", name, len(r), len(b))
		}
		mids := func(p outline.Path) []float64 {
			var out []float64
			for _, c := range p {
				_, y0, _, y1 := outline.Path{c}.BBox()
				out = append(out, (y0+y1)/2)
			}
			return out
		}
		rm, bm := mids(r), mids(b)
		for i := range rm {
			if math.Abs(rm[i]-bm[i]) > CentreSlack+1 {
				t.Errorf("%s: a bar in the middle of %v in the regular, %v in the bold", name, rm[i], bm[i])
			}
		}
	}
}

// TestBoldDots checks that the dots of … ⋯ ∷ ÷ are heavier in the bold: at
// least a tenth wider than in the regular.
func TestBoldDots(t *testing.T) {
	reg, bold := both(t)
	width := func(c outline.Contour) float64 { x0, _, x1, _ := outline.Path{c}.BBox(); return x1 - x0 }
	for _, name := range []string{"ellipsis", "uni22EF", "uni2237", "divide"} {
		r, b := reg[name].Path, bold[name].Path
		if len(r) != len(b) {
			t.Fatalf("%s: %d contours in the regular, %d in the bold", name, len(r), len(b))
		}
		for i := range r {
			if wr, wb := width(r[i]), width(b[i]); wr < 200 && wb < 1.1*wr {
				t.Errorf("%s: a dot %v wide in the regular, %v in the bold", name, wr, wb)
			}
		}
	}
}

// TestBoxesOneWeight checks that the box drawing and block glyphs of the
// bold are those of the regular, so that a bold row joins a regular table.
func TestBoxesOneWeight(t *testing.T) {
	reg, bold := both(t)
	for name, r := range reg {
		if isBox(name) && !reflect.DeepEqual(r.Path, bold[name].Path) {
			t.Errorf("%s differs between the regular and the bold", name)
		}
	}
}
