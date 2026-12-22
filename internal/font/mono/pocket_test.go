// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"math/rand"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// nearScan is near by a scan of every edge.  TestPocketEdges holds near to
// it.
func (e *pocketEdges) nearScan(p outline.Point) bool {
	in := false
	for k := range e.a {
		a, b := e.a[k], e.b[k]
		if (a.Y > p.Y) != (b.Y > p.Y) && p.X < a.X+(p.Y-a.Y)*(b.X-a.X)/(b.Y-a.Y) {
			in = !in
		}
		if math.Min(a.X, b.X)-p.X > e.d || p.X-math.Max(a.X, b.X) > e.d ||
			math.Min(a.Y, b.Y)-p.Y > e.d || p.Y-math.Max(a.Y, b.Y) > e.d {
			continue
		}
		if segDist(p, a, b) < e.d-PocketSlack {
			return true
		}
	}
	return in
}

// TestPocketEdges requires near to answer as the scan of every edge, at
// random points in and around the outlines of some glyphs, for moves of
// several sizes.
func TestPocketEdges(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for _, name := range []string{"a", "g", "B", "ampersand", "percent"} {
		for _, p := range []design.Params{design.Regular(), design.Bold()} {
			path, _, _ := glyphs.Outline(name, p)
			if len(path) == 0 {
				t.Fatalf("no outline of %s", name)
			}
			x0, y0, x1, y1 := path.BBox()
			for _, d := range []float64{2, 6, 15, 40} {
				e := newPocketEdges(path, d)
				for range 3000 {
					q := outline.Point{
						X: x0 - 50 + r.Float64()*(x1-x0+100),
						Y: y0 - 50 + r.Float64()*(y1-y0+100),
					}
					if r.Intn(4) == 0 {
						q.X, q.Y = math.Round(q.X), math.Round(q.Y)
					}
					if e.near(q) != e.nearScan(q) {
						t.Fatalf("%s, d %v: near(%v) = %v, the scan gives %v", name, d, q, e.near(q), e.nearScan(q))
					}
				}
			}
		}
	}
}
