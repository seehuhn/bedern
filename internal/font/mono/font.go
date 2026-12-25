// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"seehuhn.de/go/bedern/internal/build"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
	"seehuhn.de/go/sfnt"
)

// Style is the style of the monospace font, Bedern Mono.
func Style(r Rules) design.Style {
	s := design.Style{Family: "Bedern Mono", Weight: 400}
	switch {
	case r.Bold && r.Oblique:
		s.Subfamily, s.Weight, s.Bold, s.Italic = "Bold Oblique", 700, true, true
	case r.Bold:
		s.Subfamily, s.Weight, s.Bold = "Bold", 700, true
	case r.Oblique:
		s.Subfamily, s.Italic = "Oblique", true
	default:
		s.Subfamily = "Regular"
	}
	s.PostScript = "BedernMono-" + strings.ReplaceAll(s.Subfamily, " ", "")
	return s
}

// candidates returns the names of the glyphs which the monospace tries to
// build: .notdef, the printable ASCII set and the glyphs of the regular
// beyond ASCII with a code point, without the combining marks, the
// ligatures and the glyphs which it leaves out (left).
func candidates() []string {
	out := append([]string{".notdef"}, ASCII...)
	for _, g := range regularNames() {
		if _, ok := left[g.Name]; !ok {
			out = append(out, g.Name)
		}
	}
	out = append(out, markNamesSorted()...)
	out = append(out, extraNames...)
	out = append(out, mathNames()...)
	return append(out, boxNames()...)
}

// Glyphs builds every glyph of the monospace for the rules r: .notdef, the
// printable ASCII set and the glyphs beyond ASCII which build and whose ink
// fits the cell, in this order.
func Glyphs(r Rules) []Glyph { return GlyphsOf(r, nil) }

// GlyphsOf is Glyphs with the glyphs beyond ASCII restricted to those which
// only names, unless it is nil; the ASCII glyphs which it does not name are
// then left empty.  It is for looking at a few glyphs without the cost of
// all.
func GlyphsOf(r Rules, only map[string]bool) []Glyph {
	gs, _ := glyphsOf(r, only, nil)
	return gs
}

// GlyphsStored is GlyphsOf with the placed glyphs kept in the store in the
// directory dir (store.go): the glyphs which it holds are read from it, and
// the others are placed and added to it, their fits from the table of fits
// in dir where they still hold.  It returns, sorted, the glyphs whose fits
// were searched.  Only one call runs at a time.
func GlyphsStored(r Rules, only map[string]bool, dir string) ([]Glyph, []string, error) {
	gs, searched, _, err := glyphsStored(r, only, dir)
	return gs, searched, err
}

// Build returns the glyphs of the monospace font for the rules r, all of
// them.  If dir is not empty, the glyphs are kept in the store in dir
// (GlyphsStored).  If a glyph fails to build, or does not fit the cell, Build
// returns an error which names the glyphs.
func Build(r Rules, dir string) ([]Glyph, error) {
	var (
		gs      []Glyph
		dropped []string
		err     error
	)
	if dir == "" {
		gs, dropped = glyphsOf(r, nil, nil)
	} else if gs, _, dropped, err = glyphsStored(r, nil, dir); err != nil {
		return nil, err
	}
	if len(dropped) > 0 {
		return nil, fmt.Errorf("mono: %d glyphs do not build: %s", len(dropped), strings.Join(dropped, " "))
	}
	return gs, nil
}

// glyphsStored is GlyphsStored which also returns the names of the glyphs
// which are left out because they do not build (glyphsOf).
func glyphsStored(r Rules, only map[string]bool, dir string) ([]Glyph, []string, []string, error) {
	s, err := openStore(dir, upright(r))
	if err != nil {
		return nil, nil, nil, err
	}
	t, err := openFitTable(dir)
	if err != nil {
		return nil, nil, nil, err
	}
	if !fitStore.CompareAndSwap(nil, t) {
		return nil, nil, nil, fmt.Errorf("mono: GlyphsStored runs twice at a time")
	}
	gs, dropped := glyphsOf(r, only, s)
	fitStore.Store(nil)
	var searched []string
	for name := range t.searched {
		searched = append(searched, name)
	}
	slices.Sort(searched)
	if err := t.save(); err != nil {
		return nil, nil, nil, err
	}
	return gs, searched, dropped, s.save()
}

// upright returns the rules r without the slant.
func upright(r Rules) Rules {
	r.Oblique, r.Slant = false, 0
	return r
}

// glyphsOf is GlyphsOf with the store s, if it is not nil.  The glyphs are
// placed by the upright rules and slanted afterwards.  It also returns the
// names of the glyphs which are left out because they fail to build, are
// placeholders or do not fit the cell, and of the glyphs of ASCII which fail.
func glyphsOf(r Rules, only map[string]bool, s *store) ([]Glyph, []string) {
	u := upright(r)
	b := Params(u)
	names := candidates()
	if only != nil {
		keep := append([]string{}, names[:1+len(ASCII)]...)
		for _, n := range names[1+len(ASCII):] {
			if only[n] {
				keep = append(keep, n)
			}
		}
		names = keep
	}
	all := placeAll(&memo{}, s, names, b, u, func(i int, name string) bool {
		// Looking at a few glyphs: the ASCII glyphs stay empty.
		return only != nil && i <= len(ASCII) && !only[name]
	})
	out := all[:1+len(ASCII)]
	var dropped []string
	for _, g := range all[:1+len(ASCII)] {
		if g.Err != nil && !(r.Draft && checkOnly(g)) {
			dropped = append(dropped, g.Name)
		}
	}
	for _, g := range all[1+len(ASCII):] {
		if (g.Err == nil || r.Draft && checkOnly(g)) && !g.Placeholder && (fitsCell(g, r) || isBox(g.Name)) {
			out = append(out, g)
		} else if only == nil {
			dropped = append(dropped, g.Name)
		}
	}
	setAnchors(out, b, r)
	if r.Oblique {
		slant(out, b, r)
	}
	for i := range out {
		out[i].Path = tidy(out[i].Path)
	}
	return out, dropped
}

// SliverArea is the area below which a contour is a leftover of a union or
// an offset, invisible and dropped (tidy).
const SliverArea = 30.0

// tidy returns the path without its segments of no length and without the
// contours of less than SliverArea, which the unions and the moves of the
// emboldening leave.
func tidy(path outline.Path) outline.Path {
	if path == nil {
		return nil
	}
	out := make(outline.Path, 0, len(path))
	for _, c := range path {
		d := outline.Contour{Start: c.Start}
		prev := c.Start
		for _, sg := range c.Segs {
			if sg.P3 == prev && (!sg.IsCurve || sg.P1 == prev && sg.P2 == prev) {
				continue
			}
			d.Segs = append(d.Segs, sg)
			prev = sg.P3
		}
		if len(d.Segs) > 0 && math.Abs(d.SignedArea()) >= SliverArea {
			out = append(out, d)
		}
	}
	return out
}

// ObliqueTildeShift is how far the tilde of the oblique stands right of where
// the slant puts it, on a letter and as the combining mark: negative, to the
// left.
const ObliqueTildeShift = -20

// slant slants the glyphs for the oblique, but for the box drawings and
// blocks, which join their neighbours above and below, and moves the tilde
// by ObliqueTildeShift.
func slant(gs []Glyph, b design.Params, r Rules) {
	for i := range gs {
		g := &gs[i]
		if isBox(g.Name) {
			continue
		}
		g.Path = oblique(*g, b, r)
		switch c, ok := composed()[g.Name]; {
		case g.Name == "tildecomb" || g.Name == "tildecomb.case":
			g.Path = shift(g.Path, ObliqueTildeShift)
		case ok && c.Mark == "tilde" && !c.Joined:
			// The tilde is the contours above the base.
			top := b.XHeight
			if unicode.IsUpper(g.Rune) {
				top = b.CapHeight
			}
			out := make(outline.Path, len(g.Path))
			for k, d := range g.Path {
				out[k] = d
				if _, y0, _, _ := (outline.Path{d}).BBox(); y0 > top {
					out[k] = shift(outline.Path{d}, ObliqueTildeShift)[0]
				}
			}
			g.Path = out
		}
	}
}

// Missing returns, for the glyphs of the regular beyond ASCII which the
// monospace does not build, the reason: left out, failing, or too wide.
func Missing(r Rules) map[string]string {
	b := Params(r)
	m := &memo{}
	out := map[string]string{}
	names := append([]string{}, candidates()[1+len(ASCII):]...)
	for _, g := range regularNames() {
		if _, ok := left[g.Name]; ok {
			names = append(names, g.Name)
		}
	}
	placed := placeAll(m, nil, names, b, r, func(_ int, name string) bool {
		_, ok := left[name]
		return ok
	})
	for i, name := range names {
		if why, ok := left[name]; ok {
			out[name] = why
			continue
		}
		mg := placed[i]
		switch {
		case r.Draft && checkOnly(mg) && fitsCell(mg, r):
		case mg.Err != nil:
			out[name] = mg.Err.Error()
		case !fitsCell(mg, r) && !isBox(name):
			x0, _, x1, _ := mg.Path.BBox()
			out[name] = fmt.Sprintf("too wide for the cell: ink %.0f, sides %.0f and %.0f", x1-x0, x0, r.Advance-x1)
		}
	}
	return out
}

// placeAll places the glyphs names side by side, with the memo m, but for
// those for which skip is true, which stay empty.  The store s, if it is not
// nil, gives the glyphs it holds and takes the others.
func placeAll(m *memo, s *store, names []string, b design.Params, r Rules, skip func(i int, name string) bool) []Glyph {
	all := make([]Glyph, len(names))
	gate := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			if skip(i, name) {
				all[i] = Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance, Path: outline.Path{}}}
				return
			}
			if s != nil {
				g, ok, err := s.get(name)
				if err != nil {
					s.fail(err)
				} else if ok {
					all[i] = g
					return
				}
			}
			all[i] = m.place(name, b, r)
			if s != nil {
				s.put(all[i])
			}
		}()
	}
	wg.Wait()
	return all
}

// place builds the glyph name: a drawing of the monospace where there is one
// (drawings), and otherwise the glyph of the regular's code fitted to the
// cell.
func place(name string, b design.Params, r Rules) Glyph {
	return placeWith(nil, name, b, r)
}

// memo holds the glyphs placed for one set of parameters and rules, so that
// the composed letters on one base share its fit.
type memo struct {
	mu sync.Mutex
	m  map[string]*memoEntry
}

type memoEntry struct {
	once sync.Once
	g    Glyph
}

// place is the function place, which places each name once.  A nil memo
// places every time.
func (m *memo) place(name string, b design.Params, r Rules) Glyph {
	if m == nil {
		return place(name, b, r)
	}
	m.mu.Lock()
	if m.m == nil {
		m.m = map[string]*memoEntry{}
	}
	e := m.m[name]
	if e == nil {
		e = &memoEntry{}
		m.m[name] = e
	}
	m.mu.Unlock()
	e.once.Do(func() { e.g = placeWith(m, name, b, r) })
	return e.g
}

func placeWith(m *memo, name string, b design.Params, r Rules) Glyph {
	g := drawn(m, name, b, r)
	if g.Err != nil {
		// The cell does not let the glyph pass at the weights of r: it
		// takes the heaviest lighter weights at which it passes.  (A bug
		// in a construction panics on: safely.)
		first := g.Err
		for i, l := range r.lighter() {
			if lg := drawn(nil, name, paramsOf(l), l); lg.Err == nil {
				g = lg
				g.Step, g.StepErr = i+1, first
				break
			}
		}
	}
	if g.Err == nil && g.Narrow != nil && g.Step > 0 {
		// A glyph which takes a lighter step takes the heaviest at
		// which it is not Narrow, where there is one.
		ls := r.lighter()
		for i := g.Step; i < len(ls); i++ {
			if lg := drawn(nil, name, paramsOf(ls[i]), ls[i]); lg.Err == nil && lg.Narrow == nil {
				narrow := g.Narrow
				g = lg
				g.Step, g.StepErr = i+1, narrow
				break
			}
		}
	}
	switch {
	case r.Draft && checkOnly(g):
		// A draft shows the drawn glyph whose only fault is a structural
		// check; the report names the fault.
	case direct(name):
		if g.Err != nil {
			// A glyph of its own code has no glyph of the regular to
			// stand in for it: it has no outline.
			g.Path = nil
		}
	case g.Err != nil || placeholders[name]:
		g.Path = placeholder(name, r)
		g.Advance = r.Advance
		g.Rune = runeOf(name)
		g.Placeholder = true
	}
	return g
}

// paramsCache holds the parameters of the rules which are not those of a font.
var paramsCache sync.Map

// paramsOf returns Params(l), computed once.
func paramsOf(l Rules) design.Params {
	if v, ok := paramsCache.Load(l); ok {
		return v.(design.Params)
	}
	p := Params(l)
	paramsCache.Store(l, p)
	return p
}

// direct says whether the glyph name is drawn by its own code, a maths
// glyph, a mark or a composed letter, which take no placeholder.
func direct(name string) bool {
	_, d := drawings[name]
	_, c := mathRuneOf()[name]
	_, k := composed()[name]
	return d || c || k || zeroWidth(name)
}

// drawn draws the glyph name for the parameters b and the rules r; a
// construction which refuses them fails with an error (safely).
func drawn(m *memo, name string, b design.Params, r Rules) (g Glyph) {
	err := safely("mono: glyph "+name, func() error {
		g = drawGlyph(m, name, b, r)
		return nil
	})
	if err != nil {
		g = Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Err: err}
	}
	return g
}

// drawGlyph draws the glyph name for the parameters b and the rules r.
func drawGlyph(m *memo, name string, b design.Params, r Rules) (g Glyph) {
	if d, ok := drawings[name]; ok {
		return d(b, r)
	}
	if c, ok := mathRuneOf()[name]; ok {
		return mathGlyph(m, name, c, b, r)
	}
	if zeroWidth(name) {
		return markGlyph(name, b, r)
	}
	if c, ok := composed()[name]; ok {
		g := compose(m, c, b, r)
		if sq, ok := squeezes[name]; !ok || g.Err == nil {
			return g
		} else {
			// The composed letter which is wider than the cell (ď, ĥ)
			// is narrowed as a whole.
			return fitSqueeze(name, sq, b, r)
		}
	}
	if ff, ok := fractionForms[name]; ok {
		g = fitFraction(name, ff, b, r)
	} else if ink, ok := evens[name]; ok {
		g = fitEven(name, ink, b, r)
	} else if sq, ok := boldSqueezes[name]; ok && r.Bold {
		g = fitSqueeze(name, sq, b, r)
	} else if sq, ok := squeezes[name]; ok {
		g = fitSqueeze(name, sq, b, r)
	} else if l, ok := like[name]; ok {
		g = fitLike(name, l, b, r)
	} else {
		g = Fit(name, b, r)
	}
	if noWidth[name] {
		g.Advance = 0
	}
	if filled[name] {
		g.Path = outermost(g.Path)
	}
	return g
}

// checkOnly says whether the only fault of g is that of a structural check,
// so that its outline is drawn.
func checkOnly(g Glyph) bool {
	return g.Err != nil && len(g.Path) > 0 && strings.Contains(g.Err.Error(), "check ")
}

// filled names the glyphs whose small zeros are filled in: in the cell
// the counters of the zeros of the per-mille signs, scaled down with their
// figures, are too small to read as rings.
var filled = map[string]bool{"perthousand": true, "uni2031": true}

// outermost returns the contours of path which lie inside no other: the
// path with its counters, and what stands in them, filled in.
func outermost(path outline.Path) outline.Path {
	var out outline.Path
	for i, c := range path {
		x0, y0, x1, y1 := outline.Path{c}.BBox()
		inside := false
		for j, d := range path {
			a0, b0, a1, b1 := outline.Path{d}.BBox()
			if j != i && a0 <= x0 && b0 <= y0 && a1 >= x1 && b1 >= y1 {
				inside = true
				break
			}
		}
		if !inside {
			out = append(out, c)
		}
	}
	return out
}

// noWidth names the glyphs which have no advance, by the coverage rule: the
// compound word marks, which are empty.
var noWidth = map[string]bool{"uni200C": true, "cwmcapital": true, "cwmascender": true}

// placeholders names the glyphs which the regular's code builds with the
// parameters of the monospace but in a wrong form, so that the monospace shows
// the glyph of the regular in their place.
var placeholders = map[string]bool{}

// placeholder returns the glyph of the regular, centred in the cell, which
// stands in the monospace for a glyph which does not build.
func placeholder(name string, r Rules) outline.Path {
	path, _, err := draw(name, r.base())
	if err != nil || len(path) == 0 {
		return nil
	}
	rounded := path.Round()
	x0, _, x1, _ := rounded.BBox()
	return shift(rounded, math.Round((r.Advance-x0-x1)/2))
}

// Font builds the monospace font from the glyphs gs, without kerning.  Every
// glyph has the advance of the cell, so that the font is marked as fixed
// pitch.  The oblique has the italic angle of its slant.
func Font(r Rules, gs []Glyph, now time.Time) (*sfnt.Font, error) {
	p := Params(r)
	var set []glyphs.Glyph
	for _, g := range gs {
		if g.Path == nil && g.Name != "space" {
			return nil, fmt.Errorf("mono: glyph %s has no outline", g.Name)
		}
		set = append(set, g.Glyph)
	}
	f, err := build.FontWith(p, Style(r), set, now, build.Options{NoKern: true})
	if err != nil {
		return nil, err
	}
	if !f.IsFixedPitch() {
		return nil, fmt.Errorf("mono: the font is not fixed pitch")
	}
	if r.Oblique {
		f.ItalicAngle = -math.Atan(r.Slant) * 180 / math.Pi
	}
	return f, nil
}
