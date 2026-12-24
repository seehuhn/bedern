// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
)

// The parts of the figures which are measured from the ink left follow its
// width at every master: the base of 2 ends as far from the ink right as at
// 10 pt (also in the old-style 2), the flag of 5 and the foot of 7 keep
// their share of the ink, and so do the stem of 4 and the foot of the
// diagonal of 2.  The test needs no outlines.
func TestFigureLengthsFollowInk(t *testing.T) {
	for _, font := range []struct {
		name  string
		base  design.Params
		rules Rules
	}{{"regular", design.Regular(), RegularRules()}, {"bold", design.Bold(), BoldRules()}} {
		share := func(f design.Figures) [6]float64 {
			reach := (f.Height-f.FourBarLow)*math.Tan(f.FourAngle*math.Pi/180) + f.FourTopFlat
			return [6]float64{
				f.Ink[2] - f.TwoBase,
				f.Old.TwoInk - f.Old.TwoBase,
				f.Ink[5] - f.FiveStrokeLeft - f.FiveFlag,
				f.SevenFootX / f.Ink[7],
				reach / f.Ink[4],
				f.TwoDiagFoot / f.Ink[2],
			}
		}
		want := share(font.base.Figures)
		for _, m := range Masters(font.base, font.rules) {
			got := share(m.Params.Figures)
			for i, name := range []string{
				"the white right of the base of 2", "the white right of the base of the old-style 2",
				"the white right of the flag of 5", "the place of the foot of 7",
				"the place of the stem of 4", "the place of the foot of the diagonal of 2",
			} {
				tol := 2.0
				if i >= 3 {
					tol = 0.01
				}
				if math.Abs(got[i]-want[i]) > tol {
					t.Errorf("%s at %g pt: %s is %g, at 10 pt it is %g", font.name, m.Size, name, got[i], want[i])
				}
			}
		}
	}
}
