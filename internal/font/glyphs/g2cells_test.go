// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"
	"math/rand"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// g2CubicScan is g2Cubic as it was before g2Cells: it looks at every cell of
// the grid.  TestG2CellsMatchScan holds g2Cubic to it.
func g2CubicScan(p0, t0 outline.Point, k0 float64, p3, t3 outline.Point, k3 float64) (cubic, error) {
	cr := func(u, v outline.Point) float64 { return u.X*v.Y - u.Y*v.X }
	d := outline.Point{X: p3.X - p0.X, Y: p3.Y - p0.Y}
	chord := math.Hypot(d.X, d.Y)
	s, c1, c2 := cr(t0, t3), cr(t0, d), cr(d, t3)
	bOf := func(a float64) float64 {
		v := 2.0 / 3 * (c2 - a*s) / k3
		if !(v > 0) {
			return math.NaN()
		}
		return math.Sqrt(v)
	}
	f := func(a float64) float64 { return 1.5*k0*a*a - c1 + bOf(a)*s }
	h := arcHandle(p0, t0, p3, t3)
	best, bestDist := math.NaN(), math.Inf(1)
	const n = 400
	fnext := f(0)
	for i := 0; i < n; i++ {
		lo, hi := chord*float64(i)/n, chord*float64(i+1)/n
		flo, fhi := fnext, f(hi)
		fnext = fhi
		if math.IsNaN(flo) || math.IsNaN(fhi) || (flo > 0) == (fhi > 0) {
			continue
		}
		for k := 0; k < 60; k++ {
			mid := (lo + hi) / 2
			if fm := f(mid); (fm > 0) == (flo > 0) {
				lo, flo = mid, fm
			} else {
				hi = mid
			}
		}
		if r := (lo + hi) / 2; math.Abs(r-h) < bestDist {
			best, bestDist = r, math.Abs(r-h)
		}
	}
	a := best
	bb := bOf(a)
	if !(a > 0 && bb > 0 && bb < chord) {
		return cubic{}, &noCubicError{p0, p3, k0, k3}
	}
	return cubic{p0,
		outline.Point{X: p0.X + a*t0.X, Y: p0.Y + a*t0.Y},
		outline.Point{X: p3.X - bb*t3.X, Y: p3.Y - bb*t3.Y},
		p3}, nil
}

// TestG2CellsMatchScan requires g2Cubic, which looks only at the cells which
// g2Cells names, to give exactly the curve of the scan of every cell, on
// random ends, directions and curvatures, among them the degenerate ones.
func TestG2CellsMatchScan(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	n := 200000
	if testing.Short() {
		n = 20000
	}
	dir := func() outline.Point {
		a := r.Float64() * 2 * math.Pi
		if r.Intn(20) == 0 {
			a = math.Round(a/(math.Pi/2)) * math.Pi / 2 // an axis
		}
		return outline.Point{X: math.Cos(a), Y: math.Sin(a)}
	}
	kappa := func() float64 {
		switch r.Intn(20) {
		case 0:
			return 0
		case 1:
			return 1e-9 * (r.Float64() - 0.5)
		}
		return math.Copysign(math.Exp(-2-6*r.Float64()), r.Float64()-0.5)
	}
	for i := 0; i < n; i++ {
		p0 := outline.Point{X: math.Round(1000 * r.Float64()), Y: math.Round(1000 * r.Float64())}
		scale := math.Exp(1 + 6*r.Float64())
		p3 := outline.Point{X: p0.X + scale*(r.Float64()-0.5), Y: p0.Y + scale*(r.Float64()-0.5)}
		t0, t3 := dir(), dir()
		if r.Intn(20) == 0 {
			t3 = t0 // parallel
		}
		k0, k3 := kappa(), kappa()
		want, errWant := g2CubicScan(p0, t0, k0, p3, t3, k3)
		got, errGot := g2Cubic(p0, t0, k0, p3, t3, k3)
		if (errWant == nil) != (errGot == nil) || want != got {
			t.Fatalf("g2Cubic(%v, %v, %v, %v, %v, %v) = %v, %v; the scan gives %v, %v",
				p0, t0, k0, p3, t3, k3, got, errGot, want, errWant)
		}
	}
}
