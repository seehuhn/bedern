// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"reflect"
	"slices"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// TestBoxes checks that every box drawing and block glyph stays in the cell
// and the line height, has no self-intersections, and that the lines reach
// the edges of the cell so that neighbours join.
func TestBoxes(t *testing.T) {
	for _, r := range []Rules{Default(), BoldDefault()} {
		b := Params(r)
		geom := newBoxGeom(b, r)
		for c := rune(0x2500); c <= 0x259F; c++ {
			g := boxGlyph(c, b, r)
			if len(g.Path) == 0 {
				t.Errorf("%U: empty", c)
				continue
			}
			// The diagonal quadrants and the checker touch at corners by design.
			if p := g.Path.SelfIntersections(); len(p) > 0 && c != 0x259A && c != 0x259E && c != 0x2592 {
				t.Errorf("%U: self-intersections %v", c, p)
			}
			x0, y0, x1, y1 := g.Path.BBox()
			if x0 < 0 || x1 > r.Advance || y0 < geom.nlo || y1 > geom.nhi {
				t.Errorf("%U: ink %v %v %v %v outside the cell", c, x0, y0, x1, y1)
			}
		}
		// Plain lines run from edge to edge.
		for c, want := range map[rune][4]float64{
			0x2500: {0, geom.cy - geom.light/2, r.Advance, geom.cy + geom.light/2},
			0x2503: {geom.cx - geom.heavy/2, geom.nlo, geom.cx + geom.heavy/2, geom.nhi},
			0x2588: {0, geom.nlo, r.Advance, geom.nhi},
		} {
			x0, y0, x1, y1 := boxGlyph(c, b, r).Path.BBox()
			if got := [4]float64{x0, y0, x1, y1}; got != want {
				t.Errorf("%U: bbox %v, want %v", c, got, want)
			}
		}
		// The arcs reach the two edges of the cell at which they join.
		for c, edge := range map[rune][4]bool{ // left, bottom, right, top
			0x256D: {false, true, true, false},
			0x256E: {true, true, false, false},
			0x256F: {true, false, false, true},
			0x2570: {false, false, true, true},
		} {
			x0, y0, x1, y1 := boxGlyph(c, b, r).Path.BBox()
			got := [4]bool{x0 == 0, y0 == geom.nlo, x1 == r.Advance, y1 == geom.nhi}
			if got != edge {
				t.Errorf("%U: bbox %v %v %v %v reaches the edges %v, want %v", c, x0, y0, x1, y1, got, edge)
			}
		}
	}
}

// TestBoxesUpright checks that the oblique slants the letters but not the
// boxes, and that the boxes are candidates of the monospace.
func TestBoxesUpright(t *testing.T) {
	r := Default()
	r.Oblique = true
	b := Params(r)
	var gs []Glyph
	for c := rune(0x2500); c <= 0x259F; c++ {
		gs = append(gs, place(boxName(c), b, r))
	}
	gs = append(gs, place("period", b, r), place("slash", b, r))
	want := make([]outline.Path, len(gs))
	for i, g := range gs {
		want[i] = append(outline.Path{}, g.Path...)
	}
	slant(gs, b, r)
	for i, g := range gs {
		same := reflect.DeepEqual(g.Path, want[i])
		if isBox(g.Name) && !same {
			t.Errorf("%s: slanted", g.Name)
		}
		if g.Name == "slash" && same {
			t.Errorf("%s: not slanted", g.Name)
		}
	}
	if !slices.Contains(candidates(), "uni2502") {
		t.Error("uni2502 is not a candidate of the monospace")
	}
}
