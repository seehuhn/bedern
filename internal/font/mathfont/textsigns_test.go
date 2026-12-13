// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// TestTextSigns asks that the signs which the text fonts share with the maths
// fonts are one drawing: the same advance and the same ink, within a unit.
func TestTextSigns(t *testing.T) {
	t.Parallel()
	same := map[string]string{
		"arrowleft": "uni2190", "arrowright": "uni2192", "arrowup": "uni2191", "arrowdown": "uni2193",
		"asteriskmath": "uni2217",
	}
	for _, np := range []struct {
		name string
		p    design.Params
	}{{"regular", design.Regular()}, {"bold", design.Bold()}} {
		for text, maths := range same {
			var d *derivation
			for i := range derivations {
				if derivations[i].name == maths {
					d = &derivations[i]
				}
			}
			for i := range newSigns {
				if newSigns[i].name == maths {
					d = &newSigns[i]
				}
			}
			if d == nil {
				t.Fatalf("%s: no derivation", maths)
			}
			mp, madv := d.draw(newRoman(np.p))
			tp, tadv, _ := glyphs.Outline(text, np.p)
			mx0, my0, mx1, my1 := mp.BBox()
			tx0, ty0, tx1, ty1 := tp.BBox()
			for i, pair := range [][2]float64{{madv, tadv}, {mx0, tx0}, {my0, ty0}, {mx1, tx1}, {my1, ty1}} {
				if math.Abs(pair[0]-pair[1]) > 1.5 {
					t.Errorf("%s %s: %s differs from %s (value %d): maths %.0f, text %.0f", np.name, text, text, maths, i, pair[0], pair[1])
				}
			}
		}
	}
}
