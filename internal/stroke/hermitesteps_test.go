// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package stroke

import (
	"math"
	"math/rand"
	"testing"
)

// TestHermiteStepsMatchScan requires hermite, which scans only the steps of
// hermiteSteps, to give the curves of the scan of every step, for random
// ends, directions and curvatures: of both signs, near nought and nought,
// with parallel directions and directions along the axes, and with the
// curvatures of a circular arc between the ends, which give double roots.
func TestHermiteStepsMatchScan(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	n := 100000
	if testing.Short() {
		n = 10000
	}
	dir := func() Point {
		a := r.Float64() * 2 * math.Pi
		if r.Intn(20) == 0 {
			a = math.Round(a/(math.Pi/2)) * math.Pi / 2 // an axis
		}
		return Point{X: math.Cos(a), Y: math.Sin(a)}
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
		p0 := Point{X: math.Round(1000 * r.Float64()), Y: math.Round(1000 * r.Float64())}
		scale := math.Exp(1 + 6*r.Float64())
		p3 := Point{X: p0.X + scale*(r.Float64()-0.5), Y: p0.Y + scale*(r.Float64()-0.5)}
		t0, t3 := dir(), dir()
		if r.Intn(20) == 0 {
			t3 = t0 // parallel
		}
		k0, k3 := kappa(), kappa()
		if r.Intn(10) == 0 {
			// The curvature of the circular arc from p0 in the direction
			// t0 through p3, at both ends, perhaps a little off.
			d := sub(p3, p0)
			k := 2 * cross(t0, d) / dot(d, d)
			t3 = Point{X: 2*dot(t0, d)/dot(d, d)*d.X - t0.X, Y: 2*dot(t0, d)/dot(d, d)*d.Y - t0.Y}
			t3 = mul(t3, 1/norm(t3))
			k0, k3 = k*(1+1e-3*(r.Float64()-0.5)), k*(1+1e-3*(r.Float64()-0.5))
		}
		want, okWant := hermiteWith(p0, t0, k0, p3, t3, k3, true)
		got, okGot := hermite(p0, t0, k0, p3, t3, k3)
		if okWant != okGot || want != got {
			t.Fatalf("hermite(%v, %v, %v, %v, %v, %v) = %v, %v; the scan gives %v, %v",
				p0, t0, k0, p3, t3, k3, got, okGot, want, okWant)
		}
	}
}
