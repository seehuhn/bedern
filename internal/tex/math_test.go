// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/outline"
	"seehuhn.de/go/bedern/internal/tfm"
)

// pendingMath lists, for each encoding of mathematics, the positions whose
// glyphs Bedern Math does not have yet.  A glyph which is built must leave
// the list.
var pendingMath = map[string][]int{}

// The glyphs of Bedern Math and of the regular, built once for the tests of
// the full tier.
var (
	mathOnce    sync.Once
	mathGlyphs  []mathfont.Glyph
	mathRegular []glyphs.Glyph
	mathFonts   *MathFonts
	mathErr     error
)

// realMath returns the fonts of mathematics made from Bedern Math and the
// regular, without the kerns of the regular.  It skips the test in the
// routine tier, which does not build Bedern Math.
func realMath(t *testing.T) (*MathFonts, []mathfont.Glyph) {
	t.Helper()
	if testing.Short() {
		t.Skip("the full tier builds Bedern Math")
	}
	mathOnce.Do(func() {
		p := design.Regular()
		if mathGlyphs, mathErr = mathfont.Glyphs(p); mathErr != nil {
			return
		}
		mathRegular = ForTeX(p, glyphs.Set(p))
		mathFonts, mathErr = NewMathFonts(p, mathGlyphs, mathRegular, nil)
	})
	if mathErr != nil {
		t.Fatal(mathErr)
	}
	return mathFonts, mathGlyphs
}

// TestMathPending checks that every position of each encoding of
// mathematics has a glyph with ink, except the positions of pendingMath, and
// that no position of pendingMath has a glyph.
func TestMathPending(t *testing.T) {
	m, _ := realMath(t)
	for _, e := range MathEncodings {
		l := m.layouts[e]
		var missing []int
		for c, s := range e.Slots {
			if !s.used() {
				continue
			}
			if ch := l.Chars[c]; ch == nil || len(m.Glyphs[ch.Glyph].Path) == 0 {
				missing = append(missing, c)
			}
		}
		pending := pendingMath[e.Name]
		for _, c := range missing {
			if !slices.Contains(pending, c) {
				t.Errorf("%s: the position %#02x (%s) has no glyph with ink", e.Name, c, e.Describe(c))
			}
		}
		for _, c := range pending {
			if !slices.Contains(missing, c) {
				t.Errorf("%s: the position %#02x (%s) has a glyph; take it off the list of pending positions", e.Name, c, e.Describe(c))
			}
		}
	}
}

// readMathTFM returns the metric file of m in the encoding e, read back.
func readMathTFM(t *testing.T, m *MathFonts, e *Encoding) *tfm.File {
	t.Helper()
	data, err := m.TFM(e)
	if err != nil {
		t.Fatal(err)
	}
	file, err := tfm.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("%s: %v", MathTFM(e), err)
	}
	return file
}

// TestMathMetricFiles checks the metric files of the fonts of mathematics:
// the checks of TFtoPL find nothing, the numbers of parameters are 7, 7, 22
// and 13 with the interword space zero in the fonts of mathematics, the
// tables of dimensions fit the format, and the width of every character is
// the advance of its glyph in the font program.
func TestMathMetricFiles(t *testing.T) {
	m, _ := realMath(t)
	counts := map[*Encoding]int{OT1: 7, OML: 7, OMS: 22, OMX: 13, MSA: 7, MSB: 7, BB: 7}
	for _, e := range MathEncodings {
		file := readMathTFM(t, m, e)
		name := MathTFM(e)
		for _, f := range file.Check() {
			t.Errorf("%s: %s", name, f.Text)
		}
		if len(file.Param) != counts[e] {
			t.Errorf("%s: %d parameters, want %d", name, len(file.Param), counts[e])
		}
		if e != OT1 && len(file.Param) > 1 && file.Param[1] != 0 {
			t.Errorf("%s: the interword space is %v, want zero", name, file.Param[1])
		}
		for _, tab := range []struct {
			name  string
			n     int
			limit int
		}{
			{"heights", len(file.Height), 16}, {"depths", len(file.Depth), 16}, {"italics corrections", len(file.Italic), 64},
		} {
			if tab.n > tab.limit {
				t.Errorf("%s: %d %s, want at most %d with zero", name, tab.n, tab.name, tab.limit)
			}
		}
		for c, i := range m.index(e) {
			if file.Exists(c) != (i >= 0) {
				t.Errorf("%s: the character %#02x exists: %t, its glyph: %t", name, c, file.Exists(c), i >= 0)
			}
			if i < 0 {
				continue
			}
			want := fix(m.Glyphs[i].Advance)
			if e == OMS && c == omsNot {
				want = 0 // the slash of \not hangs right
			}
			if got := file.CharWidth(c); got-want > 1 || want-got > 1 {
				t.Errorf("%s: the width of %s is %v, its advance %v", name, m.Glyphs[i].Name, got, want)
			}
		}
	}
}

// TestMathParameters checks the parameters of OMS and OMX against the
// constants of the MATH table and parameter 5 of the fonts which hold
// accents.
func TestMathParameters(t *testing.T) {
	m, _ := realMath(t)
	p := design.Regular()
	c := mathfont.Constants(p)
	accent := float64(c.AccentBaseHeight.V)
	for _, tc := range []struct {
		e     *Encoding
		param int
		want  float64
	}{
		{OT1, 5, accent}, {OML, 5, accent}, {OMX, 5, accent}, {OMS, 5, p.XHeight},
		{OMS, 8, float64(c.FractionNumeratorDisplayStyleShiftUp.V)},
		{OMS, 9, float64(c.FractionNumeratorShiftUp.V)},
		{OMS, 10, float64(c.StackTopShiftUp.V)},
		{OMS, 11, float64(c.FractionDenominatorDisplayStyleShiftDown.V)},
		{OMS, 12, float64(c.FractionDenominatorShiftDown.V)},
		{OMS, 13, float64(c.SuperscriptShiftUp.V)},
		{OMS, 14, float64(c.SuperscriptShiftUp.V)},
		{OMS, 15, float64(c.SuperscriptShiftUpCramped.V)},
		{OMS, 16, float64(c.SubscriptShiftDown.V)},
		{OMS, 17, float64(c.SubscriptShiftDown.V)},
		{OMS, 18, float64(c.SuperscriptBaselineDropMax.V)},
		{OMS, 19, float64(c.SubscriptBaselineDropMin.V)},
		{OMS, 20, delim1}, {OMS, 21, delim2},
		{OMS, 22, float64(c.AxisHeight.V)},
		{OMX, 8, float64(c.FractionRuleThickness.V)},
		{OMX, 9, float64(c.UpperLimitGapMin.V)},
		{OMX, 10, float64(c.LowerLimitGapMin.V)},
		{OMX, 11, float64(c.UpperLimitBaselineRiseMin.V)},
		{OMX, 12, float64(c.LowerLimitBaselineDropMin.V)},
		{OMX, 13, 0},
	} {
		file := readMathTFM(t, m, tc.e)
		if got := file.Param[tc.param-1]; got != fix(tc.want) {
			t.Errorf("%s: parameter %d is %v, want %v", MathTFM(tc.e), tc.param, got, fix(tc.want))
		}
	}
}

// TestMathExtension checks the lists of larger characters and the recipes of
// OMX: each step of a list and each recipe whose characters exist is in the
// file, and no other; the two ends of a parenthesis without an extender
// make the largest size of the parenthesis, and each extender adds the
// length of its stroke; every radical has the rule thickness as its height.
func TestMathExtension(t *testing.T) {
	m, gs := realMath(t)
	file := readMathTFM(t, m, OMX)
	for _, list := range slices.Concat(omxDelimiters, omxOperators, omxAccents) {
		for i, c := range list {
			if !file.Exists(c) {
				continue
			}
			next, ok := file.NextLarger(c)
			want := i+1 < len(list) && file.Exists(list[i+1])
			switch {
			case want && (!ok || next != list[i+1]):
				t.Errorf("OMX: the next larger character of %#02x is %#02x (%t), want %#02x", c, next, ok, list[i+1])
			case !want && ok:
				t.Errorf("OMX: %#02x has the next larger character %#02x", c, next)
			}
		}
	}
	for c := range 256 {
		r, ok := file.Recipe(c)
		want, specified := omxRecipes[c]
		exists := specified && file.Exists(c) && file.Exists(int(want.Rep))
		for _, part := range []uint8{want.Top, want.Mid, want.Bot} {
			exists = exists && (part == 0 || file.Exists(int(part)))
		}
		switch {
		case exists && (!ok || r != want):
			t.Errorf("OMX: the recipe of %#02x is %+v (%t), want %+v", c, r, ok, want)
		case !exists && ok:
			t.Errorf("OMX: %#02x has the recipe %+v", c, r)
		}
	}
	length := func(c int) float64 { return (file.CharHeight(c) + file.CharDepth(c)).Float() * 1000 }
	var v7 float64
	for _, g := range gs {
		if g.Name == "parenleft.v7" {
			_, y0, _, y1 := g.Path.BBox()
			v7 = y1 - y0
		}
	}
	if got := length(0x30) + length(0x40); math.Abs(got-v7-2*sizeMargin) > 0.01 {
		t.Errorf("OMX: the ends of the parenthesis make %g units, the largest size %g", got, v7)
	}
	if got := length(0x42); math.Abs(got-300) > 0.01 {
		t.Errorf("OMX: the extender of the parenthesis adds %g units, want the 300 of its stroke", got)
	}
	rule := fix(float64(mathfont.Constants(design.Regular()).RadicalRuleThickness.V))
	for _, c := range []int{0x70, 0x71, 0x72, 0x73, 0x76} {
		if got := file.CharHeight(c); got != rule {
			t.Errorf("OMX: the radical %#02x has the height %v, want the rule thickness %v", c, got, rule)
		}
	}
	oms := readMathTFM(t, m, OMS)
	if got := oms.CharHeight(omsRadical); got != rule {
		t.Errorf("OMS: the radical has the height %v, want the rule thickness %v", got, rule)
	}
}

// TestMathSizesReachTheirHeight requires every size of a delimiter in OMX to
// be at least as tall in TeX as its glyph, at 10 pt, 5 pt and 4 pt: TeX takes
// each dimension of a metric file rounded down to the scaled point, and a
// size which falls short of its height is passed over for a delimiter of
// exactly that height.
func TestMathSizesReachTheirHeight(t *testing.T) {
	m, gs := realMath(t)
	file := readMathTFM(t, m, OMX)
	byName := make(map[string]mathfont.Glyph)
	for _, g := range gs {
		byName[g.Name] = g
	}
	scaled := func(f tfm.Fix, z int64) int64 { return int64(f) * z >> 20 }
	for _, list := range omxDelimiters {
		for _, c := range list {
			g, ok := byName[OMX.Slots[c].Name]
			if !ok || omxRoleOf(c) != roleSize || !file.Exists(c) {
				continue
			}
			_, y0, _, y1 := g.Path.Round().BBox()
			for _, z := range []int64{10 << 16, 5 << 16, 4 << 16} {
				got := scaled(file.CharHeight(c), z) + scaled(file.CharDepth(c), z)
				if want := int64(math.Ceil((y1 - y0) / 1000 * float64(z))); got < want {
					t.Errorf("OMX: %s is %d sp tall at %d pt, want %d", g.Name, got, z>>16, want)
				}
			}
		}
	}
}

// TestMathMetricFilesFitTheFormat requires every metric file of the regular
// fonts of mathematics to keep within the tables of the format: 255 widths,
// 15 heights, 15 depths and 63 italic corrections besides the zero.
// TestBoldMathFonts requires the same of the bold.
func TestMathMetricFilesFitTheFormat(t *testing.T) {
	m, _ := realMath(t)
	for _, e := range MathEncodings {
		data, err := m.TFM(e)
		if err != nil {
			t.Error(err)
			continue
		}
		checkTFMLimits(t, m.TFMName(e), data)
	}
}

// checkTFMLimits reports a metric file whose tables of dimensions exceed
// those of the format.
func checkTFMLimits(t *testing.T, name string, data []byte) {
	t.Helper()
	file, err := tfm.Read(bytes.NewReader(data))
	if err != nil {
		t.Errorf("%s: %v", name, err)
		return
	}
	for _, tab := range []struct {
		name string
		n    int
		max  int
	}{
		{"widths", len(file.Width), 256}, {"heights", len(file.Height), 16},
		{"depths", len(file.Depth), 16}, {"italic corrections", len(file.Italic), 64},
	} {
		if tab.n > tab.max {
			t.Errorf("%s: %d %s with the zero, the format holds %d", name, tab.n, tab.name, tab.max)
		}
	}
}

// TestMathRecipesKeepTheirWidth requires the parts of the recipe which ends
// the list of each delimiter of OMX to be as wide as its extender, whose
// width TeX gives the assembled delimiter.
func TestMathRecipesKeepTheirWidth(t *testing.T) {
	m, _ := realMath(t)
	file := readMathTFM(t, m, OMX)
	for _, list := range omxDelimiters {
		c := list[len(list)-1]
		r, ok := file.Recipe(c)
		if !ok {
			continue
		}
		w := file.CharWidth(int(r.Rep))
		for _, q := range []uint8{r.Top, r.Mid, r.Bot} {
			if q != 0 && file.CharWidth(int(q)) != w {
				t.Errorf("OMX: the part %s of the recipe of %#x is %v wide, its extender %s %v",
					OMX.Slots[q].Name, c, file.CharWidth(int(q)), OMX.Slots[r.Rep].Name, w)
			}
		}
	}
}

// TestMathLetters checks the letters of OML and the characters of OMS: the
// width with the italics correction is the advance with the italics
// correction of Bedern Math, so that a superscript and the next character
// stand where they do in LuaTeX, and the kern against the skew character
// is the top accent attachment less half of the width and the italics
// correction, rounded to whole units, and only where it is not zero.
func TestMathLetters(t *testing.T) {
	m, gs := realMath(t)
	byName, byRune := indexMath(gs)
	for _, e := range []*Encoding{OML, OMS} {
		file := readMathTFM(t, m, e)
		skew := skewChar(e)
		for c, s := range e.Slots {
			if !file.Exists(c) {
				continue
			}
			i, _ := lookup(s, byName, byRune)
			g := gs[i]
			if e == OMS && c == omsNot {
				continue // the width is zero: the slash hangs right
			}
			w, ic := file.CharWidth(c).Float()*1000, file.CharItalic(c).Float()*1000
			if e == OML && math.Abs(w+ic-g.Advance-g.Italic) > 0.01 {
				t.Errorf("%s: %s is %g wide with its correction, want %g", e.Name, g.Name, w+ic, g.Advance+g.Italic)
			}
			if len(g.Path) == 0 {
				continue
			}
			x0, _, x1, _ := g.Path.Round().BBox()
			attach := (x0 + x1) / 2
			if g.Attached {
				attach = g.Attach
			}
			want := attach - (w+ic)/2
			got := file.KernBetween(c, skew).Float() * 1000
			if math.Abs(got-want) > 0.5+1e-3 || (got == 0 && math.Abs(want) > 0.5+1e-3) {
				t.Errorf("%s: the kern of %s against the skew character is %g, want %g", e.Name, g.Name, got, want)
			}
		}
	}
}

// syntheticMath returns glyphs of Bedern Math for the tests of the routine
// tier: a rectangle for every position of the encodings of mathematics and
// the horizontal brace of which the tips of OMX are parts.
func syntheticMath() []mathfont.Glyph {
	gs := []mathfont.Glyph{{Name: ".notdef", Advance: 500}}
	seen := make(map[Slot]bool)
	for _, e := range MathEncodings {
		for _, s := range e.Slots {
			if !s.used() || seen[s] {
				continue
			}
			seen[s] = true
			name := s.Name
			if name == "" {
				name = fmt.Sprintf("u%04X", s.Rune)
			}
			b := box(name, s.Rune, -100, 400, 450)
			gs = append(gs, mathfont.Glyph{Name: name, Rune: s.Rune, Advance: 500, Path: b.Path})
		}
	}
	var ext outline.Path
	ext.MoveTo(0, 0)
	ext.LineTo(600, 0)
	ext.LineTo(600, 50)
	ext.LineTo(0, 50)
	gs = append(gs, mathfont.Glyph{Name: "brace.ext", Advance: 600, Path: ext})
	var parts []mathfont.Part
	for _, c := range omxTips {
		parts = append(parts, mathfont.Part{Name: OMX.Slots[c].Name})
	}
	parts = append(parts, mathfont.Part{Name: "brace.ext", Extender: true})
	return append(gs, mathfont.Glyph{Name: "brace", Advance: 600, Horizontal: true, Parts: parts})
}

// syntheticFiles returns the files of Files for three fonts of rectangles,
// a regular, a bold and an italic, with the files of AddMath for the regular
// and the bold fonts of mathematics of syntheticMath and the files of AddMono
// for the four monospaced fonts of syntheticMono.
func syntheticFiles(t *testing.T) map[string][]byte {
	t.Helper()
	p := design.Regular()
	gs := allGlyphs()
	fonts := []*Font{
		{Style: design.RegularStyle(), Series: "m", Glyphs: gs},
		{Style: design.BoldStyle(), Series: "b", Glyphs: gs},
		{Style: design.ItalicStyle(), Series: "m", Glyphs: gs, Angle: 0.25},
	}
	none := func(a, b int) int { return 0 }
	files, _, err := Files(fonts, []design.Params{p, p, p}, []KernFunc{none, none, none}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMathFonts(p, syntheticMath(), gs, none)
	if err != nil {
		t.Fatal(err)
	}
	bold, err := NewBoldMathFonts(p, syntheticMath(), gs, none)
	if err != nil {
		t.Fatal(err)
	}
	if err := AddMath(files, fonts, []*MathFonts{m, bold}, testNow); err != nil {
		t.Fatal(err)
	}
	if err := AddMono(files, syntheticMono(), testNow); err != nil {
		t.Fatal(err)
	}
	return files
}

// TestMathFiles checks the files which AddMath adds: a metric file, an
// encoding file and a font definition file for each encoding, with the skew
// characters of OML and OMS and one size range, the lines of the map file
// over the one font program, and the mappings of the glyphs to Unicode,
// before the end of that file; and the bold fonts of OT1, OML, OMS and OMX over
// the bold font program in the series b, with bx as a substitute, and the
// italic metric file of OT1Italic as the shape it of OT1.
func TestMathFiles(t *testing.T) {
	files := syntheticFiles(t)
	for _, e := range BoldMathEncodings {
		if len(files[DirTFM+"/"+BoldMathTFM(e)+".tfm"]) == 0 {
			t.Errorf("the metric file %s is missing", BoldMathTFM(e))
		}
		line := fmt.Sprintf("%s BedernMath-Bold \"Bedern%sEncoding ReEncodeFont\" <bedern-%s.enc <%s\n",
			BoldMathTFM(e), e.Name, e.Tag(), BoldMathPFB)
		if !strings.Contains(string(files[DirMap+"/"+MapFile]), line) {
			t.Errorf("the map file lacks the line %q", line)
		}
	}
	for name, want := range map[string]string{
		"ot1bedern.fd": `\DeclareFontShape{OT1}{bedern}{b}{n}{<-> bedern-mathbold-ot1}{}` + "\n" +
			`\DeclareFontShape{OT1}{bedern}{m}{it}{<-> bedern-italic-ot1-it}{}` + "\n" +
			`\DeclareFontShape{OT1}{bedern}{bx}{n}{<->ssub * bedern/b/n}{}`,
		"omlbedern.fd": `\DeclareFontShape{OML}{bedern}{b}{it}{<-> bedern-mathbold-oml}{}` + "\n" +
			`\DeclareFontShape{OML}{bedern}{bx}{it}{<->ssub * bedern/b/it}{}`,
		"omsbedern.fd": `\DeclareFontShape{OMS}{bedern}{b}{n}{<-> bedern-mathbold-oms}{}` + "\n" +
			`\DeclareFontShape{OMS}{bedern}{bx}{n}{<->ssub * bedern/b/n}{}`,
		"omxbedern.fd": `\DeclareFontShape{OMX}{bedern}{b}{n}{<-> bedern-mathbold-omx}{}` + "\n" +
			`\DeclareFontShape{OMX}{bedern}{bx}{n}{<->ssub * bedern/b/n}{}`,
	} {
		if !strings.Contains(string(files[DirLaTeX+"/"+name]), want+"\n") {
			t.Errorf("%s lacks the lines\n%s", name, want)
		}
	}
	for _, e := range MathEncodings {
		for _, name := range []string{
			DirTFM + "/" + MathTFM(e) + ".tfm",
			DirEnc + "/" + e.EncFile(),
			DirLaTeX + "/" + FDFile(e),
		} {
			if e.isAMS() && strings.HasSuffix(name, ".fd") {
				continue
			}
			if len(files[name]) == 0 {
				t.Errorf("the file %s is missing or empty", name)
			}
		}
		line := fmt.Sprintf("%s %s \"Bedern%sEncoding ReEncodeFont\" <bedern-%s.enc <%s\n",
			MathTFM(e), mathfont.PostScript, e.Name, e.Tag(), MathPFB)
		if !strings.Contains(string(files[DirMap+"/"+MapFile]), line) {
			t.Errorf("the map file lacks the line %q", line)
		}
	}
	for name, want := range map[string]string{
		"omlbedern.fd": `\DeclareFontFamily{OML}{bedern}{\skewchar\font=127 }` + "\n" +
			`\DeclareFontShape{OML}{bedern}{m}{it}{<-> bedern-math-oml}{}`,
		"omsbedern.fd": `\DeclareFontFamily{OMS}{bedern}{\skewchar\font=48 }` + "\n" +
			`\DeclareFontShape{OMS}{bedern}{m}{n}{<-> bedern-math-oms}{}`,
		"omxbedern.fd": `\DeclareFontFamily{OMX}{bedern}{}` + "\n" +
			`\DeclareFontShape{OMX}{bedern}{m}{n}{<-> bedern-math-omx}{}`,
		"ot1bedern.fd": `\DeclareFontFamily{OT1}{bedern}{}` + "\n" +
			`\DeclareFontShape{OT1}{bedern}{m}{n}{<-> bedern-math-ot1}{}`,
	} {
		if !strings.Contains(string(files[DirLaTeX+"/"+name]), want+"\n") {
			t.Errorf("%s lacks the lines\n%s", name, want)
		}
	}
	uni := string(files[DirGeneric+"/"+UnicodeFile])
	for _, want := range []string{
		`\pdfglyphtounicode{tfm:bedern-math-oml/u1D44E}{1D44E}`,
		`\pdfglyphtounicode{tfm:bedern-math-omx/uni2211.d}{2211}`,
		`\pdfglyphtounicode{tfm:bedern-math-oms/u221A}{221A}`,
		`\pdfglyphtounicode{tfm:bedern-regular-t1/u00E9}{00E9}`,
		`\pdfglyphtounicode{tfm:bedern-mathbold-oml/u1D44E}{1D44E}`,
		`\pdfglyphtounicode{tfm:bedern-mathbold-omx/uni2211.d}{2211}`,
	} {
		if !strings.Contains(uni, want+"\n") {
			t.Errorf("the mappings to Unicode lack the line %s", want)
		}
	}
	if strings.Count(uni, `\endinput`) != 1 || !strings.HasSuffix(uni, "\\endinput\n") {
		t.Error("the mappings to Unicode do not end with the one \\endinput")
	}
}

// TestMathUpperHalf checks the positions 128 to 255 of the encodings of
// mathematics: every list of larger characters of a delimiter runs through
// the seven sizes .v1 to .v7 in order, after the base for ⟮ and ⟯, those of
// the wide accents through .h1 to .h6, each integral of omxIntegrals is
// followed by its display size, OMS holds the symbols of omsUpper from 0x80
// and OT1 the upright Greek at the low bytes of the code points.
func TestMathUpperHalf(t *testing.T) {
	for _, list := range omxDelimiters {
		if omxRoleOf(list[0]) == roleBase {
			list = list[1:] // ⟮ or ⟯ before its sizes
		}
		base, _, _ := strings.Cut(OMX.Slots[list[0]].Name, ".")
		for i := range 7 {
			if got, want := OMX.Slots[list[i]].Name, fmt.Sprintf("%s.v%d", base, i+1); got != want {
				t.Errorf("OMX: the size %d of %s is %s, want %s", i+1, base, got, want)
			}
		}
	}
	for _, list := range omxAccents {
		base, _, _ := strings.Cut(OMX.Slots[list[0]].Name, ".")
		if len(list) != 6 {
			t.Errorf("OMX: %d wider forms of %s, want 6", len(list), base)
		}
		for i, c := range list {
			if got, want := OMX.Slots[c].Name, fmt.Sprintf("%s.h%d", base, i+1); got != want {
				t.Errorf("OMX: the wider form %d of %s is %s, want %s", i+1, base, got, want)
			}
		}
	}
	for _, a := range omxWideAccents {
		if !slices.ContainsFunc(omxAccents, func(l []int) bool { return l[0] == a.Pos }) {
			t.Errorf("OMX: \\%s starts at %#02x, which begins no list of wide accents", a.Name, a.Pos)
		}
	}
	for i, m := range omxIntegrals {
		c := 0xC8 + 2*i
		if OMX.Slots[c].Rune != m.Rune || OMX.Slots[c+1].Name != fmt.Sprintf("uni%04X.d", m.Rune) ||
			!slices.ContainsFunc(omxOperators, func(l []int) bool { return l[0] == c && l[1] == c+1 }) {
			t.Errorf("OMX: the integral U+%04X is not at %#02x with its display size after it", m.Rune, c)
		}
	}
	for i, m := range omsUpper {
		if got := OMS.Slots[0x80+i].Rune; got != m.Rune {
			t.Errorf("OMS: the position %#02x holds U+%04X, want U+%04X", 0x80+i, got, m.Rune)
		}
	}
	greek := ot1Greek()
	if len(greek) != 31 {
		t.Errorf("%d upright Greek letters, want 31", len(greek))
	}
	for _, m := range greek {
		if got := OT1.Slots[m.Rune&0xFF].Rune; got != m.Rune {
			t.Errorf("OT1: the position %#02x holds U+%04X, want U+%04X", m.Rune&0xFF, got, m.Rune)
		}
	}
	for _, e := range MathEncodings {
		for c := range 0x80 {
			if e.Slots[0x80+c].used() && e.Slots[c].used() && e.Slots[0x80+c] == e.Slots[c] {
				t.Errorf("%s: the positions %#02x and %#02x hold the same glyph", e.Name, c, 0x80+c)
			}
		}
	}
}

// TestMathOperatorDepths checks that every operator of OMX has the depth of
// the integral of its size and a box as long as its ink.
func TestMathOperatorDepths(t *testing.T) {
	m, gs := realMath(t)
	file := readMathTFM(t, m, OMX)
	byName, byRune := indexMath(gs)
	for _, l := range omxOperators {
		for k, c := range l {
			if !file.Exists(c) {
				continue
			}
			if got, want := file.CharDepth(c), file.CharDepth(omxOperators[7][k]); got != want {
				t.Errorf("OMX: the operator %#02x has the depth %v, the integral %v", c, got, want)
			}
			i, _ := lookup(OMX.Slots[c], byName, byRune)
			_, y0, _, y1 := gs[i].Path.Round().BBox()
			got := (file.CharHeight(c) + file.CharDepth(c)).Float() * 1000
			if math.Abs(got-(y1-y0)) > 0.01 {
				t.Errorf("OMX: the box of %s is %g long, its ink %g", gs[i].Name, got, y1-y0)
			}
		}
	}
}

// TestPackageMathCommands checks the commands which the package gives to the
// positions 128 to 255 of the fonts of mathematics: their declarations, the
// commands of the kernel, of amsmath, of mathtools and of unicode-math which
// it lets be them at the beginning of the document, and that all of this is
// in the part for pdfTeX and only with the fonts of mathematics.
func TestPackageMathCommands(t *testing.T) {
	pkg := string(Package([]*Font{{Style: design.RegularStyle(), Series: "m", Glyphs: allGlyphs()}}, testNow))
	wants := []string{
		`\DeclareMathSymbol{\bedern@neq}{\mathrel}{symbols}{"80}`,
		`\DeclareMathSymbol{\bedern@unicodecdots}{\mathord}{symbols}{"94}`,
		`\DeclareMathSymbol{\bedern@iint}{\mathop}{largesymbols}{"C8}`,
		`\DeclareMathSymbol{\bedern@oiint}{\mathop}{largesymbols}{"CC}`,
		`\DeclareMathAccent{\bedern@widecheck}{\mathord}{largesymbols}{"B6}`,
		`\DeclareMathAccent{\bedern@widebreve}{\mathord}{largesymbols}{"BC}`,
		`\DeclareMathSymbol{\bedern@upalpha}{\mathord}{operators}{"B1}`,
		`\DeclareMathSymbol{\bedern@upepsilon}{\mathord}{operators}{"F5}`,
		`\DeclareMathSymbol{\bedern@upvarepsilon}{\mathord}{operators}{"B5}`,
		`\DeclareMathSymbol{\bedern@upphi}{\mathord}{operators}{"D5}`,
		`\DeclareMathSymbol{\bedern@upvarphi}{\mathord}{operators}{"C6}`,
		`\let\neq\bedern@neq`, `\let\ne\bedern@neq`, `\let\not\bedern@not`,
		`\let\nni\bedern@nni`, `\let\coloneq\bedern@coloneq`,
		`\let\coloneqq\bedern@coloneq`, `\let\eqqcolon\bedern@eqcolon`,
		`\let\widecheck\bedern@widecheck`, `\let\widehat\bedern@widehat`, `\let\upomega\bedern@upomega`,
		`\ifx\bedern@next=\bedern@notuse\bedern@neq\fi`,
		`\ifx\bedern@next\in\bedern@notuse\bedern@notin\fi`,
		`\protected\def\mathellipsis{\mathinner{\bedern@unicodeellipsis}}`,
		`\def\@cdots{\mathinner{\bedern@unicodecdots}}`, `\let\dotsb@\@cdots`,
		`\def\bBigg@##1##2{{\delimiterfactor\@m\bedern@bBigg{##1}{##2}}}`,
		`\protected\def\cdots{\mathinner{\bedern@unicodecdots}}`,
		`\def\iint{\DOTSI\bedern@iint\ilimits@}`, `\def\iint{\bedern@iint\nolimits}`,
		`\AddToHook{begindocument/end}{\bedern@mathcommands}`,
	}
	for _, m := range omsUpper {
		wants = append(wants, fmt.Sprintf(`\DeclareMathSymbol{\bedern@%s}`, m.Name))
	}
	for _, want := range wants {
		if !strings.Contains(pkg, want) {
			t.Errorf("the package lacks %s", want)
		}
	}
	// the declarations stand between \ifbedern@math and its \fi in the part
	// for pdfTeX, after the symbol fonts
	pdf := pkg[strings.Index(pkg, "\\else\n  \\RequirePackage[T1]{fontenc}"):]
	start := strings.Index(pdf, "  \\ifbedern@math\n")
	end := strings.Index(pdf, "\n  \\fi\n\\fi\n")
	first := strings.Index(pdf, `\DeclareSymbolFont{symbols}`)
	for _, want := range []string{`\DeclareMathSymbol{\bedern@neq}`, `\AddToHook{begindocument/end}{\bedern@mathcommands}`} {
		i := strings.Index(pdf, want)
		if start < 0 || i < start || i > end || i < first {
			t.Errorf("%s is not among the declarations of the fonts of mathematics for pdfTeX", want)
		}
	}
	// a skipped part must hold as many conditionals as \fi
	part := pdf[start : end+len("\n  \\fi")]
	opened := strings.Count(part, `\if`) + strings.Count(part, `\unless`)
	if closed := strings.Count(part, `\fi`); opened != closed {
		t.Errorf("the part for the fonts of mathematics opens %d conditionals and closes %d", opened, closed)
	}
}

// TestOT1Italic checks the encoding of \mathit: the italic Greek capitals of
// OML at the positions 0 to 10, £ at 0x24, the other positions below 128 as
// in OT1 but with the spacing accents, and nothing from 128.
func TestOT1Italic(t *testing.T) {
	for c := range 256 {
		got, want := OT1Italic.Slots[c], OT1.Slots[c]
		want.Name = ""
		switch {
		case c < ot1ItalicGreek:
			want = OML.Slots[c]
		case c == 0x24:
			want = Slot{Rune: 0x00A3}
		case c >= 0x80:
			want = Slot{}
		}
		if got != want {
			t.Errorf("position %#02x holds %v, want %v", c, got, want)
		}
	}
	if OT1Italic.EncFile() == OT1.EncFile() || OT1Italic.VectorName() == OT1.VectorName() {
		t.Error("OT1Italic shares the encoding file of OT1")
	}
}

// TestOT1ItalicLigatures checks that the metric file of OT1Italic has the
// ligatures of the glyphs with parts and those of ot1Ligs.
func TestOT1ItalicLigatures(t *testing.T) {
	m := NewMetrics(OT1Italic, design.Regular(), allGlyphs(), func(a, b int) int { return 0 })
	has := func(a, b, res int) bool {
		return m.Chars[a] != nil && slices.Contains(m.Chars[a].Ligs, Lig{Next: b, Result: res})
	}
	for _, l := range append([][3]int{{'f', 'f', 0x0B}, {'f', 'i', 0x0C}, {0x0B, 'i', 0x0E}}, ot1Ligs...) {
		if !has(l[0], l[1], l[2]) {
			t.Errorf("no ligature of %#02x and %#02x to %#02x", l[0], l[1], l[2])
		}
	}
}

// TestBoldMathFonts builds the bold fonts of mathematics from Bedern Math for
// the parameters of the bold: each of BoldMathEncodings has a glyph at every
// position at which the regular has one, and the reductions of the tables of
// the metric files are logged.
func TestBoldMathFonts(t *testing.T) {
	m, _ := realMath(t)
	p := design.Bold()
	gs, err := mathfont.Glyphs(p)
	if err != nil {
		t.Fatal(err)
	}
	bold, err := NewBoldMathFonts(p, gs, ForTeX(p, glyphs.Set(p)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(bold.Encodings(), BoldMathEncodings) || bold.PFB() != BoldMathPFB {
		t.Errorf("the bold fonts have the encodings %v and the font program %s", bold.Encodings(), bold.PFB())
	}
	for i, e := range BoldMathEncodings {
		if !slices.Equal(bold.Reports[i].Missing, m.Reports[i].Missing) {
			t.Errorf("%s: the bold lacks the positions %v, the regular %v", e.Name, bold.Reports[i].Missing, m.Reports[i].Missing)
		}
		if data, err := bold.TFM(e); err != nil {
			t.Error(err)
		} else {
			checkTFMLimits(t, bold.TFMName(e), data)
		}
		for _, r := range bold.Reports[i].Reductions {
			t.Logf("%s: %s %d to %d values, change %.2f", bold.TFMName(e), r.Table, r.Before, r.After, r.Change)
		}
	}
}

// TestAMSFonts checks the fonts which stand in for msam10 and msbm10: the
// metric files, the encodings and the map lines are written under the names
// bedern-msam and bedern-msbm without a font definition file of their own,
// every position of msam10 and the positions of msbm10 carry a glyph with
// ink, the positions of the commands of amssymb hold the glyphs which
// they name (and none holds a glyph of another position), the wide accents of
// msbm10 are linked as larger characters, and the package declares the fonts
// U/msa/m/n and U/msb/m/n before amssymb can read its own font definitions.
func TestAMSFonts(t *testing.T) {
	m, _ := realMath(t)
	files := syntheticFiles(t)
	for e, name := range map[*Encoding]string{MSA: "bedern-msam", MSB: "bedern-msbm"} {
		if MathTFM(e) != name {
			t.Errorf("%s: the metric file is %s", e.Name, MathTFM(e))
		}
		for _, path := range []string{DirTFM + "/" + name + ".tfm", DirEnc + "/" + e.EncFile()} {
			if len(files[path]) == 0 {
				t.Errorf("the file %s is missing or empty", path)
			}
		}
		if _, ok := files[DirLaTeX+"/"+FDFile(e)]; ok {
			t.Errorf("%s has a font definition file", e.Name)
		}
		line := fmt.Sprintf("%s %s \"Bedern%sEncoding ReEncodeFont\" <bedern-%s.enc <%s\n",
			name, mathfont.PostScript, e.Name, e.Tag(), MathPFB)
		if !strings.Contains(string(files[DirMap+"/"+MapFile]), line) {
			t.Errorf("the map file lacks the line %q", line)
		}
		l := m.layouts[e]
		for c, s := range e.Slots {
			if !s.used() {
				continue
			}
			if ch := l.Chars[c]; ch == nil || len(m.Glyphs[ch.Glyph].Path) == 0 {
				t.Errorf("%s: the position %#02x has no glyph with ink", e.Name, c)
			}
		}
	}
	for c := range 128 {
		if !MSA.Slots[c].used() {
			t.Errorf("MSA: the position %#02x is not used", c)
		}
	}
	for _, w := range []struct {
		e *Encoding
		c int
		r rune
		n string
	}{
		{MSA, 0x03, 0x25A1, ""},         // \square
		{MSA, 0x04, 0x25A0, ""},         // \blacksquare
		{MSA, 0x09, 0x21BA, ""},         // \circlearrowleft
		{MSA, 0x55, 0xA5, ""},           // \yen
		{MSA, 0x5F, 0, "uni221D.alt"},   // \varpropto
		{MSB, 0x41, 0x1D538, ""},        // \mathbb{A}
		{MSB, 0x52, 0x211D, ""},         // \mathbb{R}
		{MSB, 0x73, 0, "uni223C.thick"}, // \thicksim
		{MSB, 0x7E, 0x210F, ""},         // \hbar
		{MSB, 0x7D, 0, "uni210F.alt"},   // \hslash
	} {
		if got := w.e.Slots[w.c]; got != (Slot{Rune: w.r, Name: w.n}) {
			t.Errorf("%s: the position %#02x holds %+v, want %+v", w.e.Name, w.c, got, Slot{Rune: w.r, Name: w.n})
		}
	}
	file := readMathTFM(t, m, MSB)
	for _, list := range amsAccents {
		a, b := file.Chars[list[0]-file.First], file.Chars[list[1]-file.First]
		if a.Tag != tfm.ListTag || int(a.Remainder) != list[1] || file.Width[b.WidthIndex] <= file.Width[a.WidthIndex] {
			t.Errorf("MSB: the accents %#x and %#x are not linked from the narrower to the wider", list[0], list[1])
		}
	}
	pkg := string(Package([]*Font{{Style: design.RegularStyle(), Series: "m", Glyphs: allGlyphs()}}, testNow))
	for _, want := range []string{
		`\DeclareFontFamily{U}{msa}{}`, `\DeclareFontShape{U}{msa}{m}{n}{<-> bedern-msam}{}`,
		`\DeclareFontFamily{U}{msb}{}`, `\DeclareFontShape{U}{msb}{m}{n}{<-> bedern-msbm}{}`,
	} {
		if !strings.Contains(pkg, want+"\n") {
			t.Errorf("the package lacks %s", want)
		}
	}
}

// TestAMSLeftoversAreInTheAMSFonts requires every command of amssymb which
// \setBedernMath points at a glyph of Bedern Math to stand with that glyph
// in a position of msam10 or msbm10 (MSA or MSB), so that the two tables of
// the glyphs of the commands cannot drift apart.
func TestAMSLeftoversAreInTheAMSFonts(t *testing.T) {
	for _, m := range mathfont.AMSLeftovers() {
		found := false
		for _, e := range []*Encoding{MSA, MSB} {
			for _, s := range e.Slots {
				if (m.Name != "" && s.Name == m.Name) || (m.Name == "" && s.Rune == m.Rune) {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("\\%s (U+%04X %q) is in neither MSA nor MSB", m.Command, m.Rune, m.Name)
		}
	}
}

// TestBBSlots requires \mathbb to find the figure 1 and the capitals in
// BB, and the capitals to be those of msbm10, whose figures are symbols.
func TestBBSlots(t *testing.T) {
	if BB.Slots['1'].Rune != 0x1D7D9 {
		t.Error("BB has no double-struck 1")
	}
	for c := 'A'; c <= 'Z'; c++ {
		if BB.Slots[c].Rune != MSB.Slots[c].Rune || BB.Slots[c].Rune == 0 {
			t.Errorf("BB: the slot %q holds U+%04X, MSB U+%04X", c, BB.Slots[c].Rune, MSB.Slots[c].Rune)
		}
	}
	if MSB.Slots['1'].Rune == 0x1D7D9 {
		t.Error("MSB holds the double-struck 1 at its figure, where msbm10 has a symbol")
	}
}
