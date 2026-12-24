// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/kern"
	"seehuhn.de/go/bedern/internal/outline"
)

// A Family holds the glyphs of the three masters of one font, those of the
// masters at 5 and 17 pt with the nodes of the master at 10 pt.
type Family struct {
	Axis    Axis
	Params  [3]design.Params
	Masters [3][]glyphs.Glyph
	// Failed holds, for each master, the glyphs which are not compatible
	// with those of the master at 10 pt, with the reason.  Such a glyph has
	// the outline which the master gives it alone, or none if it does not
	// build.
	Failed [3]map[string]error

	kernOnce sync.Once
	kerns    [3]*kern.Table
}

// NewFamily builds the masters of the font whose parameters at 10 pt are
// base, by the rules r.
func NewFamily(base design.Params, r Rules) *Family {
	f := &Family{Axis: DefaultAxis()}
	ms := Masters(base, r)
	f.Masters[1] = glyphs.Set(base)
	f.Failed[1] = map[string]error{}
	var wg sync.WaitGroup
	for k := range ms {
		f.Params[k] = ms[k].Params
		if k == 1 {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Masters[k], f.Failed[k] = Conformed(ms[k].Params, base, f.Masters[1])
		}()
	}
	wg.Wait()
	return f
}

// An InstanceGlyph is a glyph of a font at a fixed size.  Master is -1 for a
// glyph which is interpolated, and else the index of the master from which
// the glyph is taken as it is, because its outlines at the masters are not
// compatible.
type InstanceGlyph struct {
	glyphs.Glyph
	Master int
}

// Instance returns the glyphs of the font at the design size.  A glyph whose
// outlines are compatible at the master at 10 pt and at the master on the
// side of the size is interpolated, outline and advance; another glyph is
// taken from the nearer of the two on the axis, or from the master at 10 pt
// if it does not build at the other.
func (f *Family) Instance(size float64) []InstanceGlyph {
	t := f.Axis.Coordinate(size)
	m, s := Share(t)
	out := make([]InstanceGlyph, len(f.Masters[1]))
	for i, g := range f.Masters[1] {
		o := f.Masters[m][i]
		switch {
		case s == 0:
			out[i] = InstanceGlyph{g, -1}
		case f.Failed[m][g.Name] != nil:
			if s > 0.5 && (o.Path != nil || g.Path == nil) && o.Advance != 0 {
				out[i] = InstanceGlyph{o, m}
			} else {
				out[i] = InstanceGlyph{g, 1}
			}
		default:
			path, err := Outline([3]outline.Path{o.Path, g.Path, o.Path}, t)
			if err != nil {
				out[i] = InstanceGlyph{g, 1}
				continue
			}
			ig := g
			ig.Path = path
			ig.Advance = Value([3]float64{o.Advance, g.Advance, o.Advance}, t)
			ig.Marks = nil
			out[i] = InstanceGlyph{ig, -1}
		}
	}
	return out
}

// Kern returns the kern of the pair of glyphs, by their indices, at the
// design size: the kerns which the kerning model gives the pair at the three
// masters, interpolated.
func (f *Family) Kern(size float64, a, b int) float64 {
	f.kernOnce.Do(func() {
		var wg sync.WaitGroup
		for k := range f.kerns {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					// A master with glyphs which do not build has no kerning.
					_ = recover()
				}()
				f.kerns[k] = kern.Compute(f.Params[k], f.Masters[k])
			}()
		}
		wg.Wait()
	})
	var v [3]float64
	for k, t := range f.kerns {
		if t == nil {
			t = f.kerns[1]
		}
		if t != nil {
			v[k] = float64(t.Kern(a, b))
		}
	}
	return Value(v, f.Axis.Coordinate(size))
}
