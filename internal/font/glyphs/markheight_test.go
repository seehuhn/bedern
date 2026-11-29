// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
)

// TestDotsStandAtTheMiddleOfTheAcute checks that the middle of the ink
// of the diaeresis and the dot above lies no more than 10 units
// below and 25 units above the middle of the ink of the acute of the same
// form, in the regular, its variants and the bold.
func TestDotsStandAtTheMiddleOfTheAcute(t *testing.T) {
	t.Parallel()
	sets := []namedParams{boldParams()}
	for _, v := range design.Variants() {
		sets = append(sets, namedParams{name: v.Name, params: v.Params})
	}
	for _, np := range sets {
		for _, f := range []markForm{formLower, formCap, formNarrow} {
			_, a0, _, a1 := markOutline(np.params, markAcute, f).BBox()
			for _, k := range []markKind{markDieresis, markDot} {
				_, y0, _, y1 := markOutline(np.params, k, f).BBox()
				if d := (y0+y1)/2 - (a0+a1)/2; d < -10 || d > 25 {
					t.Errorf("%s: %s in the form %s: the middle of the ink is %.0f from that of the acute",
						np.name, markNames[k], formNames[f], d)
				}
			}
		}
	}
}

// TestCommaBelowLStandsUnderTheLetter checks that the comma below of Ļ stands
// under the middle of the ink of L and not under its stem.
func TestCommaBelowLStandsUnderTheLetter(t *testing.T) {
	t.Parallel()
	for _, np := range []namedParams{{name: "regular", params: design.Regular()}, boldParams()} {
		base, _, _ := Outline("L", np.params)
		x0, _, x1, _ := base.BBox()
		dx, _, _ := composites["Lcommaaccent"].place(np.params, base)
		if mid := (x0 + x1) / 2; math.Abs(dx-mid) > 0.05*(x1-x0) {
			t.Errorf("%s: the comma below L stands at %.0f, the middle of the ink of L is %.0f", np.name, dx, mid)
		}
	}
}
