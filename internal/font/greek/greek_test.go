// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/fair"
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

// letterOf returns the letter r of p.
func letterOf(t *testing.T, p design.Params, r rune) Letter {
	t.Helper()
	ls, err := Build(p, string(r))
	if err != nil {
		t.Fatal(err)
	}
	return ls[0]
}

// TestZetaXiHead checks that ζ and ξ share their head, a flat loop at the
// top, in the regular and the bold: across the head the top edges of the
// two letters agree; under the right half of the head the ink of ζ ends
// where that of ξ does, so that the body of ζ leaves the head at the left
// end of the bar as the upper bow of ξ does, not from its right half; and
// in the bold the white under the right half of the head stays open.
func TestZetaXiHead(t *testing.T) {
	for i, p := range []design.Params{design.Regular(), design.Bold()} {
		name := []string{"regular", "bold"}[i]
		z, x := letterOf(t, p, 'ζ'), letterOf(t, p, 'ξ')
		_, _, zx1, _ := z.Path.BBox()
		xx0, _, xx1, _ := x.Path.BBox()
		dx := zx1 - xx1 // the offset of ζ against ξ: the tip of the head is the right end of both
		w := xx1 - xx0
		for f := 0.15; f <= 0.9; f += 0.025 {
			cx := xx0 + f*w
			zc, xc := z.Path.CrossingsY(cx+dx), x.Path.CrossingsY(cx)
			if len(zc) < 2 || len(xc) < 2 {
				t.Errorf("%s: no ink at the top at x = %.0f", name, cx)
				continue
			}
			zTop, xTop := zc[len(zc)-1], xc[len(xc)-1]
			if math.Abs(zTop-xTop) > 5 {
				t.Errorf("%s: at x = %.0f the top of ζ is at %.0f, that of ξ at %.0f", name, cx, zTop, xTop)
			}
			if f < 0.5 || f > 0.85 {
				continue
			}
			zBot, xBot := zc[len(zc)-2], xc[len(xc)-2]
			if zBot < xBot-10 {
				t.Errorf("%s: at x = %.0f the ink under the head of ζ reaches down to %.0f, that of ξ to %.0f", name, cx, zBot, xBot)
			}
		}
		if name != "bold" {
			continue
		}
		for _, l := range []Letter{z, x} {
			x0, _, x1, _ := l.Path.BBox()
			open := false
			for f := 0.5; f <= 0.85; f += 0.025 {
				cs := l.Path.CrossingsY(x0 + f*(x1-x0))
				if len(cs) >= 3 && cs[len(cs)-2]-cs[len(cs)-3] >= 20 {
					open = true
				}
			}
			if !open {
				t.Errorf("%s: the white under the head of %c is closed", name, l.Rune)
			}
		}
	}
}

// TestZetaSpine checks that the left side of ζ, from under the head down to
// the hook, is smooth in the regular and the bold, at full width and
// narrowed as in the monospaced fonts: the fairness analysis finds no kink,
// jump, wiggle or spike on the outer edge of the spine and of the belly, and
// the curvature of the outer edge changes gradually from the spine into the
// belly, without a sudden turn where they meet.
func TestZetaSpine(t *testing.T) {
	for _, k := range []float64{1, 0.9, 0.8} {
		testZetaSpine(t, "regular", design.Regular(), k)
	}
	for _, k := range []float64{1, 0.9} { // the bold hook needs more room
		testZetaSpine(t, "bold", design.Bold(), k)
	}
}

func testZetaSpine(t *testing.T, name string, p design.Params, k float64) {
	ls, err := BuildFor(p, "ζ", k)
	if err != nil {
		t.Fatal(err)
	}
	z := ls[0]
	_, _, _, top := z.Path.BBox()
	a := fair.Analyse("zeta", z.Path, fair.Default)
	for _, f := range a.Findings {
		// the outer left edge runs down, with the ink on its left
		down := f.Dir < -20 && f.Dir > -160
		if !down || f.Y < 0 || f.Y > top-p.Ascender/4 {
			continue
		}
		switch f.Kind {
		case fair.Kink, fair.Jump, fair.Wiggle, fair.Spike:
			t.Errorf("%s, narrowed by %g: ζ has a %s on its left side at %.0f,%.0f: %s", name, k, f.Kind, f.X, f.Y, f.Detail)
		}
	}
	// the radius of curvature of the outer left edge, as a function of
	// the height, at steps of dy
	left := func(y float64) float64 { return z.Path.CrossingsX(y)[0] }
	radius := func(y float64) float64 {
		const h = 10
		a, b, c := left(y-h), left(y), left(y+h)
		d1, d2 := (c-a)/(2*h), (c-2*b+a)/(h*h)
		return math.Pow(1+d1*d1, 1.5) / d2
	}
	const dy = 15
	for y := 130.0; y+dy <= 460; y += dy {
		r0, r1 := radius(y), radius(y+dy)
		if q := r1 / r0; r0 <= 0 || r1 <= 0 || q > 1.3 || q < 1/1.3 {
			t.Errorf("%s, narrowed by %g: the radius of the left side of ζ changes from %.0f at %.0f to %.0f at %.0f", name, k, r0, y, r1, y+dy)
		}
	}
}

// TestXiLoops checks that the two flat loops of ξ, the head and the waist,
// end alike in the regular and the bold: each ends in a straight cut which
// falls steeply to the right, the two cuts are parallel, and the lower end
// of each cut is the right end of the ink at its height, so that the bar
// bends up into the cut.
func TestXiLoops(t *testing.T) {
	for i, p := range []design.Params{design.Regular(), design.Bold()} {
		name := []string{"regular", "bold"}[i]
		x := letterOf(t, p, 'ξ')
		var dirs []float64 // the directions of the cuts, of the head first
		for _, k := range []int{0, 1} {
			found := false
			for _, c := range x.Path {
				p0 := c.Start
				for _, sg := range c.Segs {
					p1 := sg.P3
					lo, hi := p0, p1
					p0 = p1
					if sg.IsCurve || math.Hypot(hi.X-lo.X, hi.Y-lo.Y) < 20 {
						continue
					}
					if lo.Y > hi.Y {
						lo, hi = hi, lo
					}
					steep := lo.X > hi.X && hi.Y-lo.Y > lo.X-hi.X
					head := lo.Y > p.XHeight
					if !steep || head != (k == 0) {
						continue
					}
					found = true
					dirs = append(dirs, math.Atan2(hi.Y-lo.Y, hi.X-lo.X)*180/math.Pi)
					cs := x.Path.CrossingsX(lo.Y + 1)
					if len(cs) == 0 || cs[len(cs)-1] > lo.X+2 {
						t.Errorf("%s: ink of ξ right of the lower end of the cut at %.0f,%.0f", name, lo.X, lo.Y)
					}
				}
			}
			if !found {
				t.Errorf("%s: no cut at the end of the %s of ξ", name, []string{"head", "waist"}[k])
			}
		}
		if len(dirs) == 2 && math.Abs(dirs[0]-dirs[1]) > 1 {
			t.Errorf("%s: the cuts of the head and the waist of ξ differ by %.1f degrees", name, math.Abs(dirs[0]-dirs[1]))
		}
	}
}
