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

	gg, err := groupGlyphs(p, parts)
	if err != nil {
		return nil, nil, err
	}
	out = append(out, gg...)
	verticalArrowParts(p, parts)

	hs, err := hslash(set)
	if err != nil {
		return nil, nil, err
	}
	out = append(out, hs)
	out = append(out, doubleStruckK(p, 0))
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

// The flattened parentheses and the moustaches.  ⟮ is the brace with the
// turn into its point taken out: its upper and its lower hook, cut in the
// straight runs of the arm, joined by a straight arm, with the side spaces of
// the brace; ⟯ is made from the right brace in the same way.  The base is
// made from the brace of the regular and stands as it does; the sizes and
// the assembly are those of a delimiter (delims.go), each made from the
// brace of its size.  A moustache is the upper half of one of them over the
// lower half of the other, their arms in one line, with the side spaces of
// the brace: ⎰ is the upper half of ⟮ over the lower half of ⟯, ⎱ the other
// way round; the parts of its assembly are those of ⟮ and ⟯ moved sideways.
var groups = []delimiter{
	{"uni27EE", withEnds, group(false)},
	{"uni27EF", withEnds, group(true)},
}

// group draws ⟮, or ⟯ if right is set.
func group(right bool) func(r *roman) (outline.Path, float64) {
	return func(r *roman) (outline.Path, float64) {
		name := "braceleft"
		if right {
			name = "braceright"
		}
		brace, _ := r.get(name)
		path, err := withoutPoint(brace, (r.p.BracketTop()+r.p.BracketBottom())/2)
		if err != nil {
			panic(fmt.Sprintf("mathfont: the group of %s: %v", name, err))
		}
		return withSides(path, r.p.Sym.BraceSide, r.p.Sym.BraceSide)
	}
}

// withoutPoint returns the brace with what lies between the middles of the
// straight runs of its arms, above and below mid, replaced by a straight arm.
func withoutPoint(brace outline.Path, mid float64) (outline.Path, error) {
	if len(brace) != 1 {
		return nil, fmt.Errorf("the brace has %d contours, want 1", len(brace))
	}
	hi, err := armCut(brace, mid, true)
	if err != nil {
		return nil, err
	}
	lo, err := armCut(brace, mid, false)
	if err != nil {
		return nil, err
	}
	c := withNodesAt(withNodesAt(brace[0], hi), lo)
	above, _, err := halves(c, hi)
	if err != nil {
		return nil, err
	}
	_, below, err := halves(c, lo)
	if err != nil {
		return nil, err
	}
	return outline.Path{joinRuns(above, below)}, nil
}

// joinRuns returns the contour of the run above and the run below, joined
// by straight lines from the end of each to the start of the other.
func joinRuns(above, below run) outline.Contour {
	out := outline.Contour{Start: above.start, Segs: append([]outline.Segment(nil), above.segs...)}
	out.Segs = append(out.Segs, outline.Segment{P3: below.start})
	out.Segs = append(out.Segs, below.segs...)
	out.Segs = append(out.Segs, outline.Segment{P3: above.start})
	return out
}

// moustache returns the upper half of the path upper over the lower half of
// the path lower, both cut at y = mid in their straight arms, the lower
// moved sideways by dx, with the side spaces of the brace.
func moustache(p design.Params, upper, lower outline.Path, mid, dx float64) (outline.Path, float64, error) {
	above, _, err := halves(withNodesAt(upper[0], mid), mid)
	if err != nil {
		return nil, 0, err
	}
	_, below, err := halves(withNodesAt(shifted(lower, dx, 0)[0], mid), mid)
	if err != nil {
		return nil, 0, err
	}
	path, adv := withSides(outline.Path{joinRuns(above, below)}, p.Sym.BraceSide, p.Sym.BraceSide)
	return path, adv, nil
}

// armAt returns the left and the right edge of the arm of a group at the
// height y.
func armAt(path outline.Path, y float64) (float64, float64, error) {
	xs := path.CrossingsX(y)
	if len(xs) != 2 {
		return 0, 0, fmt.Errorf("%d crossings at %v, want 2", len(xs), y)
	}
	return math.Min(xs[0], xs[1]), math.Max(xs[0], xs[1]), nil
}

// groupGlyphs returns ⟮ ⟯ ⎰ ⎱ with their sizes and the parts of their
// assemblies, and enters the assemblies into parts.
func groupGlyphs(p design.Params, parts map[string][]Part) ([]Glyph, error) {
	r := newRoman(p)
	mid := (p.BracketTop() + p.BracketBottom()) / 2
	var out []Glyph
	base := map[string]outline.Path{}
	byName := map[string]Glyph{}
	for i, d := range groups {
		path, adv := d.draw(r)
		base[d.base] = path
		gs, vs, ps, err := delimiterGlyphs(p, d)
		if err != nil {
			return nil, err
		}
		g := Glyph{Name: d.base, Rune: 0x27EE + rune(i), Advance: math.Round(adv), Path: path, Class: Fence, Like: likeOf(d.base), Variants: vs, Parts: ps}
		out = append(out, g)
		out = append(out, gs...)
		parts[d.base] = ps
		for _, q := range gs {
			byName[q.Name] = q
		}
	}

	// The moustaches: the lower half moves until the arms are in one line.
	l0, _, err := armAt(base["uni27EE"], mid)
	if err != nil {
		return nil, err
	}
	r0, _, err := armAt(base["uni27EF"], mid)
	if err != nil {
		return nil, err
	}
	extL, extR := byName["uni27EE.ext"], byName["uni27EF.ext"]
	el, _, _, _ := extL.Path.BBox()
	er, _, _, _ := extR.Path.BBox()
	for _, m := range moustaches(l0, r0) {
		extDx := el - er
		if m.upper == "uni27EF" {
			extDx = er - el
		}
		path, adv, err := moustache(p, base[m.upper], base[m.lower], mid, m.dx)
		if err != nil {
			return nil, fmt.Errorf("mathfont: %s: %w", m.name, err)
		}
		g := Glyph{Name: m.name, Rune: m.r, Advance: math.Round(adv), Path: path, Class: Fence, Like: likeOf(m.name)}

		// The parts: the upper part of the upper group and the lower part
		// of the lower one, moved as the halves of the base are, then all
		// three moved to the side spaces of the brace; the extender is the
		// arm of the upper group.
		top := byName[m.upper+".top"]
		bot := byName[m.lower+".bot"]
		bot.Path = shifted(bot.Path, extDx, 0)
		ext := extL
		if m.upper == "uni27EF" {
			ext = extR
		}
		joined := join(top.Path, bot.Path)
		x0, _, x1, _ := joined.BBox()
		dx := math.Round(p.Sym.BraceSide - x0)
		padv := math.Round(x1 + dx + p.Sym.BraceSide)
		partOf := func(name string) Part {
			for _, pt := range parts[name[:len("uni27EE")]] {
				if pt.Name == name {
					return pt
				}
			}
			panic("mathfont: no part " + name)
		}
		var ps []Part
		for _, q := range []Glyph{bot, ext, top} {
			pt := partOf(q.Name)
			pt.Name = m.name + q.Name[len("uni27EE"):]
			out = append(out, Glyph{Name: pt.Name, Advance: padv, Path: shifted(q.Path, dx, 0), Class: Fence, Like: likeOf(m.name)})
			ps = append(ps, pt)
		}
		g.Parts = ps
		parts[m.name] = ps
		out = append(out, g)
	}
	return out, nil
}

// braceHooks returns ⟮ ⟯ ⎰ ⎱ at the height of the parentheses, without
// their sizes and parts.
func braceHooks(p design.Params) ([]Glyph, error) {
	r := newRoman(p)
	mid := (p.BracketTop() + p.BracketBottom()) / 2
	var out []Glyph
	base := map[string]outline.Path{}
	for i, d := range groups {
		path, adv := d.draw(r)
		base[d.base] = path
		out = append(out, Glyph{Name: d.base, Rune: 0x27EE + rune(i), Advance: math.Round(adv), Path: path, Class: Fence, Like: likeOf(d.base)})
	}
	l0, _, err := armAt(base["uni27EE"], mid)
	if err != nil {
		return nil, err
	}
	r0, _, err := armAt(base["uni27EF"], mid)
	if err != nil {
		return nil, err
	}
	for _, m := range moustaches(l0, r0) {
		path, adv, err := moustache(p, base[m.upper], base[m.lower], mid, m.dx)
		if err != nil {
			return nil, fmt.Errorf("mathfont: %s: %w", m.name, err)
		}
		out = append(out, Glyph{Name: m.name, Rune: m.r, Advance: math.Round(adv), Path: path, Class: Fence, Like: likeOf(m.name)})
	}
	return out, nil
}

// A moustacheOf names a moustache: ⎰ or ⎱, the upper half of one group over
// the lower half of the other, the lower moved sideways by dx.
type moustacheOf struct {
	name         string
	r            rune
	upper, lower string
	dx           float64
}

// moustaches returns ⎰ and ⎱ for the groups whose arms stand at l0 and r0.
func moustaches(l0, r0 float64) []moustacheOf {
	return []moustacheOf{
		{"uni23B0", 0x23B0, "uni27EE", "uni27EF", l0 - r0},
		{"uni23B1", 0x23B1, "uni27EF", "uni27EE", r0 - l0},
	}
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
// from the stem and the arm of the roman k.  With clear set, the left serif
// of the arm reaches no nearer than clear to the right line of the stem, and
// where the arm itself comes nearer, its head joins the stem; the serifs of
// the feet keep clear apart.
func doubleStruckK(p design.Params, clear float64) Glyph {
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
	// A lower edge which reaches the stem only below the baseline leaves
	// it at the baseline, inside the foot.
	a.lineTo(pt(xc, math.Max(ar.yAt(xc), 0)))
	d.diagHeadRight(&a, ar, xh, d.diagJut())
	if gap := al.at(xh-d.p.Caps.BracketHeight) - xs; clear > 0 && gap < clear {
		// The white between the arm and the stem would be a slit: the
		// head of the arm joins the stem at the x-height.
		a.lineTo(pt(xc, xh))
	} else {
		jut := d.diagJut()
		if clear > 0 {
			jut = math.Min(jut, gap-clear)
		}
		d.diagHeadLeft(&a, al, xh, jut)
		a.lineTo(pt(xc, al.yAt(xc)))
	}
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
	leg = leg.shift(math.Max(0, sx1+math.Max(3*design.ClearanceFloor(p), clear)-fx0))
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
