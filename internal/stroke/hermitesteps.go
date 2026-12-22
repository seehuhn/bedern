// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package stroke

import (
	"math"
	"slices"
)

// hermiteGrid is the number of the steps of the scan of hermite across
// [0, hi].
const hermiteGrid = 600

// hermiteMargin is the number of steps on either side of a place found by
// hermiteSteps which it names as well.
const hermiteMargin = 3

// hermiteSteps returns, in increasing order, the steps of the scan of
// hermite (from 1 to hermiteGrid, across [0, hi]) at which it may find a
// root of its function
//
//	f(a) = 3/2 k3 b(a)^2 - B + c a,   b(a) = (A - 3/2 k0 a^2) / c,
//
// a change of sign between two steps or a value next to nought below those
// on either side; false means that it cannot tell, and every step must be
// looked at.
//
// f is the polynomial p4 a^4 + p2 a^2 + p1 a + p0.  Where the rounding of f
// decides its sign, f is close to nought, which happens near a root of f or
// near a point at which f or its slope has an extreme; a value below its
// neighbours lies near a root of f or of its slope.  The steps within
// hermiteMargin of all these places are returned.
func hermiteSteps(k0, k3, A, B, c, hi float64) ([]int, bool) {
	for _, v := range []float64{k0, k3, A, B, c, hi} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
	}
	if c == 0 || !(hi > 0) {
		return nil, false
	}
	cc := c * c
	p4 := 3.375 * k3 * k0 * k0 / cc
	p2 := -4.5 * k3 * A * k0 / cc
	p1 := c
	p0 := 1.5*k3*A*A/cc - B
	for _, v := range []float64{p4, p2, p0} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
	}
	f := func(a float64) float64 { return ((p4*a*a+p2)*a+p1)*a + p0 }
	df := func(a float64) float64 { return (4*p4*a*a+2*p2)*a + p1 }

	// The places, as brackets of values of a.
	var spans [][2]float64
	pad := 1e-6 * (hi + 1)
	lo, up := -pad, hi+pad

	// The slope of f is monotone between the roots of its own slope,
	// 12 p4 a^2 + 2 p2, and f between the roots of its slope.
	cuts := []float64{lo}
	if p4 != 0 {
		if r := -p2 / (6 * p4); r > 0 {
			s := math.Sqrt(r)
			for _, a := range []float64{-s, s} {
				if a > lo && a < up {
					cuts = append(cuts, a)
					spans = append(spans, [2]float64{a, a})
				}
			}
		}
	}
	cuts = append(cuts, up)
	fcuts := []float64{lo}
	for i := 1; i < len(cuts); i++ {
		if a0, a1, ok := hermiteRoot(df, cuts[i-1], cuts[i]); ok {
			spans = append(spans, [2]float64{a0, a1})
			fcuts = append(fcuts, (a0+a1)/2)
		}
	}
	fcuts = append(fcuts, up)
	for i := 1; i < len(fcuts); i++ {
		if a0, a1, ok := hermiteRoot(f, fcuts[i-1], fcuts[i]); ok {
			spans = append(spans, [2]float64{a0, a1})
		}
	}

	// A place in the cell from step j to step j+1 concerns the steps j+1,
	// where a change of sign in that cell is found, and j+2, where a value
	// below its neighbours at either end of it is.
	const n = hermiteGrid
	var steps []int
	for _, sp := range spans {
		if math.IsNaN(sp[0]) || math.IsNaN(sp[1]) {
			return nil, false
		}
		j0 := int(math.Floor(sp[0]/hi*n)) - hermiteMargin
		j1 := int(math.Floor(sp[1]/hi*n)) + 2 + hermiteMargin
		j0, j1 = max(j0, 1), min(j1, n)
		if j1-j0 > n/4 {
			return nil, false
		}
		for j := j0; j <= j1; j++ {
			steps = append(steps, j)
		}
	}
	slices.Sort(steps)
	return slices.Compact(steps), true
}

// hermiteRoot returns a bracket of the root of g in [x0, x1], where g is
// monotone, and false if g has no root there.  The bracket is narrowed by
// the method of Illinois to a width of 1e-12 of its place.
func hermiteRoot(g func(float64) float64, x0, x1 float64) (float64, float64, bool) {
	g0, g1 := g(x0), g(x1)
	if g0 == 0 {
		return x0, x0, true
	}
	if g1 == 0 {
		return x1, x1, true
	}
	if (g0 > 0) == (g1 > 0) || math.IsNaN(g0) || math.IsNaN(g1) {
		return 0, 0, false
	}
	side := 0
	for range 200 {
		if x1-x0 <= 1e-12*math.Max(1, math.Abs(x0)) {
			break
		}
		x := (x0*g1 - x1*g0) / (g1 - g0)
		if !(x > x0 && x < x1) {
			x = (x0 + x1) / 2
		}
		gx := g(x)
		if gx == 0 {
			return x, x, true
		}
		if (gx > 0) == (g0 > 0) {
			x0, g0 = x, gx
			if side == -1 {
				g1 /= 2
			}
			side = -1
		} else {
			x1, g1 = x, gx
			if side == 1 {
				g0 /= 2
			}
			side = 1
		}
	}
	return x0, x1, true
}
