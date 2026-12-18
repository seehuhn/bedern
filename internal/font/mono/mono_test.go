// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"sync"
	"testing"
	"time"

	"seehuhn.de/go/bedern/internal/outline"
)

// The tests of the monospace build every glyph with its fit, which takes about
// forty seconds of processor time; they belong to the full tier.

var trialGlyphs = sync.OnceValue(func() []Glyph { return Glyphs(Default()) })
var boldGlyphs = sync.OnceValue(func() []Glyph { return Glyphs(BoldDefault()) })

func trial(t *testing.T) []Glyph {
	t.Helper()
	if testing.Short() {
		t.Skip("the monospace is built in the full tier")
	}
	return trialGlyphs()
}

func glyphNamed(t *testing.T, name string) Glyph {
	for _, g := range trial(t) {
		if g.Name == name {
			return g
		}
	}
	t.Fatalf("no glyph %s", name)
	return Glyph{}
}

// TestOneAdvance checks that every glyph has the advance of the cell and that
// the font is marked as fixed pitch.
func TestOneAdvance(t *testing.T) {
	gs := trial(t)
	r := Default()
	for _, g := range gs {
		if zeroWidth(g.Name) {
			if g.Advance != 0 || len(g.Path) == 0 {
				t.Errorf("%s: advance %g with %d contours, want a combining mark with ink and without width", g.Name, g.Advance, len(g.Path))
			}
			continue
		}
		if noWidth[g.Name] {
			if g.Advance != 0 || len(g.Path) != 0 {
				t.Errorf("%s: advance %g with %d contours, want an empty glyph without width", g.Name, g.Advance, len(g.Path))
			}
			continue
		}
		if g.Advance != r.Advance {
			t.Errorf("%s: advance %g, want %g", g.Name, g.Advance, r.Advance)
		}
	}
	f, err := Font(r, gs, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if !f.IsFixedPitch() {
		t.Error("the font is not fixed pitch")
	}
}

// wide names the glyphs whose ink is known to reach closer to the edge of the
// cell than MinSide: the underscore, the em dash and the horizontal bar,
// which fill the cell so that a row of them joins.
var wide = map[string]bool{"underscore": true, "emdash": true, "uni2015": true}

// TestInkInCell checks that the ink of every glyph which is not a placeholder,
// a combining mark or a box drawing keeps MinSide from both edges of the cell and is centred in it.
func TestInkInCell(t *testing.T) {
	r := Default()
	for _, g := range trial(t) {
		if len(g.Path) == 0 || g.Placeholder || wide[g.Name] || zeroWidth(g.Name) || isBox(g.Name) {
			continue
		}
		x0, _, x1, _ := g.Path.BBox()
		if x0 < r.MinSide || g.Advance-x1 < r.MinSide {
			t.Errorf("%s: ink from %.0f to %.0f, want at least %.0f from the edges of %.0f", g.Name, x0, x1, r.MinSide, g.Advance)
		}
		if d := x0 - (g.Advance - x1); d < -1 || d > 1 {
			t.Errorf("%s: side bearings %.0f and %.0f differ by more than one unit", g.Name, x0, g.Advance-x1)
		}
	}
}

// TestBuilds checks that every glyph builds and passes the structural checks
// of the regular, except the glyphs listed as placeholders here.
func TestBuilds(t *testing.T) {
	need := map[string]bool{}
	for _, g := range trial(t) {
		if g.Err != nil && !need[g.Name] {
			t.Errorf("%s: %v", g.Name, g.Err)
		}
	}
}

// inkAt reports whether the point lies in the ink of the path, by the
// nonzero rule on a horizontal ray.
func inkAt(path outline.Path, x, y float64) bool {
	xs := path.CrossingsX(y)
	n := 0
	for _, c := range xs {
		if c < x {
			n++
		}
	}
	return n%2 == 1
}

// TestZeroAgainstO checks the distinction of the zero from the capital O:
// the zero has ink in the middle of its counter, the O none, and the zero is
// narrower and lower.
func TestZeroAgainstO(t *testing.T) {
	z, o := glyphNamed(t, "zero"), glyphNamed(t, "O")
	zx0, zy0, zx1, zy1 := z.Path.BBox()
	ox0, oy0, ox1, oy1 := o.Path.BBox()
	if !inkAt(z.Path, (zx0+zx1)/2, (zy0+zy1)/2) {
		t.Error("the zero has no ink in the middle of its counter")
	}
	if inkAt(o.Path, (ox0+ox1)/2, (oy0+oy1)/2) {
		t.Error("the O has ink in the middle of its counter")
	}
	if zx1-zx0 > 0.97*(ox1-ox0) {
		t.Errorf("the zero is %.0f wide and the O %.0f, want the zero at most 0.97 of the O", zx1-zx0, ox1-ox0)
	}
	if zy1-zy0 >= oy1-oy0 {
		t.Errorf("the zero is %.0f high and the O %.0f, want the zero lower", zy1-zy0, oy1-oy0)
	}
}

// TestOneLI checks the distinctions of 1, l, I and |: the bar descends below
// the baseline and the others stand on it; I has ink at its top on both
// sides of its stem as far as at its foot, l reaches at its top to the left
// only, and 1 has no ink at the top right of its stem.
func TestOneLI(t *testing.T) {
	widthAt := func(g Glyph, y float64) (float64, float64) {
		xs := g.Path.CrossingsX(y)
		if len(xs) < 2 {
			return 0, 0
		}
		return xs[0], xs[len(xs)-1]
	}
	one, l, i, bar := glyphNamed(t, "one"), glyphNamed(t, "l"), glyphNamed(t, "I"), glyphNamed(t, "bar")
	if _, y0, _, _ := bar.Path.BBox(); y0 >= -20 {
		t.Errorf("the bar reaches down to %.0f, want below -20", y0)
	}
	p := i.Params
	il, ir := widthAt(i, p.CapHeight-5)
	fl, fr := widthAt(i, 5)
	if il-fl > 2 || fr-ir > 2 {
		t.Errorf("the top of I spans %.0f to %.0f and its foot %.0f to %.0f", il, ir, fl, fr)
	}
	lp := l.Params
	ll, lr := widthAt(l, lp.Ascender-lp.HeadSerifDrop-5)
	sl, sr := widthAt(l, lp.XHeight/2)
	if !(ll < sl-20 && lr < sr+2) {
		t.Errorf("the head of l spans %.0f to %.0f over the stem %.0f to %.0f, want it to the left only", ll, lr, sl, sr)
	}
	op := one.Params
	ol, or := widthAt(one, op.Figures.Height-100)
	cl, cr := widthAt(one, op.Figures.Height/2)
	if or > cr+2 || ol > cl-20 {
		t.Errorf("the top of 1 spans %.0f to %.0f over the stem %.0f to %.0f, want the flag to the left", ol, or, cl, cr)
	}
}

// TestObliqueSignsUpright checks that the obliques keep the mathematical
// signs upright: for a sign of each block of uprightBlocks which the monospace
// has, and for + < = > ± × ÷ ¬ −, the glyph of the oblique is that of the
// upright font moved sideways.
func TestObliqueSignsUpright(t *testing.T) {
	if testing.Short() {
		t.Skip("the signs are built in the full tier")
	}
	names := []string{"plus", "less", "equal", "greater", "plusminus", "multiply", "divide",
		"logicalnot", "minus", "uni2200", "uni2A01", "uni27C2", "uni2983", "arrowright",
		"uni27F6", "uni2933", "uni25B7"}
	only := map[string]bool{}
	for _, n := range names {
		only[n] = true
	}
	for _, r := range []Rules{Default(), BoldDefault()} {
		up := map[string]Glyph{}
		for _, g := range GlyphsOf(r, only) {
			up[g.Name] = g
		}
		r.Oblique = true
		ob := map[string]Glyph{}
		for _, g := range GlyphsOf(r, only) {
			ob[g.Name] = g
		}
		slid := 0
		for _, n := range names {
			u, o := up[n], ob[n]
			if len(u.Path) == 0 || len(u.Path) != len(o.Path) {
				t.Errorf("bold %v: %s: %d contours upright, %d oblique", r.Bold, n, len(u.Path), len(o.Path))
				continue
			}
			dx := o.Path[0].Start.X - u.Path[0].Start.X
			moved := shift(u.Path, dx)
			if !samePath(moved, o.Path) {
				t.Errorf("bold %v: %s: the oblique is not the upright glyph moved sideways", r.Bold, n)
			}
			if dx != 0 {
				slid++
			}
		}
		if slid == 0 {
			t.Errorf("bold %v: no sign is moved by the slant", r.Bold)
		}
	}
}

// TestContourDirection checks the direction of the contours of every glyph
// of the regular and the bold: an outer contour runs counter-clockwise, a
// counter clockwise, as CFF asks.
func TestContourDirection(t *testing.T) {
	if testing.Short() {
		t.Skip("the monospace is built in the full tier")
	}
	for _, gs := range [][]Glyph{trialGlyphs(), boldGlyphs()} {
		for _, g := range gs {
			if d := wrongDirection(g.Path); d >= 0 {
				t.Errorf("%s: contour %d runs the wrong way", g.Name, d)
			}
		}
	}
}

// wrongDirection returns the first contour of path whose direction does
// not agree with its depth inside the others, or -1.
func wrongDirection(path outline.Path) int {
	polys := make([][]outline.Point, len(path))
	for i, c := range path {
		polys[i] = c.Flatten()
	}
	for i, c := range path {
		a := c.SignedArea()
		if math.Abs(a) < 1 || len(polys[i]) < 2 {
			continue
		}
		p, q := polys[i][0], polys[i][1]
		probe := outline.Point{X: (p.X + q.X) / 2, Y: (p.Y + q.Y) / 2}
		depth := 0
		for j := range path {
			if j != i && insidePolygon(probe, polys[j]) {
				depth++
			}
		}
		if (depth%2 == 0) != (a > 0) {
			return i
		}
	}
	return -1
}

// insidePolygon says whether q lies inside the polygon pts (even-odd).
func insidePolygon(q outline.Point, pts []outline.Point) bool {
	in := false
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		if (a.Y > q.Y) != (b.Y > q.Y) && q.X < a.X+(q.Y-a.Y)*(b.X-a.X)/(b.Y-a.Y) {
			in = !in
		}
	}
	return in
}

// TestObliqueExtremes checks that the slant leaves a node at every extreme
// of the curves of the glyphs of the regular: no curve reaches further left,
// right, up or down than the nearer of its nodes by more than ExtremeSlack.
// ExtremeSlack is how far the curve of a rounded outline may pass the
// node at its extreme: the grid, as the rounding of the nodes and handles
// leaves it.
const ExtremeSlack = 1.0

func TestObliqueExtremes(t *testing.T) {
	r := Default()
	r.Oblique = true
	b := Params(r)
	for _, g := range trial(t) {
		if isBox(g.Name) {
			continue
		}
		path := oblique(g, b, r)
		for _, c := range path {
			p0 := c.Start
			for _, s := range c.Segs {
				if s.IsCurve {
					q := [4]pt{p0, s.P1, s.P2, s.P3}
					for _, tt := range outline.CubicExtrema(q[0].X, q[1].X, q[2].X, q[3].X) {
						at := cubicAt(q, tt)
						if d := math.Min(math.Abs(at.X-p0.X), math.Abs(at.X-s.P3.X)); d > ExtremeSlack {
							t.Errorf("%s: an extreme at (%.0f, %.0f) lies %.1f beyond its nodes in x", g.Name, at.X, at.Y, d)
						}
					}
					for _, tt := range outline.CubicExtrema(q[0].Y, q[1].Y, q[2].Y, q[3].Y) {
						at := cubicAt(q, tt)
						if d := math.Min(math.Abs(at.Y-p0.Y), math.Abs(at.Y-s.P3.Y)); d > ExtremeSlack {
							t.Errorf("%s: an extreme at (%.0f, %.0f) lies %.1f beyond its nodes in y", g.Name, at.X, at.Y, d)
						}
					}
				}
				p0 = s.P3
			}
		}
	}
}

// TestCircledSignsRound checks that the circled operators, small and big,
// and the circle are round in the four fonts of the monospace and centred
// on the axis.
func TestCircledSignsRound(t *testing.T) {
	if testing.Short() {
		t.Skip("the signs are built in the full tier")
	}
	names := []string{"uni2295", "uni2297", "uni2A01", "uni2A02", "uni25CB"}
	only := map[string]bool{}
	for _, n := range names {
		only[n] = true
	}
	for _, r := range []Rules{Default(), BoldDefault()} {
		for _, oblique := range []bool{false, true} {
			r.Oblique = oblique
			got := map[string]bool{}
			for _, g := range GlyphsOf(r, only) {
				got[g.Name] = true
				x0, y0, x1, y1 := g.Path.BBox()
				w, h := x1-x0, y1-y0
				if math.Abs(w-h) > 1 {
					t.Errorf("bold %v, oblique %v: %s is %.0f wide and %.0f high", r.Bold, oblique, g.Name, w, h)
				}
				if c, axis := (y0+y1)/2, g.Params.Punct.MathAxis; math.Abs(c-axis) > 1 {
					t.Errorf("bold %v, oblique %v: %s is centred at %.0f, the axis at %.0f", r.Bold, oblique, g.Name, c, axis)
				}
			}
			for _, n := range names {
				if !got[n] {
					t.Errorf("bold %v, oblique %v: %s is missing", r.Bold, oblique, n)
				}
			}
		}
	}
}

// TestProductsHaveTheCounterOfH checks that ∏ and ∐ leave between their
// stems at least the white between the stems of H, in both weights.
func TestProductsHaveTheCounterOfH(t *testing.T) {
	if testing.Short() {
		t.Skip("the signs are built in the full tier")
	}
	only := map[string]bool{"H": true, "uni220F": true, "uni2210": true}
	for _, r := range []Rules{Default(), BoldDefault()} {
		by := map[string]Glyph{}
		for _, g := range GlyphsOf(r, only) {
			by[g.Name] = g
		}
		counter := func(g Glyph, y float64) float64 {
			xs := g.Path.CrossingsX(y)
			if len(xs) != 4 {
				t.Fatalf("bold %v: %s is crossed %d times at %.0f", r.Bold, g.Name, len(xs), y)
			}
			return xs[2] - xs[1]
		}
		h := by["H"]
		want := counter(h, 0.75*h.Params.CapHeight)
		for _, n := range []string{"uni220F", "uni2210"} {
			g := by[n]
			if got := counter(g, g.Params.Punct.MathAxis); got < want-1 {
				t.Errorf("bold %v: the counter of %s is %.0f, that of H %.0f", r.Bold, n, got, want)
			}
		}
	}
}

// samePath says whether the paths have the same points.
func samePath(a, b outline.Path) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Start != b[i].Start || len(a[i].Segs) != len(b[i].Segs) {
			return false
		}
		for j := range a[i].Segs {
			if a[i].Segs[j] != b[i].Segs[j] {
				return false
			}
		}
	}
	return true
}
