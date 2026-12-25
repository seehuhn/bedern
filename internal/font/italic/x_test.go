// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"
	"testing"
)

// TestXCrossing asks that the two strokes of x cross in one run of ink at
// half the x-height.
func TestXCrossing(t *testing.T) {
	p := Default()
	g := glyph(t, "x")
	y := p.XHeight/2 + 0.5
	if len(runs(g.Path, y)) != 1 {
		t.Fatalf("x: the strokes do not cross in one run at %v", y)
	}
}

// TestXContrast asks that the stroke from the upper left to the lower right
// is the thick one: at 0.86 and 0.14 of the x-height, where the arcs have
// parted, the run of the thick arc next to the meeting is at least 1.4 times
// as wide as the run of the thin one.
func TestXContrast(t *testing.T) {
	p := Default()
	g := glyph(t, "x")
	for _, cs := range []struct {
		y          float64
		upperThick bool
	}{{0.86 * p.XHeight, true}, {0.14 * p.XHeight, false}} {
		// The two arcs are the runs on either side of the gap nearest to the
		// vertical of the meeting.
		xm := p.XWidth / 2
		rs := runs(g.Path, cs.y)
		best := -1
		for i := 0; i+1 < len(rs); i++ {
			d := math.Abs((rs[i][1]+rs[i+1][0])/2 - xm)
			if best < 0 || d < math.Abs((rs[best][1]+rs[best+1][0])/2-xm) {
				best = i
			}
		}
		if best < 0 {
			t.Fatalf("x: the arcs have not parted at %.0f", cs.y)
		}
		left, right := rs[best], rs[best+1]
		thick, thin := left, right
		if !cs.upperThick {
			thick, thin = right, left
		}
		if a, b := thick[1]-thick[0], thin[1]-thin[0]; a < 1.4*b {
			t.Errorf("x: at %.0f the thick arc is %.1f and the thin %.1f wide", cs.y, a, b)
		}
	}
}

// TestXWidth asks that the ink of x is at most 1.1 x-heights wide, at most
// 1.2 times as wide as that of y and at least as wide as that of v.
func TestXWidth(t *testing.T) {
	p := Default()
	width := func(name string) float64 {
		x0, _, x1, _ := bbox(glyph(t, name).Path)
		return x1 - x0
	}
	w, wv, wy := width("x"), width("v"), width("y")
	if w > 1.1*p.XHeight {
		t.Errorf("x: the ink is %.0f wide, want at most %.0f (1.1 x-heights)", w, 1.1*p.XHeight)
	}
	if w > 1.2*wy || w < wv {
		t.Errorf("x: the ink is %.0f wide, want from %.0f (v) to %.0f (1.2 y)", w, wv, 1.2*wy)
	}
}

// TestXWithinTheXHeight asks that the ink of x in the italic and the bold
// italic reaches at most 3 units further up or down than that of n.
func TestXWithinTheXHeight(t *testing.T) {
	for _, c := range []struct {
		name string
		p    Params
	}{{"italic", Default()}, {"bold italic", Bold(BoldDefault())}} {
		var lo, hi [2]float64
		for i, name := range []string{"x", "n"} {
			g, err := Build(c.p, name)
			if err != nil {
				t.Fatal(err)
			}
			_, lo[i], _, hi[i] = bbox(g.Path)
		}
		if lo[0] < lo[1]-3 || hi[0] > hi[1]+3 {
			t.Errorf("%s: the ink of x runs from %.0f to %.0f, that of n from %.0f to %.0f",
				c.name, lo[0], hi[0], lo[1], hi[1])
		}
	}
}

// TestXSymmetric asks that the ink of x in the italic and the bold italic
// is the same after a half turn about the middle of its bounding box, at
// every tenth of the x-height, to within 2 units.
func TestXSymmetric(t *testing.T) {
	for _, c := range []struct {
		name string
		p    Params
	}{{"italic", Default()}, {"bold italic", Bold(BoldDefault())}} {
		g, err := Build(c.p, "x")
		if err != nil {
			t.Fatal(err)
		}
		x0, y0, x1, y1 := bbox(g.Path)
		cx, cy := (x0+x1)/2, (y0+y1)/2
		for i := 1; i < 10; i++ {
			y := cy + (float64(i)/10-0.5)*c.p.XHeight
			a, b := runs(g.Path, y), runs(g.Path, 2*cy-y)
			if len(a) != len(b) {
				t.Errorf("%s: %d runs at %.0f, %d at %.0f", c.name, len(a), y, len(b), 2*cy-y)
				continue
			}
			for k, r := range a {
				q := b[len(b)-1-k]
				if math.Abs(r[0]-(2*cx-q[1])) > 2 || math.Abs(r[1]-(2*cx-q[0])) > 2 {
					t.Errorf("%s: the run %.0f to %.0f at %.0f turns into %.0f to %.0f", c.name, r[0], r[1], y, 2*cx-q[1], 2*cx-q[0])
				}
			}
		}
	}
}
