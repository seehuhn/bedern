// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/italic"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
	"seehuhn.de/go/bedern/internal/outline"
	"seehuhn.de/go/bedern/internal/stroke"
)

// The script capitals: one alphabet of calligraphic capitals, which serves
// as \mathcal (the slots 0x41 to 0x5A of OMS) and as the script capitals of
// unicode-math (U+1D49C to U+1D4B5 with the eleven of the Letterlike
// Symbols).  Each letter is drawn upright from strokes of the pen of the
// italic, made larger by the stem of the capitals over the stem of the
// lowercase, sheared by the slant of the italic and given its side spaces
// from its ink.

// scriptScale is the size of the pen of the script capitals over the pen of
// the lowercase of the italic, as a share of the stem of the italic
// capitals over the stem of the lowercase.
const scriptScale = 0.82

// scriptWide is the factor by which the drawings of the regular are made
// wider before they are sheared.
const scriptWide = 1.08

// scriptWidePerStem is the width over which one more unit of stem widens a
// letter of the bold by one unit: about the width of a letter over the
// number of its thick strokes.
const scriptWidePerStem = 400

// A scriptPen holds what the drawings of the script capitals share: the pen,
// the slant and the heights.
type scriptPen struct {
	nib      *stroke.Nib
	num, den int
	H, O     float64 // the cap height and the overshoot of the capitals
	X, D     float64 // the x-height and the descender
	thin     float64 // the minor axis of the pen
	thick    float64 // the major axis of the pen
	drop     float64 // the width of a teardrop
	hair     float64 // the thickness of the hairlines
	wide     float64 // the factor by which the drawings are made wider
	lo       italic.Params
	sc       float64       // the size of the parts of the italic lowercase which the capitals take over
	geo      italic.Params // the lowercase of the regular, whose parts reach as far in both weights
	gs       float64       // the size of the parts of geo
	k        float64       // the slant
	stem     float64       // the stem, horizontally in the italic
}

// newScriptPen returns the pen of the script capitals of the italic set
// and the upright parameters p.
func newScriptPen(set italicSet, p design.Params) scriptPen {
	lo := set.asm.Lower
	s := scriptScale * set.asm.Caps.CapStem / lo.Stem
	reg := italicSets[0]().asm
	sReg := scriptScale * reg.Caps.CapStem / reg.Lower.Stem
	k := float64(lo.SlantNum) / float64(lo.SlantDen)
	a := lo.Stress * math.Pi / 180
	nib := &stroke.Nib{Major: lo.Curve * s, Minor: lo.Thin * s,
		Angle: math.Atan2(math.Sin(a), math.Cos(a)+k*math.Sin(a)) * 180 / math.Pi}
	return scriptPen{
		nib: nib, num: lo.SlantNum, den: lo.SlantDen,
		H: p.CapHeight, O: p.OvershootUpper, X: p.XHeight, D: p.Descender,
		thin: nib.Minor, thick: nib.Major,
		drop: 2.1 * nib.Minor,
		hair: nib.Minor,
		wide: scriptWide * (1 + scriptScale*(set.asm.Caps.CapStem-reg.Caps.CapStem)/scriptWidePerStem),
		lo:   lo, sc: s, k: k, stem: 2 * math.Round(lo.Stem*s/2),
		geo: reg.Lower, gs: sReg,
	}
}

// across returns the thickness at right angles of a stem w wide
// horizontally in the italic.
func (f scriptPen) across(w float64) float64 { return w / math.Sqrt(1+f.k*f.k) }

// lat returns the height y moved to the nearest multiple of the
// denominator of the slant, where the lines of the slant pass through
// whole units.
func (f scriptPen) lat(y float64) float64 { return float64(f.den) * math.Round(y/float64(f.den)) }

// vertical is the direction, upright, of a stroke which runs straight down
// in the italic.
func (f scriptPen) vertical() float64 { return -90 + math.Atan(f.k)*180/math.Pi }

// stemNode returns a node of a straight stem whose centre line passes
// through x at the height y, travelling down.
func (f scriptPen) stemNode(x, y float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: -90, W: f.across(f.stem)}
}

// vertNode returns the node where a curve which leaves or enters a stem
// whose centre line stands at c, at the height ys, runs vertically in the
// italic, at the height y (the vertNode of the italic).
func (f scriptPen) vertNode(c, ys, y float64) stroke.Node {
	return stroke.Node{P: pt(c-(y-ys)/12, y), Dir: f.vertical(), K: stroke.Auto, W: f.across(f.stem), DW: 0}
}

// stemExit returns the nodes of the foot of a stem whose centre stands at c
// which turns at the baseline to the right into a hairline: the exit of the
// italic, made exitScale times as large, ending in a cut.
func (f scriptPen) stemExit(c float64) []stroke.Node {
	p, s, gs, e := f.lo, f.sc, f.gs, exitScale
	turn := f.lat(e * p.ExitTurn * s)
	return []stroke.Node{
		f.stemNode(c, turn),
		f.vertNode(c, turn, f.lat(e*p.ExitVert*s)),
		{P: pt(c+e*f.geo.ExitLowShift*gs, -p.Overshoot+p.ExitLowW*s/2), Dir: 0, K: stroke.Auto, W: p.ExitLowW * s, DW: p.ExitLowDW},
		{P: pt(c+f.stem/2+e*f.geo.ExitReach*gs-p.ExitEndW*s/2, e*p.ExitTipHeight*s-p.ExitEndW*s/2), Dir: p.ExitAngle, K: p.ExitEndK / (e * s), W: p.ExitEndW * s, DW: 0},
	}
}

// stemFoot returns the nodes of the foot of a stem whose centre stands at
// c which turns at the baseline to the left and rises into a teardrop: the
// exit of the italic turned about the stem, its turn footTurn times as
// high and its lowest point footShift times as far out.
func (f scriptPen) stemFoot(c float64) []stroke.Node {
	p, s, g, gs := f.lo, f.sc, f.geo, f.gs
	turn := f.lat(footTurn * p.ExitTurn * s)
	low := c - footShift*g.ExitLowShift*gs
	return []stroke.Node{
		f.stemNode(c, turn),
		{P: pt(low, -p.Overshoot+p.ExitLowW*s/2), Dir: 180, K: stroke.Auto, W: p.ExitLowW * s, DW: -p.ExitLowDW},
		f.dropEnd(low-footReach*g.Thin*gs, 0.8*g.ExitTipHeight*gs, footDropDir, f.drop),
	}
}

// The foot: how much higher its turn and how much farther out its lowest
// point lie than those of the exit of the italic, how far its teardrop
// reaches beyond the lowest point, in thin strokes of the italic, and the
// direction in which the stroke runs into the teardrop.
const (
	footTurn    = 1.4
	footShift   = 1.5
	footReach   = 1.6 * 2.1
	footDropDir = 125
)

// stemEntry returns the nodes of the entry of the italic, made larger, into
// the top of a stem whose centre stands at c, from a teardrop at its start.
func (f scriptPen) stemEntry(c float64) []stroke.Node {
	p, s, g, gs, H := f.lo, f.sc, f.geo, f.gs, f.H
	edge := c - f.stem/2
	return []stroke.Node{
		f.dropStart(edge-g.EntryReach*gs, H+(p.EntryLow-p.XHeight)*s, p.EntryStartDir, f.drop),
		{P: pt(edge+g.EntryTopShift*gs, H+(p.EntryTop-p.XHeight-p.EntryTopW/2)*s), Dir: 0, K: stroke.Auto, W: p.EntryTopW * s, DW: stroke.Auto},
		f.vertNode(c, f.lat(H-p.EntryJoin*s), f.lat(H-p.EntryVert*s)),
		f.stemNode(c, f.lat(H-p.EntryJoin*s)),
	}
}

// n returns a node at (x, y) travelling in the direction dir, with the
// thickness of the pen.
func (f scriptPen) n(x, y, dir float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: stroke.Auto, DW: stroke.Auto}
}

// nw returns a node w thick.
func (f scriptPen) nw(x, y, dir, w float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: w, DW: stroke.Auto}
}

// ns returns a node of a straight part.
func (f scriptPen) ns(x, y, dir float64) stroke.Node {
	nd := f.n(x, y, dir)
	nd.K = 0
	return nd
}

// dropStart returns the first node of a stroke which starts in a teardrop
// of the width w centred at (x, y), the stroke leaving it in the direction
// dir; dropEnd the last node of a stroke which ends in one.  The stroke ends
// in a round end there (dropped).
func (f scriptPen) dropStart(x, y, dir, w float64) stroke.Node {
	r := w / 2
	return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: w, DW: 0,
		Edge: &stroke.EdgeK{Right: 0.8 / r, Left: -0.8 / r}}
}

func (f scriptPen) dropEnd(x, y, dir, w float64) stroke.Node {
	r := w / 2
	return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: w, DW: 0,
		Edge: &stroke.EdgeK{Right: 0.8 / r, Left: -0.8 / r}}
}

// hairEnd returns the last node of a stroke which thins to a hairline
// end, cut at right angles.
func (f scriptPen) hairEnd(x, y, dir float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: 0.8 * f.thin, DW: stroke.Auto}
}

// The ends of the strokes.
var (
	scRound  = stroke.End{Kind: stroke.Round}
	scCut    = stroke.End{Kind: stroke.Cut}
	scHidden = stroke.End{Kind: stroke.Cut, Hidden: true}
)

// st returns a stroke of the pen along the nodes.
func (f scriptPen) st(start, end stroke.End, nodes ...stroke.Node) stroke.Stroke {
	n := len(nodes)
	// A stroke ends round only in a teardrop; else it ends in a cut, as the
	// entries and exits of the italic do: a round end would turn from the
	// straight edge into a radius of half the stroke.
	if start.Kind == stroke.Round && nodes[0].Edge == nil && nodes[0].W < f.drop {
		start = scCut
	}
	if end.Kind == stroke.Round && nodes[n-1].Edge == nil && nodes[n-1].W < f.drop {
		end = scCut
	}
	return stroke.Stroke{Nib: f.nib, Nodes: nodes, Start: start, End: end}
}

// A scriptLetter is one of the script capitals: its code point, the Latin
// capital whose math kerns and accent rules it follows, its drawing and its
// side spaces from the ink, left and right (see scriptSides).
type scriptLetter struct {
	r           rune
	like        string
	draw        func(f scriptPen) []stroke.Stroke
	left, right float64
}

// scriptForm is a built script capital.
type scriptForm struct {
	Glyph
	Warnings []string // the warnings of the stroke tool
}

// buildScript builds the script capital l with the pen f.
func buildScript(f scriptPen, l scriptLetter) (scriptForm, error) {
	out := scriptForm{}
	out.Name, out.Rune, out.Class, out.Like = glyphName(l.r), l.r, Ord, l.like
	sl := stroke.Letter{Strokes: scriptStrokes(f, l)}
	res, err := sl.Build()
	if err != nil {
		return out, fmt.Errorf("script %s: %w", l.like, err)
	}
	out.Warnings = res.Warnings
	path := res.Path().Round()
	path, adv := scriptSides(path, l.left, l.right)
	out.Path, out.Advance = clearOfBrackets(withinOverhang(path, adv))
	g := glyphs.Glyph{Name: out.Name, Rune: out.Rune, Advance: out.Advance, Path: out.Path}
	out.Italic = assembly.ItalicCorrection(g, icPad)
	out.Attach, out.Attached = accentAttachment("A", out.Path), true
	out.Kern = mathKerns(l.like, out.Path, out.Advance)
	return out, nil
}

// scriptCapitals returns the code points of the script capitals A to Z.
func scriptCapitals() []rune {
	out := make([]rune, len(scriptLetters))
	for i, l := range scriptLetters {
		out[i] = l.r
	}
	return out
}

// scriptSides returns the path moved so that its ink starts at left, and
// the advance which leaves right after its ink in the lower part of its
// height, given by scriptSideZone, all to whole units.  The ink above may
// overhang the advance by up to scriptOverhang and makes the italic
// correction.
func scriptSides(p outline.Path, left, right float64) (outline.Path, float64) {
	x0, y0, x1, y1 := p.BBox()
	_, hi := inkSpan(p, y0, y0+scriptSideZone*(y1-y0))
	dx := math.Round(left - x0)
	return shifted(p, dx, 0), math.Round(math.Max(hi+right, x1-scriptOverhang) + dx)
}

// scriptSideZone is the part of the height, from the bottom of the ink,
// whose ink lies within the advance; ink above it may overhang the advance
// and makes the italic correction.
const scriptSideZone = 0.6

// scriptOverhang is how far the ink above scriptSideZone may reach beyond
// the advance.
const scriptOverhang = 20

// scriptStrokes returns the strokes of the script letter l, sheared unless
// the letter stands upright.
func scriptStrokes(f scriptPen, l scriptLetter) []stroke.Stroke {
	if scriptLowercase[l.r] {
		f = f.lowercase()
	}
	if scriptUpright[l.r] {
		f.nib = &stroke.Nib{Major: f.nib.Major, Minor: f.nib.Minor, Angle: f.lo.Stress}
		var out []stroke.Stroke
		for _, s := range l.draw(f) {
			out = append(out, widened(s, f.wide))
		}
		return out
	}
	var out []stroke.Stroke
	for _, s := range l.draw(f) {
		out = append(out, widened(s, f.wide).ShearedRatio(f.num, f.den))
	}
	return out
}

// widened returns the stroke stretched horizontally by the factor w: its
// nodes move away from the origin, and their directions, curvatures and
// rates of change of the thickness follow, so that the centre line is the
// stretched one.  The thicknesses stay.
func widened(s stroke.Stroke, w float64) stroke.Stroke {
	s.Nodes = slices.Clone(s.Nodes)
	for i := range s.Nodes {
		nd := &s.Nodes[i]
		r := nd.Dir * math.Pi / 180
		ex, ey := w*math.Cos(r), math.Sin(r)
		g := math.Hypot(ex, ey)
		nd.P.X *= w
		nd.Dir += math.Remainder(math.Atan2(ey, ex)*180/math.Pi-nd.Dir, 360)
		if !math.IsNaN(nd.K) {
			nd.K *= w / (g * g * g)
		}
		if nd.Edge != nil {
			nd.Edge = &stroke.EdgeK{Right: nd.Edge.Right * w / (g * g * g), Left: nd.Edge.Left * w / (g * g * g)}
		}
		if !math.IsNaN(nd.DW) {
			nd.DW /= g
		}
		nd.DDW /= g * g
	}
	return s
}

// scriptFormsBy holds the script capitals of each set, made once.
var scriptFormsBy = [2]func() ([]scriptForm, error){
	sync.OnceValues(func() ([]scriptForm, error) { return buildScriptForms(italicSets[0](), design.Regular()) }),
	sync.OnceValues(func() ([]scriptForm, error) { return buildScriptForms(italicSets[1](), design.Bold()) }),
}

func buildScriptForms(set italicSet, p design.Params) ([]scriptForm, error) {
	f := newScriptPen(set, p)
	ls := append(slices.Clone(scriptLetters), scriptSpecials...)
	out := make([]scriptForm, len(ls))
	errs := make([]error, len(out))
	var wg sync.WaitGroup
	for i, l := range ls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i], errs[i] = buildScript(f, l)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// scriptGlyphs returns the glyphs of the script capitals of the set s.
func scriptGlyphs(s italicSet) ([]Glyph, error) {
	fs, err := scriptFormsBy[s.index()]()
	if err != nil {
		return nil, err
	}
	out := make([]Glyph, len(fs))
	for i, f := range fs {
		out[i] = f.Glyph
	}
	return out, nil
}

// exitScale is how much larger the exits and feet of the capitals are
// than the exit of the italic.
const exitScale = 1.25
