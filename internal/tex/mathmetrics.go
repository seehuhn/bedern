// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"bytes"
	"fmt"
	"math"
	"slices"

	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/tfm"
)

// omxDelimiters are the lists of larger characters of the delimiters and of
// the radical in OMX: the seven sizes, of which .v1, .v3, .v5 and .v7 are the
// sizes of \big, \Big, \bigg and \Bigg at the positions which the kernel
// names and .v2, .v4 and .v6 are at the positions of omxSized, and for a
// delimiter with a recipe the position which carries the recipe.  The bars
// and the groups have their sizes at the positions of omxMore, a group
// its base before them.
var omxDelimiters = [][]int{
	{0x00, 0x80, 0x10, 0x90, 0x12, 0xA0, 0x20, 0x30}, // parenthesis
	{0x01, 0x81, 0x11, 0x91, 0x13, 0xA1, 0x21, 0x31},
	{0x02, 0x82, 0x68, 0x92, 0x14, 0xA2, 0x22, 0x32}, // bracket
	{0x03, 0x83, 0x69, 0x93, 0x15, 0xA3, 0x23, 0x33},
	{0x04, 0x84, 0x6A, 0x94, 0x16, 0xA4, 0x24, 0xC2}, // floor
	{0x05, 0x85, 0x6B, 0x95, 0x17, 0xA5, 0x25, 0xC3},
	{0x06, 0x86, 0x6C, 0x96, 0x18, 0xA6, 0x26, 0xC4}, // ceiling
	{0x07, 0x87, 0x6D, 0x97, 0x19, 0xA7, 0x27, 0xC5},
	{0x08, 0x88, 0x6E, 0x98, 0x1A, 0xA8, 0x28, 0x38}, // brace
	{0x09, 0x89, 0x6F, 0x99, 0x1B, 0xA9, 0x29, 0x39},
	{0x0A, 0x8A, 0x44, 0x9A, 0x1C, 0xAA, 0x2A}, // angle bracket
	{0x0B, 0x8B, 0x45, 0x9B, 0x1D, 0xAB, 0x2B},
	{0x0E, 0x8C, 0x2E, 0x9C, 0x1E, 0xAC, 0x2C},             // slash
	{0x0F, 0x8D, 0x2F, 0x9D, 0x1F, 0xAD, 0x2D},             // backslash
	{0x70, 0x8E, 0x71, 0x9E, 0x72, 0xAE, 0x73, 0x74},       // radical
	{0x0C, 0xD0, 0xD1, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6},       // bar
	{0x0D, 0xD7, 0xD8, 0xD9, 0xDA, 0xDB, 0xDC, 0xDD},       // double bar
	{0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7, 0xEA}, // group
	{0xEB, 0xEC, 0xED, 0xEE, 0xEF, 0xF0, 0xF1, 0xF2, 0xF5},
}

// omxOperators are the big operators of OMX, each with its size for text
// style and its size for display style: those of Computer Modern and ∬, ∭
// and ∯.
var omxOperators = [][]int{
	{0x46, 0x47}, {0x48, 0x49}, {0x4A, 0x4B}, {0x4C, 0x4D}, {0x4E, 0x4F},
	{0x50, 0x58}, {0x51, 0x59}, {0x52, 0x5A}, {0x53, 0x5B}, {0x54, 0x5C},
	{0x55, 0x5D}, {0x56, 0x5E}, {0x57, 0x5F}, {0x60, 0x61},
	{0xC8, 0xC9}, {0xCA, 0xCB}, {0xCC, 0xCD},
}

// omxIntegral is the position of the integral ∫ in OMX, in its size for text
// style; omxOperators lists its size for display style.
const omxIntegral = 0x52

// omxAccents are the lists of the wide accents of OMX in increasing width:
// the circumflex and the tilde, whose first three sizes are at the positions
// of Computer Modern, the caron and the breve.
var omxAccents = [][]int{
	{0x62, 0x63, 0x64, 0xB0, 0xB1, 0xB2},
	{0x65, 0x66, 0x67, 0xB3, 0xB4, 0xB5},
	{0xB6, 0xB7, 0xB8, 0xB9, 0xBA, 0xBB},
	{0xBC, 0xBD, 0xBE, 0xBF, 0xC0, 0xC1},
}

// omxTips are the four tips of the horizontal braces, from which the kernel
// builds \overbrace and \underbrace with rules between them, and the middles
// of the braces, which take the place of two tips in bedern.sty.
var omxTips = []int{0x7A, 0x7B, 0x7C, 0x7D, omxBraceMd, omxBraceMu}

// omxRecipes are the recipes of OMX by the position which carries them: those
// which end the lists of the delimiters and of the radical, and the recipes
// on the positions of parts on which the kernel declares \lgroup, \rgroup,
// \lmoustache, \rmoustache, \bracevert, \arrowvert, \Arrowvert and the
// vertical arrows.  The floors and the ceilings, \lgroup, \rgroup and the
// moustaches take parts of their own.
var omxRecipes = map[int]tfm.Recipe{
	0xD6: {Rep: 0xD6},
	0xDD: {Rep: 0xDD},
	0xC2: {Bot: 0xC2, Rep: 0xC6},
	0xC3: {Bot: 0xC3, Rep: 0xC7},
	0xC4: {Top: 0xC4, Rep: 0xC6},
	0xC5: {Top: 0xC5, Rep: 0xC7},
	0xEA: {Top: 0xE9, Bot: 0xE8, Rep: 0xEA},
	0xF5: {Top: 0xF4, Bot: 0xF3, Rep: 0xF5},
	0x30: {Top: 0x30, Bot: 0x40, Rep: 0x42},
	0x31: {Top: 0x31, Bot: 0x41, Rep: 0x43},
	0x32: {Top: 0x32, Bot: 0x34, Rep: 0x36},
	0x33: {Top: 0x33, Bot: 0x35, Rep: 0x37},
	0x34: {Bot: 0x34, Rep: 0x36},
	0x35: {Bot: 0x35, Rep: 0x37},
	0x36: {Top: 0x32, Rep: 0x36},
	0x37: {Top: 0x33, Rep: 0x37},
	0x38: {Top: 0x38, Mid: 0x3C, Bot: 0x3A, Rep: 0x3E},
	0x39: {Top: 0x39, Mid: 0x3D, Bot: 0x3B, Rep: 0xFD},
	0x3A: {Top: 0xE9, Bot: 0xE8, Rep: 0xEA},
	0x3B: {Top: 0xF4, Bot: 0xF3, Rep: 0xF5},
	0x3C: {Rep: 0x3F},
	0x3D: {Rep: 0x77},
	0x3E: {Rep: 0x3E},
	0x3F: {Top: 0x78, Bot: 0x79, Rep: 0x3F},
	0x40: {Top: 0xF7, Bot: 0xF6, Rep: 0xFA},
	0x41: {Top: 0xF9, Bot: 0xF8, Rep: 0xFA},
	0x42: {Rep: 0x42},
	0x43: {Rep: 0x43},
	0x74: {Top: 0x76, Bot: 0x74, Rep: 0x75},
	0x77: {Top: 0x7E, Bot: 0x7F, Rep: 0x77},
	0x78: {Top: 0x78, Rep: 0x3F},
	0x79: {Bot: 0x79, Rep: 0x3F},
	0x7E: {Top: 0x7E, Rep: 0x77},
	0x7F: {Bot: 0x7F, Rep: 0x77},
}

// ot1Ligs are the ligatures of OT1 for characters which have no key: the
// quotation marks, the dashes and the inverted marks.  Each entry gives the
// two characters and the result.
var ot1Ligs = [][3]int{
	{0x60, 0x60, 0x5C}, // two left quotes
	{0x27, 0x27, 0x22}, // two right quotes
	{0x2D, 0x2D, 0x7B}, // two hyphens
	{0x7B, 0x2D, 0x7C}, // en dash and hyphen
	{0x21, 0x60, 0x3C}, // exclamation mark and left quote
	{0x3F, 0x60, 0x3E}, // question mark and left quote
}

// The skew characters of OML and OMS, against which a character has the
// kern by which TeX moves an accent over it.
const (
	omlSkew = 0x7F
	omsSkew = 0x30
)

// The sizes of the delimiters of \atopwithdelims in display style and in the
// other styles, parameters 20 and 21 of OMS, in units of the em divided by
// 1000.  The MATH table has no constants for them; these are the values
// which luaotfload gives a font without them.
const (
	delim1 = 2400
	delim2 = 1010
)

// metrics completes the characters of the layouts: the ligatures and kerns
// of OT1, with the kerns of the regular from kern, the reduction of the
// tables of heights, depths and italics corrections, and the counts of the
// reports.
func (m *MathFonts) metrics(kern KernFunc) error {
	m.ot1Programs(kern)
	p := m.p
	for i, e := range m.Encodings() {
		l := m.layouts[e]
		hKeep := []float64{p.XHeight, p.Figures.Height, p.CapHeight, p.Ascender}
		dKeep := []float64{p.Descender}
		for c, ch := range l.Chars {
			if ch != nil && l.fixed[c] {
				hKeep = append(hKeep, ch.Height)
				dKeep = append(dKeep, ch.Depth)
			}
		}
		reds := []Reduction{
			l.reduceTable("height", 15, hKeep, func(ch *Char) *float64 { return &ch.Height }),
			l.reduceTable("depth", 15, dKeep, func(ch *Char) *float64 { return &ch.Depth }),
			l.reduceTable("italic", 63, nil, func(ch *Char) *float64 { return &ch.Italic }),
		}
		for _, r := range reds {
			limit := 15
			if r.Table == "italic" {
				limit = 63
			}
			if r.After > limit {
				return fmt.Errorf("%s: %d values of the %s, more than the format holds", m.TFMName(e), r.After, r.Table)
			}
		}
		r := &m.Reports[i]
		r.Reductions = reds
		for c, ch := range l.Chars {
			if ch == nil {
				continue
			}
			r.Chars++
			r.Ligs += len(ch.Ligs)
			r.Kerns += len(ch.Kerns)
			if _, ok := m.skewKern(e, c); ok {
				r.Kerns++
			}
		}
	}
	return nil
}

// ot1Programs gives the characters of OT1 their ligatures and kerns: the
// ligatures of the glyphs of the regular which have parts and those of
// ot1Ligs, and the kerns which kern gives for the pairs of glyphs of the
// regular, as NewMetrics does for T1.
func (m *MathFonts) ot1Programs(kern KernFunc) {
	l := m.layouts[OT1]
	slotOf := make(map[string]int)
	byParts := make(map[string]int)
	for c := 255; c >= 0; c-- {
		if ch := l.Chars[c]; ch != nil {
			g := m.Glyphs[ch.Glyph]
			slotOf[g.Name] = c
			if len(g.Parts) > 0 {
				byParts[partsKey(g.Parts)] = c
			}
		}
	}
	add := func(a, b, res int) {
		if l.Chars[a] == nil || l.Chars[b] == nil || l.Chars[res] == nil {
			return
		}
		l.Chars[a].Ligs = append(l.Chars[a].Ligs, Lig{Next: b, Result: res})
	}
	for res, ch := range l.Chars {
		if ch == nil {
			continue
		}
		parts := m.Glyphs[ch.Glyph].Parts
		n := len(parts)
		if n < 2 {
			continue
		}
		a, okA := slotOf[parts[0]]
		if n > 2 {
			a, okA = byParts[partsKey(parts[:n-1])]
		}
		b, okB := slotOf[parts[n-1]]
		if okA && okB {
			add(a, b, res)
		}
	}
	for _, lig := range ot1Ligs {
		add(lig[0], lig[1], lig[2])
	}
	for _, ch := range l.Chars {
		if ch != nil {
			slices.SortFunc(ch.Ligs, func(x, y Lig) int { return x.Next - y.Next })
		}
	}
	if kern == nil {
		return
	}
	k := func(a, b int) float64 {
		ra, rb := l.regular[a], l.regular[b]
		if ra < 0 || rb < 0 {
			return 0
		}
		return float64(kern(ra, rb))
	}
	forms := l.ligatureForms()
	for a, ca := range l.Chars {
		if ca == nil {
			continue
		}
		for b, cb := range l.Chars {
			if cb == nil || slices.ContainsFunc(ca.Ligs, func(x Lig) bool { return x.Next == b }) {
				continue
			}
			v := k(a, b)
			if fs := forms[b]; len(fs) > 0 {
				var ks []float64
				for _, f := range fs {
					ks = append(ks, k(a, f))
				}
				v = firstKern(b, v, ks)
			}
			if v != 0 {
				ca.Kerns = append(ca.Kerns, Kern{Next: b, Amount: v})
			}
		}
	}
}

// skewKern returns the kern of the position c of e against the skew
// character of e, which places an accent over it as the MATH table does: the
// top accent attachment less half the width and the italics correction,
// since TeX centres an accent over the width with the correction and moves
// it by this kern.  The kern is rounded to whole units, and false is
// returned for an encoding without a skew character and for a kern which is
// zero.
func (m *MathFonts) skewKern(e *Encoding, c int) (float64, bool) {
	if e != OML && e != OMS {
		return 0, false
	}
	l := m.layouts[e]
	ch := l.Chars[c]
	if ch == nil || !l.hasAttach[c] {
		return 0, false
	}
	k := math.RoundToEven(l.attach[c] - (ch.Width+ch.Italic)/2)
	return k, k != 0
}

// skewChar returns the position of the skew character of e, or -1.
func skewChar(e *Encoding) int {
	switch e {
	case OML:
		return omlSkew
	case OMS:
		return omsSkew
	}
	return -1
}

// params returns the font parameters of the metric file of e, in units of
// the em divided by 1000, except the slant, which is a ratio and zero in
// every font.  Parameter 2, the interword space, is zero in a font of
// mathematics; OT1 is a text font, with the space of the regular.
func (m *MathFonts) params(e *Encoding) []float64 {
	p := m.p
	c := mathfont.Constants(p)
	quad := p.UnitsPerEm
	accent := accentBaseHeight(p)
	switch e {
	case OT1:
		return []float64{0, m.space, m.space / 2, m.space / 3, accent, quad, m.space / 3}
	case OML, MSA, MSB, BB:
		return []float64{0, 0, 0, 0, accent, quad, 0}
	case OMS:
		return []float64{
			0, 0, 0, 0, p.XHeight, quad, 0,
			float64(c.FractionNumeratorDisplayStyleShiftUp.V),
			float64(c.FractionNumeratorShiftUp.V),
			float64(c.StackTopShiftUp.V),
			float64(c.FractionDenominatorDisplayStyleShiftDown.V),
			float64(c.FractionDenominatorShiftDown.V),
			float64(c.SuperscriptShiftUp.V),
			float64(c.SuperscriptShiftUp.V),
			float64(c.SuperscriptShiftUpCramped.V),
			float64(c.SubscriptShiftDown.V),
			float64(c.SubscriptShiftDown.V),
			float64(c.SuperscriptBaselineDropMax.V),
			float64(c.SubscriptBaselineDropMin.V),
			delim1, delim2,
			float64(c.AxisHeight.V),
		}
	case OMX:
		return []float64{
			0, 0, 0, 0, accent, quad, 0,
			float64(c.FractionRuleThickness.V),
			float64(c.UpperLimitGapMin.V),
			float64(c.LowerLimitGapMin.V),
			float64(c.UpperLimitBaselineRiseMin.V),
			float64(c.LowerLimitBaselineDropMin.V),
			0,
		}
	}
	return nil
}

// omsNot is the position of the slash of \not in OMS.
const omsNot = 0x36

// TFM returns the metric file of the font of mathematics in the encoding e,
// which is one of m.Encodings().  The design size is 10 pt, and one em is
// one design size.  The parameters are those of params.  The characters of
// OMX have the lists of larger characters of omxDelimiters, omxOperators and
// omxAccents and the recipes of omxRecipes, wherever the characters which
// they name exist.  OML and OMS have the kerns of skewKern against their
// skew characters, OT1 the ligatures and kerns of ot1Programs.
func (m *MathFonts) TFM(e *Encoding) ([]byte, error) {
	l, ok := m.layouts[e]
	if !ok {
		return nil, fmt.Errorf("no font of mathematics in the encoding %s", e.Name)
	}
	f := tfm.NewFont()
	f.DesignSize = DesignSize * tfm.Unity
	f.CodingScheme = e.Scheme
	f.Family = "BEDERN"
	if e == OML {
		f.Face = 1
	}
	for i, v := range m.params(e) {
		if i == 0 {
			f.Params = append(f.Params, tfm.FixFromFloat(v))
		} else {
			f.Params = append(f.Params, fix(v))
		}
	}
	for c, ch := range l.Chars {
		if ch == nil {
			continue
		}
		f.Chars[c] = &tfm.Char{
			Width:  fix(ch.Width),
			Height: fix(ch.Height),
			Depth:  fix(ch.Depth),
			Italic: fix(ch.Italic),
		}
		// \not, as in cmsy10: no width, so that the slash hangs right over
		// the relation which follows.
		if e == OMS && c == omsNot {
			f.Chars[c].Width = 0
		}
	}
	if e == OMX {
		for _, list := range slices.Concat(omxDelimiters, omxOperators, omxAccents) {
			for i := 0; i+1 < len(list); i++ {
				a, b := list[i], list[i+1]
				if f.Chars[a] == nil || f.Chars[b] == nil {
					break
				}
				f.Chars[a].Tag = tfm.ListTag
				f.Chars[a].NextLarger = uint8(b)
			}
		}
		for c, r := range omxRecipes {
			if f.Chars[c] == nil || !recipeExists(f, r) {
				continue
			}
			if f.Chars[c].Tag != tfm.NoTag {
				return nil, fmt.Errorf("%s: the position %#02x has a list and a recipe", m.TFMName(e), c)
			}
			f.Chars[c].Tag = tfm.ExtTag
			f.Chars[c].Recipe = r
		}
	}
	if e == MSB {
		for _, list := range amsAccents {
			f.Chars[list[0]].Tag = tfm.ListTag
			f.Chars[list[0]].NextLarger = uint8(list[1])
		}
	}
	progs := make(map[int][]tfm.Step)
	skew := skewChar(e)
	for c, ch := range l.Chars {
		if ch == nil {
			continue
		}
		var steps []tfm.Step
		for _, lig := range ch.Ligs {
			steps = append(steps, tfm.Step{Next: uint8(lig.Next), Op: tfm.OpLig, Result: uint8(lig.Result)})
		}
		for _, k := range ch.Kerns {
			steps = append(steps, tfm.Step{Next: uint8(k.Next), Op: tfm.OpKern, Kern: fix(k.Amount)})
		}
		if k, ok := m.skewKern(e, c); ok {
			steps = append(steps, tfm.Step{Next: uint8(skew), Op: tfm.OpKern, Kern: fix(k)})
		}
		if len(steps) > 0 {
			progs[c] = steps
		}
	}
	f.LigTable = tfm.Programs(progs)
	var buf bytes.Buffer
	report, err := f.Write(&buf)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", m.TFMName(e), err)
	}
	if len(report.Reductions) > 0 {
		r := report.Reductions[0]
		return nil, fmt.Errorf("%s: the table of the %ss has %d values, more than the format holds", m.TFMName(e), r.Table, r.From)
	}
	return buf.Bytes(), nil
}

// recipeExists says whether every part of the recipe r is a character of f.
func recipeExists(f *tfm.Font, r tfm.Recipe) bool {
	for _, c := range []uint8{r.Top, r.Mid, r.Bot} {
		if c != 0 && f.Chars[c] == nil {
			return false
		}
	}
	return f.Chars[r.Rep] != nil
}
