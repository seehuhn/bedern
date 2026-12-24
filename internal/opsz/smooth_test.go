// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"testing"

	"seehuhn.de/go/bedern/internal/fair"

	"seehuhn.de/go/bedern/internal/outline"
)

// kinked returns a contour with a smooth node at (100, 0) between two
// curves whose handles have the lengths a and b, at the angle tilt (degrees)
// to the horizontal.
func kinked(a, b, tilt float64) outline.Path {
	s, c := math.Sincos(tilt * math.Pi / 180)
	var p outline.Path
	p.MoveTo(0, 100)
	p.CurveTo(0, 100-a*0.5, 100-a*c, -a*s, 100, 0)
	p.CurveTo(100+b*c, b*s, 200, 50, 200, 100)
	p.LineTo(0, 100)
	return p
}

// A node which is smooth at both masters is smooth between them, and a node
// which turns at the masters turns between them by the interpolated angle,
// where the points alone, interpolated linearly, make the handles of a node
// of unlike proportions turn against each other.
func TestSmoothedOutlineKeepsTurns(t *testing.T) {
	ms := [3]outline.Path{kinked(30, 90, 20), kinked(60, 60, 35), kinked(120, 30, 50)}
	for _, at := range []float64{-0.8, -0.3, 0.3, 0.75} {
		lin, err := ExactOutline(ms, at)
		if err != nil {
			t.Fatal(err)
		}
		got, err := SmoothedOutline(ms, at)
		if err != nil {
			t.Fatal(err)
		}
		if tl := math.Abs(lin[0].NodeTurn(0)); tl < 1 {
			t.Errorf("at %g the linear interpolation turns by %.2f degrees, want a case of at least 1", at, tl)
		}
		if tg := math.Abs(got[0].NodeTurn(0)); tg > 1e-6 {
			t.Errorf("at %g the smoothed outline turns by %.4f degrees at a smooth node", at, tg)
		}
	}

	// Nodes which turn at the masters keep the interpolated turn.
	k := func(turn float64) outline.Path {
		var p outline.Path
		p.MoveTo(0, 100)
		p.CurveTo(0, 50, 60, 0, 100, 0)
		s, c := math.Sincos(turn * math.Pi / 180)
		p.CurveTo(100+60*c, -60*s, 200, 50, 200, 100)
		p.LineTo(0, 100)
		return p
	}
	got, _ := SmoothedOutline([3]outline.Path{k(4), k(1), k(7)}, 0.5)
	if tg := got[0].NodeTurn(0); math.Abs(tg-(-4)) > 0.01 && math.Abs(tg-4) > 0.01 {
		t.Errorf("a node which turns by 1 and 7 degrees turns by %.3f halfway, want 4 in size", tg)
	}
}

// At 7, 8 and 12 pt no node which is smooth at the two masters between which
// the size lies turns by a degree or more before the rounding to whole
// units.  The fonts at the fixed sizes interpolate every outline by
// SmoothedOutline.
func TestInstancesHaveNoTurningSmoothNodes(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the masters of both fonts")
	}
	for name, f := range auditFonts() {
		for _, size := range []float64{7, 8, 12} {
			k := 0
			if size > 10 {
				k = 2
			}
			tt := f.Axis.Coordinate(size)
			total, bad := 0, 0
			for i, g := range f.Instance(size) {
				if g.Master != -1 {
					continue
				}
				a, b := f.Masters[1][i].Path, f.Masters[k][i].Path
				ex, err := SmoothedOutline([3]outline.Path{b, a, b}, tt)
				if err != nil {
					t.Fatalf("%s: %v", g.Name, err)
				}
				for ci, c := range ex {
					for j := range c.Segs {
						if math.Abs(a[ci].NodeTurn(j)) >= outline.SmoothAngle || math.Abs(b[ci].NodeTurn(j)) >= outline.SmoothAngle {
							continue
						}
						total++
						if turn := math.Abs(c.NodeTurn(j)); turn >= outline.SmoothAngle {
							bad++
							if bad <= 5 {
								t.Errorf("%s at %g pt: %s turns by %.2f degrees at (%.0f, %.0f)", name, size, g.Name, turn, c.Segs[j].P3.X, c.Segs[j].P3.Y)
							}
						}
					}
				}
			}
			if total < 4000 {
				t.Errorf("%s at %g pt: only %d smooth nodes", name, size, total)
			}
		}
	}
}

// instanceExtras is the number of findings of the fairness analysis of the
// regular at each size which the instances have beyond those of the master
// at 10 pt and the master on their side of the axis, after the rounding to
// whole units: a finding of an instance is not beyond them if a master has a
// finding of the same kind on the same contour in the same or the next
// segment.  The glyphs with findings which are all judged as those of their
// base letters in the gate of the regular count once for the base: a
// composed letter has the findings of its parts.
//
// The numbers are those found, and may only fall.  What remains is the
// interpolation of curves whose handles have other proportions at the two
// masters (the curvature then changes along the way, which no choice of the
// directions of the handles removes), the rounding of end handles of a few
// units, which turns a node by up to a few degrees, and the accents, whose
// curves are drawn with different handle proportions at the three masters.
var instanceExtras = map[float64]int{7: 27, 8: 44, 12: 29}

// segmentOf returns the index of the segment of its contour at which the
// finding of the analysis lies, and the number of segments.
func segmentOf(a *fair.Analysis, f fair.Finding) (seg, n int) {
	c := a.Contours[f.Contour]
	best, bd := 0, math.Inf(1)
	for _, s := range c.Samples {
		if d := math.Abs(s.S - f.S); d < bd {
			best, bd = s.Seg, d
		}
	}
	return best, len(c.Segs)
}

// instanceFindings returns the findings of the instance of the glyph i at the
// size which the masters do not have, as text.
func instanceFindings(f *Family, i int, g InstanceGlyph, k int, masters map[[2]int]*fair.Analysis) []string {
	ai := fair.Analyse(g.Name, g.Path, fair.Default)
	ams := []*fair.Analysis{masters[[2]int{1, i}], masters[[2]int{k, i}]}
	var out []string
	for _, x := range ai.Findings {
		xs, ns := segmentOf(ai, x)
		found := false
		for _, am := range ams {
			for _, y := range am.Findings {
				if y.Kind != x.Kind || y.Contour != x.Contour {
					continue
				}
				ys, ny := segmentOf(am, y)
				if d := (xs - ys + ns) % ns; ny == ns && (d <= 1 || d >= ns-1) {
					found = true
				}
			}
		}
		if !found {
			out = append(out, fmt.Sprintf("%s: %s at (%.0f, %.0f): %s", g.Name, x.Kind, x.X, x.Y, x.Detail))
		}
	}
	return out
}

// The instances of the regular have no more findings of the fairness
// analysis than instanceExtras says beyond those of the masters.
func TestInstancesAreAsFairAsTheirMasters(t *testing.T) {
	if testing.Short() {
		t.Skip("analyses the instances at three sizes")
	}
	f := auditFonts()["regular"]
	masters := map[[2]int]*fair.Analysis{}
	var mu sync.Mutex
	gate := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for k := 0; k < 3; k++ {
		for i, g := range f.Masters[k] {
			wg.Add(1)
			go func() {
				defer wg.Done()
				gate <- struct{}{}
				defer func() { <-gate }()
				a := fair.Analyse(g.Name, g.Path, fair.Default)
				mu.Lock()
				masters[[2]int{k, i}] = a
				mu.Unlock()
			}()
		}
	}
	wg.Wait()
	for _, size := range []float64{7, 8, 12} {
		k := 0
		if size > 10 {
			k = 2
		}
		inst := f.Instance(size)
		results := make([][]string, len(inst))
		for i, g := range inst {
			if g.Master != -1 || g.Base != "" || g.Like != "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				gate <- struct{}{}
				defer func() { <-gate }()
				results[i] = instanceFindings(f, i, g, k, masters)
			}()
		}
		wg.Wait()
		var all []string
		for _, r := range results {
			all = append(all, r...)
		}
		if len(all) > instanceExtras[size] {
			t.Errorf("at %g pt the instances have %d findings beyond their masters, want at most %d:", size, len(all), instanceExtras[size])
			for _, s := range all {
				t.Log("   ", s)
			}
		}
	}
}
