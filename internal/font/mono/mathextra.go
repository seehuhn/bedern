// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/outline"
)

// The glyphs of Bedern Math beyond the upright ones: the script capitals
// and the alef (mathfont.ScriptGlyphs), the double-struck k and the
// flattened parentheses (mathfont.DoubleStruckK, FlatParentheses), drawn from the parameters of
// the monospace and centred in the cell.  The bold script capitals are the
// script capitals of the bold monospace.

// extraMath lists the code points of this file, with the code point of the
// glyph of the maths font each is made from, whether it is taken from the
// bold, whether it is drawn from the outline of the regular instead, which
// is narrower, at the weight of the glyph it is taken from, and the number
// of curls which the weight may join to the strokes they face: the curl of
// ℒ, which the narrowing brings within the weight of its stem, closes to a
// loop.
var extraMath = map[rune]struct {
	from        rune
	bold, light bool
	eyes        int
}{
	0x1D49C: {from: 0x1D49C}, 0x1D49E: {from: 0x1D49E}, 0x1D4A2: {from: 0x1D4A2},
	0x1D4AA: {from: 0x1D4AA}, 0x1D4AB: {from: 0x1D4AB}, 0x1D4AE: {from: 0x1D4AE, light: true},
	0x1D4B0: {from: 0x1D4B0}, 0x1D4B1: {from: 0x1D4B1}, 0x2112: {from: 0x2112, eyes: 1},
	0x212C: {from: 0x212C}, 0x2131: {from: 0x2131}, 0x2135: {from: 0x2135, light: true},
	0x1D4D5: {from: 0x2131, bold: true}, 0x1D4D8: {from: 0x2110, bold: true}, 0x1D4DD: {from: 0x1D4A9, bold: true},
	0x1D4DE: {from: 0x1D4AA, bold: true}, 0x1D4DF: {from: 0x1D4AB, bold: true}, 0x1D4E4: {from: 0x1D4B0, bold: true},
	0x1D4E7: {from: 0x1D4B3, bold: true, light: true},
	0x1D55C: {from: 0x1D55C},
	0x27EE:  {from: 0x27EE}, 0x27EF: {from: 0x27EF},
}

// The weight of a letter of the maths font whose counters the weight would
// close is made lighter by ScriptLighter of it at a time, down to
// ScriptLightest (lighterFit).
const (
	ScriptLighter  = 0.01
	ScriptLightest = 0.65
)

// extraSet holds the extra glyphs of the maths font for one set of rules.
type extraSet struct {
	once sync.Once
	m    map[rune]mathfont.Glyph
	err  error
}

// extraSets holds the extraSet of each set of rules.
var extraSets sync.Map

// extraGlyph returns the glyph of the maths font for the code point c,
// drawn with the parameters of the monospace of the rules r.
func extraGlyph(c rune, r Rules) (mathfont.Glyph, error) {
	v, _ := extraSets.LoadOrStore(r, &extraSet{})
	e := v.(*extraSet)
	e.once.Do(func() {
		// The script capitals do not depend on the parameters beyond the
		// choice of the bold; the flattened parentheses do.  The
		// double-struck k is drawn by dsK.
		p := Params(r)
		e.m = map[rune]mathfont.Glyph{}
		gs, err := mathfont.ScriptGlyphs(p)
		if err != nil {
			e.err = err
			return
		}
		ds, err := mathfont.FlatParentheses(p)
		if err != nil {
			// The flattened parentheses of the maths font cannot be
			// drawn with the parameters of the bold: the bold takes
			// those of the regular.
			ds, err = mathfont.FlatParentheses(Params(Default()))
		}
		if err != nil {
			e.err = err
			return
		}
		gs = append(gs, ds...)
		for _, g := range gs {
			if g.Rune != 0 && len(g.Path) > 0 {
				e.m[g.Rune] = g
			}
		}
	})
	if e.err != nil {
		return mathfont.Glyph{}, e.err
	}
	g, ok := e.m[c]
	if !ok {
		return g, fmt.Errorf("mono: the maths font has no U+%04X", c)
	}
	return g, nil
}

func init() {
	for c, f := range extraMath {
		mathRunes = append(mathRunes, c)
		name := mathName(c)
		drawings[name] = func(b design.Params, r Rules) Glyph { return fitExtra(name, c, f.from, f.bold, f.light, f.eyes, b, r) }
	}
}

// fitExtra builds the glyph name for the code point c from the glyph of the
// maths font for from, of the bold if bold is set, and centres it in the
// cell.  The letters stand at the heights of the monospace, narrowed to the
// cell where they are wider, with the weight of their drawing, which the
// narrowing would lighten (letterFit): the script capitals and the alef at
// the cap height, the double-struck k at its own height (dsK).  The bold
// script capitals are the script capitals of the bold, in the bold made
// heavier by as much again; those marked light in extraMath are drawn from
// the outline of the regular at that weight.  The script capitals of the
// bold have the heights of those of the regular.  The flattened parentheses are
// made smaller as a whole where they are wider than the cell.
func fitExtra(name string, c, from rune, bold, light bool, eyes int, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: c, Advance: r.Advance}, Params: b}
	src := r
	if bold {
		src = BoldDefault()
	}
	if c == 0x1D55C {
		if l, ok := r.lightest(); ok {
			// The doubled stem takes the lightest weights (lightest).
			return dsK(name, c, paramsOf(l), l)
		}
		return dsK(name, c, b, r)
	}
	mg, err := extraGlyph(from, src)
	if err != nil {
		out.Err = err
		return out
	}
	path := mg.Path
	limit := r.Advance - 2*r.MinSide
	switch c {
	case 0x27EE, 0x27EF:
		if inkWidth(path) > limit {
			path = scaledTo(path, limit, false)
			out.Target = limit
		}
		// The bold draws them with the parameters of the regular.
		return boldened(placedMath(out, path, r), b, r)
	default:
		if bold && r.Bold {
			// The bold script capitals of the bold are their drawings
			// in the regular made heavier (boldScript).
			path, err = boldScript(c, r)
			break
		}
		w := strokeWeight(path)
		if light {
			// The narrower drawing of the regular, made as heavy.
			reg, err := extraGlyph(from, Default())
			if err != nil {
				out.Err = err
				return out
			}
			path, src = reg.Path, Default()
		}
		if !bold && !light {
			// The heights of the letter of the regular.
			reg, err := extraGlyph(from, Default())
			if err != nil {
				out.Err = err
				return out
			}
			k := Params(Default()).CapHeight / Default().base().CapHeight * src.base().CapHeight / b.CapHeight
			_, y0, _, y1 := reg.Path.BBox()
			path = keptHeights(path, y0*k, y1*k)
		}
		path, out.Step, out.StepErr, err = lighterFit(path, b.CapHeight, src.base().CapHeight, w, eyes, r)
	}
	if err != nil {
		out.Err = err
		return out
	}
	out.Target = limit
	out.Path = path
	out.Ink = inkWidth(path)
	return out
}

// boldScript returns the bold script capital c of the bold: its drawing
// in the regular made heavier by the share of boldScriptShare of the
// difference by which the script capitals of the bold are heavier than
// those of the regular, where the move closes nothing (keptOpen), or the
// drawing itself.
func boldScript(c rune, r Rules) (outline.Path, error) {
	q, err := boldScriptShare(r)
	if err != nil {
		return nil, err
	}
	if path, err := boldScriptAt(c, q, r); err == nil {
		return path, nil
	}
	// Where even the drawing of the regular does not pass in the cell
	// of the bold, the bold takes it as it is.
	f := extraMath[c]
	drawn := fitExtra(mathName(c), c, f.from, f.bold, f.light, f.eyes, Params(Default()), Default())
	return drawn.Path, drawn.Err
}

// boldScriptAt returns the bold script capital c of the bold with the share
// q of the extra weight, or an error where the move closes a counter of its
// drawing in the regular or leaves a white narrower than that drawing has
// it, or than the clearance floor.
func boldScriptAt(c rune, q float64, r Rules) (outline.Path, error) {
	b := boldScriptBaseOf(c, r)
	if b.err != nil {
		return nil, b.err
	}
	return letterFit(b.path, 1, 1, b.weight*(1+q*(b.heavy-1)), 0, b.least, r)
}

// A boldScriptBase holds what boldScriptAt takes from the drawings of a
// bold script capital, the same for every share: the drawing of the regular
// in the cell (shared, not to be changed), its stroke weight, how much
// heavier the capital of the bold is than that of the regular, and the
// least white of the move.
type boldScriptBase struct {
	once                 sync.Once
	path                 outline.Path
	weight, heavy, least float64
	err                  error
	panicVal             any
}

type boldScriptKey struct {
	c rune
	r Rules
}

// boldScriptBases holds the boldScriptBase of each capital and set of rules.
var boldScriptBases sync.Map

// boldScriptBaseOf returns the boldScriptBase of the capital c for the rules
// r, made once.
func boldScriptBaseOf(c rune, r Rules) *boldScriptBase {
	v, _ := boldScriptBases.LoadOrStore(boldScriptKey{c, r}, &boldScriptBase{})
	b := v.(*boldScriptBase)
	b.once.Do(func() {
		defer func() { b.panicVal = recover() }()
		f := extraMath[c]
		src, err := extraGlyph(f.from, BoldDefault())
		if err != nil {
			b.err = err
			return
		}
		reg, err := extraGlyph(f.from, Default())
		if err != nil {
			b.err = err
			return
		}
		drawn := fitExtra(mathName(c), c, f.from, f.bold, f.light, f.eyes, Params(Default()), Default())
		if drawn.Err != nil {
			b.err = drawn.Err
			return
		}
		b.path = drawn.Path
		b.weight = strokeWeight(drawn.Path)
		b.heavy = strokeWeight(src.Path) / strokeWeight(reg.Path)
		floor := design.ClearanceFloor(paramsOf(r))
		b.least = math.Min(floor, minWhite(drawn.Path)) - SlitSlack
	})
	if b.panicVal != nil {
		panic(b.panicVal)
	}
	return b
}

// boldScriptShare returns the share of the extra weight of the bold which
// the bold script capitals of the bold take, one for all of them: the most,
// in steps of ShareStep, at which none of them closes a white of its
// drawing in the regular (boldScriptAt); at 0 they are those drawings.
func boldScriptShare(r Rules) (float64, error) {
	v, _ := boldScriptShares.LoadOrStore(r, &shareSet{})
	s := v.(*shareSet)
	s.once.Do(func() {
		// The capitals are searched side by side; each stops where its next
		// step would pass the least share found so far, which leaves the
		// least share as it is.
		var cs []rune
		for c, f := range extraMath {
			if f.bold {
				cs = append(cs, c)
			}
		}
		var mu sync.Mutex
		least := 1.0
		bound := func() float64 {
			mu.Lock()
			defer mu.Unlock()
			return least
		}
		sideBySide(len(cs), func(i int) {
			q := 0.0
			for q+ShareStep <= bound()+1e-9 {
				if _, err := boldScriptAt(cs[i], q+ShareStep, r); err != nil {
					break
				}
				q += ShareStep
			}
			mu.Lock()
			least = math.Min(least, q)
			mu.Unlock()
		})
		s.q = least
	})
	return s.q, s.err
}

// sideBySide calls f(0), ..., f(n-1) side by side and returns when all have
// returned.  If calls panic, it panics with the value of the first of them.
func sideBySide(n int, f func(i int)) {
	panics := make([]any, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			defer func() { panics[i] = recover() }()
			f(i)
		})
	}
	wg.Wait()
	for _, v := range panics {
		if v != nil {
			panic(v)
		}
	}
}

// ShareStep is the step of the share of boldScriptShare.
const ShareStep = 0.05

// boldScriptShares holds the shareSet of each set of rules.
var boldScriptShares sync.Map

// shareSet holds the share of boldScriptShare for one set of rules.
type shareSet struct {
	once sync.Once
	q    float64
	err  error
}

// dsK draws the double-struck k from the parameters of the k of the
// monospace fitted to the cell, narrowed to the cell with the weight of its
// strokes (letterFit).
func dsK(name string, c rune, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: c, Advance: r.Advance}, Params: b,
		Target: r.Advance - 2*r.MinSide}
	draw := func(r Rules) (outline.Path, float64, error) {
		k := Fit("k", b, r)
		return mathfont.DoubleStruckK(k.Params).Path, k.Ink, nil
	}
	path, _, err := draw(r)
	if err != nil {
		out.Err = err
		return out
	}
	if path, out.Step, out.StepErr, err = lighterFit(path, 1, 1, strokeWeight(path), 0, r); err != nil {
		out.Err = err
		return out
	}
	out.Path = path
	out.Ink = inkWidth(path)
	return out
}

// scaledTo returns the path, which is wider than limit, scaled about the
// middle of its ink to be limit wide: about the baseline as a whole, or only
// across if upright is set, which keeps the height.  The strokes are lighter
// by the factor.
func scaledTo(path outline.Path, limit float64, upright bool) outline.Path {
	x0, _, x1, _ := path.BBox()
	// A unit under the limit, for the rounding.
	k := (limit - 1) / (x1 - x0)
	ky := k
	if upright {
		ky = 1
	}
	cx := (x0 + x1) / 2
	return mapPath(path, func(p outline.Point) outline.Point {
		return outline.Point{X: cx + (p.X-cx)*k, Y: p.Y * ky}
	})
}

// lighterFit is letterFit at the weight w, or, where the weight closes a
// counter to specks of white, leaves a slit or a pocket, or leaves the ink
// wider than the cell, at a weight lighter
// by steps of ScriptLighter of it, down to ScriptLightest.  It returns the
// step and the failure at the weight w which made it step.  The move may
// close eyes curls to counters.
func lighterFit(path outline.Path, height, fromHeight, w float64, eyes int, r Rules) (outline.Path, int, error, error) {
	var first error
	for i := 0; ; i++ {
		k := 1 - float64(i)*ScriptLighter
		if k < ScriptLightest-1e-9 {
			return nil, 0, nil, fmt.Errorf("%w; and at every weight down to %v of it", first, ScriptLightest)
		}
		p, err := letterFit(path, height, fromHeight, w*k, eyes, 0, r)
		if err == nil && inkWidth(p) > r.Advance-2*r.MinSide {
			err = fmt.Errorf("mono: the ink is %.0f wide, wider than the cell", inkWidth(p))
		}
		if err == nil {
			if i == 0 {
				return p, 0, nil, nil
			}
			return p, i, first, nil
		}
		if first == nil {
			first = err
		}
	}
}
