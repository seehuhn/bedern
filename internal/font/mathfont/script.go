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
const scriptScale = 0.91

// scriptHair is the minor axis of the pen of the script capitals over that
// of the pen of the lowercase made scriptScale as large: the hairlines are
// heavier than the pen of the italic gives, for a lower contrast.
const scriptHair = 1.3

// scriptRoundEnd is the width over the stem from which the end of a stroke
// may be round (scriptPen.roundMin); a thinner end is cut.
const scriptRoundEnd = 0.8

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
	roundMin float64 // the width of the end of a stroke from which it may be round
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
	nib := &stroke.Nib{Major: lo.Curve * s, Minor: lo.Thin * s * scriptHair,
		Angle: math.Atan2(math.Sin(a), math.Cos(a)+k*math.Sin(a)) * 180 / math.Pi}
	return scriptPen{
		nib: nib, num: lo.SlantNum, den: lo.SlantDen,
		H: p.CapHeight, O: p.OvershootUpper, X: p.XHeight, D: p.Descender,
		thin: nib.Minor, thick: nib.Major,
		roundMin: scriptRoundEnd * 2 * math.Round(lo.Stem*s/2),
		hair:     nib.Minor,
		wide:     scriptWide * (1 + scriptScale*(set.asm.Caps.CapStem-reg.Caps.CapStem)/scriptWidePerStem),
		lo:       lo, sc: s, k: k, stem: 2 * math.Round(lo.Stem*s/2),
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
// c which turns at the baseline to the left into a ball (footBall): the
// exit of the italic turned about the stem, its turn footTurn times as
// high, its lowest point footReach beyond the left edge of the stem.
func (f scriptPen) stemFoot(c float64) []stroke.Node {
	turn := f.lat(footTurn * f.lo.ExitTurn * f.sc)
	return []stroke.Node{
		f.stemNode(c, turn),
		f.stalk(f.footLow(c), -f.O+f.hair/2, 180),
	}
}

// footLow returns the x of the lowest point of the centre line of the foot
// of a stem whose centre stands at c.
func (f scriptPen) footLow(c float64) float64 { return c - f.stem/2 - footReach*f.stem }

// footBall is the end of a stroke which ends in the foot of stemFoot.
func (f scriptPen) footBall() stroke.End { return f.ball(footDepth) }

// The foot: how much higher its turn lies than that of the exit of the
// italic, how far its lowest point lies beyond the left edge of the stem in
// stem widths, and the depth of its ball in radii.
const (
	footTurn  = 1.4
	footReach = 1.1
	footDepth = 2.2
)

// stemEntry returns the nodes of the entry of the italic, made larger, into
// the top of a stem whose centre stands at c, from a ball (entryBall) at its
// start.
func (f scriptPen) stemEntry(c float64) []stroke.Node {
	p, s, g, gs, H := f.lo, f.sc, f.geo, f.gs, f.H
	edge := c - f.stem/2
	return []stroke.Node{
		f.stalk(edge+g.EntryTopShift*gs, H+f.O/2-f.hair/2, 0),
		f.vertNode(c, f.lat(H-p.EntryJoin*s), f.lat(H-p.EntryVert*s)),
		f.stemNode(c, f.lat(H-p.EntryJoin*s)),
	}
}

// entryBall is the start of a stroke which starts in the entry of
// stemEntry, from its stalk.
func (f scriptPen) entryBall() stroke.End { return f.stalkBall(-entryDepth) }

// entryDepth is the depth of the ball of an entry in radii.
const entryDepth = 2.3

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

// ball returns the ball terminal of the script capitals at an end of a
// stroke whose node there is a stalk node: placed by the rule of the spiral
// of the stroke tool, its centre depth radii from the tangent of the outer
// edge at that node, to the right of the stroke as it runs into the ball if
// depth is positive and to its left if negative.
func (f scriptPen) ball(depth float64) stroke.End {
	r := scriptBall * f.stem / 2
	return stroke.End{Kind: stroke.Ball, Ball: stroke.BallSpec{
		R: r, Neck: scriptNeck * f.hair, Open: f.lo.BallOpen, TipK: stroke.Auto,
		Power: [2]float64{f.lo.BallPowerMin, f.lo.BallPowerMax}, Depth: depth * r,
	}}
}

// stalkBall returns the ball at the end of a stroke which ends in a stalk:
// the tip of its wedge lies within the stalk, stalkNeck of its width from
// the outer edge.  A tip beyond the stalk would make its inner edge bulge
// out to the tip and back.
func (f scriptPen) stalkBall(depth float64) stroke.End {
	e := f.ball(depth)
	e.Ball.Neck = stalkNeck * f.hair
	return e
}

// stalkNeck is the distance of the tip of the wedge of a stalkBall from the
// outer edge of the stalk, over the width of the stalk.
const stalkNeck = 0.9

// scriptBall is the diameter of the balls over the stem; scriptNeck the
// distance of the tip of the wedge of a ball from the outer edge of the curl,
// in hairlines.
const (
	scriptBall = 0.8
	scriptNeck = 1.1
)

// stalk returns the node of a stroke where it runs into a ball: a hairline
// which keeps its thickness there.
func (f scriptPen) stalk(x, y, dir float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: dir, K: stroke.Auto, W: f.hair, DW: 0}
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
	// A stroke ends round only where it is at least roundMin wide; else it
	// ends in a cut, as the entries and exits of the italic do: a round end
	// would turn from the straight edge into a radius of half the stroke.
	if start.Kind == stroke.Round && nodes[0].Edge == nil && nodes[0].W < f.roundMin {
		start = scCut
	}
	if end.Kind == stroke.Round && nodes[n-1].Edge == nil && nodes[n-1].W < f.roundMin {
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
	path := dropNotches(res.Path().Round())
	path, adv := scriptSides(path, l.left, l.right)
	out.Path, out.Advance = clearOfBrackets(withinOverhang(path, adv))
	g := glyphs.Glyph{Name: out.Name, Rune: out.Rune, Advance: out.Advance, Path: out.Path}
	out.Italic = assembly.ItalicCorrection(g, icPad)
	out.Attach, out.Attached = accentAttachment("A", out.Path), true
	if l.like != "" {
		// Every script capital has kerns; the specials, which have no like,
		// have none.
		out.Kern = bottomKerns(out.Path, out.Advance)
	}
	return out, nil
}

// notchLen is the length under which the two lines of a notch, which the
// ends of two strokes at a join leave in the outline, are dropped.
const notchLen = 4

// dropNotches returns the path without zero-length lines and without the
// notches of two short lines of which the second turns back on the first:
// the tip, which sticks out of the outline by no more than notchLen, goes.
func dropNotches(p outline.Path) outline.Path {
	short := func(a outline.Point, s outline.Segment) bool {
		return !s.IsCurve && math.Hypot(s.P3.X-a.X, s.P3.Y-a.Y) < notchLen
	}
	out := make(outline.Path, 0, len(p))
	for _, c := range p {
		nc := outline.Contour{Start: c.Start}
		// end returns the end of the first n segments of nc.
		end := func(n int) outline.Point {
			if n == 0 {
				return nc.Start
			}
			return nc.Segs[n-1].P3
		}
		for _, s := range c.Segs {
			zero := false
			for {
				n := len(nc.Segs)
				a := end(n)
				if !s.IsCurve && s.P3 == a {
					zero = true
					break
				}
				if n == 0 || !short(a, s) || !short(end(n-1), nc.Segs[n-1]) {
					break
				}
				b := end(n - 1)
				if (a.X-b.X)*(s.P3.X-a.X)+(a.Y-b.Y)*(s.P3.Y-a.Y) >= 0 {
					break
				}
				// The tip a goes: the line runs from b to the end of s.
				nc.Segs = nc.Segs[:n-1]
			}
			if zero {
				continue
			}
			nc.Segs = append(nc.Segs, s)
		}
		out = append(out, nc)
	}
	return out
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
	endOf := func(e stroke.End) stroke.End {
		if e.Kind == stroke.Clip || e.Line {
			r := e.Angle * math.Pi / 180
			e.Angle += math.Remainder(math.Atan2(math.Sin(r), w*math.Cos(r))*180/math.Pi-e.Angle, 360)
		}
		e.Q.X *= w
		return e
	}
	s.Start, s.End = endOf(s.Start), endOf(s.End)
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
