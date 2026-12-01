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
var pendingMath = map[string][]int{
	"OT1": nil,
	"OML": {
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, // italic Greek capitals
		0x2A, // ⇀
		0x7D, // ℘
	},
	"OMS": {
		0x09, 0x10, 0x25, 0x26, 0x2E, 0x34, 0x3B, 0x3C, 0x3D, 0x40,
		0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4A, 0x4B, 0x4C, 0x4D, // calligraphic capitals
		0x4E, 0x4F, 0x50, 0x51, 0x52, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5A,
		0x5D, 0x60, 0x73, 0x74, 0x75,
	},
	"OMX": {
		0x1E, 0x1F, 0x2C, 0x2D, 0x2E, 0x2F, // sizes of the slash and the backslash
		0x3F, 0x77, 0x7E, 0x7F, // parts of the vertical arrows
		0x46, 0x47, 0x55, 0x56, 0x57, 0x5D, 0x5E, 0x5F, // operators
	},
}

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
	counts := map[*Encoding]int{OT1: 7, OML: 7, OMS: 22, OMX: 13}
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
	if got := length(0x30) + length(0x40); math.Abs(got-v7) > 0.01 {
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

// syntheticFiles returns the files of Files for two fonts of rectangles,
// with the files of AddMath for the fonts of mathematics of syntheticMath.
func syntheticFiles(t *testing.T) map[string][]byte {
	t.Helper()
	p := design.Regular()
	gs := allGlyphs()
	fonts := []*Font{
		{Style: design.RegularStyle(), Series: "m", Glyphs: gs},
		{Style: design.BoldStyle(), Series: "b", Glyphs: gs},
	}
	none := func(a, b int) int { return 0 }
	files, _, err := Files(fonts, []design.Params{p, p}, []KernFunc{none, none}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMathFonts(p, syntheticMath(), gs, none)
	if err != nil {
		t.Fatal(err)
	}
	if err := AddMath(files, m, testNow); err != nil {
		t.Fatal(err)
	}
	return files
}

// TestMathFiles checks the files which AddMath adds: a metric file, an
// encoding file and a font definition file for each encoding, with the skew
// characters of OML and OMS and one size range, the lines of the map file
// over the one font program, and the mappings of the glyphs to Unicode,
// before the end of that file.
func TestMathFiles(t *testing.T) {
	files := syntheticFiles(t)
	for _, e := range MathEncodings {
		for _, name := range []string{
			DirTFM + "/" + MathTFM(e) + ".tfm",
			DirEnc + "/" + e.EncFile(),
			DirLaTeX + "/" + FDFile(e),
		} {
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
	} {
		if !strings.Contains(uni, want+"\n") {
			t.Errorf("the mappings to Unicode lack the line %s", want)
		}
	}
	if strings.Count(uni, `\endinput`) != 1 || !strings.HasSuffix(uni, "\\endinput\n") {
		t.Error("the mappings to Unicode do not end with the one \\endinput")
	}
}
