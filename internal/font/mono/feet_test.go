// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// TestFeet checks the serifs which the monospace draws by rules of its own:
// the foot of r reaches equally far on both sides of its stem; the head
// serif of l is as long as that of i; the dot of i stands to the left of the
// middle of its stem; and the capitals of capHeads have a serif at the top
// left which is longer than their foot on the left by CapHead.
func TestFeet(t *testing.T) {
	// span returns the outermost ink of g at the height y, and stem that at
	// the height of the middle of its stem.
	span := func(g Glyph, y float64) (float64, float64) {
		t.Helper()
		xs := g.Path.CrossingsX(y)
		if len(xs) < 2 {
			t.Fatalf("%s: no ink at the height %.0f", g.Name, y)
		}
		return xs[0], xs[len(xs)-1]
	}
	get := func(name string) Glyph {
		t.Helper()
		g := glyphNamed(t, name)
		if g.Err != nil {
			t.Fatalf("%s: %v", name, g.Err)
		}
		return g
	}

	rg := get("r")
	sl, _ := span(rg, rg.Params.XHeight*0.3)
	sr := sl + rg.Params.Stem
	fl, fr := span(rg, 5)
	if left, right := sl-fl, fr-sr; math.Abs(left-right) > 2 {
		t.Errorf("the foot of r reaches %.0f to the left and %.0f to the right of its stem", left, right)
	}

	i, l := get("i"), get("l")
	il, _ := span(i, i.Params.XHeight/2)
	ih, _ := span(i, i.Params.XHeight-i.Params.HeadSerifDrop-5)
	ll, _ := span(l, l.Params.XHeight/2)
	lh, _ := span(l, l.Params.Ascender-l.Params.HeadSerifDrop-5)
	if a, c := il-ih, ll-lh; math.Abs(a-c) > 1 {
		t.Errorf("the head serif of i is %.0f long and that of l %.0f", a, c)
	}
	// The dot is the contour which lies above the x-height.
	for _, c := range i.Path {
		x0, y0, x1, _ := outline.Path{c}.BBox()
		if y0 < i.Params.XHeight {
			continue
		}
		if dot, stem := (x0+x1)/2, il+i.Params.Stem/2; dot >= stem-2 {
			t.Errorf("the dot of i is centred at %.0f, want left of the middle of the stem at %.0f", dot, stem)
		}
	}

	for name := range capHeads {
		g := get(name)
		p := g.Params
		stem, _ := span(g, p.CapHeight*0.25)
		head, _ := span(g, p.CapHeight-5)
		foot, _ := span(g, 5)
		if h, f := stem-head, stem-foot; math.Abs(h-CapHead*f) > 2 {
			t.Errorf("%s: the serif at the top left is %.0f long and the foot %.0f, want the factor %.1f", name, h, f, CapHead)
		}
	}

	// A composed letter keeps its marks over the base with the longer serif.
	e, ea := get("E"), get("Eacute")
	if len(ea.Marks) == 0 {
		t.Fatalf("Eacute has no marks")
	}
	raw, _, err := draw("Eacute", e.Params)
	if err != nil {
		t.Fatal(err)
	}
	rawStem := raw.CrossingsX(e.Params.CapHeight * 0.25)[0]
	rx0, _, rx1, _ := raw[len(raw)-1:].BBox()
	eStem, _ := span(e, e.Params.CapHeight*0.25)
	mx0, _, mx1, _ := ea.Marks.BBox()
	if want, got := (rx0+rx1)/2-rawStem, (mx0+mx1)/2-eStem; math.Abs(want-got) > 1.5 {
		t.Errorf("the acute of Eacute is centred %.1f right of the stem, want %.1f as the letter is drawn", got, want)
	}
}
