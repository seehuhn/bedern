// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The glyphs of the second tier which need more than a derivation: the larger
// forms of the slash and the backslash (slotsymbols.go gives their first
// size), the small integral, the flattened parentheses and the moustaches
// made from the hooks of the braces, ℏ with a slanted stroke and the
// double-struck k.
const (
	// legInset is how far the corners of the level top of the leg of 𝕜 move
	// inwards, in units.
	legInset = 2.0

	// slashedHBar is the length of the slanted stroke of ℏ in its second form
	// over the x-height, slashedLean its angle from the level in degrees, and
	// slashedAt its height over the ascender.
	slashedHBar = 0.55
	slashedLean = 30.0
	slashedAt   = 0.66
)

// slashSizes returns the derivations of the larger forms .v2 to .v7 of the
// slash and the backslash.
func slashSizes() []derivation {
	var out []derivation
	for k := 1; k < len(delimSizes); k++ {
		h := delimSizes[k]
		for _, back := range []bool{false, true} {
			name, like := fmt.Sprintf("slash.v%d", k+1), "slash"
			if back {
				name, like = fmt.Sprintf("backslash.v%d", k+1), "backslash"
			}
			out = append(out, derivation{name, 0, Ord, like,
				func(r *roman) (outline.Path, float64) { return solidusSize(r, h, back) }})
		}
	}
	return out
}

// extraGlyphs returns the glyphs of this file for the parameters p and the
// italic set.
func extraGlyphs(p design.Params, set italicSet) ([]Glyph, map[string][]Part, error) {
	var out []Glyph
	parts := map[string][]Part{}
	path, adv, ic, err := integral(p, smallIntegral)
	if err != nil {
		return nil, nil, fmt.Errorf("mathfont: the small integral: %w", err)
	}
	out = append(out, Glyph{Name: "uni222B.small", Advance: math.Round(adv), Path: path, Class: Ord, Like: "f", Italic: ic})

	bg, err := braceHooks(p)
	if err != nil {
		return nil, nil, err
	}
	out = append(out, bg...)
	mg, err := moustacheParts(p, parts)
	if err != nil {
		return nil, nil, err
	}
	out = append(out, mg...)
	verticalArrowParts(p, parts)

	hs, err := hslash(set)
	if err != nil {
		return nil, nil, err
	}
	out = append(out, hs)
	out = append(out, doubleStruckK(p))
	return out, parts, nil
}

// verticalArrowParts enters the assemblies of the vertical arrows into parts,
// by the glyph: the extender with the head of ↑ or ⇑ above it, the head of ↓
// or ⇓ below it, or both heads.  The parts stand on the baseline.
func verticalArrowParts(p design.Params, parts map[string][]Part) {
	r := newRoman(p)
	height := func(draw func(r *roman) (outline.Path, float64)) float64 {
		path, _ := draw(r)
		_, y0, _, y1 := path.BBox()
		return y1 - y0
	}
	for _, a := range []struct {
		double                          bool
		up, down, updown, ext, top, bot string
	}{
		{false, "uni2191", "uni2193", "uni2195", "uni2191.ext", "uni2191.top", "uni2193.bot"},
		{true, "uni21D1", "uni21D3", "uni21D5", "uni21D1.ext", "uni21D1.top", "uni21D3.bot"},
	} {
		ext := Part{Name: a.ext, StartConn: connector, EndConn: connector, FullAdvance: extender, Extender: true}
		top := Part{Name: a.top, StartConn: connector, FullAdvance: height(headPiece(a.double, true))}
		bot := Part{Name: a.bot, EndConn: connector, FullAdvance: height(headPiece(a.double, false))}
		parts[a.up] = []Part{ext, top}
		parts[a.down] = []Part{bot, ext}
		parts[a.updown] = []Part{bot, ext, top}
	}
}

// moustacheParts returns the lower parts of the assemblies of ⎰ and ⎱, the
// lower part of the right (left) brace moved sideways until its stroke is that
// of the extender of the left (right) brace, and enters the assemblies of
// ⟮ ⟯ ⎰ ⎱ into parts: the parts of the left or right brace with the parts of
// the other brace for the lower hook.
func moustacheParts(p design.Params, parts map[string][]Part) ([]Glyph, error) {
	glyphsOf := map[string]map[string]Glyph{}
	partsOf := map[string]map[string]Part{}
	for _, base := range []string{"braceleft", "braceright"} {
		for _, d := range delimiters {
			if d.base != base {
				continue
			}
			gs, ps, err := braceParts(p, d)
			if err != nil {
				return nil, err
			}
			glyphsOf[base], partsOf[base] = map[string]Glyph{}, map[string]Part{}
			for _, g := range gs {
				glyphsOf[base][g.Name] = g
			}
			for _, q := range ps {
				partsOf[base][q.Name] = q
			}
		}
	}
	extLeft := glyphsOf["braceleft"]["braceleft.ext"].Path
	extRight := glyphsOf["braceright"]["braceright.ext"].Path
	lx, _, _, _ := extLeft.BBox()
	rx, _, _, _ := extRight.BBox()
	var out []Glyph
	for _, m := range []struct {
		name, upper, lower string // the brace of the upper and of the lower hook
	}{
		{"uni27EE", "braceleft", "braceleft"},
		{"uni27EF", "braceright", "braceright"},
		{"uni23B0", "braceleft", "braceright"},
		{"uni23B1", "braceright", "braceleft"},
	} {
		bot := m.lower + ".bot"
		if m.upper != m.lower {
			g := glyphsOf[m.lower][bot]
			dx := lx - rx
			if m.upper == "braceright" {
				dx = -dx
			}
			g.Name = m.name + ".bot"
			g.Path = shifted(g.Path, dx, 0)
			out = append(out, g)
			q := partsOf[m.lower][bot]
			q.Name = g.Name
			partsOf[m.lower][m.name+".bot"] = q
			bot = g.Name
		}
		lowerPart := partsOf[m.lower][bot]
		parts[m.name] = []Part{lowerPart, partsOf[m.upper][m.upper+".ext"], partsOf[m.upper][m.upper+".top"]}
	}
	return out, nil
}

// braceHooks returns ⟮ ⟯ ⎰ ⎱ at the height of the parentheses, centred on the
// axis: the upper hook of the left brace over the straight arm over the
// lower hook of the left brace (⟮) or of the right brace (⎰), moved sideways
// so that the arms meet; ⟯ and ⎱ are their mirror images.
func braceHooks(p design.Params) ([]Glyph, error) {
	r := newRoman(p)
	left, adv := r.get("braceleft")
	right, _ := r.get("braceright")
	axis := p.Punct.MathAxis
	hi, err := armCut(left, axis, true)
	if err != nil {
		return nil, err
	}
	lo, err := armCut(left, axis, false)
	if err != nil {
		return nil, err
	}
	piece := func(path outline.Path, upper bool, yc float64) (outline.Path, float64, float64, error) {
		c := withNodesAt(path[0], yc)
		above, below, err := halves(c, yc)
		if err != nil {
			return nil, 0, 0, err
		}
		x0, x1 := math.Min(above.start.X, below.start.X), math.Max(above.start.X, below.start.X)
		q, err := end(c, yc, 0, upper)
		return q, x0, x1, err
	}
	top, tx0, _, err := piece(left, true, hi)
	if err != nil {
		return nil, err
	}
	botL, lx0, _, err := piece(left, false, lo)
	if err != nil {
		return nil, err
	}
	botR, rx0, _, err := piece(right, false, lo)
	if err != nil {
		return nil, err
	}
	h := baseHeight(p)
	_, _, _, ht := top.BBox()
	_, _, _, hb := botL.BBox()
	stem := math.Max(h-ht-hb, 0)
	// The hooks are two contours cut level where the arm was cut, closed
	// along the cut: the outline is the upper hook down its left edge to the
	// lower one, round it, and up its right edge.
	build := func(bot outline.Path, bx0 float64) outline.Path {
		b := shifted(bot, tx0-bx0, 0)[0]
		up := shifted(top, 0, hb+stem)[0]
		n, m := len(up.Segs), len(b.Segs)
		c := outline.Contour{Start: up.Start, Segs: append([]outline.Segment(nil), up.Segs[:n-3]...)}
		c.Segs = append(c.Segs, outline.Segment{P3: b.Start})
		c.Segs = append(c.Segs, b.Segs[:m-3]...)
		c.Segs = append(c.Segs, outline.Segment{P3: up.Start})
		return outline.Path{c}
	}
	place := func(name string, rn rune, path outline.Path, mirror bool, like string) Glyph {
		_, y0, _, y1 := path.BBox()
		path = shifted(path, 0, math.Round(axis-(y0+y1)/2))
		path, a := withSides(path, p.Sym.BraceSide, p.Sym.BraceSide)
		if mirror {
			x0, _, x1, _ := path.BBox()
			path, a = withSides(mirroredX(path, (x0+x1)/2), p.Sym.BraceSide, p.Sym.BraceSide)
		}
		// the group keeps the advance of its ink and the side spaces of the
		// brace, the moustache that of the brace
		a = math.Round(a)
		if name == "uni23B0" || name == "uni23B1" {
			a = math.Max(a, math.Round(adv))
			x0, _, x1, _ := path.BBox()
			path = shifted(path, math.Round((a-x0-x1)/2), 0)
		}
		return Glyph{Name: name, Rune: rn, Advance: a, Path: path, Class: Fence, Like: like}
	}
	group := build(botL, lx0)
	moustache := build(botR, rx0)
	return []Glyph{
		place("uni27EE", 0x27EE, group, false, "braceleft"),
		place("uni27EF", 0x27EF, group, true, "braceright"),
		place("uni23B0", 0x23B0, moustache, false, "braceleft"),
		place("uni23B1", 0x23B1, moustache, true, "braceright"),
	}, nil
}

// hslash returns ℏ in its second form, the h of the maths italic with a
// stroke of the hairline slanted by slashedLean across its stem, as long as
// slashedHBar of the stem at its height, centred on the stem.
func hslash(s italicSet) (Glyph, error) {
	forms, err := italicFormsOf(s)
	if err != nil {
		return Glyph{}, err
	}
	h := forms[26+'h'-'a']
	p := s.asm.Lower
	y := slashedAt * p.Ascender
	xs := h.Path.CrossingsX(y)
	if len(xs) < 2 {
		return Glyph{}, fmt.Errorf("mathfont: no stem of h at %.0f", y)
	}
	lo, hi := xs[0], xs[1]
	half := slashedHBar * design.Regular().XHeight / 2
	a := slashedLean * math.Pi / 180
	cx := (lo + hi) / 2
	bar := outline.Path{slab(pt(cx-half*math.Cos(a), y-half*math.Sin(a)), pt(cx+half*math.Cos(a), y+half*math.Sin(a)), p.Hair)}
	f := h
	f.Name, f.Rune = "uni210F.alt", 0
	f.Path = glyphs.Union(h.Path, bar)
	f.Path, f.Advance = withinOverhang(f.Path, h.Advance)
	finish(&f)
	return f.Glyph, nil
}

// doubleStruckK returns 𝕜 by the rule of the double-struck capitals
// (doublestruck.go): the stem doubled, with the serifs of the capitals at its
// foot and the flag of its head on the left, the arm and the leg of one line,
// from the stem and the arm of the roman k.
func doubleStruckK(p design.Params) Glyph {
	rp, radv, _ := glyphs.Outline("k", p)
	d := newDSFrameOf(p, rp, radv)
	xh := p.XHeight
	asc := p.Ascender
	stem := d.romanRun(0.5*xh, firstRun)
	x := stem[0]
	xs := x + d.d
	var c pen
	d.footRight(&c, x)
	c.lineTo(pt(xs, asc))
	d.headLeft(&c, x, asc)
	d.footLeft(&c, x)
	body := outline.Path{c.close(), d.doubleStem(x, 0, asc)}
	// The arm leaves the stem inside its right line and ends at the x-height
	// as the arm of the roman does, the leg leaves the arm and ends on the
	// baseline; both are the strokes of the roman moved right by what the
	// doubled stem adds.
	arm := d.centreOf(0.80*xh, 0.95*xh, 1, 1).shift(d.extra)
	wA := across(d.t, arm.s)
	al, ar := arm.shift(-wA/2), arm.shift(wA/2)
	xc := xs - d.t/2
	var a pen
	a.lineTo(pt(xc, ar.yAt(xc)))
	d.diagHeadRight(&a, ar, xh, d.diagJut())
	d.diagHeadLeft(&a, al, xh, d.diagJut())
	a.lineTo(pt(xc, al.yAt(xc)))
	armPath := outline.Path{a.close()}
	leg := d.centreOf(0.10*xh, 0.33*xh, 1, 1).shift(d.extra)
	wG := across(d.t, leg.s)
	// The serifs of the foot of the leg reach as far as those of the leg of
	// K (diagJut, at least the reach of the bracket), so that no serif folds
	// back on its bracket.  The leg moves right until its left serif is clear
	// of the right serif of the foot of the stem, so that the two never meet
	// edge to edge; the leg then crosses the arm where the centre lines cross.
	foot := d.legRod(leg.shift(-wG/2), leg.shift(wG/2), 2*d.p.Caps.BracketHeight, d.diagJut())
	_, _, sx1, _ := body.BBox()
	fx0, _, _, _ := outline.Path{foot}.BBox()
	leg = leg.shift(math.Max(0, sx1+3*design.ClearanceFloor(p)-fx0))
	yj := crossY(arm, leg)
	// The corners of its level top lie on the two edges of the arm; they move
	// inwards by legInset, so that the union meets the edges at a clear angle.
	var lc pen
	d.diagFootRight(&lc, leg.shift(wG/2), d.diagJut())
	lc.lineTo(pt(leg.shift(wG/2).at(yj)-legInset, yj))
	lc.lineTo(pt(leg.shift(-wG/2).at(yj)+legInset, yj))
	d.diagFootLeft(&lc, leg.shift(-wG/2), d.diagJut())
	path := glyphs.Union(body, armPath, outline.Path{lc.close()})
	x0, _, x1, _ := rp.BBox()
	left, right := x0, radv-x1
	ux0, _, ux1, _ := path.BBox()
	shift := math.Ceil(left - ux0)
	path = shifted(path, shift, 0)
	return Glyph{Name: "u1D55C", Rune: 0x1D55C, Advance: math.Ceil(ux1 + shift + right), Path: path, Class: Ord, Like: "k"}
}
