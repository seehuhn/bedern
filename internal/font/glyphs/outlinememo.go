// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// A memo holds the results of a function by its argument, each computed once
// in a process; callers which ask while a result is computed wait for it.  A
// panic of the function is kept and raised again for every caller.
type memo[K comparable, V any] struct {
	m sync.Map // K -> *memoEntry[V]
}

type memoEntry[V any] struct {
	once     sync.Once
	v        V
	panicked bool
	panicVal any
}

// get returns f(k), calling f at most once for each k.
func (m *memo[K, V]) get(k K, f func() V) V {
	v, ok := m.m.Load(k)
	if !ok {
		v, _ = m.m.LoadOrStore(k, &memoEntry[V]{})
	}
	e := v.(*memoEntry[V])
	e.once.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				e.panicked, e.panicVal = true, r
			}
		}()
		e.v = f()
	})
	if e.panicked {
		panic(e.panicVal)
	}
	return e.v
}

// outlineMemo holds the outlines which Outline has drawn, by the name of the
// glyph and the parameters: the search of the monospaced fonts asks for many
// glyphs again with the same parameters, and the oblique fonts ask for the
// same glyphs as the upright ones.
var outlineMemo memo[outlineKey, drawn]

type outlineKey struct {
	name string
	p    design.Params
}

type drawn struct {
	path    outline.Path
	advance float64
}

// drawRemembered returns the outline and the advance width which e draws for
// p, drawing them at most once for each name and set of parameters.  The path
// is a copy, which the caller may change.
func drawRemembered(e entry, p design.Params) (outline.Path, float64) {
	d := outlineMemo.get(outlineKey{e.name, p}, func() drawn {
		path, adv := e.draw(p)
		return drawn{path, adv}
	})
	return copyPath(d.path), d.advance
}

// copyPath returns a copy of p which shares no memory with it.
func copyPath(p outline.Path) outline.Path {
	if p == nil {
		return nil
	}
	q := make(outline.Path, len(p))
	for i, c := range p {
		q[i] = outline.Contour{Start: c.Start, Segs: append([]outline.Segment(nil), c.Segs...)}
	}
	return q
}
