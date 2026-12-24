// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// Stages holds the outline of a glyph at the steps of its making: as the
// glyph program draws it, with the short segments merged, and rounded.
type Stages struct {
	Raw, Merged, Final outline.Path
	Advance            float64
	// Err is set if the glyph does not build.
	Err error
}

// A GlyphInfo names a glyph and, for a composed letter, its base and whether
// the mark is united with it.
type GlyphInfo struct {
	Name, Base string
	Joined     bool
}

// Glyphs returns the glyphs of the font in the order of the table.
var Glyphs = sync.OnceValue(func() []GlyphInfo {
	gs := glyphs.Set(design.Regular())
	final := map[string]outline.Path{}
	for _, g := range gs {
		final[g.Name] = g.Path
	}
	out := make([]GlyphInfo, len(gs))
	for i, g := range gs {
		out[i] = GlyphInfo{Name: g.Name, Base: g.Base}
		if g.Base != "" {
			out[i].Joined = len(g.Path) != len(final[g.Base])+len(g.Marks)
		}
	}
	return out
})

// workers is the number of glyphs which Build draws at the same time.
var workers = min(4, runtime.GOMAXPROCS(0))

// Build draws every glyph for the parameters p.  A glyph whose program
// panics has Err set.
func Build(p design.Params) map[string]*Stages {
	infos := Glyphs()
	res := make([]*Stages, len(infos))
	gate := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, g := range infos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			res[i] = buildOne(g.Name, p)
		}()
	}
	wg.Wait()
	out := make(map[string]*Stages, len(infos))
	for i, g := range infos {
		out[g.Name] = res[i]
	}
	return out
}

func buildOne(name string, p design.Params) (s *Stages) {
	s = new(Stages)
	defer func() {
		if r := recover(); r != nil {
			s.Err = fmt.Errorf("%v", r)
		}
	}()
	raw, adv, _ := glyphs.Outline(name, p)
	s.Raw, s.Advance = raw, adv
	s.Merged = raw.Merged()
	s.Final = raw.Round()
	return s
}

// Causes lists the causes for which a glyph cannot be interpolated, in the
// order in which a glyph with several is counted.
var Causes = []string{"build", "contours", "direction", "order", "start", "corner", "kinds", "smooth", "extreme", "merge", "round"}

// CauseText describes each cause.
var CauseText = map[string]string{
	"build":     "the glyph does not build at a master: a search of its construction finds no solution",
	"contours":  "the parts of the glyph cross or join otherwise, so that the number of contours differs",
	"direction": "a contour runs the other way round",
	"order":     "the contours stand in another order",
	"start":     "a contour starts at another point",
	"corner":    "a corner or a crossing exists at one master only",
	"kinds":     "a line at one master is a curve at another",
	"smooth":    "a node on a smooth run is set at one master and left out at another",
	"extreme":   "a curve is cut at an extreme which it has at one master only",
	"merge":     "the rounding merges a short segment at one master and not at another",
	"round":     "the rounding changes the structure",
}

// A Finding says why a glyph cannot be interpolated between a reference set
// and another set.
type Finding struct {
	Glyph string
	// Cause is one of Causes.  It is taken from the first difference of the
	// outlines as the glyph program draws them, or, if these are compatible,
	// from the step which makes the rounded outlines differ.
	Cause string
	// Diff is the first difference of the rounded outlines; it is nil for
	// the cause "build".
	Diff *Difference
	// Raw is the first difference of the outlines as drawn, or nil.
	Raw *Difference
	Err error
}

// Findings compares the glyphs of the set other with those of the reference
// ref and returns a finding for every glyph which is not compatible, by the
// name of the glyph.
func Findings(ref, other map[string]*Stages) map[string]*Finding {
	out := map[string]*Finding{}
	for _, g := range Glyphs() {
		a, b := ref[g.Name], other[g.Name]
		switch {
		case a.Err != nil:
			out[g.Name] = &Finding{Glyph: g.Name, Cause: "build", Err: a.Err}
			continue
		case b.Err != nil:
			out[g.Name] = &Finding{Glyph: g.Name, Cause: "build", Err: b.Err}
			continue
		}
		d := Compare(a.Final, b.Final)
		if d == nil {
			continue
		}
		f := &Finding{Glyph: g.Name, Diff: d, Raw: Compare(a.Raw, b.Raw)}
		switch {
		case f.Raw == nil && Compare(a.Merged, b.Merged) == nil:
			f.Cause = "round"
		case f.Raw == nil:
			f.Cause = "merge"
		case f.Raw.Kind != "points":
			f.Cause = f.Raw.Kind
		default:
			f.Cause = "extreme"
			for _, e := range f.Raw.Extra {
				switch {
				case e.Kind == "corner":
					f.Cause = "corner"
				case e.Kind == "smooth" && f.Cause != "corner":
					f.Cause = "smooth"
				}
			}
		}
		out[g.Name] = f
	}
	return out
}

// Conformed returns the glyphs for the parameters p with the nodes of the
// glyphs for ref (glyphs.SetLike), and for every glyph which is not
// compatible with its glyph of refSet, which is glyphs.Set(ref), the reason.
func Conformed(p, ref design.Params, refSet []glyphs.Glyph) (gs []glyphs.Glyph, failed map[string]error) {
	gs, failed = glyphs.SetLike(p, ref)
	for i, g := range gs {
		if failed[g.Name] != nil {
			continue
		}
		if d := Compare(refSet[i].Path, g.Path); d != nil {
			failed[g.Name] = fmt.Errorf("after the nodes of the reference were taken: %v", d)
			continue
		}
		if at, turn, ok := apart(refSet[i].Path, g.Path); ok {
			failed[g.Name] = fmt.Errorf("the nodes do not correspond: at (%.0f, %.0f) the outline runs %.0f degrees from the direction of the reference", at.X, at.Y, turn)
		}
	}
	return gs, failed
}

// maxApart is the largest angle, in degrees, between the directions in which
// two compatible outlines leave a node which is smooth in both.  Nodes
// further apart do not stand for the same place of the shape, and the
// outlines between the masters turn there.
const maxApart = 30.0

// apart returns the first node which is smooth in both outlines and at
// which they run more than maxApart apart, with the angle.
func apart(ref, p outline.Path) (at outline.Point, turn float64, found bool) {
	for i, c := range ref {
		o := p[i]
		for j := range c.Segs {
			if math.Abs(c.NodeTurn(j)) >= outline.SmoothAngle || math.Abs(o.NodeTurn(j)) >= outline.SmoothAngle {
				continue
			}
			k := (j + 1) % len(c.Segs)
			if k == 0 && closingLine(c) {
				continue
			}
			da, db := leaveDir(c, k), leaveDir(o, k)
			a := math.Abs(math.Atan2(da.X*db.Y-da.Y*db.X, da.X*db.X+da.Y*db.Y)) * 180 / math.Pi
			if a > maxApart {
				return o.Segs[j].P3, a, true
			}
		}
	}
	return outline.Point{}, 0, false
}

// leaveDir returns the direction in which segment k of the contour leaves
// its start.
func leaveDir(c outline.Contour, k int) outline.Point {
	from := c.Start
	if k > 0 {
		from = c.Segs[k-1].P3
	}
	s := c.Segs[k]
	for _, q := range []outline.Point{s.P1, s.P2, s.P3} {
		if s.IsCurve && q != from || q == s.P3 {
			return outline.Point{X: q.X - from.X, Y: q.Y - from.Y}
		}
	}
	return outline.Point{}
}
