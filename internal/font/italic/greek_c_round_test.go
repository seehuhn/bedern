// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "testing"

// TestKappaApartFromVarkappa checks that ϰ is not drawn as κ: two thirds
// up the x-height ϰ shows its left stroke, its diagonal and its right
// stroke apart, where κ shows at most two pieces of ink, its stem and its
// arm or leg.  Near the x-height ϰ reaches as far right as its exit does.
func TestKappaApartFromVarkappa(t *testing.T) {
	if testing.Short() {
		t.Skip("the Greek is tested in the full tier")
	}
	p := Default()
	y := 2 * p.XHeight / 3
	if n := len(runs(greek(t, "kappaVar").Path, y)); n != 3 {
		t.Errorf("ϰ has %d pieces of ink at two thirds of the x-height, want 3", n)
	}
	if n := len(runs(greek(t, "kappa").Path, y)); n > 2 {
		t.Errorf("κ has %d pieces of ink at two thirds of the x-height, want at most 2", n)
	}
	g := greek(t, "kappaVar")
	_, low := greekInk(g, 40)
	_, high := greekInk(g, 0.9*p.XHeight)
	if high < low {
		t.Errorf("ϰ reaches %.0f at 0.9 of the x-height and %.0f at 40: its right stroke does not come from the top", high, low)
	}
}
