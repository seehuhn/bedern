// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package assembly

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// TestTCommaUnderTheCurl asks that the comma of ț stands under the middle of
// the bottom of the curl of t, within the middle half of the span of the ink
// where the curl reaches the baseline, and clear of the axis of the stem.
func TestTCommaUnderTheCurl(t *testing.T) {
	for name, set := range map[string]struct {
		gs []glyphs.Glyph
		p  Params
	}{"italic": {fullTable(t), Default()}, "bold italic": {fullBoldTable(t), Bold()}} {
		var tt, tc, mark glyphs.Glyph
		for _, g := range set.gs {
			switch g.Name {
			case "uni0326":
				mark = g
			case "t":
				tt = g
			case "uni021B":
				tc = g
			}
		}
		lo, hi := inkSpan(tt.Path, 0, 0)
		const y = 200.0
		stemLo, stemHi := leftStroke(tt.Path, y)
		axis := (stemLo+stemHi)/2 - set.p.Slant()*y
		x0, _, x1, _ := tc.Path[len(tc.Path)-1:].BBox()
		// The anchor of the comma is its frame, which the ink does not
		// centre: the comma slants.
		mx0, _, mx1, _ := mark.Path.BBox()
		cx := (x0+x1)/2 - ((mx0+mx1)/2 - mark.Anchors[0].X)
		if math.Abs(cx-(lo+hi)/2) >= (hi-lo)/4 {
			t.Errorf("%s: the comma is centred at %v; the bottom of the curl spans %v to %v", name, cx, lo, hi)
		}
		if math.Abs(cx-axis) < (stemHi-stemLo)/2 {
			t.Errorf("%s: the comma at %v hangs under the stem, whose axis is at %v", name, cx, axis)
		}
	}
}

// TestTCedillaHangsFromTheCurl asks that the cedilla of ţ leaves the curl of
// t within the span of its bottom, and does not stand higher above the lowest
// ink of the curl than the cedilla of ç stands above that of c.
func TestTCedillaHangsFromTheCurl(t *testing.T) {
	for name, gs := range map[string][]glyphs.Glyph{"italic": fullTable(t), "bold italic": fullBoldTable(t)} {
		by := map[string]glyphs.Glyph{}
		for _, g := range gs {
			by[g.Name] = g
		}
		tt, tc, mark, cc, c := by["t"], by["uni0163"], by["uni0327"], by["ccedilla"], by["c"]
		if len(tc.Marks) == 0 || len(mark.Anchors) == 0 || len(cc.Marks) == 0 {
			t.Fatalf("%s: no cedilla marks", name)
		}
		lo, hi := inkSpan(tt.Path, 0, 0)
		mx0, _, mx1, _ := mark.Path.BBox()
		x0, _, x1, rise := tc.Marks.BBox()
		cx := (x0+x1)/2 - ((mx0+mx1)/2 - mark.Anchors[0].X)
		if math.Abs(cx-(lo+hi)/2) >= (hi-lo)/2 {
			t.Errorf("%s: the cedilla is attached at %v; the bottom of the curl spans %v to %v", name, cx, lo, hi)
		}
		_, ty := lowestPoint(tt.Path)
		_, cy := lowestPoint(c.Path)
		_, _, _, crise := cc.Marks.BBox()
		if rise-ty > crise-cy+1 {
			t.Errorf("%s: the cedilla of ţ rises %v above the curl, that of ç %v", name, rise-ty, crise-cy)
		}
	}
}
