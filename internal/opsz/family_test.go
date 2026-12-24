// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"math"
	"reflect"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
)

// At the sizes of the masters the parameters and glyphs are those of the
// master, and between them the glyphs have the names of the master at 10 pt,
// anchors between those of the masters, and marks where the master at 10 pt
// has them.
func TestAt(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the masters")
	}
	f := NewFamily(design.Regular(), RegularRules())
	for k, size := range []float64{SizeSmall, SizeDefault, SizeLarge} {
		p, gs := f.At(size)
		if !reflect.DeepEqual(p, f.Params[k]) || !reflect.DeepEqual(gs, f.Masters[k]) {
			t.Errorf("at %g pt the font is not the master", size)
		}
	}

	_, gs := f.At(7)
	if len(gs) != len(f.Masters[1]) {
		t.Fatalf("%d glyphs at 7 pt, %d at 10 pt", len(gs), len(f.Masters[1]))
	}
	anchors, marks := 0, 0
	for i, g := range gs {
		g10, g5 := f.Masters[1][i], f.Masters[0][i]
		if g.Name != g10.Name {
			t.Fatalf("glyph %d is %s at 7 pt and %s at 10 pt", i, g.Name, g10.Name)
		}
		if g10.Marks != nil {
			marks++
			if g.Marks == nil {
				t.Errorf("%s has no marks at 7 pt", g.Name)
			}
		}
		if len(g.Anchors) != len(g10.Anchors) {
			t.Errorf("%s has %d anchors at 7 pt and %d at 10 pt", g.Name, len(g.Anchors), len(g10.Anchors))
			continue
		}
		if len(g5.Anchors) != len(g10.Anchors) {
			continue
		}
		for j, a := range g.Anchors {
			anchors++
			a5, a10 := g5.Anchors[j], g10.Anchors[j]
			if a.Class != a10.Class {
				t.Errorf("%s: anchor %d is %s, want %s", g.Name, j, a.Class, a10.Class)
			}
			if !between(a.X, a5.X, a10.X) || !between(a.Y, a5.Y, a10.Y) {
				t.Errorf("%s: anchor (%g, %g) at 7 pt is not between (%g, %g) and (%g, %g)",
					g.Name, a.X, a.Y, a5.X, a5.Y, a10.X, a10.Y)
			}
		}
	}
	if anchors == 0 || marks == 0 {
		t.Errorf("the test saw %d anchors and %d marks", anchors, marks)
	}
}

// between says whether x lies between a and b, which are in either order.
func between(x, a, b float64) bool {
	return x >= math.Min(a, b) && x <= math.Max(a, b)
}
