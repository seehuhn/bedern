// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"sort"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// TestMArchStroke checks that the stroke of each arch of m grows from the
// branch to the next stem without dipping.  Along the outer edge of an arch,
// above its counter, the thickness of the stroke is the distance to the
// nearest point of an edge which faces the other way; it may not fall below
// the largest value before it by more than the noise of the measurement.
func TestMArchStroke(t *testing.T) {
	r := Default()
	g := Fit("m", Params(r), r)
	stems := g.Path.CrossingsX(200) // the edges of the three stems
	if len(stems) != 6 {
		t.Fatalf("m has %d edges at height 200, want 6", len(stems))
	}
	sort.Float64s(stems)

	type sample struct{ q, n outline.Point } // n: the inward normal
	var all []sample
	for _, c := range g.Path {
		pts := c.Flatten()
		for i, a := range pts {
			b := pts[(i+1)%len(pts)]
			dx, dy := b.X-a.X, b.Y-a.Y
			l := math.Hypot(dx, dy)
			for s := 0.0; s < l; s++ {
				all = append(all, sample{
					outline.Point{X: a.X + dx*s/l, Y: a.Y + dy*s/l},
					outline.Point{X: -dy / l, Y: dx / l},
				})
			}
		}
	}
	thickness := func(s sample) float64 {
		d := math.Inf(1)
		for _, o := range all {
			if o.n.X*s.n.X+o.n.Y*s.n.Y < -0.3 {
				d = math.Min(d, math.Hypot(o.q.X-s.q.X, o.q.Y-s.q.Y))
			}
		}
		return d
	}

	// The first arch is checked above its counter, as it ends in the notch of
	// the second; the second over its counter and its shoulder, down to where
	// its outer edge is steep.
	for k, span := range [][2]float64{{stems[1], stems[2]}, {stems[3], stems[5]}} {
		var outer []sample
		for _, s := range all {
			if s.n.Y < -0.3 && s.q.Y > g.Params.XHeight/2 && s.q.X > span[0] && s.q.X < span[1] {
				outer = append(outer, s)
			}
		}
		sort.Slice(outer, func(i, j int) bool { return outer[i].q.X < outer[j].q.X })
		most := 0.0
		for _, s := range outer {
			d := thickness(s)
			if d < most-0.25 {
				t.Errorf("arch %d: the stroke is %.1f thick at (%.0f, %.0f), after %.1f", k+1, d, s.q.X, s.q.Y, most)
				break
			}
			most = math.Max(most, d)
		}
	}
}
