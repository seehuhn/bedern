// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"
	"testing"
)

// TestTCommaUnderTheCurl asks that the comma of ț stands under the middle of
// the bottom of the curl of t, within the middle half of the span of the ink
// where the curl reaches the baseline, and clear of the axis of the stem.
func TestTCommaUnderTheCurl(t *testing.T) {
	t.Parallel()
	for _, np := range derivedParams() {
		t.Run(np.name, func(t *testing.T) {
			t.Parallel()
			raw, _ := cachedOutline(np, "t")
			lo, hi := inkSpan(raw, 0, 0)
			stemLo, stemHi := stemAt(raw, 0.4*np.params.XHeight)
			path := cachedRounded(np, "uni021B").Path
			x0, _, x1, _ := path[len(path)-1:].BBox()
			cx := (x0 + x1) / 2
			mid := (lo + hi) / 2
			if math.Abs(cx-mid) >= (hi-lo)/4 {
				t.Errorf("the comma is centred at %v; the bottom of the curl spans %v to %v", cx, lo, hi)
			}
			if math.Abs(cx-(stemLo+stemHi)/2) < (stemHi-stemLo)/2 {
				t.Errorf("the comma at %v hangs under the stem %v to %v", cx, stemLo, stemHi)
			}
		})
	}
}
