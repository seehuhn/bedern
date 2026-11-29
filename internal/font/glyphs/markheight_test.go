// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// TestDotsStandAtTheDotOfI checks that the lowest ink of the dots of ä and ż,
// of the spacing diaeresis and dot above and of the combining forms lies
// within 2 units of the lowest ink of the dot of i, in the regular, its
// variants and the bold, and that the middle of the capital forms of the dots
// lies no more than 10 units below and 25 units above the middle of the
// capital acute.
func TestDotsStandAtTheDotOfI(t *testing.T) {
	t.Parallel()
	sets := []namedParams{boldParams()}
	for _, v := range design.Variants() {
		sets = append(sets, namedParams{name: v.Name, params: v.Params})
	}
	for _, np := range sets {
		p := np.params
		i, _, _ := Outline("i", p)
		_, want, _, _ := outline.Path{i.Round()[len(i)-1]}.BBox()
		low := func(path outline.Path) float64 {
			y := math.Inf(1)
			for _, c := range path {
				if _, y0, _, _ := (outline.Path{c}).BBox(); y0 > p.XHeight {
					y = math.Min(y, y0)
				}
			}
			return y
		}
		got := map[string]float64{
			"adieresis":  low(composites["adieresis"].roundedFromScratch(p)),
			"zdotaccent": low(composites["zdotaccent"].roundedFromScratch(p)),
		}
		for _, k := range []markKind{markDieresis, markDot} {
			sp, _ := spacingAccent(p, k)
			got[markNames[k]] = low(sp.Round())
			got[markNames[k]+" combining"] = low(combiningMark(p, k).Round())
		}
		for name, y := range got {
			if math.Abs(y-want) > 2 {
				t.Errorf("%s: the dots of %s stand on %.0f, the dot of i on %.0f", np.name, name, y, want)
			}
		}
		_, a0, _, a1 := markOutline(p, markAcute, formCap).BBox()
		for _, k := range []markKind{markDieresis, markDot} {
			_, y0, _, y1 := markOutline(p, k, formCap).BBox()
			if d := (y0+y1)/2 - (a0+a1)/2; d < -10 || d > 25 {
				t.Errorf("%s: %s on the capitals: the middle of the ink is %.0f from that of the acute",
					np.name, markNames[k], d)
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

// TestTildeStandsAtTheMiddleOfTheAcute checks that the middle of the ink of the
// lowercase tilde lies within 12 units of the middle of the ink of the
// lowercase acute, in the regular, its variants and the bold.
func TestTildeStandsAtTheMiddleOfTheAcute(t *testing.T) {
	t.Parallel()
	sets := []namedParams{boldParams()}
	for _, v := range design.Variants() {
		sets = append(sets, namedParams{name: v.Name, params: v.Params})
	}
	for _, np := range sets {
		_, a0, _, a1 := markOutline(np.params, markAcute, formLower).BBox()
		_, y0, _, y1 := markOutline(np.params, markTilde, formLower).BBox()
		if d := (y0+y1)/2 - (a0+a1)/2; math.Abs(d) > 12 {
			t.Errorf("%s: the middle of the tilde is %.0f from that of the acute", np.name, d)
		}
	}
}
