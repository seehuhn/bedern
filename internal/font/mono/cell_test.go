// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"sort"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/outline"
)

// nameOf returns the glyph name of an ASCII character.
func nameOf(ch rune) string {
	if ch < ' ' || int(ch-' ') >= len(ASCII) {
		return ""
	}
	return ASCII[ch-' ']
}

// raster samples the ink of a path on a grid of the given step, from y0 to
// y1 and from 0 to the advance, by the even-odd rule on horizontal scan lines.
func raster(path outline.Path, adv, y0, y1, step float64) []bool {
	var out []bool
	for y := y0 + step/2; y < y1; y += step {
		xs := path.CrossingsX(y)
		for x := step / 2; x < adv; x += step {
			n := 0
			for _, c := range xs {
				if c < x {
					n++
				}
			}
			out = append(out, n%2 == 1)
		}
	}
	return out
}

// distinctness returns the area in which exactly one of the two glyphs has
// ink over the area in which either has, both in their cells.
func distinctness(a, b Glyph, step float64) float64 {
	ra := raster(a.Path, a.Advance, -300, 900, step)
	rb := raster(b.Path, b.Advance, -300, 900, step)
	diff, union := 0, 0
	for i := range ra {
		if ra[i] || rb[i] {
			union++
			if ra[i] != rb[i] {
				diff++
			}
		}
	}
	if union == 0 {
		return 0
	}
	return float64(diff) / float64(union)
}

// TestUnmistakablePairs checks the pairs of the unmistakable set by the
// share of their ink which differs, in their cells, on a fine grid and on a
// coarse one of 25 units, which is about one pixel of 8 pt type at 300 dpi.
// The limits are the minimum of the twenty monospaced faces measured
// (the measured share of ink which differs), and for 1, l and I the median less
// a margin of a few hundredths.
func TestUnmistakablePairs(t *testing.T) {
	cases := []struct {
		a, b       string
		fine, crse float64
	}{
		{"zero", "O", 0.20, 0.20},
		{"zero", "o", 0.54, 0},
		{"one", "l", 0.55, 0.55},
		{"one", "I", 0.42, 0.42},
		{"l", "I", 0.42, 0.42},
		{"l", "bar", 0.40, 0.385},
		{"one", "bar", 0.48, 0.50},
		{"I", "bar", 0.45, 0.45},
		{"quotesingle", "grave", 0.50, 0},
		{"quotesingle", "quotedbl", 0.90, 0},
		{"hyphen", "underscore", 0.99, 0},
		{"comma", "period", 0.36, 0},
		{"parenleft", "bracketleft", 0.50, 0},
		{"bracketleft", "braceleft", 0.30, 0},
		{"parenleft", "braceleft", 0.52, 0},
	}
	for _, c := range cases {
		a, b := glyphNamed(t, c.a), glyphNamed(t, c.b)
		if d := distinctness(a, b, 3); d < c.fine {
			t.Errorf("%s and %s differ in %.3f of their ink, want at least %.3f", c.a, c.b, d, c.fine)
		}
		if c.crse == 0 {
			continue
		}
		// The coarse grid at four phases.
		sum := 0.0
		for _, ph := range []float64{0, 6.25, 12.5, 18.75} {
			sa, sb := a, b
			sa.Path, sb.Path = shiftXY(a.Path, ph), shiftXY(b.Path, ph)
			sum += distinctness(sa, sb, 25)
		}
		if d := sum / 4; d < c.crse {
			t.Errorf("%s and %s differ in %.3f of their ink on the coarse grid, want at least %.3f", c.a, c.b, d, c.crse)
		}
	}
}

func shiftXY(path outline.Path, dy float64) outline.Path {
	out := make(outline.Path, len(path))
	for i, c := range path {
		d := outline.Contour{Start: outline.Point{X: c.Start.X + dy, Y: c.Start.Y + dy}}
		for _, s := range c.Segs {
			s.P1.X, s.P1.Y = s.P1.X+dy, s.P1.Y+dy
			s.P2.X, s.P2.Y = s.P2.X+dy, s.P2.Y+dy
			s.P3.X, s.P3.Y = s.P3.X+dy, s.P3.Y+dy
			d.Segs = append(d.Segs, s)
		}
		out[i] = d
	}
	return out
}

// profile returns, for heights from -300 to 900 in steps of 4 units, the
// leftmost and the rightmost ink of the path, NaN where it has none.
func profile(path outline.Path) (ys, lo, hi []float64) {
	for y := -300.0; y <= 900; y += 4 {
		xs := path.CrossingsX(y)
		ys = append(ys, y)
		if len(xs) < 2 {
			lo, hi = append(lo, math.NaN()), append(hi, math.NaN())
			continue
		}
		lo, hi = append(lo, xs[0]), append(hi, xs[len(xs)-1])
	}
	return ys, lo, hi
}

// MinClearance is the least distance between the ink of two neighbouring
// cells.
const MinClearance = 40

// TestNeighboursKeepApart checks every pair of glyphs set side by side: no
// ink of the one comes closer than MinClearance to the ink of the other, the
// pairs of the glyphs which fill their cell (wide), the combining marks, which
// stand over the cell before them, and the box drawings, which join their
// neighbours, excepted.
func TestNeighboursKeepApart(t *testing.T) {
	gs := trial(t)
	type prof struct{ lo, hi []float64 }
	ps := map[string]prof{}
	var ys []float64
	for _, g := range gs {
		if len(g.Path) == 0 || g.Name == ".notdef" || zeroWidth(g.Name) || isBox(g.Name) {
			continue
		}
		y, lo, hi := profile(g.Path)
		ys = y
		ps[g.Name] = prof{lo, hi}
	}
	adv := Default().Advance
	reach := int(MinClearance / 4)
	worst, wa, wb := math.Inf(1), "", ""
	for a, pa := range ps {
		for b, pb := range ps {
			if wide[a] || wide[b] {
				continue
			}
			d := math.Inf(1)
			for i := range ys {
				if math.IsNaN(pa.hi[i]) {
					continue
				}
				for j := max(0, i-reach); j <= min(len(ys)-1, i+reach); j++ {
					if math.IsNaN(pb.lo[j]) {
						continue
					}
					dx := adv + pb.lo[j] - pa.hi[i]
					dy := ys[j] - ys[i]
					d = math.Min(d, math.Hypot(math.Max(dx, 0), dy))
				}
			}
			if d < MinClearance {
				t.Errorf("%s followed by %s: the ink comes within %.0f units, want at least %d", a, b, d, MinClearance)
			}
			if d < worst {
				worst, wa, wb = d, a, b
			}
		}
	}
	t.Logf("the closest pair is %s %s at %.0f units", wa, wb, worst)
}

// codeBlock and proseBlock are the blocks of the colour measurement:
// a block of code and one of prose.
var codeBlock = strings.Join([]string{
	`func (s *Stack) Push(v int) error {`,
	`    if len(s.items) >= cap(s.items) {`,
	`        return fmt.Errorf("stack full: %d", len(s.items))`,
	`    }`,
	`    s.items = append(s.items, v) // amortised O(1)`,
	`    return nil`,
	`}`,
	`\newcommand{\norm}[1]{\left\lVert #1 \right\rVert_{2}}`,
	`\begin{align*} f(x) &= \sum_{k=0}^{n} a_k x^k \\ &\le C|x|^{n}, \quad x \neq 0 \end{align*}`,
	`% TODO: check x[i] != y[j] && ~p == 0x1F ?`,
}, "")

const proseBlock = "Typography is the craft of arranging type so that written language is " +
	"legible, readable and pleasant to look at. A good text face " +
	"disappears into the reading: the eye sees words, and the letters do " +
	"their work without asking for attention. In a program listing the " +
	"demands differ, because every character must be told apart from its " +
	"neighbours: a zero from a capital O, a one from a lower case l, and " +
	"a quote from a backtick. The quick brown fox jumps over the lazy " +
	"dog, and five boxing wizards jump quickly."

// area returns the ink area of a path whose contours do not overlap.
func area(path outline.Path) float64 {
	a := 0.0
	for _, c := range path {
		a += c.SignedArea()
	}
	return math.Abs(a)
}

// colour returns the ink of the text over its advance times 1.2 em, for the
// outline and the advance of each character which get gives.
func colour(text string, get func(name string) (outline.Path, float64)) float64 {
	ink, adv := 0.0, 0.0
	for _, ch := range text {
		path, a := get(nameOf(ch))
		ink += area(path)
		adv += a
	}
	return ink / (adv * 1200)
}

// TestColourAndContrast checks that a block of code in the monospace has
// 0.80 to 0.90 of the colour of prose in the regular, and that the contrast,
// the stem of n over the thin of o on its centre line, lies between 1.25 and
// 1.45.
func TestColourAndContrast(t *testing.T) {
	gs := trial(t)
	by := map[string]Glyph{}
	for _, g := range gs {
		by[g.Name] = g
	}
	mono := colour(codeBlock, func(name string) (outline.Path, float64) {
		g := by[name]
		return g.Path, g.Advance
	})
	reg := design.Regular()
	prose := colour(proseBlock, func(name string) (outline.Path, float64) {
		path, adv, _ := glyphs.Outline(name, reg)
		return path, adv
	})
	if c := mono / prose; c < 0.80 || c > 0.90 {
		t.Errorf("the code is %.3f of the colour of the prose of the regular, want 0.80 to 0.90", c)
	} else {
		t.Logf("the code is %.3f of the colour of the prose of the regular", c)
	}

	n, o := by["n"], by["o"]
	xs := n.Path.CrossingsX(0.35 * n.Params.XHeight)
	if len(xs) < 2 {
		t.Fatal("no stem of n")
	}
	stem := xs[1] - xs[0]
	x0, _, x1, _ := o.Path.BBox()
	ys := o.Path.CrossingsY((x0 + x1) / 2)
	if len(ys) != 4 {
		t.Fatalf("the centre line of o crosses %d edges", len(ys))
	}
	thin := (ys[1] - ys[0] + ys[3] - ys[2]) / 2
	if c := stem / thin; c < 1.25 || c > 1.45 {
		t.Errorf("the contrast is %.2f (stem %.0f, thin %.1f), want 1.25 to 1.45", c, stem, thin)
	}
}

// fragile names the glyphs whose constructions work in a narrower range of
// the parameters than the others or which are drawn here; the routine tier
// builds the first three, the full tier all.
var fragile = []string{"six", "W", "zero", "a", "question", "t", "nine", "N", "M", "ampersand", "l"}

// TestFragileGlyphsBuild builds the glyphs of fragile with the rules of the
// monospace and checks that they build, pass the structural checks and fit the
// cell.  It is the test of the monospace in the routine tier.
func TestFragileGlyphsBuild(t *testing.T) {
	r := Default()
	b := Params(r)
	names := fragile
	if testing.Short() {
		names = fragile[:3]
	}
	for _, name := range names {
		g := place(name, b, r)
		if g.Err != nil || g.Placeholder {
			t.Errorf("%s: %v", name, g.Err)
			continue
		}
		x0, _, x1, _ := g.Path.BBox()
		if x0 < r.MinSide-1 || g.Advance-x1 < r.MinSide-1 {
			t.Errorf("%s: ink from %.0f to %.0f in a cell of %.0f", name, x0, x1, g.Advance)
		}
	}
}

// TestBoldColour checks that the bold monospace has BoldColour of the colour
// of Bedern Bold, within BoldColourSlack: the colour of a block of prose set
// in each.
func TestBoldColour(t *testing.T) {
	if testing.Short() {
		t.Skip("the monospace is built in the full tier")
	}
	only := map[string]bool{}
	for _, ch := range proseBlock {
		only[nameOf(ch)] = true
	}
	r := BoldDefault()
	by := map[string]Glyph{}
	for _, g := range GlyphsOf(r, only) {
		by[g.Name] = g
	}
	mono := colour(proseBlock, func(name string) (outline.Path, float64) {
		g := by[name]
		return g.Path, g.Advance
	})
	base := r.base()
	bold := colour(proseBlock, func(name string) (outline.Path, float64) {
		path, adv, _ := glyphs.Outline(name, base)
		return path, adv
	})
	if c := mono / bold; math.Abs(c-BoldColour) > BoldColourSlack {
		t.Errorf("the bold monospace has %.3f of the colour of Bedern Bold, want %.2f to %.2f", c, BoldColour-BoldColourSlack, BoldColour+BoldColourSlack)
	} else {
		t.Logf("the bold monospace has %.3f of the colour of Bedern Bold", c)
	}
}

// TestBoldStemsEven checks that the lowercase letters of the bold have the
// stems of the rules: none takes a lighter step (placeWith) but m, whose
// three stems the cell cannot hold at that weight.
func TestBoldStemsEven(t *testing.T) {
	if testing.Short() {
		t.Skip("the monospace is built in the full tier")
	}
	only := map[string]bool{}
	for c := 'a'; c <= 'z'; c++ {
		only[string(c)] = true
	}
	n := 0
	for _, g := range GlyphsOf(BoldDefault(), only) {
		if !only[g.Name] {
			continue
		}
		n++
		if g.Name != "m" && g.Step > 0 {
			t.Errorf("%s takes the lighter step %d: %v", g.Name, g.Step, g.StepErr)
		}
	}
	if n != len(only) {
		t.Errorf("%d of %d lowercase letters built", n, len(only))
	}
}

// BoldColour is the colour of the bold monospace over that of Bedern Bold,
// which its stems give it, and BoldColourSlack how much
// lighter or darker it may be.
const (
	BoldColour      = 0.90
	BoldColourSlack = 0.03
)

// TestUpsilonStemAndArms checks the Υ of the regular and the bold of the
// monospace and of the maths font: its stem keeps the width of the stems of
// the capitals from above the foot serifs up to the fork, where a level line
// first crosses two runs of ink, and its arms are nowhere thinner than the
// thin of O.  The thickness of an arm is measured at points of its middle,
// found from the middle of a level run of ink by taking in turn the middle of
// the upright and of the level run through the point, as the shortest chord
// of the ink through the point.
func TestUpsilonStemAndArms(t *testing.T) {
	type upsilon struct {
		what string
		path outline.Path
		p    design.Params
	}
	var cases []upsilon
	for _, r := range []struct {
		what string
		r    Rules
	}{{"monospace regular", Default()}, {"monospace bold", BoldDefault()}} {
		var psi float64
		for _, g := range GlyphsOf(r.r, map[string]bool{"uni03A5": true, "uni03A8": true}) {
			if g.Name != "uni03A5" && g.Name != "uni03A8" {
				continue
			}
			if g.Err != nil {
				t.Fatalf("%s: %s: %v", r.what, g.Name, g.Err)
			}
			if g.Name == "uni03A8" {
				psi = inkWidth(g.Path)
				continue
			}
			cases = append(cases, upsilon{r.what, g.Path, g.Params})
		}
		if w := inkWidth(cases[len(cases)-1].path); math.Abs(w-psi) > 2 {
			t.Errorf("%s: Υ is %.0f wide, Ψ %.0f", r.what, w, psi)
		}
	}
	for _, m := range []struct {
		what string
		p    design.Params
	}{{"maths regular", design.Regular()}, {"maths bold", design.Bold()}} {
		g, err := mathfont.NewUpright(m.p, nil).Glyph(0x03A5)
		if err != nil {
			t.Fatalf("%s: %v", m.what, err)
		}
		cases = append(cases, upsilon{m.what, g.Path, m.p})
	}
	if len(cases) != 4 {
		t.Fatalf("%d drawings of Υ, want 4", len(cases))
	}
	for _, u := range cases {
		c := u.p.Caps
		cap := u.p.CapHeight
		x0, _, x1, _ := u.path.BBox()
		cx := (x0 + x1) / 2
		fork := cap
		for y := 0.25 * cap; y < cap; y++ {
			xs := u.path.CrossingsX(y)
			if len(xs) != 2 {
				fork = y
				break
			}
			if w := xs[1] - xs[0]; w < c.Stem-1 {
				t.Errorf("%s: the stem is %.0f wide at %.2f of the cap height, want %.0f", u.what, w, y/cap, c.Stem)
				fork = -1
				break
			}
		}
		if fork < 0 {
			continue
		}
		if fork == cap {
			t.Errorf("%s: no fork", u.what)
			continue
		}
		var edges [][2]outline.Point
		for _, ct := range u.path {
			pts := ct.Flatten()
			for i, a := range pts {
				edges = append(edges, [2]outline.Point{a, pts[(i+1)%len(pts)]})
			}
		}
		// span returns how far the run of ink through q in the direction d
		// reaches backwards (lo, at most 0) and forwards (hi), or ok false
		// if q is not in the ink.
		span := func(q, d outline.Point) (lo, hi float64, ok bool) {
			var ss []float64
			for _, e := range edges {
				a, b := e[0], e[1]
				den := d.X*(b.Y-a.Y) - d.Y*(b.X-a.X)
				if den == 0 {
					continue
				}
				r := (d.X*(q.Y-a.Y) - d.Y*(q.X-a.X)) / den
				if r < 0 || r >= 1 {
					continue
				}
				ss = append(ss, ((a.X-q.X)*(b.Y-a.Y)-(a.Y-q.Y)*(b.X-a.X))/den)
			}
			sort.Float64s(ss)
			for i := 0; i+1 < len(ss); i += 2 {
				if ss[i] <= 0 && 0 <= ss[i+1] {
					return ss[i], ss[i+1], true
				}
			}
			return 0, 0, false
		}
		// middle returns the middle of the run of ink through q in the
		// direction d.
		middle := func(q, d outline.Point) outline.Point {
			lo, hi, _ := span(q, d)
			m := (lo + hi) / 2
			return outline.Point{X: q.X + m*d.X, Y: q.Y + m*d.Y}
		}
		thinnest, at := math.Inf(1), outline.Point{}
		// The left arm, short of its blunt end.
		left := x0 + c.Stem
		for y := fork + 2; y < cap; y += 2 {
			xs := u.path.CrossingsX(y)
			for i := 0; i+1 < len(xs); i += 2 {
				q := outline.Point{X: (xs[i] + xs[i+1]) / 2, Y: y}
				for range 3 {
					q = middle(middle(q, outline.Point{Y: 1}), outline.Point{X: 1})
				}
				if q.X < left || q.X > cx-2 || q.Y < fork {
					continue
				}
				for a := 0; a < 180; a += 2 {
					th := float64(a) * math.Pi / 180
					lo, hi, ok := span(q, outline.Point{X: math.Cos(th), Y: math.Sin(th)})
					if ok && hi-lo < thinnest {
						thinnest, at = hi-lo, q
					}
				}
			}
		}
		if thinnest < c.RoundThin-1 {
			t.Errorf("%s: an arm is %.0f thick at (%.0f, %.0f), want at least %.0f", u.what, thinnest, at.X, at.Y, c.RoundThin)
		}
	}
}
