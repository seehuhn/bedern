// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"
	"slices"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"

	"seehuhn.de/go/bedern/internal/font/italic/assembly"
	"seehuhn.de/go/bedern/internal/font/italic/upper"
)

// greekForms returns the italic Greek capitals by code point, or skips the
// test in the routine tier.
func greekForms(t *testing.T) map[rune]italicForm {
	t.Helper()
	if testing.Short() {
		t.Skip("the maths italic is built in the full tier")
	}
	fs, err := greekItalicForms()
	if err != nil {
		t.Fatal(err)
	}
	out := map[rune]italicForm{}
	for _, f := range fs {
		out[f.Rune] = f
	}
	return out
}

// allForms returns the forms of the maths italic and the italic Greek
// capitals.
func allForms(t *testing.T) []italicForm {
	t.Helper()
	fs := forms(t)
	gs, err := greekItalicForms()
	if err != nil {
		t.Fatal(err)
	}
	return append(slices.Clone(fs), gs...)
}

// italicOf returns the italic form of the upright Greek capital of the
// derivation.
func italicOf(gs map[rune]italicForm, d derivation) italicForm {
	return gs[greekItalicRune(d.r)]
}

// TestGreekItalicCodePoints asks for a glyph with ink at every code point
// from U+1D6E2 to U+1D6FA, the thirteen capitals of the shapes of Latin
// capitals with the outline, the advance and the metrics of the maths
// italic capital, and the theta symbol with those of Θ.
func TestGreekItalicCodePoints(t *testing.T) {
	gs := greekForms(t)
	for r := rune(0x1D6E2); r <= 0x1D6FA; r++ {
		g, ok := gs[r]
		if !ok || len(g.Path) == 0 {
			t.Errorf("no glyph with ink for %U", r)
		}
	}
	same := func(what string, a, b italicForm) {
		if a.Advance != b.Advance || a.Italic != b.Italic || a.Attach != b.Attach || len(a.Path) != len(b.Path) {
			t.Errorf("%s: advance %.0f, italics correction %.0f, attachment %.0f, want %.0f, %.0f, %.0f",
				what, a.Advance, a.Italic, a.Attach, b.Advance, b.Italic, b.Attach)
			return
		}
		x0, y0, x1, y1 := a.Path.BBox()
		u0, v0, u1, v1 := b.Path.BBox()
		if x0 != u0 || y0 != v0 || x1 != u1 || y1 != v1 {
			t.Errorf("%s: the ink differs from its model", what)
		}
	}
	latin := textForms(forms(t))
	for _, d := range greekCapitals[11:] {
		same(glyphName(greekItalicRune(d.r)), italicOf(gs, d), latin[d.like])
	}
	same("the theta symbol", gs[0x1D6F3], gs[0x1D6E9])
}

// TestGreekItalicIsClean applies the italic profile of the smoothness check
// to the eleven italic Greek capitals drawn new; a finding is allowed only
// where intendedItalicCapFinding gives it a reason.
func TestGreekItalicIsClean(t *testing.T) {
	gs := greekForms(t)
	latin := textForms(forms(t))
	p := design.Regular()
	for _, d := range greekCapitals[:11] {
		g := italicOf(gs, d)
		like := upper.ProfileFindings(d.like, latin[d.like].Path)
		for _, f := range upper.ProfileFindings(g.Name, g.Path) {
			if intendedItalicCapFinding(d.name, like, p, f) == "" {
				t.Errorf("%s: %s at %.0f,%.0f: %s", g.Name, f.Kind, f.X, f.Y, f.Detail)
			}
		}
	}
}

// TestGreekItalicHeights asks the ink of every italic Greek capital to reach
// from the bottom to the top of its upright form within a unit, as the ink
// of the italic Latin capitals reaches that of the roman.
func TestGreekItalicHeights(t *testing.T) {
	gs := greekForms(t)
	up := byName(GreekCapitals(design.Regular()))
	for _, d := range greekCapitals[:11] {
		_, y0, _, y1 := italicOf(gs, d).Path.BBox()
		_, v0, _, v1 := up[d.name].Path.Round().BBox()
		if math.Abs(y0-v0) > 1 || math.Abs(y1-v1) > 1 {
			t.Errorf("%s: the ink reaches from %.0f to %.0f, the upright form from %.0f to %.0f", d.name, y0, y1, v0, v1)
		}
	}
}

// stemEdge returns the left edge of the run i of the ink at the height y,
// and NaN where there is no such run.
func stemEdge(path outline.Path, y float64, i int) float64 {
	runs := runAt(path, y)
	if i >= len(runs) {
		return math.NaN()
	}
	return runs[i][0]
}

// TestGreekItalicSlant asks the stems of Γ, Π, Φ and Ψ to lean by the slant
// of the italic, as the stem of the italic H does, within 0.005, and to be
// as wide horizontally as the stem of the italic H within a unit, which the
// lattice of the slant may take.
func TestGreekItalicSlant(t *testing.T) {
	gs := greekForms(t)
	latin := textForms(forms(t))
	k := assembly.Default().Slant()
	h := latin["H"].Path
	hRuns := runAt(h, 300)
	stem := hRuns[0][1] - hRuns[0][0]
	cases := []struct {
		what   string
		path   outline.Path
		y0, y1 float64
		i0, i1 int // the run of the stem at y0 and at y1
	}{
		{"H", h, 150, 450, 0, 0},
		{"Γ", gs[0x1D6E4].Path, 150, 450, 0, 0},
		{"Π left", gs[0x1D6F1].Path, 150, 450, 0, 0},
		{"Π right", gs[0x1D6F1].Path, 150, 450, 1, 1},
		{"Φ", gs[0x1D6F7].Path, 100, 300, 0, 1},
		{"Ψ", gs[0x1D6F9].Path, 150, 450, 0, 1},
	}
	for _, c := range cases {
		a, b := stemEdge(c.path, c.y0, c.i0), stemEdge(c.path, c.y1, c.i1)
		if s := (b - a) / (c.y1 - c.y0); !(math.Abs(s-k) <= 0.005) {
			t.Errorf("%s: the stem leans by %.4f, want %.4f", c.what, s, k)
		}
		runs := runAt(c.path, c.y0)
		if c.i0 >= len(runs) {
			continue
		}
		if w := runs[c.i0][1] - runs[c.i0][0]; math.Abs(w-stem) > 1+1e-6 {
			t.Errorf("%s: the stem is %.2f wide at %.0f, the stem of H %.2f", c.what, w, c.y0, stem)
		}
	}
}

// strokeWeight returns the weight at right angles of the run i of the ink at
// the height y, from its width and the lean of its edges over 15 units
// above and below, and NaN where there is no such run.
func strokeWeight(path outline.Path, y float64, i int) float64 {
	r0, r1, r2 := runAt(path, y-15), runAt(path, y), runAt(path, y+15)
	if i >= len(r0) || i >= len(r1) || i >= len(r2) {
		return math.NaN()
	}
	s := (r2[i][0] - r0[i][0] + r2[i][1] - r0[i][1]) / 60
	return (r1[i][1] - r1[i][0]) / math.Sqrt(1+s*s)
}

// TestGreekItalicDiagonals asks the thin and the thick diagonals of Δ, Λ and
// Σ to have the weights at right angles of the thin and the thick diagonal
// of the italic A within 3 per cent, and the sides of the rounds of Θ, Φ
// and Ω at half the cap height to lie between the stem of the italic H and
// the round of the italic O.
func TestGreekItalicDiagonals(t *testing.T) {
	gs := greekForms(t)
	latin := textForms(forms(t))
	a := latin["A"].Path
	thin, thick := strokeWeight(a, 300, 0), strokeWeight(a, 300, 1)
	cases := []struct {
		what string
		w    float64
		want float64
	}{
		{"Δ thin", strokeWeight(gs[0x1D6E5].Path, 300, 0), thin},
		{"Δ thick", strokeWeight(gs[0x1D6E5].Path, 300, 1), thick},
		{"Λ thin", strokeWeight(gs[0x1D6EC].Path, 300, 0), thin},
		{"Λ thick", strokeWeight(gs[0x1D6EC].Path, 300, 1), thick},
		{"Σ thin", strokeWeight(gs[0x1D6F4].Path, 200, 0), thin},
		{"Σ thick", strokeWeight(gs[0x1D6F4].Path, 500, 0), thick},
	}
	for _, c := range cases {
		if !(math.Abs(c.w/c.want-1) <= 0.03) {
			t.Errorf("%s: the weight is %.1f, that of A %.1f", c.what, c.w, c.want)
		}
	}
	cap := design.Regular().CapHeight
	h := runAt(latin["H"].Path, 300)
	o := runAt(latin["O"].Path, cap/2)
	lo, hi := h[0][1]-h[0][0], o[0][1]-o[0][0]
	for _, r := range []rune{0x1D6E9, 0x1D6F7, 0x1D6FA} {
		runs := runAt(gs[r].Path, cap/2)
		for _, run := range [][2]float64{runs[0], runs[len(runs)-1]} {
			if w := run[1] - run[0]; w < lo-1 || w > hi+1 {
				t.Errorf("%U: a side is %.1f wide at half the cap height, want %.1f to %.1f", r, w, lo, hi)
			}
		}
	}
}

// TestGreekItalicMetrics asks each of the eleven italic Greek capitals drawn
// new for a top accent attachment, and for an italics correction wherever
// its ink above half the cap height reaches beyond its advance.
func TestGreekItalicMetrics(t *testing.T) {
	gs := greekForms(t)
	cap := design.Regular().CapHeight
	for _, d := range greekCapitals[:11] {
		g := italicOf(gs, d)
		if !g.Attached {
			t.Errorf("%s: no top accent attachment", g.Name)
		}
		_, _, _, top := g.Path.BBox()
		if _, x1 := inkSpan(g.Path, cap/2, top); x1 > g.Advance && g.Italic <= 0 {
			t.Errorf("%s: the ink reaches %.0f beyond the advance and the italics correction is %.0f", g.Name, x1-g.Advance, g.Italic)
		}
	}
}

// TestGreekItalicNeighbours asks for at least bracketGap of white between
// each italic Greek capital and an opening parenthesis or bracket before it
// and a closing one after it.
func TestGreekItalicNeighbours(t *testing.T) {
	gs := greekForms(t)
	bs := brackets()
	for _, d := range greekCapitals[:11] {
		g := italicOf(gs, d)
		for _, b := range bs[0] {
			if w := inkDistance(b.Path, shifted(g.Path, b.Advance, 0)); w < bracketGap {
				t.Errorf("%s %s: %.0f units of white, want at least %d", b.Name, g.Name, w, bracketGap)
			}
		}
		for _, b := range bs[1] {
			if w := inkDistance(g.Path, shifted(b.Path, g.Advance, 0)); w < bracketGap {
				t.Errorf("%s %s: %.0f units of white, want at least %d", g.Name, b.Name, w, bracketGap)
			}
		}
	}
}
