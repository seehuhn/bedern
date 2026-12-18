// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"testing"
	"time"
	"unicode"

	"seehuhn.de/go/bedern/internal/outline"
	"seehuhn.de/go/sfnt/glyph"
	"seehuhn.de/go/sfnt/opentype/gtab"
)

// TestDashLengths checks the order of the lengths of the hyphen and the
// dashes, that they stand centred in the cell on the axis of + = < >, and
// that the em dash and the horizontal bar fill the cell.
func TestDashLengths(t *testing.T) {
	for _, r := range []Rules{Default(), BoldDefault()} {
		b := Params(r)
		ink := func(name string) float64 {
			g := drawings[name](b, r)
			x0, y0, x1, y1 := g.Path.BBox()
			if x0+x1 != r.Advance {
				t.Errorf("%s: ink %v to %v is not centred in the cell", name, x0, x1)
			}
			if math.Abs((y0+y1)/2-BoxAxis) > 1 {
				t.Errorf("%s: centre at %v, not on the axis %v", name, (y0+y1)/2, BoxAxis)
			}
			return x1 - x0
		}
		order := []string{"hyphen", "endash", "figuredash", "twelveudash", "threequartersemdash", "emdash"}
		for i := 1; i < len(order); i++ {
			if a, b := ink(order[i-1]), ink(order[i]); a >= b {
				t.Errorf("bold %v: %s is %v long, %s %v", r.Bold, order[i-1], a, order[i], b)
			}
		}
		for _, name := range []string{"uni2010", "uni2011"} {
			if ink(name) != ink("hyphen") {
				t.Errorf("%s differs from the hyphen", name)
			}
		}
		for _, name := range []string{"emdash", "uni2015"} {
			if got := ink(name); got != r.Advance {
				t.Errorf("%s is %v long, the cell is %v", name, got, r.Advance)
			}
		}
		// In -> and <- the shaft meets the point of the head on the axis.
		for _, name := range []string{"hyphen", "uni2010"} {
			_, y0, _, y1 := drawings[name](b, r).Path.BBox()
			if math.Abs((y0+y1)/2-BoxAxis) > 1 {
				t.Errorf("%s stands at %v, the axis is %v", name, (y0+y1)/2, BoxAxis)
			}
		}
	}
}

// TestMinusIsPlus checks that the minus is as wide as the bar of +.
func TestMinusIsPlus(t *testing.T) {
	plus, minus := glyphNamed(t, "plus"), glyphNamed(t, "minus")
	px0, _, px1, _ := plus.Path.BBox()
	mx0, _, mx1, _ := minus.Path.BBox()
	if px0 != mx0 || px1 != mx1 {
		t.Errorf("the bar of + is %v to %v, the minus %v to %v", px0, px1, mx0, mx1)
	}
}

// TestLowLine checks that the combining low line has the height and the
// thickness of the underscore and fills the cell before it.
func TestLowLine(t *testing.T) {
	for _, r := range []Rules{Default(), BoldDefault()} {
		b := Params(r)
		u := place("underscore", b, r)
		_, uy0, _, uy1 := u.Path.BBox()
		g := drawings["uni0332"](b, r)
		x0, y0, x1, y1 := g.Path.BBox()
		if g.Advance != 0 || x0 != -r.Advance || x1 != 0 || y0 != uy0 || y1 != uy1 {
			t.Errorf("bold %v: low line %v %v %v %v with advance %v, underscore %v to %v of %v",
				r.Bold, x0, y0, x1, y1, g.Advance, uy0, uy1, r.Advance)
		}
	}
}

// TestObliqueRule checks the rule of the slant: mathematics stands, text
// leans.
func TestObliqueRule(t *testing.T) {
	for _, c := range "!?¿¡‽⸘()[]{}|‖*/\\@&abcXYZ019" {
		if uprightSign(c) {
			t.Errorf("%c stands, it is text", c)
		}
	}
	for _, c := range "+<=>±×÷¬⌈⌉⌊⌋⟨⟩⟦⟧⦃⦄⁅⁆∈∉∀∑→⇒ℝℕℤℚℂℍℙ𝔸𝟙" {
		if !uprightSign(c) {
			t.Errorf("%c leans, it is mathematics", c)
		}
	}
}

// TestPercentRings checks that the zeros of the percent sign are rings
// whose counter is at least as wide as the thinnest stroke.
func TestPercentRings(t *testing.T) {
	for _, gs := range [][]Glyph{trial(t), boldGlyphs()} {
		for _, g := range gs {
			if g.Name != "percent" {
				continue
			}
			least := g.Params.ThinLower
			rings := 0
			for _, c := range g.Path {
				if c.SignedArea() > 0 {
					continue
				}
				// A counter, which stands inside an outer contour.
				x0, _, x1, _ := outline.Path{c}.BBox()
				rings++
				if x1-x0 < least-1 {
					t.Errorf("a counter of the percent sign is %v wide, the thinnest stroke %v", x1-x0, least)
				}
			}
			if rings != 2 {
				t.Errorf("the percent sign has %d counters, want 2", rings)
			}
		}
	}
}

// TestBulletOperator checks that ∙ lies between the middle dot and the
// bullet in size.
func TestBulletOperator(t *testing.T) {
	size := func(name string) float64 { return inkWidth(glyphNamed(t, name).Path) }
	dot, op, bullet := size("uni22C5"), size("uni2219"), size("bullet")
	if !(dot < op && op < bullet) {
		t.Errorf("the middle dot is %v, ∙ %v, the bullet %v wide", dot, op, bullet)
	}
}

// TestMarksOnEverything checks the combining marks in the GPOS table: every
// letter and figure with an outline has a top and a bottom anchor, the top
// anchor lies over the ink, and a mark sets on a mark above or below it
// (mkmk).
func TestMarksOnEverything(t *testing.T) {
	gs := trial(t)
	r := Default()
	f, err := Font(r, gs, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var base *gtab.Gpos4_1
	var marks *gtab.Gpos6_1
	for _, l := range f.Gpos.LookupList {
		for _, st := range l.Subtables {
			switch s := st.(type) {
			case *gtab.Gpos4_1:
				base = s
			case *gtab.Gpos6_1:
				marks = s
			}
		}
	}
	if base == nil || marks == nil {
		t.Fatalf("the GPOS table has no mark (%v) or no mkmk (%v) lookup", base != nil, marks != nil)
	}
	b := Params(r)
	for i, g := range gs {
		if g.Advance == 0 || len(g.Path) == 0 || !(unicode.IsLetter(g.Rune) || unicode.IsDigit(g.Rune)) {
			continue
		}
		// The anchors of a to z, A to Z are those of the regular's code.
		own := !anchoredLetter(g.Name) || g.Base != ""
		idx, ok := base.BaseCov[glyph.ID(i)]
		if !ok {
			t.Errorf("%s (%U) takes no marks", g.Name, g.Rune)
			continue
		}
		row := base.BaseArray[idx]
		x0, _, x1, y1 := g.Path.BBox()
		top, bottom := row[0], row[1]
		if top == nil || bottom == nil {
			t.Errorf("%s: no top or bottom anchor", g.Name)
			continue
		}
		if own && (float64(top.X) < x0 || float64(top.X) > x1 || float64(top.Y)+b.Acc.Gap < y1) {
			t.Errorf("%s: top anchor %v, %v, not over the ink %v to %v, %v", g.Name, top.X, top.Y, x0, x1, y1)
		}
		if float64(top.Y) < b.XHeight {
			t.Errorf("%s: top anchor %v under the x-height", g.Name, top.Y)
		}
	}
	// The marks above and below take a second mark.
	for i, g := range gs {
		switch g.Name {
		case "uni0302", "uni0302.case", "acutecomb", "tildecomb", "uni0308", "dotbelowcomb", "uni0326":
			if _, ok := marks.Mark2Cov[glyph.ID(i)]; !ok {
				t.Errorf("%s takes no second mark", g.Name)
			}
			if _, ok := marks.Mark1Cov[glyph.ID(i)]; !ok {
				t.Errorf("%s does not set on a mark", g.Name)
			}
		}
	}
}
