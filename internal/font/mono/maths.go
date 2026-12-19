// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"unicode"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/outline"
)

// The maths glyphs.  Each is drawn by the construction of Bedern Math
// (mathfont.Upright) from the parameters of the monospace with the widths
// which the fit gives its letters and signs (cellParams), and centred in the
// cell:
//
//   - a glyph which the maths font copies from a glyph of the roman (the
//     Greek capitals which look like Latin ones) is that glyph of the
//     monospace;
//   - the arrows are drawn for the cell with the heads of the maths font,
//     ArrowHead high and ArrowHeadLength long: ArrowInk wide, the long
//     arrows LongArrowInk, the arrows which point up or down UprightArrow
//     long, as those of the maths font, and those which point aslant
//     SlantArrow long; the arrows with two heads across the cell have the
//     small heads (SmallHead), which leave them a shaft;
//   - the big operators are as high as those of the text style of the maths
//     font, OpHeight (the integral IntHeight), centred on the axis, OpInk
//     wide; the circled ones are round, as wide as the cell lets them be;
//     ∏ and ∐ are as wide as the cell lets them be and keep at least the
//     counter of H, their stems thinned where the cell forces it, and ∑ has
//     their stems (stemmedOps);
//   - Υ has a straight stem up to UpsilonFork of the cap height and is as
//     wide as Ψ; the whites between the stems of Ψ keep at least the share
//     of the counter of H which they have in the regular, its stems thinned
//     where the cell forces it (psiStemmed);
//   - the double-struck letters are drawn from the capitals of the
//     monospace, fitted to their ink (dsGlyph);
//   - the Greek lowercase is drawn with the pen grown with the weights of
//     the monospace, narrowed where it is wider than GreekInk (greekGlyph).

// mathRunes lists the code points taken from the maths font.
var mathRunes = []rune{
	0x0391, 0x0392, 0x0393, 0x0394, 0x0395, 0x0396, 0x0397, 0x0398, 0x0399, 0x039A,
	0x039B, 0x039C, 0x039D, 0x039E, 0x039F, 0x03A0, 0x03A1, 0x03A3, 0x03A4, 0x03A5,
	0x03A6, 0x03A7, 0x03A8, 0x03A9,
	0x03B1, 0x03B2, 0x03B3, 0x03B4, 0x03B5, 0x03B6, 0x03B7, 0x03B8, 0x03B9, 0x03BA,
	0x03BB, 0x03BC, 0x03BD, 0x03BE, 0x03BF, 0x03C0, 0x03C1, 0x03C2, 0x03C3, 0x03C4,
	0x03C5, 0x03C6, 0x03C7, 0x03C8, 0x03C9, 0x03D5,
	0x1D538, 0x1D53C, 0x1D54E, 0x1D7D9, 0x2102, 0x210D, 0x2113, 0x2115, 0x2119, 0x211A,
	0x211D, 0x2124,
	0x2194, 0x21A6, 0x21AA, 0x21BE, 0x21BF, 0x21D1, 0x21D2,
	0x2200, 0x2202, 0x2203, 0x2205, 0x2207, 0x2208, 0x2209, 0x220B, 0x220C, 0x220F,
	0x2210, 0x2211, 0x2213, 0x2218, 0x2219, 0x221E, 0x2223, 0x2227, 0x2228, 0x2229,
	0x222A, 0x222B, 0x223C, 0x2243, 0x2245, 0x2248, 0x2249, 0x2260, 0x2261, 0x2262,
	0x2264, 0x2265, 0x226E, 0x226F, 0x2270, 0x2271, 0x227A, 0x2282,
	0x2284, 0x2286, 0x2287, 0x2288, 0x228A, 0x2295, 0x2297, 0x229E, 0x22A3, 0x22A4,
	0x22A5, 0x22BB, 0x22BC, 0x22C2, 0x22C3, 0x22C5, 0x22C6, 0x22EF,
	0x2308, 0x2309, 0x230A, 0x230B, 0x25B7, 0x25C1, 0x25CB, 0x2713, 0x27C2, 0x27E8,
	0x27E9, 0x27F6, 0x27F9, 0x2A01, 0x2A02, 0x2A3F,
}

// mathOverride names the glyphs of the regular which the maths font draws
// for the cell: the arrows, whose shaft and head the regular draws for a
// full em.
var mathOverride = map[string]rune{"arrowleft": 0x2190, "arrowright": 0x2192,
	"arrowup": 0x2191, "arrowdown": 0x2193}

// mathName returns the name of the glyph taken from the maths font for the
// code point c.
func mathName(c rune) string {
	if c > 0xFFFF {
		return fmt.Sprintf("u%X", c)
	}
	return fmt.Sprintf("uni%04X", c)
}

// mathRuneOf returns the code point of the glyph name taken from the maths
// font, and whether there is one.
var mathRuneOf = sync.OnceValue(func() map[string]rune {
	out := map[string]rune{}
	for _, c := range mathRunes {
		out[mathName(c)] = c
	}
	for n, c := range mathOverride {
		out[n] = c
	}
	return out
})

// mathNames returns the names of the glyphs which are not in the regular,
// sorted.
func mathNames() []string {
	var out []string
	for _, c := range mathRunes {
		out = append(out, mathName(c))
	}
	sort.Strings(out)
	return out
}

// The arrows of the cell: the ink widths of the arrows and of the long
// arrows, the lengths of the arrows which point up or down and aslant, and
// the height and the length of their heads.
const (
	ArrowInk        = 430
	LongArrowInk    = CellInk
	UprightArrow    = 880
	SlantArrow      = 600
	ArrowHead       = 372
	ArrowHeadLength = 238
)

// uprightArrows and slantArrows are the arrows which point up or down and
// those which point aslant.
var (
	uprightArrows = map[rune]bool{0x2191: true, 0x2193: true, 0x2195: true,
		0x21BE: true, 0x21BF: true, 0x21C2: true, 0x21C3: true,
		0x21D1: true, 0x21D3: true, 0x21D5: true}
	slantArrows = map[rune]bool{0x2196: true, 0x2197: true, 0x2198: true, 0x2199: true,
		0x21D6: true, 0x21D7: true, 0x21D8: true, 0x21D9: true}
	bothArrows = map[rune]bool{0x2194: true, 0x21D4: true, 0x27F7: true, 0x27FA: true}
)

// The big operators are OpHeight high, the integral IntHeight, as those of
// the text style of Bedern Math, and OpInk wide.  Centred on the axis, the
// integral stays within the line (TestInkInLine).
const (
	OpHeight  = 1000
	IntHeight = 1080
	OpInk     = 440
)

// circledOperators lists the big operators which are circles.
var circledOperators = map[rune]bool{0x2A00: true, 0x2A01: true, 0x2A02: true}

// bigOperators lists the big operators, which are drawn at the size of the
// cell (mathfont.Upright.BigOperator).
var bigOperators = map[rune]bool{
	0x2211: true, 0x220F: true, 0x2210: true, 0x22C3: true, 0x22C2: true, 0x2A01: true,
	0x2A02: true, 0x2A06: true, 0x2A05: true, 0x22C0: true, 0x22C1: true, 0x222B: true,
}

// GreekInk is the widest ink of a letter of the Greek lowercase; a wider
// letter is narrowed to it.
const GreekInk = 450

// cellSources names the glyphs of the monospace whose fitted widths the
// maths glyphs are drawn with: H, O, A, E and F give the widths of the
// capitals (the Greek capitals are drawn from them), the plus that of the
// operators and relations, the less-than sign that of the angles.
var cellSources = []string{"H", "O", "A", "E", "F", "plus", "less"}

// cellParams returns the parameters of the maths glyphs of the monospace:
// the base parameters b with the serifs of the capitals of the monospace
// (capTweak) and the widths which the fit gives the glyphs of cellSources.
func cellParams(b design.Params, r Rules) design.Params {
	p := b
	capTweak(&p, r)
	for _, n := range cellSources {
		g := Fit(n, b, r)
		fits[n].knob(&p, g.Params, 1)
	}
	// The beaks of the arms of Ξ, Σ and Ω rise from bars almost as heavy as
	// the stems: at the rise of the capitals they fill the short feet of
	// Ω.  They rise above the bar by BeakRise of what the capitals' beaks
	// rise above theirs.
	c := &p.Caps
	c.BottomRise = math.Round(c.Bar + BeakRise*(c.BottomRise-c.Bar))
	return p
}

// UpsilonFork is the top of the straight stem of Υ, where its arms begin, as
// a share of the cap height.
const UpsilonFork = 0.623

// BeakRise is the share of the rise of the beaks of the capitals above their
// bars which the beaks of the Greek capitals keep.
const BeakRise = 0.4

// cellMaths holds the maths glyphs of one set of rules.
type cellMaths struct {
	once sync.Once
	p    design.Params
	cell mathfont.Cell
	u    *mathfont.Upright
	// up and slant draw the arrows which point up or down and aslant,
	// both those with two heads across the cell.
	up, slant, both *mathfont.Upright
	// ops draws ∑, ∏ and ∐ (stemmedOps).
	opsOnce sync.Once
	ops     *mathfont.Upright
	opsErr  error
	// psi draws Ψ (psiStemmed).
	psi *mathfont.Upright
}

// stemmed returns the drawing of ∑, ∏ and ∐ (stemmedOps).
func (cm *cellMaths) stemmed(r Rules) (*mathfont.Upright, error) {
	cm.opsOnce.Do(func() {
		cm.ops, cm.opsErr = stemmedOps(cm, r)
	})
	return cm.ops, cm.opsErr
}

// stemmedOps returns the drawing of ∑, ∏ and ∐: ∏ and ∐ are as wide as the
// cell lets them be and keep at least the counter of H, their stems thinned
// where the cell forces it; ∑ has the stems of ∏.
func stemmedOps(cm *cellMaths, r Rules) (*mathfont.Upright, error) {
	path, err := cm.u.BigOperator(0x220F, OpHeight, r.Advance-2*r.MinSide)
	if err != nil {
		return nil, err
	}
	xs := path.CrossingsX(cm.p.Punct.MathAxis)
	if len(xs) != 4 {
		return nil, fmt.Errorf("the axis crosses ∏ %d times", len(xs))
	}
	thick, counter := xs[1]-xs[0], xs[2]-xs[1]
	if counter >= cm.p.Caps.HCounter {
		return cm.u, nil
	}
	// The stems of ∏ grow with its height from the stem of the capitals.
	q := cm.p
	q.Caps.Stem -= (cm.p.Caps.HCounter - counter) / 2 * q.Caps.Stem / thick
	cell := cm.cell
	return mathfont.NewUpright(q, &cell), nil
}

// psiStemmed returns the drawing of Ψ: its whites between the stems keep
// at least the share of the counter of H which they have in the regular, its
// stems thinned where the cell forces it, with the ink width of H.  The
// regular draws Ψ with u.
func psiStemmed(cm *cellMaths, r Rules) *mathfont.Upright {
	if !r.Bold {
		return cm.u
	}
	q := regularOf(r)
	reg := cellOf(paramsOf(q), q)
	white := func(u *mathfont.Upright, p design.Params) (float64, bool) {
		g, err := u.Glyph(0x03A8)
		if err != nil {
			return 0, false
		}
		xs := g.Path.CrossingsX(PsiWhiteAt * p.CapHeight)
		if len(xs) != 6 {
			return 0, false
		}
		return math.Min(xs[2]-xs[1], xs[4]-xs[3]), true
	}
	want, ok := white(reg.u, reg.p)
	if !ok {
		return cm.u
	}
	want *= cm.p.Caps.HCounter / reg.p.Caps.HCounter
	if w, ok := white(cm.u, cm.p); ok && w >= want {
		return cm.u
	}
	// The white is drawn at two stems, that of the regular's Ψ and the
	// mean of the two, and follows the stem linearly between them.
	at := func(stem float64) (*mathfont.Upright, float64, bool) {
		p := cm.p
		p.Caps.Stem = stem
		p.Caps.HCounter += 2 * (cm.p.Caps.Stem - stem)
		cell := cm.cell
		u := mathfont.NewUpright(p, &cell)
		w, ok := white(u, p)
		return u, w, ok
	}
	s0, s1 := reg.p.Caps.Stem, (reg.p.Caps.Stem+cm.p.Caps.Stem)/2
	_, w0, ok0 := at(s0)
	_, w1, ok1 := at(s1)
	if !ok0 || !ok1 || w0 == w1 {
		return cm.u
	}
	stem := math.Min(cm.p.Caps.Stem, whole(s0+(want-w0)*(s1-s0)/(w1-w0)))
	if u, _, ok := at(stem); ok {
		return u
	}
	return cm.u
}

// PsiWhiteAt is the height, as a share of the cap height, at which the
// whites between the stems of Ψ are measured (psiStemmed).
const PsiWhiteAt = 0.75

// upright returns the drawing of the sign c.
func (cm *cellMaths) upright(c rune) *mathfont.Upright {
	switch {
	case c == 0x03A8:
		return cm.psi
	case uprightArrows[c]:
		return cm.up
	case slantArrows[c]:
		return cm.slant
	case bothArrows[c]:
		return cm.both
	}
	return cm.u
}

// cells holds the cellMaths of each set of rules.
var cells sync.Map

// cellOf returns the maths glyphs of the rules r, whose base parameters are
// b.
func cellOf(b design.Params, r Rules) *cellMaths {
	v, _ := cells.LoadOrStore(r, &cellMaths{})
	c := v.(*cellMaths)
	c.once.Do(func() {
		c.p = cellParams(b, r)
		c.cell = mathfont.Cell{
			Arrow: ArrowInk, LongArrow: LongArrowInk, HeadHeight: ArrowHead, HeadLength: ArrowHeadLength,
			DSLine: dsLine(c.p), DSGap: DSGap, UpsilonFork: UpsilonFork}
		c.u = mathfont.NewUpright(c.p, &c.cell)
		c.cell.HookTop = hookTop(c.u, c.p)
		c.psi = psiStemmed(c, r)
		c.cell.UpsilonInk = psiInk(c.psi, r)
		up, slant, both := c.cell, c.cell, c.cell
		up.Arrow, slant.Arrow = UprightArrow, SlantArrow
		both.HeadHeight = math.Round(SmallHead * ArrowHead)
		both.HeadLength = math.Round(SmallHead * ArrowHeadLength)
		c.up, c.slant = mathfont.NewUpright(c.p, &up), mathfont.NewUpright(c.p, &slant)
		c.both = mathfont.NewUpright(c.p, &both)
	})
	return c
}

// hookTop returns the top of the hook of ↪ above the axis which leaves the
// white between the end of the hook and the head of → the clearance floor,
// and RoundSlack beyond it, where the hook of the maths font leaves less;
// zero keeps the hook of the maths font.
func hookTop(u *mathfont.Upright, p design.Params) float64 {
	arrow, err := u.Glyph(0x2192)
	if err != nil {
		return 0
	}
	hook, err := u.Glyph(0x21AA)
	if err != nil {
		return 0
	}
	_, _, _, head := arrow.Path.BBox()
	_, _, _, top := hook.Path.BBox()
	want := head + design.ClearanceFloor(p) + RoundSlack + p.Punct.MathThick
	if top >= want {
		return 0
	}
	return math.Ceil(want - p.Punct.MathAxis)
}

// psiInk returns the ink width of Ψ drawn by u for the rules r, or, where
// the weights of r do not let it pass, at the heaviest lighter weights at
// which it passes, as placeWith draws it.
func psiInk(u *mathfont.Upright, r Rules) float64 {
	if g, err := u.Glyph(0x03A8); err == nil {
		return inkWidth(g.Path)
	}
	for _, l := range r.lighter() {
		if g, err := cellOf(paramsOf(l), l).u.Glyph(0x03A8); err == nil {
			return inkWidth(g.Path)
		}
	}
	return 0
}

// mathGlyph builds the glyph name for the code point c from the maths font.
func mathGlyph(m *memo, name string, c rune, b design.Params, r Rules) Glyph {
	cm := cellOf(b, r)
	sm := cm // the maths glyphs of the signs
	if s, ok := r.signs(); ok && !unicode.IsLetter(c) {
		sm = cellOf(paramsOf(s), s)
	}
	switch {
	case bigOperators[c]:
		return bigOperatorGlyph(name, c, sm, r)
	case mathfont.DoubleStruckRoman(c) != "":
		if l, ok := r.lightest(); ok {
			// The doubled strokes take the lightest weights (lightest).
			return dsGlyph(name, c, paramsOf(l), l)
		}
		return dsGlyph(name, c, b, r)
	case unicode.Is(unicode.Greek, c) && unicode.IsLower(c):
		return greekGlyph(name, c, cm, r)
	}
	if l := cm.u.CopyOf(c); l != "" && runeOf(l) != 0 {
		g := m.place(l, b, r)
		g.Name, g.Rune = name, c
		return g
	}
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: c, Advance: r.Advance}, Params: sm.p}
	mg, err := sm.upright(c).Glyph(c)
	if err != nil {
		out.Err = err
		return out
	}
	path := mg.Path
	if limit := r.Advance - 2*r.MinSide; inkWidth(path) > limit {
		if geometric(c) {
			path, err = sm.shrunk(c, path, limit)
		} else {
			path, err = condensed(path, r)
		}
		if err != nil {
			out.Err = err
			return out
		}
	}
	return placedMath(out, path, r)
}

// geometric says whether the sign c is a geometric figure, round or
// square, which keeps its shape in the cell: the geometric shapes, the
// circled and squared operators and the empty set.
func geometric(c rune) bool {
	return c >= 0x25A0 && c <= 0x25FF || c >= 0x2295 && c <= 0x22A1 || c == 0x2205
}

// condensed returns the sign path, which is wider than the ink of the cell,
// narrowed across to that ink, with its height and the weight of its
// strokes (letterFit).
func condensed(path outline.Path, r Rules) (outline.Path, error) {
	return letterFit(path, 1, 1, strokeWeight(path), 0, 0, r)
}

// shrunk returns the geometric sign c, whose outline path is wider than
// limit, drawn smaller as a whole, so that its ink is limit wide, with its strokes as
// heavy as those of the other signs: it is drawn with the rule heavier by the
// inverse of the factor and then scaled by the factor, about the middle of
// its ink and the axis, or the baseline for a sign which is not centred on
// the axis.
func (cm *cellMaths) shrunk(c rune, path outline.Path, limit float64) (outline.Path, error) {
	k := limit / inkWidth(path)
	q := cm.p
	q.Punct.MathThick /= k
	q.Punct.MathVertexFlat /= k
	cell := cm.cell
	if uprightArrows[c] {
		cell.Arrow = UprightArrow
	} else if slantArrows[c] {
		cell.Arrow = SlantArrow
	}
	g, err := mathfont.NewUpright(q, &cell).Glyph(c)
	if err != nil {
		return nil, err
	}
	axis := cm.p.Punct.MathAxis
	x0, y0, x1, y1 := g.Path.BBox()
	cy := 0.0
	if math.Abs((y0+y1)/2-axis) < 2 {
		cy = axis
	}
	k = limit / (x1 - x0)
	cx := (x0 + x1) / 2
	return mapPath(g.Path, func(p outline.Point) outline.Point {
		return outline.Point{X: cx + (p.X-cx)*k, Y: cy + (p.Y-cy)*k}
	}), nil
}

// placedMath returns g with the outline path, rounded and centred in the
// cell.
func placedMath(g Glyph, path outline.Path, r Rules) Glyph {
	g.Path = centred(path.Round(), r)
	g.Ink = inkWidth(g.Path)
	return g
}

// bigOperatorGlyph draws the big operator c OpHeight high, OpInk wide,
// centred on the axis.  The circled operators are round, as wide as the
// cell lets them be; ∑, ∏ and ∐ are drawn by stemmedOps; the integral,
// IntHeight high, whose width follows its height, is condensed to the cell.
func bigOperatorGlyph(name string, c rune, cm *cellMaths, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: c, Advance: r.Advance}, Params: cm.p, Target: OpInk}
	ink, h := float64(OpInk), float64(OpHeight)
	limit := r.Advance - 2*r.MinSide
	if circledOperators[c] {
		ink, h = limit, limit
	}
	u := cm.u
	if c == 0x2211 || c == 0x220F || c == 0x2210 {
		var err error
		if u, err = cm.stemmed(r); err != nil {
			out.Err = err
			return out
		}
		if c != 0x2211 {
			ink = limit
		}
	}
	if c == 0x222B {
		h = IntHeight
	}
	path, err := u.BigOperator(c, h, ink)
	if err != nil {
		out.Err = err
		return out
	}
	if inkWidth(path) > limit {
		if path, err = condensed(path, r); err != nil {
			out.Err = err
			return out
		}
	}
	_, y0, _, y1 := path.BBox()
	return placedMath(out, moveXY(path, 0, cm.p.Punct.MathAxis-(y0+y1)/2), r)
}

// dsInk is the ink of a double-struck letter over that of the capital of
// the monospace it is drawn from, up to the widest ink of the cell.
const dsInk = 40

// DSRBowl is the width of the bowl of ℝ over that of R.
const DSRBowl = 0.78

// DSLine is the line of the double-struck letters over the stem of the
// capitals, and DSGap the white between the two lines of a doubled stroke.
const (
	DSLine = 0.55
	DSGap  = 64.0
)

// dsLine returns the line of the double-struck letters for the parameters p.
func dsLine(p design.Params) float64 { return math.Round(DSLine * p.Caps.Stem) }

// dsGlyph draws the double-struck letter c from the capital of the
// monospace it is made from, whose widths are fitted so that the ink of the
// double-struck letter is that of the capital and dsInk more.
func dsGlyph(name string, c rune, b design.Params, r Rules) Glyph {
	roman := mathfont.DoubleStruckRoman(c)
	f, ok := fits[roman]
	if ok && f.knob != nil {
		f.ink = math.Min(f.ink+dsInk, r.Advance-2*r.MinSide)
	}
	if roman == "R" && ok {
		// The bowl of ℝ is narrower than that of R, so that its leg,
		// which the fit lengthens to the ink, reaches clearly beyond it.
		t := f.tweak
		f.tweak = func(p *design.Params, r Rules) {
			t(p, r)
			p.Caps.CapBowls.RWidth = whole(p.Caps.CapBowls.RWidth * DSRBowl)
		}
	}
	g := fitBy("doublestruck", name, f, ok, b, r, func(q design.Params) (outline.Path, error) {
		rp, adv, err := draw(roman, q)
		if err != nil {
			return nil, err
		}
		d, err := mathfont.NewUpright(q, &mathfont.Cell{DSLine: dsLine(b), DSGap: DSGap}).DoubleStruck(c, rp, adv)
		return d.Path, err
	}, nil)
	g.Rune = c
	// What the knob of the capital cannot narrow enough, the tail of ℚ or
	// the four diagonals of 𝕎, is narrowed across, with its lines kept.
	if limit := r.Advance - 2*r.MinSide; g.Err == nil && inkWidth(g.Path) > limit {
		g.Path = centred(scaledTo(g.Path, limit, true).Round(), r)
		g.Ink = inkWidth(g.Path)
	}
	return g
}

// greekGlyph draws the letter c of the Greek lowercase, narrowed to GreekInk
// where it is wider.
func greekGlyph(name string, c rune, cm *cellMaths, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: c, Advance: r.Advance}, Params: cm.p}
	at := func(k float64) (outline.Path, error) {
		g, err := cm.u.Greek(c, k)
		return g.Path, err
	}
	path, err := at(1)
	if err != nil {
		out.Err = err
		return out
	}
	if w := inkWidth(path); w > GreekInk {
		// The narrowing of the centre lines leaves the strokes as thick as
		// they are, so that the ink narrows less than the factor: bisection
		// finds the factor which gives GreekInk.  A narrowing too strong
		// for the turns of the pen fails, and the factor is then larger.
		lo, hi := 0.7, 1.0
		best, found := path, false
		for range 8 {
			mid := (lo + hi) / 2
			p, err := at(mid)
			switch {
			case err != nil:
				lo = mid
			case inkWidth(p) > GreekInk:
				hi = mid
				if !found {
					best = p
				}
			default:
				lo, best, found = mid, p, true
			}
		}
		path = best
		out.Target = GreekInk
		if inkWidth(path) > GreekInk {
			// What the turns of the pen do not allow, ω, is narrowed
			// across with its stems kept.
			path = scaledTo(path, GreekInk, true)
		}
	}
	if r.Bold {
		// A letter of the bold which the heavier pen carries higher
		// than the same letter of the regular, ζ and ξ, whose heads
		// lie on the pen, is made as high as it, from the same lowest
		// ink.
		rr := regularOf(r)
		reg := greekGlyph(name, c, cellOf(paramsOf(rr), rr), rr)
		_, y0, _, y1 := path.BBox()
		if _, _, _, top := reg.Path.BBox(); reg.Err == nil && len(reg.Path) > 0 && y1 > top+GreekRise {
			path = keptHeights(path, y0, top)
		}
	}
	return placedMath(out, path, r)
}

// GreekRise is how much higher than the regular's a letter of the Greek
// lowercase of the bold may reach.
const GreekRise = 10.0
