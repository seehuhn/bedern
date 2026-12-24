// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/outline"
)

// The interpolation between the masters is the one which a variable font
// with one axis applies.  The font holds the master at 10 pt and, for each of
// the two other masters, the differences from it (deltas, whole units) with
// a region of the axis: the region of the master at 5 pt has its peak at the
// coordinate -1 and ends at 0, that of the master at 17 pt has its peak at
// +1 and starts at 0.  At a coordinate t a value is the value at 10 pt plus
// the delta of the region in which t lies times the share |t| of the way to
// its peak, so that the two halves of the axis are interpolated linearly and
// independently.  The coordinates of the points of the outlines, the
// advances and the kerns are interpolated in the same way.

// An Axis maps design sizes to coordinates: Min, Default and Max are the
// sizes of the three masters in points, which have the coordinates -1, 0 and
// +1.
type Axis struct {
	Min, Default, Max float64
	// Map lists pairs of coordinates (from, to) in increasing order, as the
	// table avar of a font holds them: a coordinate which the sizes give
	// linearly is mapped through these pairs, linearly between them.  It
	// contains (-1, -1), (0, 0) and (1, 1); an empty Map is the identity.
	Map [][2]float64
}

// f2dot14 rounds a coordinate to a multiple of 1/16384, the precision with
// which a font program holds it.
func f2dot14(t float64) float64 { return math.Round(t*16384) / 16384 }

// Linear returns the coordinate which the size has before Map is applied:
// linear in the size on each side of the default, held to [-1, 1].
func (a Axis) Linear(size float64) float64 {
	var t float64
	switch {
	case size < a.Default:
		t = (size - a.Default) / (a.Default - a.Min)
	case size > a.Default:
		t = (size - a.Default) / (a.Max - a.Default)
	}
	return f2dot14(math.Max(-1, math.Min(1, t)))
}

// Coordinate returns the coordinate of the design size on the axis, as a
// font program computes it: Linear, then Map.
func (a Axis) Coordinate(size float64) float64 {
	t := a.Linear(size)
	for k := 1; k < len(a.Map); k++ {
		lo, hi := a.Map[k-1], a.Map[k]
		if t >= lo[0] && t <= hi[0] {
			if hi[0] == lo[0] {
				return f2dot14(lo[1])
			}
			return f2dot14(lo[1] + (t-lo[0])/(hi[0]-lo[0])*(hi[1]-lo[1]))
		}
	}
	return t
}

// Share returns, for the coordinate t, the index of the master whose delta
// applies (0 for the master at the least size, 2 for that at the greatest)
// and the share of the delta.  At t = 0 the share is 0.
func Share(t float64) (master int, share float64) {
	if t < 0 {
		return 0, -t
	}
	return 2, t
}

// roundUnit rounds an interpolated value to a whole unit: halves are rounded
// up, as the instancing of a font file rounds.
func roundUnit(x float64) float64 { return math.Floor(x + 0.5) }

// Value returns the value at the coordinate t of a quantity which has the
// whole values v at the three masters, rounded to a whole unit.  Advances
// and kerns are interpolated by it.
func Value(v [3]float64, t float64) float64 {
	m, s := Share(t)
	return roundUnit(v[1] + s*(v[m]-v[1]))
}

// Outline returns the outline at the coordinate t between the outlines of
// one glyph at the three masters, which have whole coordinates and are
// compatible (Compare), rounded to whole units: SmoothedOutline, rounded as
// the masters are rounded (outline.Path.RoundNodes), so that a smooth node
// stays smooth.
func Outline(masters [3]outline.Path, t float64) (outline.Path, error) {
	p, err := SmoothedOutline(masters, t)
	if err != nil {
		return nil, err
	}
	return p.RoundNodes(), nil
}

// PlainOutline is ExactOutline with every coordinate rounded to the nearest
// whole unit by Value: what the instancing of a font file gives when its
// outlines are rounded point by point.
func PlainOutline(masters [3]outline.Path, t float64) (outline.Path, error) {
	return outlineAt(masters, t, roundUnit)
}

// ExactOutline is Outline without the rounding to whole units: the outline
// which the instancing of a font file with cubic outlines gives.
func ExactOutline(masters [3]outline.Path, t float64) (outline.Path, error) {
	return outlineAt(masters, t, func(x float64) float64 { return x })
}

func outlineAt(masters [3]outline.Path, t float64, round func(float64) float64) (outline.Path, error) {
	for k := range masters {
		if d := Compare(masters[1], masters[k]); d != nil {
			return nil, fmt.Errorf("opsz: the outlines of the masters are not compatible: %v", d)
		}
		if len(masters[k]) != len(masters[1]) {
			return nil, fmt.Errorf("opsz: the outlines of the masters are not compatible")
		}
		for i := range masters[k] {
			if len(masters[k][i].Segs) != len(masters[1][i].Segs) {
				// Compare takes a contour with and without its closing line
				// for the same; the interpolation needs the same segments.
				return nil, fmt.Errorf("opsz: contour %d has %d segments at one master and %d at another",
					i, len(masters[k][i].Segs), len(masters[1][i].Segs))
			}
		}
	}
	m, s := Share(t)
	mix := func(a, b outline.Point) outline.Point {
		return outline.Point{X: round(a.X + s*(b.X-a.X)), Y: round(a.Y + s*(b.Y-a.Y))}
	}
	ref, other := masters[1], masters[m]
	out := make(outline.Path, len(ref))
	for i, c := range ref {
		o := other[i]
		out[i] = outline.Contour{Start: mix(c.Start, o.Start), Segs: make([]outline.Segment, len(c.Segs))}
		for j, sg := range c.Segs {
			og := o.Segs[j]
			out[i].Segs[j] = outline.Segment{IsCurve: sg.IsCurve, P3: mix(sg.P3, og.P3)}
			if sg.IsCurve {
				out[i].Segs[j].P1, out[i].Segs[j].P2 = mix(sg.P1, og.P1), mix(sg.P2, og.P2)
			}
		}
	}
	return out, nil
}
