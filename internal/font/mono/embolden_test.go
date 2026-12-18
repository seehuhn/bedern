// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// TestEmbolden checks that embolden moves the outlines of a square, a circle
// and an L outwards by d: the area of the square and of the L grows by d
// times the perimeter and the four corners, that of the circle to the
// circle of the larger radius; and that each stays one contour, counter-
// clockwise.
func TestEmbolden(t *testing.T) {
	const d = 10.0
	var square, ell, circle outline.Path
	square.MoveTo(0, 0)
	square.LineTo(100, 0)
	square.LineTo(100, 100)
	square.LineTo(0, 100)
	// The L: a stem 40 wide and 200 high, a foot 160 long and 40 high.
	ell.MoveTo(0, 0)
	ell.LineTo(160, 0)
	ell.LineTo(160, 40)
	ell.LineTo(40, 40)
	ell.LineTo(40, 200)
	ell.LineTo(0, 200)
	ellipse(&circle, 0, 0, 100, 100, true)
	cases := []struct {
		name string
		path outline.Path
		want float64
	}{
		{"square", square, (100 + 2*d) * (100 + 2*d)},
		// The perimeter, the five outer corners and the inner one.
		{"L", ell, 160*40 + 40*160 + d*720 + 5*d*d - d*d},
		{"circle", circle, math.Pi * (100 + d) * (100 + d)},
	}
	for _, c := range cases {
		out, err := embolden(c.path, d, design.ClearanceFloor(design.Regular()))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if len(out) != 1 {
			t.Errorf("%s: %d contours, want 1", c.name, len(out))
			continue
		}
		got := out[0].SignedArea()
		if math.Abs(got-c.want) > 0.005*c.want {
			t.Errorf("%s: area %.0f, want %.0f", c.name, got, c.want)
		}
	}
}

// TestEmboldenKeepsHeights checks that the glyphs which letterFit emboldens
// stand at the same heights in the regular and the bold, within a unit or
// two, and that the double-struck k stands on the baseline and reaches the
// top of k exactly.
func TestEmboldenKeepsHeights(t *testing.T) {
	if testing.Short() {
		t.Skip("the glyphs are built in the full tier")
	}
	only := map[string]bool{"k": true, "fraction": true, "uni22C6": true}
	for c := range extraMath {
		only[mathName(c)] = true
	}
	reg := map[string]Glyph{}
	for _, g := range GlyphsOf(Default(), only) {
		reg[g.Name] = g
	}
	bold := map[string]Glyph{}
	for _, g := range GlyphsOf(BoldDefault(), only) {
		bold[g.Name] = g
	}
	for name := range only {
		r, b := reg[name], bold[name]
		if len(r.Path) == 0 || len(b.Path) == 0 {
			t.Errorf("%s: not drawn", name)
			continue
		}
		_, r0, _, r1 := r.Path.BBox()
		_, b0, _, b1 := b.Path.BBox()
		if math.Abs(b0-r0) > 2 || math.Abs(b1-r1) > 2 {
			t.Errorf("%s: from %.0f to %.0f in the regular, from %.0f to %.0f in the bold", name, r0, r1, b0, b1)
		}
	}
	for _, gs := range []map[string]Glyph{reg, bold} {
		_, k0, _, k1 := gs["k"].Path.BBox()
		_, d0, _, d1 := gs["u1D55C"].Path.BBox()
		if d0 != k0 || d1 != k1 {
			t.Errorf("u1D55C from %.0f to %.0f, k from %.0f to %.0f", d0, d1, k0, k1)
		}
	}
}
