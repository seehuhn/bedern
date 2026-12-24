// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/kern"
	"seehuhn.de/go/bedern/internal/outline"
)

// The masters stand at the coordinates -1, 0 and +1, the sizes between them
// lie linearly between on each side, and a coordinate is a multiple of
// 1/16384.
func TestAxisCoordinates(t *testing.T) {
	a := Axis{Min: 5, Default: 10, Max: 17}
	for _, tc := range []struct{ size, want float64 }{
		{5, -1}, {10, 0}, {17, 1}, {7.5, -0.5}, {13.5, 0.5}, {4, -1}, {20, 1},
		{7, -0.6}, {8, -0.4}, {12, 2.0 / 7},
	} {
		got := a.Coordinate(tc.size)
		if math.Abs(got-tc.want) > 0.5/16384 {
			t.Errorf("%g pt has the coordinate %g, want %g", tc.size, got, tc.want)
		}
		if f := got * 16384; f != math.Round(f) {
			t.Errorf("the coordinate %g of %g pt is not a multiple of 1/16384", got, tc.size)
		}
	}
	a.Map = [][2]float64{{-1, -1}, {-0.5, -0.25}, {0, 0}, {1, 1}}
	if got := a.Coordinate(7.5); got != -0.25 {
		t.Errorf("with a map 7.5 pt has the coordinate %g, want -0.25", got)
	}
	if got := a.Coordinate(6.25); math.Abs(got+0.625) > 1e-4 {
		t.Errorf("with a map 6.25 pt has the coordinate %g, want -0.625", got)
	}
}

// A value is that of a master at its coordinate, lies linearly between the
// master at 10 pt and the master of its side elsewhere, takes nothing from
// the master of the other side, and is rounded to a whole unit with halves
// up.
func TestValue(t *testing.T) {
	v := [3]float64{620, 540, 500}
	for _, tc := range []struct{ t, want float64 }{
		{-1, 620}, {0, 540}, {1, 500}, {-0.5, 580}, {0.5, 520}, {-0.6, 588}, {0.25, 530},
	} {
		if got := Value(v, tc.t); got != tc.want {
			t.Errorf("at %g the value is %g, want %g", tc.t, got, tc.want)
		}
	}
	if got := Value([3]float64{1, 0, 0}, -0.5); got != 1 {
		t.Errorf("0.5 is rounded to %g, want 1", got)
	}
	if got := Value([3]float64{-5, 0, 0}, -0.5); got != -2 {
		t.Errorf("-2.5 is rounded to %g, want -2", got)
	}
}

func box(x0, y0, x1, y1, bulge float64) outline.Path {
	var p outline.Path
	p.MoveTo(x0, y0)
	p.LineTo(x1, y0)
	p.LineTo(x1, y1)
	p.CurveTo(x1-30, y1+bulge, x0+30, y1+bulge, x0, y1)
	return p
}

// The outline between the masters is the master at its coordinate, moves
// each point linearly on each side, and is refused for masters which are
// not compatible.
func TestOutline(t *testing.T) {
	ms := [3]outline.Path{box(40, 0, 640, 448, 30), box(30, 0, 530, 448, 20), box(26, 0, 490, 440, 15)}
	for k, at := range []float64{-1, 0, 1} {
		got, err := Outline(ms, at)
		if err != nil {
			t.Fatal(err)
		}
		if d := Compare(got, ms[k]); d != nil {
			t.Fatalf("at %g: %v", at, d)
		}
		for j, s := range got[0].Segs {
			if s != ms[k][0].Segs[j] {
				t.Errorf("at %g segment %d is %v, want that of the master, %v", at, j, s, ms[k][0].Segs[j])
			}
		}
	}
	got, err := Outline(ms, -0.5)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Start != (outline.Point{X: 35, Y: 0}) || got[0].Segs[1].P3 != (outline.Point{X: 585, Y: 448}) {
		t.Errorf("half way to the master at 5 pt the outline starts at %v and has the corner %v, want (35, 0) and (585, 448)",
			got[0].Start, got[0].Segs[1].P3)
	}
	if s := got[0].Segs[2]; s.P1 != (outline.Point{X: 555, Y: 473}) {
		t.Errorf("half way to the master at 5 pt the handle is %v, want (555, 473)", s.P1)
	}
	got, _ = Outline(ms, 0.5)
	if got[0].Segs[1].P3 != (outline.Point{X: 510, Y: 444}) {
		t.Errorf("half way to the master at 17 pt the corner is %v, want (510, 444)", got[0].Segs[1].P3)
	}

	var tri outline.Path
	tri.MoveTo(0, 0)
	tri.LineTo(500, 0)
	tri.LineTo(250, 400)
	if _, err := Outline([3]outline.Path{ms[0], ms[1], tri}, 0.5); err == nil {
		t.Error("masters with other segments are interpolated")
	}
}

// The font at 10 pt is the regular font, the fonts at 5 and 17 pt are the
// masters, and between them every advance and every kern lies between those
// of the masters of its side.
func TestFamilyInstances(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the three masters and their kerning")
	}
	reg := design.Regular()
	f := auditFonts()["regular"]
	set := glyphs.Set(reg)
	index := map[string]int{}
	for i, g := range f.Instance(10) {
		index[g.Name] = i
		if g.Master != -1 || g.Advance != set[i].Advance || Compare(g.Path, set[i].Path) != nil {
			t.Errorf("%s at 10 pt is not the glyph of the regular font", g.Name)
		}
	}
	for k, size := range []float64{5, 10, 17} {
		if k == 1 {
			continue
		}
		for i, g := range f.Instance(size) {
			if g.Master != -1 {
				continue
			}
			m := f.Masters[k][i]
			if g.Advance != m.Advance {
				t.Errorf("%s at %g pt has the advance %g, the master has %g", g.Name, size, g.Advance, m.Advance)
			}
			for ci, c := range g.Path {
				for j, s := range c.Segs {
					if s.P3 != m.Path[ci].Segs[j].P3 {
						t.Errorf("%s at %g pt is not the glyph of the master", g.Name, size)
						break
					}
				}
			}
		}
	}
	for _, size := range []float64{7, 8, 12} {
		k := 0
		if size > 10 {
			k = 2
		}
		n := 0
		for i, g := range f.Instance(size) {
			if g.Master != -1 {
				continue
			}
			n++
			lo, hi := f.Masters[k][i].Advance, f.Masters[1][i].Advance
			if lo > hi {
				lo, hi = hi, lo
			}
			if g.Advance < lo || g.Advance > hi {
				t.Errorf("%s at %g pt has the advance %g, outside %g to %g of the masters", g.Name, size, g.Advance, lo, hi)
			}
		}
		if n < len(set)*3/4 {
			t.Errorf("at %g pt %d of %d glyphs are interpolated, want three quarters", size, n, len(set))
		}
	}
	table := kern.Compute(reg, set)
	for _, pair := range [][2]string{{"T", "o"}, {"A", "V"}, {"r", "period"}, {"n", "n"}} {
		a, b := index[pair[0]], index[pair[1]]
		if got, want := f.Kern(10, a, b), float64(table.Kern(a, b)); got != want {
			t.Errorf("%s %s has the kern %g at 10 pt, the regular font has %g", pair[0], pair[1], got, want)
		}
		k5, k10 := f.Kern(5, a, b), f.Kern(10, a, b)
		if got := f.Kern(7.5, a, b); got < math.Min(k5, k10) || got > math.Max(k5, k10) {
			t.Errorf("%s %s has the kern %g at 7.5 pt, outside %g to %g", pair[0], pair[1], got, k5, k10)
		}
	}
}
