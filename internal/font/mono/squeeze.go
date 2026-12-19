// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// squeezes lists the glyphs which are drawn at their natural widths and then
// narrowed in x until their ink is the width given, with the strokes whose
// thickness runs across the glyph drawn heavier beforehand by the inverse of
// the narrowing, so that they keep their weight.  The glyphs are those of
// two letters in one cell, whose parts the fit cannot narrow alone, and
// signs whose construction has a fixed width.
var squeezes = map[string]squeeze{
	"AE":        {CellInk, aeCapSqueeze, ""},
	"ae":        {CellInk, aeSqueeze, ""},
	"paragraph": {CellInk, noTweak, ""},
	"uni2034":   {CellInk, noTweak, ""},

	"OE": {CellInk, lightCapSqueeze, ""}, "IJ": {CellInk, capSqueeze, ""}, "S_S": {CellInk, capSqueeze, ""},
	"uni1E9E": {CellInk, eszettSqueeze, ""}, "uni2116": {CellInk, numeroSqueeze, "N"},
	"oe": {CellInk, aeSqueeze, ""}, "dcaron": {CellInk, apoSqueeze, ""},
	"uogonek": {CellInk, heavier, ""},

	"Euro": {CellInk, heavier, ""}, "uni0E3F": {CellInk, heavier, ""}, "uni203B": {CellInk, heavier, ""},
	"uni2422": {CellInk, heavier, ""}, "musicalnote": {CellInk, heavier, ""},
	"dong": {CellInk, heavier, ""}, "colonmonetary": {CellInk, heavier, ""}, "uni20B2": {CellInk, heavier, ""},
	"prescription": {CellInk, heavier, ""}, "radical": {CellInk, heavier, ""}, "twelveudash": {CellInk, heavier, ""},
	"threequartersemdash": {CellInk, heavier, ""},
	"uni2120":             {CellInk, heavier, ""},
	"trademark":           {CellInk, heavier, ""}, "Orogate": {CellInk, heavier, ""},
}

// evens lists the pictures which a narrowing would distort, with the ink
// width to which they are scaled evenly (fitEven): the rings of the
// marriage and the divorce, the star of birth and the estimated sign.
var evens = map[string]float64{
	"uni26AD": CellInk, "uni26AE": CellInk, "born": CellInk, "estimated": CellInk,
}

// The leaf of the monospace is the leaf of the regular with its midrib
// rising by LeafLean degrees, as long as makes its ink CellInk wide, and its
// stroke LeafWeight times that of the leaf of the monospace's parameters.
const (
	LeafLean   = 60.0
	LeafWeight = 0.8
)

// leafGlyph draws the leaf of the monospace, standing on the lowest ink of
// the leaf of the regular.
func leafGlyph(b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: "leaf", Rune: runeOf("leaf"), Advance: r.Advance}, Target: CellInk, Params: b}
	p := b
	p.Punct.MathThick = b.Punct.MathThick * LeafWeight
	// The leaf grows wider with its length: bisection finds the length
	// of the ink width.
	at := func(l float64) (path outline.Path, err error) {
		err = safely("mono: the leaf", func() error {
			path = glyphs.Leaf(p, l, LeafLean)
			return nil
		})
		return path, err
	}
	width := func(l float64) (float64, error) {
		path, err := at(l)
		return inkWidth(path.Round()), err
	}
	lo, hi := LeafShortest, LeafLongest
	if w, err := width(lo); err != nil || w > out.Target {
		out.Err = fmt.Errorf("mono: the leaf %.0f long: ink %.0f, %v", lo, w, err)
		return out
	}
	if w, err := width(hi); err != nil || w < out.Target {
		out.Err = fmt.Errorf("mono: the leaf %.0f long: ink %.0f, %v", hi, w, err)
		return out
	}
	for range 30 {
		l := (lo + hi) / 2
		w, err := width(l)
		// Where parts of the leaf touch, the union fails: a length a
		// little longer makes them cross.
		for k := 1; err != nil && k <= 4 && l+LeafNudge < hi; k++ {
			l += LeafNudge
			w, err = width(l)
		}
		if err != nil {
			out.Err = fmt.Errorf("mono: the leaf %.0f long: %v", l, err)
			return out
		}
		if w <= out.Target {
			lo = l
		} else {
			hi = l
		}
	}
	path, err := at(lo)
	if err != nil {
		out.Err = err
		return out
	}
	out.Path = centred(path.Round(), r)
	out.Ink = inkWidth(out.Path)
	if math.Abs(out.Ink-out.Target) > 1 {
		out.Err = fmt.Errorf("mono: the leaf has the ink %.0f, not %.0f", out.Ink, out.Target)
	}
	return out
}

// LeafShortest and LeafLongest bracket the length of the leaf of the
// monospace; LeafNudge is the step by which a length at which the union
// fails is lengthened.
const (
	LeafShortest = 200.0
	LeafLongest  = 700.0
	LeafNudge    = 0.25
)

// fitEven draws the picture name with the strokes of the parameters b made
// heavier by the inverse of the scale k (heavier) and then scales it by k
// about the middle of its ink, so that its ink is ink wide, or less if it
// is narrower, and its strokes have the weights of the monospace.
func fitEven(name string, ink float64, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Target: ink}
	path, _, err := draw(name, b)
	if err != nil {
		out.Err = err
		return out
	}
	k := math.Min(1, ink/inkWidth(path))
	p := b
	for range 3 {
		p = b
		heavier(&p, r, k)
		if path, _, err = draw(name, p); err != nil {
			out.Err = err
			return out
		}
		k = math.Min(1, ink/inkWidth(path))
	}
	x0, y0, x1, y1 := path.BBox()
	cx, cy := (x0+x1)/2, (y0+y1)/2
	at := func(k float64) outline.Path {
		return mapPath(path, func(q outline.Point) outline.Point {
			return outline.Point{X: cx + (q.X-cx)*k, Y: cy + (q.Y-cy)*k}
		}).Round()
	}
	scaled := at(k)
	if w := inkWidth(scaled); w > ink {
		// The rounding has widened the ink by a unit.
		scaled = at(k * (ink - 1) / w)
	}
	out.Path = centred(scaled, r)
	out.Ink = inkWidth(out.Path)
	out.Params = p
	return out
}

// boldSqueezes lists the glyphs which only the bold narrows: their ink in
// the bold is wider than the cell.
var boldSqueezes = map[string]squeeze{
	"orogate": {CellInk, heavier, ""}, "ij": {CellInk, heavier, ""},
	"germandbls": {CellInk, heavier, ""},
	// The bold roman draws these wider than the cell; they take the ink
	// of those of the regular monospace.  The pound and the lira grow
	// wider where their frame is narrowed, which leaves only the squeeze.
	"sterling": {443, shortBars, ""}, "lira": {443, shortBars, ""},
	"florin": {441, heavier, ""}, "eng": {412, heavier, ""},
}

// A squeeze is the ink width which a glyph is narrowed to, the tweak of the
// parameters which makes its vertical strokes heavier by 1/k for the
// narrowing k, and the glyph, if any, whose fitted parameters it is drawn
// with.
type squeeze struct {
	ink   float64
	tweak func(p *design.Params, r Rules, k float64)
	like  string
}

// heavier makes the stems and the rounds of the lowercase, the capitals and
// the figures, and the rule of the signs, heavier by 1/k.
func heavier(p *design.Params, r Rules, k float64) {
	c, cb := &p.Caps, &p.Caps.CapBowls
	f := &p.Figures
	for _, v := range []*float64{&p.Stem, &p.AscenderStem, &p.CurveLower, &p.ABowl.Thick,
		&p.GBowlThick, &c.Stem, &c.Round, &cb.BowlRound, &cb.BUpperRound, &cb.BLowerRound,
		&cb.RBowlRound, &f.Stem, &f.Round, &f.Bowl, &p.Punct.MathThick} {
		*v = whole(*v / k)
	}
}

// shortBars is heavier with the bars of the pound and the lira shortened
// to BoldSterBar: squeezed, the bars at their length reach the ball of the
// hook.
func shortBars(p *design.Params, r Rules, k float64) {
	heavier(p, r, k)
	p.Sym.SterBarLen = whole(p.Sym.SterBarLen * BoldSterBar)
}

// BoldSterBar is the share of the bars of the squeezed pound and lira of
// the bold which they keep.
const BoldSterBar = 0.85

// numeroSqueeze is heavier with the diagonal and the stems of the N of №
// made heavier as well: heavier leaves them at the weight of the regular's
// N, which the squeeze then thins.
func numeroSqueeze(p *design.Params, r Rules, k float64) {
	if !r.Bold {
		// The o of the bold, drawn heavier still for its small size,
		// keeps no counter if it is made heavier by 1/k too: there only
		// the N is.
		heavier(p, r, k)
	}
	// The steep strokes of the N lose less of their weight to the squeeze
	// than the stems: they are made heavier by the root of 1/k.
	d := &p.CapDiag
	for _, v := range []*float64{&d.NThick, &d.ThinStem, &d.Thin} {
		*v = whole(*v / math.Sqrt(k))
	}
}

// noTweak leaves the parameters as they are.
func noTweak(p *design.Params, r Rules, k float64) {}

// capSqueeze is capTweak with the vertical strokes and the serifs of the
// capitals made heavier by 1/k.
func capSqueeze(p *design.Params, r Rules, k float64) {
	capTweak(p, r)
	c := &p.Caps
	d := &p.CapDiag
	// The arms and the diagonal are shortened first, so that the
	// narrowing stays mild.
	c.ETopArm, c.EMiddleArm, c.EBottomArm = whole(c.ETopArm*0.6), whole(c.EMiddleArm*0.6), whole(c.EBottomArm*0.6)
	d.AInk = whole(d.AInk * 0.5)
	for _, v := range []*float64{&d.VertexFlat, &d.ApexFlat, &d.OverThin, &d.OverThick} {
		*v = whole(*v / k)
	}
	heavier(p, r, k)
}

// eszettSqueeze is capSqueeze for ẞ.  In the bold the white between the
// stem and the ball is drawn wider where the narrowing k would leave it
// narrower than the clearance floor and RoundSlack beyond it.
func eszettSqueeze(p *design.Params, r Rules, k float64) {
	capSqueeze(p, r, k)
	if r.Bold {
		p.EszettBallGap = math.Max(p.EszettBallGap, math.Ceil((design.ClearanceFloor(*p)+RoundSlack)/k))
	}
}

// lightCapSqueeze is capSqueeze with the stems, rounds and thin diagonal
// lighter by CapPairLight, for Æ and Œ, whose two letters in one
// cell are darker than the other capitals.
func lightCapSqueeze(p *design.Params, r Rules, k float64) {
	capSqueeze(p, r, k)
	c, d := &p.Caps, &p.CapDiag
	for _, v := range []*float64{&c.Stem, &c.Round, &c.RoundThin, &d.Thin} {
		*v = whole(*v * CapPairLight)
	}
}

// CapPairLight is the weight of the strokes of Æ and Œ over those of the
// other capitals.
const CapPairLight = 0.85

// aeCapSqueeze is lightCapSqueeze with the feet of the diagonal and the
// left foot of the stem of Æ shortened to AEFeet, which leaves a clear
// white between the two feet which face each other.
func aeCapSqueeze(p *design.Params, r Rules, k float64) {
	lightCapSqueeze(p, r, k)
	p.Caps.SerifJut = whole(p.Caps.SerifJut * AEFeet)
	p.CapDiag.OverThin = whole(p.CapDiag.OverThin * AEFeet)
}

// AEFeet is the share of the length of the feet which Æ keeps.
const AEFeet = 0.6

// apoSqueeze is heavier with the apostrophe of ď moved away from the stem
// by the inverse of the narrowing, so that it keeps ApoGap.
func apoSqueeze(p *design.Params, r Rules, k float64) {
	heavier(p, r, k)
	p.Acc.ApoGap = math.Ceil(p.Acc.ApoGap / k)
}

// aeSqueeze narrows the bowls of a, e and o to AEBowls of their widths,
// as far as the construction of a allows, then makes the strokes heavier by
// 1/k for the narrowing k.  The round strokes of the bold, heavier than its
// stems already, keep their weight: made heavier still, they leave the
// narrowed bowls no counters.
func aeSqueeze(p *design.Params, r Rules, k float64) {
	p.ABowl.Width = whole(p.ABowl.Width * AEBowls)
	p.EBowlWidth = whole(p.EBowlWidth * AEBowls)
	p.OBowlWidth = whole(p.OBowlWidth * AEBowls)
	curve := p.CurveLower
	heavier(p, r, k)
	if r.Bold {
		p.CurveLower = curve
	}
}

// AEBowls is the share of their widths which the bowls of æ and œ keep.
const AEBowls = 0.85

// fitSqueeze draws the glyph name at the widths of the parameters b,
// narrows it to the ink of the squeeze s and centres it in the cell.  Where
// the narrowing leaves a white narrower than the clearance floor and than
// the drawing has it, less SlitSlack, the glyph is Narrow.
func fitSqueeze(name string, s squeeze, b design.Params, r Rules) Glyph {
	g := fitSqueezeOnce(name, s, b, r)
	gv, ok := gives[name]
	if !r.Bold || !ok {
		return g
	}
	want := design.ClearanceFloor(b) + RoundSlack
	if g.Err == nil && minWhite(g.Path) >= want {
		return g
	}
	for cut := GiveStep; cut < gv.most(b); cut += GiveStep {
		c, tweak := cut, s.tweak
		s.tweak = func(p *design.Params, r Rules, k float64) {
			tweak(p, r, k)
			gv.cut(p, c)
		}
		h := fitSqueezeOnce(name, s, b, r)
		s.tweak = tweak
		if h.Err == nil && minWhite(h.Path) >= want {
			return h
		}
	}
	return g
}

// A give is a part of a squeezed glyph of the bold which gives way where
// the glyph would have a white narrower than the clearance floor and
// RoundSlack beyond it: it is cut by GiveStep at a time, short of most of
// the parameters (fitSqueeze).
type give struct {
	cut  func(p *design.Params, c float64)
	most func(b design.Params) float64
}

// gives lists the parts which give way: the serifs of the middle arm of E
// in Æ and Œ, which come close to the serifs of the top and the bottom
// arm, get shorter, and the strokes of ₡, which come close to each other,
// get thinner, to at most half their weight.
var gives = map[string]give{
	"AE": middleSerifs, "OE": middleSerifs,
	"colonmonetary": {
		func(p *design.Params, c float64) { p.Sym.DollarStroke -= c },
		func(b design.Params) float64 { return b.Sym.DollarStroke / 2 },
	},
}

var middleSerifs = give{
	func(p *design.Params, c float64) { p.Caps.MiddleReach -= c },
	func(b design.Params) float64 { return b.Caps.MiddleReach },
}

// GiveStep is the step by which a part gives way (fitSqueeze).
const GiveStep = 2.0

// fitSqueezeOnce is fitSqueeze without the gives.
func fitSqueezeOnce(name string, s squeeze, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}, Target: s.ink}
	if f, ok := fits[name]; ok && f.tweak != nil {
		f.tweak(&b, r)
	}
	if s.like != "" {
		b = Fit(s.like, b, r).Params
	}
	p := b
	s.tweak(&p, r, 1)
	path, _, err := draw(name, p)
	if err != nil {
		out.Err = err
		return out
	}
	k := s.ink / inkWidth(path.Round())
	for range 3 {
		p = b
		s.tweak(&p, r, k)
		path, _, err = draw(name, p)
		if err != nil {
			out.Err = err
			return out
		}
		k *= s.ink / inkWidth(scaleX(path, k).Round())
	}
	if err := checkGlyph(p, name); err != nil {
		out.Err = err
	}
	wide := path
	path = roundDots(scaleX(path, k), path, p).Round()
	if w := inkWidth(path); w > s.ink {
		// The rounding has widened the ink by a unit.
		path = roundDots(scaleX(path, (s.ink-1)/w), path, p).Round()
	}
	out.Ink = inkWidth(path)
	if w, least := minWhite(path), math.Min(design.ClearanceFloor(p), minWhite(wide))-SlitSlack; w < least {
		out.Narrow = fmt.Errorf("mono: %s: the narrowing leaves a white %.1f wide, less than %.1f", name, w, least)
	}
	x0, _, x1, _ := path.BBox()
	out.Path = shift(path, math.Round((r.Advance-x0-x1)/2))
	out.Params = p
	return out
}

// scaleX returns the path with every abscissa multiplied by k.
func scaleX(path outline.Path, k float64) outline.Path {
	out := make(outline.Path, len(path))
	for i, c := range path {
		d := outline.Contour{Start: outline.Point{X: c.Start.X * k, Y: c.Start.Y}}
		for _, s := range c.Segs {
			s.P1.X *= k
			s.P2.X *= k
			s.P3.X *= k
			d.Segs = append(d.Segs, s)
		}
		out[i] = d
	}
	return out
}

// The ring of ℃ is CelsiusRing times the degree sign of the regular across, and CelsiusGap
// stands between it and the C, which is narrowed to what the cell leaves.
// The ring is as heavy as the strokes of the C, but at most CelsiusThick of
// its width.
const (
	CelsiusRing  = 0.6
	CelsiusGap   = 20.0
	CelsiusThick = 0.3
)

// celsius draws ℃: a round ring with its top at the top of the C, and the C
// narrowed (see fitSqueeze) to the rest of the ink of the cell.
func celsius(b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: "uni2103", Rune: 0x2103, Advance: r.Advance}, Params: b}
	d := math.Round(CelsiusRing * design.Regular().Sym.DegDiam)
	ink := r.Advance - 2*r.MinSide
	c := fitSqueeze("C", squeeze{ink - d - CelsiusGap, heavier, ""}, b, r)
	if c.Err != nil {
		out.Err = c.Err
		return out
	}
	t := math.Min(math.Round(strokeWeight(c.Path)), math.Round(d*CelsiusThick))
	cx0, _, _, cy1 := c.Path.BBox()
	left := math.Round((r.Advance - ink) / 2)
	var path outline.Path
	ellipse(&path, left+d/2, cy1-d/2, d/2, d/2, true)
	ellipse(&path, left+d/2, cy1-d/2, d/2-t, d/2-t, false)
	path = append(path, shift(c.Path, left+d+CelsiusGap-cx0)...)
	out.Path = path.Round()
	out.Ink = inkWidth(out.Path)
	out.Params = c.Params
	return out
}

// roundDots returns the narrowed path with every dot of the wide path (see
// isDot) put back round: the dot as drawn, centred where the narrowing has
// put its centre.
func roundDots(narrowed, wide outline.Path, p design.Params) outline.Path {
	out := make(outline.Path, len(narrowed))
	copy(out, narrowed)
	for i, c := range wide {
		if !isDot(wide, i, p) {
			continue
		}
		x0, y0, x1, y1 := outline.Path{c}.BBox()
		a0, b0, a1, b1 := outline.Path{narrowed[i]}.BBox()
		out[i] = moveXY(outline.Path{c}, (a0+a1)/2-(x0+x1)/2, (b0+b1)/2-(y0+y1)/2)[0]
	}
	return out
}
