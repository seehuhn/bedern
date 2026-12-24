// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"reflect"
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

	base  design.Params
	rules Rules

	kernOnce sync.Once
	kerns    [3]*kern.Table
}

// NewFamily builds the masters of the font whose parameters at 10 pt are
// base, by the rules r.
func NewFamily(base design.Params, r Rules) *Family {
	f := &Family{Axis: DefaultAxis(), base: base, rules: r}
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
// side of the size is interpolated: outline, advance, marks, anchors and
// height.  The marks which are not compatible are taken from the nearer of
// the two masters on the axis, and the anchors which differ in number or in
// class are those of the master at 10 pt.  Another glyph is taken from the
// nearer of the two on the axis, or from the master at 10 pt if it does not
// build at the other.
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
			ig.Marks = marksAt(g, o, t)
			ig.Anchors = anchorsAt(g, o, t)
			ig.Height = Value([3]float64{o.Height, g.Height, o.Height}, t)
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

// marksAt returns the marks of the glyph g at the coordinate t, between those
// of g and those of the glyph o of the master on the side of t.
func marksAt(g, o glyphs.Glyph, t float64) outline.Path {
	if g.Marks == nil && o.Marks == nil {
		return nil
	}
	if g.Marks != nil && o.Marks != nil {
		if m, err := Outline([3]outline.Path{o.Marks, g.Marks, o.Marks}, t); err == nil {
			return m
		}
	}
	_, s := Share(t)
	if (s > 0.5 && o.Marks != nil) || g.Marks == nil {
		return o.Marks
	}
	return g.Marks
}

// anchorsAt returns the anchors of the glyph g at the coordinate t, between
// those of g and those of the glyph o of the master on the side of t.
func anchorsAt(g, o glyphs.Glyph, t float64) []glyphs.Anchor {
	if len(g.Anchors) != len(o.Anchors) {
		return g.Anchors
	}
	out := make([]glyphs.Anchor, len(g.Anchors))
	for i, a := range g.Anchors {
		b := o.Anchors[i]
		if a.Class != b.Class {
			return g.Anchors
		}
		out[i] = glyphs.Anchor{
			Class: a.Class,
			X:     Value([3]float64{b.X, a.X, b.X}, t),
			Y:     Value([3]float64{b.Y, a.Y, b.Y}, t),
		}
	}
	return out
}

// At returns the parameters and the glyphs of the font at the design size.
// At the sizes of the masters these are those of the master; between them the
// glyphs are those of Instance, and the parameters are those which the factors
// give, each interpolated from the identity to the factors of the master on
// the side of the size, by the share of the way on the axis.
func (f *Family) At(size float64) (design.Params, []glyphs.Glyph) {
	t := f.Axis.Coordinate(size)
	k := 1
	switch t {
	case -1:
		k = 0
	case 1:
		k = 2
	}
	if t == 0 || k != 1 {
		return f.Params[k], f.Masters[k]
	}
	m, s := Share(t)
	end := f.rules.Small
	if m == 2 {
		end = f.rules.Large
	}
	id := Identity()
	var mix Factors
	a, b, c := reflect.ValueOf(id), reflect.ValueOf(end), reflect.ValueOf(&mix).Elem()
	for i := range c.NumField() {
		x, y := a.Field(i).Float(), b.Field(i).Float()
		c.Field(i).SetFloat(x + s*(y-x))
	}
	inst := f.Instance(size)
	gs := make([]glyphs.Glyph, len(inst))
	for i, g := range inst {
		gs[i] = g.Glyph
	}
	return From(f.base, mix), gs
}
