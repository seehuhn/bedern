// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"slices"
	"testing"
)

// TestTCommaUnderTheCurl asks that the comma of ț stands under the middle of
// the bottom of the curl of t, within the middle half of the span of the ink
// where the curl reaches the baseline, and clear of the axis of the stem.
func TestTCommaUnderTheCurl(t *testing.T) {
	trial(t)
	for name, gs := range map[string][]Glyph{"regular": trialGlyphs(), "bold": boldGlyphs()} {
		var tt, tc Glyph
		for _, g := range gs {
			switch g.Name {
			case "t":
				tt = g
			case "uni021B":
				tc = g
			}
		}
		if len(tt.Path) == 0 || len(tc.Marks) == 0 {
			t.Fatalf("%s: no t or no ț with a comma", name)
		}
		xs := tt.Path.CrossingsX(0)
		slices.Sort(xs)
		if len(xs) < 2 {
			t.Fatalf("%s: the curl of t does not reach the baseline", name)
		}
		lo, hi := xs[0], xs[len(xs)-1]
		st := tt.Path.CrossingsX(0.4 * tt.Params.XHeight)
		slices.Sort(st)
		x0, _, x1, _ := tc.Marks.BBox()
		cx := (x0 + x1) / 2
		if math.Abs(cx-(lo+hi)/2) >= (hi-lo)/4 {
			t.Errorf("%s: the comma is centred at %v; the bottom of the curl spans %v to %v", name, cx, lo, hi)
		}
		if math.Abs(cx-(st[0]+st[1])/2) < (st[1]-st[0])/2 {
			t.Errorf("%s: the comma at %v hangs under the stem %v to %v", name, cx, st[0], st[1])
		}
	}
}
