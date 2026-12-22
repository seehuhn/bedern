// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"
	"slices"
)

// g2Grid is the number of the cells of the grid across the chord in which
// g2Cubic looks for the roots of its function.
const g2Grid = 400

// g2Margin is the number of cells on either side of a place found by g2Cells
// which it names as well.
const g2Margin = 3

// g2Cells returns, in increasing order, the cells of the grid of g2Cubic
// which may hold a change of sign of its function
//
//	f(a) = 3/2 k0 a^2 - c1 + s b(a),   b(a) = sqrt(2/3 (c2 - a s)/k3),
//
// a superset of the cells in which f, as g2Cubic computes it, has values of
// opposite signs at the ends; false means that it cannot tell, and every cell
// must be looked at.
//
// With u = b(a), a = (alpha - u^2)/beta, where alpha = 2/3 c2/k3 and
// beta = 2/3 s/k3, and beta^2 f is the polynomial
//
//	q(u) = 3/2 k0 u^4 - 3 k0 alpha u^2 + s beta^2 u + 3/2 k0 alpha^2 - c1 beta^2.
//
// f changes its sign at a root of q.  Where the rounding of f decides its
// sign, f is close to nought, which happens near a root of q or near a point
// at which q or its slope has an extreme; the cells within g2Margin of all
// these places, and of the point where b vanishes, are returned.
func g2Cells(k0, k3, s, c1, c2, chord float64) ([]int, bool) {
	for _, v := range []float64{k0, k3, s, c1, c2, chord} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
	}
	if k0 == 0 || k3 == 0 || s == 0 || !(chord > 0) {
		return nil, false
	}
	alpha := 2.0 / 3 * c2 / k3
	beta := 2.0 / 3 * s / k3
	qa := 1.5 * k0
	qb := -3 * k0 * alpha
	qc := s * beta * beta
	qd := 1.5*k0*alpha*alpha - c1*beta*beta
	q := func(u float64) float64 { return ((qa*u*u+qb)*u+qc)*u + qd }
	dq := func(u float64) float64 { return (4*qa*u*u+2*qb)*u + qc }

	// The places, as brackets of values of a.
	var spans [][2]float64
	add := func(u0, u1 float64) {
		spans = append(spans, [2]float64{(alpha - u0*u0) / beta, (alpha - u1*u1) / beta})
	}
	add(0, 0)

	// The range of u across the chord, a little widened.
	w0, w1 := alpha, alpha-beta*chord
	if hi := math.Max(w0, w1); hi > 0 {
		uHi := math.Sqrt(hi)
		uLo := math.Sqrt(math.Max(0, math.Min(w0, w1)))
		pad := 1e-6 * (uHi + 1)
		uLo, uHi = math.Max(0, uLo-pad), uHi+pad

		// The slope of q is monotone between the roots of its own slope,
		// and q between the roots of its slope.
		cuts := []float64{uLo}
		if r := -qb / (6 * qa); r > 0 {
			if u := math.Sqrt(r); u > uLo && u < uHi {
				cuts = append(cuts, u)
				add(u, u)
			}
		}
		cuts = append(cuts, uHi)
		qcuts := []float64{uLo}
		for i := 1; i < len(cuts); i++ {
			if u0, u1, ok := g2Root(dq, cuts[i-1], cuts[i]); ok {
				add(u0, u1)
				qcuts = append(qcuts, (u0+u1)/2)
			}
		}
		qcuts = append(qcuts, uHi)
		for i := 1; i < len(qcuts); i++ {
			if u0, u1, ok := g2Root(q, qcuts[i-1], qcuts[i]); ok {
				add(u0, u1)
			}
		}
	}

	var cells []int
	for _, sp := range spans {
		a0, a1 := math.Min(sp[0], sp[1]), math.Max(sp[0], sp[1])
		if math.IsNaN(a0) || math.IsNaN(a1) || a1 < -chord || a0 > 2*chord {
			continue
		}
		i0 := int(math.Floor(a0/chord*g2Grid)) - g2Margin
		i1 := int(math.Floor(a1/chord*g2Grid)) + g2Margin
		i0, i1 = max(i0, 0), min(i1, g2Grid-1)
		if i1-i0 > g2Grid/4 {
			return nil, false
		}
		for i := i0; i <= i1; i++ {
			cells = append(cells, i)
		}
	}
	slices.Sort(cells)
	return slices.Compact(cells), true
}

// g2Root returns a bracket of the root of g in [x0, x1], where g is
// monotone, and false if g has no root there.  The bracket is narrowed by
// the method of Illinois to a width of 1e-12 of its place.
func g2Root(g func(float64) float64, x0, x1 float64) (float64, float64, bool) {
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
