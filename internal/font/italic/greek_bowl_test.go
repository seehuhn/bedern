// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/stroke"
)

// TestThetaIsAnOval asks that each edge of the bowl of θ, the outer and the
// inner, bends most at its top and at its bottom only: going round it, the
// curvature has two local maxima, one in the top fifth of the bowl and one in
// the bottom fifth, and falls from each to the sides.
func TestThetaIsAnOval(t *testing.T) {
	if testing.Short() {
		t.Skip("the Greek is tested in the full tier")
	}
	g := greek(t, "theta")
	bowl := g.Result.Strokes[0]
	for _, e := range []struct {
		name  string
		chain stroke.Chain
	}{{"outer", bowl.Right}, {"inner", bowl.Left}} {
		var ks []float64
		var ys []float64
		for _, pc := range e.chain {
			for i := 0; i < 40; i++ {
				u := float64(i) / 40
				ks = append(ks, pc.C.Curvature(u))
				ys = append(ys, pc.C.At(u).Y)
			}
		}
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, y := range ys {
			lo, hi = math.Min(lo, y), math.Max(hi, y)
		}
		n := len(ks)
		var maxima []float64
		for i := range ks {
			a, b, c := ks[(i+n-1)%n], ks[i], ks[(i+1)%n]
			if b > a && b >= c {
				maxima = append(maxima, ys[i])
			}
		}
		if len(maxima) != 2 {
			t.Errorf("the %s edge of θ has %d local maxima of the curvature at the heights %.0f, want 2", e.name, len(maxima), maxima)
			continue
		}
		for _, y := range maxima {
			if f := (y - lo) / (hi - lo); f > 0.2 && f < 0.8 {
				t.Errorf("the %s edge of θ bends most at %.0f, %.0f%% of its height, want the top or the bottom fifth", e.name, y, 100*f)
			}
		}
	}
}
