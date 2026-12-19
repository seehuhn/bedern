// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/tfm"
)

// syntheticMono returns the four monospaced fonts, a regular, a bold, an
// oblique and a bold oblique, each of the rectangles of allGlyphs, which all
// have the advance of the cell.
func syntheticMono() []*MonoFont {
	var fonts []*MonoFont
	for _, s := range []struct {
		name         string
		bold, italic bool
	}{{"Regular", false, false}, {"Bold", true, false}, {"Oblique", false, true}, {"Bold Oblique", true, true}} {
		style := design.Style{Family: "Bedern Mono", Subfamily: s.name, Bold: s.bold, Italic: s.italic}
		style.PostScript = "BedernMono-" + strings.ReplaceAll(s.name, " ", "")
		f := &MonoFont{Style: style, Params: design.Regular(), Glyphs: monoGlyphs(), PFB: []byte(style.PostScript)}
		if s.italic {
			f.Slant = 1.0 / 6
		}
		fonts = append(fonts, f)
	}
	return fonts
}

// monoGlyphs returns the glyphs of allGlyphs, the space, which no encoding
// holds, and glyphs for further characters, which fill one encoding of the
// further characters and part of a second: the capital Greek letters, the
// signs U+2200 to U+22FF without U+2260, the letter U+0250, and the combining
// acute accent, which has no advance.  U+0100 to U+0105 are below the lowest
// code point of the further characters and held by no encoding, and the
// arrows U+2191 and U+2193 are held by TS1.
func monoGlyphs() []glyphs.Glyph {
	gs := append(allGlyphs(), glyphs.Glyph{Name: "space", Rune: 0x20, Advance: 500})
	have := make(map[rune]bool)
	for _, g := range gs {
		have[g.Rune] = true
	}
	add := func(r rune) {
		if !have[r] {
			have[r] = true
			gs = append(gs, box(fmt.Sprintf("uni%04X", r), r, 0, 400, 450))
		}
	}
	for r := rune(0x391); r <= 0x3A9; r++ {
		add(r)
	}
	for r := rune(0x2200); r <= 0x22FF; r++ {
		if r != 0x2260 {
			add(r)
		}
	}
	for _, r := range []rune{0x250, 0x100, 0x101, 0x102, 0x103, 0x104, 0x105} {
		add(r)
	}
	add(0x2191)
	add(0x2193)
	gs = append(gs, glyphs.Glyph{Name: "acutecomb", Rune: 0x301})
	return gs
}

// TestMonoFiles checks the files which AddMono adds: a metric file of each
// font in T1 and TS1 without ligatures and kerns, whose widths are the
// advance of the cell, whose interword space is the advance of the space
// without stretch and shrink and whose slant parameter is that of the font;
// the lines of the map file, the encoding files and the font definition
// files, in which the shapes sl and it and the series bx are the fonts of the
// obliques and of the bold, and the mappings to Unicode before the end of
// that file.
func TestMonoFiles(t *testing.T) {
	files := syntheticFiles(t)
	fix := func(v float64) tfm.Fix { return tfm.FixFromFloat(v / 1000) }
	for _, f := range syntheticMono() {
		for _, e := range Encodings {
			name := DirTFM + "/" + f.TFM(e) + ".tfm"
			file, err := tfm.Read(bytes.NewReader(files[name]))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, finding := range file.Check() {
				t.Errorf("%s: %s", name, finding.Text)
			}
			index, _ := e.Resolve(f.Glyphs)
			for c, i := range index {
				if file.Exists(c) != (i >= 0) {
					t.Errorf("%s: the character %#02x exists: %t, its glyph: %t", name, c, file.Exists(c), i >= 0)
				}
				if i >= 0 && file.CharWidth(c) != fix(500) {
					t.Errorf("%s: width of %s is %v", name, f.Glyphs[i].Name, file.CharWidth(c))
				}
				if i >= 0 && len(file.Program(c)) > 0 {
					t.Errorf("%s: %s has a ligature and kern program", name, f.Glyphs[i].Name)
				}
			}
			want := map[int]tfm.Fix{0: tfm.FixFromFloat(f.Slant), 1: fix(500), 2: 0, 3: 0, 5: fix(1000), 6: fix(500)}
			for i, w := range want {
				if file.Param[i] != w {
					t.Errorf("%s: parameter %d is %v, want %v", name, i+1, file.Param[i], w)
				}
			}
			line := f.TFM(e) + " " + f.Style.PostScript + ` "` + MonoVectorName(e) + ` ReEncodeFont" <` + MonoEncFile(e) + " <" + f.PFBName() + "\n"
			if !strings.Contains(string(files[DirMap+"/"+MapFile]), line) {
				t.Errorf("the map file lacks %q", line)
			}
			if !strings.Contains(string(files[DirGeneric+"/"+UnicodeFile]), "{tfm:"+f.TFM(e)+"/") {
				t.Errorf("the mappings to Unicode lack %s", f.TFM(e))
			}
		}
		if !bytes.Equal(files[DirPFB+"/"+f.PFBName()], f.PFB) {
			t.Errorf("the file %s is missing", f.PFBName())
		}
	}
	if !strings.HasSuffix(string(files[DirGeneric+"/"+UnicodeFile]), "\\endinput\n") {
		t.Error("the mappings to Unicode do not end with \\endinput")
	}
	for _, e := range Encodings {
		enc := string(files[DirEnc+"/"+MonoEncFile(e)])
		if !strings.Contains(enc, "\n/"+MonoVectorName(e)+" [") || strings.Contains(enc, "\n/"+e.VectorName()+" [") {
			t.Errorf("the encoding file of %s has the wrong vector name", e.Name)
		}
		fd := string(files[DirLaTeX+"/"+MonoFDFile(e)])
		for _, want := range []string{
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{m}{n}{<-> bedernmono-regular-` + e.Tag() + `}{}`,
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{m}{sl}{<-> bedernmono-oblique-` + e.Tag() + `}{}`,
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{m}{it}{<-> bedernmono-oblique-` + e.Tag() + `}{}`,
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{b}{n}{<-> bedernmono-bold-` + e.Tag() + `}{}`,
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{bx}{n}{<-> bedernmono-bold-` + e.Tag() + `}{}`,
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{b}{sl}{<-> bedernmono-boldoblique-` + e.Tag() + `}{}`,
			`\DeclareFontShape{` + e.Name + `}{bedernmono}{bx}{it}{<-> bedernmono-boldoblique-` + e.Tag() + `}{}`,
		} {
			if !strings.Contains(fd, want+"\n") {
				t.Errorf("%s lacks %s", MonoFDFile(e), want)
			}
		}
		if !strings.Contains(fd, `\DeclareFontFamily{`+e.Name+`}{bedernmono}{`) {
			t.Errorf("%s does not declare the family", MonoFDFile(e))
		}
		if strings.Contains(fd, "ssub") {
			t.Errorf("%s substitutes a shape", MonoFDFile(e))
		}
		if e == T1 && !strings.Contains(fd, "\\hyphenchar\\font=-1") {
			t.Error("the family has a hyphen character in T1")
		}
		if e == TS1 && !strings.Contains(fd, "\\DeclareEncodingSubset{TS1}{bedernmono}{0}\n") {
			t.Errorf("%s does not declare the subset of TS1", MonoFDFile(e))
		}
	}
}

// TestMonoPackage checks the package and the macro file: the option nomono,
// the family of \texttt under pdfTeX, \setmonofont with the four fonts of the
// family under the other engines, and \tt in plain TeX.
func TestMonoPackage(t *testing.T) {
	fonts := []*Font{{Style: design.RegularStyle(), Series: "m", Glyphs: allGlyphs()}}
	pkg := string(Package(fonts, testNow))
	for _, want := range []string{
		"\\DeclareOption{nomono}{\\bedern@monofalse}\n",
		"\\setmonofont{BedernMono-Regular}[Extension=.otf,UprightFont=*,BoldFont=BedernMono-Bold," +
			"ItalicFont=BedernMono-Oblique,BoldItalicFont=BedernMono-BoldOblique," +
			"SlantedFont=BedernMono-Oblique,BoldSlantedFont=BedernMono-BoldOblique]\n",
		"\\ifbedern@mono\\renewcommand{\\ttdefault}{bedernmono}\\fi\n",
	} {
		if !strings.Contains(pkg, want) {
			t.Errorf("the package lacks %q", want)
		}
	}
	if !strings.Contains(string(Plain(fonts)), "\\font\\bedernttfont=bedernmono-regular-t1\n") {
		t.Error("the macro file does not set \\tt in the regular monospaced font")
	}
	for _, want := range []string{
		"\\font\\bedernmathtt=bedernmono-regular-ot1\n",
		"\\textfont\\ttfam=\\bedernmathtt \\scriptfont\\ttfam=\\bedernmathtt \\scriptscriptfont\\ttfam=\\bedernmathtt\n",
	} {
		if !strings.Contains(string(Plain(fonts)), want) {
			t.Errorf("the macro file lacks %q", want)
		}
	}
}

// TestMonoFurther checks the encodings of the further characters: they are
// the glyphs with a code point from U+0250 upwards which T1 and TS1 do not
// hold, in the order of their code points, 256 to each encoding; each has
// metric files in the four fonts, whose characters have the advance of the
// glyph and no ligatures and kerns, an encoding file, a font definition file
// for the family of its own, lines in the map file, and mappings to Unicode;
// the file MonoSetupFile lists their code points in ranges, and declares the
// subset of TS1.
func TestMonoFurther(t *testing.T) {
	files := syntheticFiles(t)
	gs := monoGlyphs()
	held := make(map[rune]bool)
	for _, e := range Encodings {
		index, _ := e.Resolve(gs)
		for _, i := range index {
			if i >= 0 {
				held[gs[i].Rune] = true
			}
		}
	}
	var want []rune
	for _, g := range gs[1:] {
		if g.Rune >= 0x250 && !held[g.Rune] {
			want = append(want, g.Rune)
		}
	}
	slices.Sort(want)
	if len(want) <= 256 || len(want) > 512 {
		t.Fatalf("%d further characters, the test needs two encodings", len(want))
	}
	for _, r := range []rune{0x2200, 0x3A9, 0x250, 0x301} {
		if !slices.Contains(want, r) {
			t.Errorf("%U is not among the further characters", r)
		}
	}
	for _, r := range []rune{0x2260, 0x2191, 0x100, 0x41} {
		if slices.Contains(want, r) {
			t.Errorf("%U is among the further characters", r)
		}
	}
	further := MonoFurther(gs)
	if len(further) != 2 {
		t.Fatalf("%d encodings of further characters, want 2", len(further))
	}
	var got []rune
	for i, e := range further {
		if e.Part != fmt.Sprint(i+1) || e.Name != "U" || MonoFamilyOf(e) != fmt.Sprintf("bedernmonou%d", i+1) {
			t.Errorf("encoding %d is %s part %s of the family %s", i+1, e.Name, e.Part, MonoFamilyOf(e))
		}
		n, gap := 0, false
		for c, s := range e.Slots {
			if s.used() {
				n++
				got = append(got, s.Rune)
				if gap {
					t.Errorf("encoding %d: the position %d is used after an unused one", i+1, c)
				}
			} else {
				gap = true
			}
		}
		if (i == 0) != (n == 256) {
			t.Errorf("encoding %d holds %d characters", i+1, n)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("the encodings hold %d characters in a wrong order, want %d", len(got), len(want))
	}
	fix := func(v float64) tfm.Fix { return tfm.FixFromFloat(v / 1000) }
	mapFile := string(files[DirMap+"/"+MapFile])
	uni := string(files[DirGeneric+"/"+UnicodeFile])
	for _, e := range further {
		for _, f := range syntheticMono() {
			name := DirTFM + "/" + f.TFM(e) + ".tfm"
			if f.TFM(e) != fmt.Sprintf("bedernmono-%s-u%s", strings.ToLower(strings.ReplaceAll(f.Style.Subfamily, " ", "")), e.Part) {
				t.Errorf("the metric file is %s", f.TFM(e))
			}
			file, err := tfm.Read(bytes.NewReader(files[name]))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, finding := range file.Check() {
				t.Errorf("%s: %s", name, finding.Text)
			}
			index, _ := e.Resolve(f.Glyphs)
			for c, i := range index {
				if file.Exists(c) != (i >= 0) {
					t.Errorf("%s: the character %#02x exists: %t, its glyph: %t", name, c, file.Exists(c), i >= 0)
				}
				if i >= 0 && file.CharWidth(c) != fix(f.Glyphs[i].Advance) {
					t.Errorf("%s: width of %s is %v", name, f.Glyphs[i].Name, file.CharWidth(c))
				}
				if i >= 0 && len(file.Program(c)) > 0 {
					t.Errorf("%s: %s has a ligature and kern program", name, f.Glyphs[i].Name)
				}
			}
			line := f.TFM(e) + " " + f.Style.PostScript + ` "` + MonoVectorName(e) + ` ReEncodeFont" <` + MonoEncFile(e) + " <" + f.PFBName() + "\n"
			if !strings.Contains(mapFile, line) {
				t.Errorf("the map file lacks %q", line)
			}
			if !strings.Contains(uni, "{tfm:"+f.TFM(e)+"/uni2200}{2200}") && e.Part == "1" {
				t.Errorf("the mappings to Unicode lack U+2200 for %s", f.TFM(e))
			}
		}
		enc := string(files[DirEnc+"/"+MonoEncFile(e)])
		if MonoEncFile(e) != "bedernmono-u"+e.Part+".enc" || !strings.Contains(enc, "\n/BedernMonoU"+e.Part+"Encoding [") {
			t.Errorf("the encoding file %s has the wrong name or vector", MonoEncFile(e))
		}
		fdName := "ubedernmonou" + e.Part + ".fd"
		if MonoFDFile(e) != fdName {
			t.Errorf("the font definition file is %s", MonoFDFile(e))
		}
		fd := string(files[DirLaTeX+"/"+fdName])
		for _, want := range []string{
			`\DeclareFontFamily{U}{bedernmonou` + e.Part + `}{\hyphenchar\font=-1 }`,
			`\DeclareFontShape{U}{bedernmonou` + e.Part + `}{m}{n}{<-> bedernmono-regular-u` + e.Part + `}{}`,
			`\DeclareFontShape{U}{bedernmonou` + e.Part + `}{m}{sl}{<-> bedernmono-oblique-u` + e.Part + `}{}`,
			`\DeclareFontShape{U}{bedernmonou` + e.Part + `}{m}{it}{<-> bedernmono-oblique-u` + e.Part + `}{}`,
			`\DeclareFontShape{U}{bedernmonou` + e.Part + `}{bx}{n}{<-> bedernmono-bold-u` + e.Part + `}{}`,
			`\DeclareFontShape{U}{bedernmonou` + e.Part + `}{b}{it}{<-> bedernmono-boldoblique-u` + e.Part + `}{}`,
		} {
			if !strings.Contains(fd, want+"\n") {
				t.Errorf("%s lacks %s", fdName, want)
			}
		}
	}
	// the setup file lists the code points of each encoding in ranges
	setup := string(files[DirLaTeX+"/"+MonoSetupFile])
	if !strings.Contains(setup, "\\DeclareEncodingSubset{TS1}{bedernmono}{") {
		t.Error("the setup file does not declare the subset of TS1")
	}
	for _, e := range further {
		_, body, ok := strings.Cut(setup, "\\bedern@ufont{"+e.Part+"}{%\n")
		if !ok {
			t.Fatalf("the setup file does not call \\bedern@ufont for the part %s", e.Part)
		}
		body, _, _ = strings.Cut(body, "}\n")
		var runes []rune
		for _, item := range strings.Split(strings.ReplaceAll(body, "%\n", ""), ",") {
			lo, hi, _ := strings.Cut(item, "-")
			if hi == "" {
				hi = lo
			}
			var a, b rune
			if _, err := fmt.Sscanf(lo, "%X", &a); err != nil {
				t.Fatalf("the range %q: %v", item, err)
			}
			if _, err := fmt.Sscanf(hi, "%X", &b); err != nil {
				t.Fatalf("the range %q: %v", item, err)
			}
			for r := a; r <= b; r++ {
				runes = append(runes, r)
			}
		}
		var slots []rune
		for _, s := range e.Slots {
			if s.used() {
				slots = append(slots, s.Rune)
			}
		}
		if !slices.Equal(runes, slots) {
			t.Errorf("the setup file lists %d characters for the part %s, the encoding holds %d", len(runes), e.Part, len(slots))
		}
	}
	// a font with no further character has no further encoding
	if e := MonoFurther(allGlyphs()); len(e) != 0 {
		t.Errorf("%d encodings of further characters without glyphs for them", len(e))
	}
}

// TestMonoOT1 checks the encoding OT1Mono and the files of the typewriter
// font for \mathtt: the positions of the typewriter fonts of LaTeX, with the
// capital Greek letters at 0 to 10; a metric file for the upright regular and
// bold only, without ligatures and kerns; the font definition file with the
// series m, b and bx in the shape n.
func TestMonoOT1(t *testing.T) {
	files := syntheticFiles(t)
	for c, want := range map[int]rune{
		0: 0x393, 10: 0x3A9, 11: 0x2191, 12: 0x2193, 13: '\'', 14: 0xA1, 24: 0xB8,
		25: 0xDF, 31: 0xD8, 32: 0x2423, 34: '"', 39: 0x2019, 92: '\\', 96: 0x2018,
		0x7E: '~', 0x7F: 0xA8,
	} {
		if OT1Mono.Slots[c].Rune != want || OT1Mono.Slots[c].Name != "" {
			t.Errorf("position %d holds %+v, want %U", c, OT1Mono.Slots[c], want)
		}
	}
	for c := 0x80; c < 256; c++ {
		if OT1Mono.Slots[c].used() {
			t.Errorf("position %d is used", c)
		}
	}
	gs := monoGlyphs()
	index, _ := OT1Mono.Resolve(gs)
	for _, f := range syntheticMono() {
		name := DirTFM + "/" + f.TFM(OT1Mono) + ".tfm"
		data, ok := files[name]
		if f.Style.Italic {
			if ok {
				t.Errorf("there is a metric file %s for an oblique font", name)
			}
			continue
		}
		if !ok {
			t.Fatalf("no metric file %s", name)
		}
		file, err := tfm.Read(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		for c, i := range index {
			if file.Exists(c) != (i >= 0) {
				t.Errorf("%s: the character %d exists: %t, its glyph: %t", name, c, file.Exists(c), i >= 0)
			}
			if i >= 0 && len(file.Program(c)) > 0 {
				t.Errorf("%s: character %d has a ligature and kern program", name, c)
			}
		}
		line := f.TFM(OT1Mono) + " " + f.Style.PostScript + ` "BedernMonoOT1Encoding ReEncodeFont" <bedernmono-ot1.enc <` + f.PFBName() + "\n"
		if !strings.Contains(string(files[DirMap+"/"+MapFile]), line) {
			t.Errorf("the map file lacks %q", line)
		}
	}
	if TypewriterMathFont != syntheticMono()[0].TFM(OT1Mono) {
		t.Errorf("TypewriterMathFont is %s", TypewriterMathFont)
	}
	fd := string(files[DirLaTeX+"/ot1bedernmono.fd"])
	for _, want := range []string{
		`\DeclareFontFamily{OT1}{bedernmono}{\hyphenchar\font=-1 }`,
		`\DeclareFontShape{OT1}{bedernmono}{m}{n}{<-> bedernmono-regular-ot1}{}`,
		`\DeclareFontShape{OT1}{bedernmono}{b}{n}{<-> bedernmono-bold-ot1}{}`,
		`\DeclareFontShape{OT1}{bedernmono}{bx}{n}{<-> bedernmono-bold-ot1}{}`,
	} {
		if !strings.Contains(fd, want+"\n") {
			t.Errorf("ot1bedernmono.fd lacks %s", want)
		}
	}
	if strings.Contains(fd, "{sl}") || strings.Contains(fd, "{it}") {
		t.Error("ot1bedernmono.fd declares an oblique shape")
	}
	if !strings.Contains(string(files[DirEnc+"/bedernmono-ot1.enc"]), "\n/BedernMonoOT1Encoding [") {
		t.Error("the encoding file bedernmono-ot1.enc has the wrong vector name")
	}
}

// TestMonoPackageCharacters checks the parts of the package for pdfTeX which
// belong to the further characters of the monospaced fonts and to \mathtt:
// they are in the part for pdfTeX, after the option nomono, and \mathtt is
// declared with the maths alphabets, in the bold version too, between the
// conditionals of nomath and nomono.
func TestMonoPackageCharacters(t *testing.T) {
	fonts := []*Font{
		{Style: design.RegularStyle(), Series: "m", Glyphs: allGlyphs()},
		{Style: design.BoldStyle(), Series: "b", Glyphs: allGlyphs()},
	}
	pkg := string(Package(fonts, testNow))
	pdf := pkg[strings.Index(pkg, "\\else\n  \\RequirePackage[T1]{fontenc}"):]
	chars := pdf[strings.Index(pdf, "\\def\\bedern@monofamily{bedernmono}"):]
	for _, want := range []string{
		`\gdef#1{\csname bedern@u\ifmmode old\else\ifx\f@family\bedern@monofamily print\else old\fi\fi\endcsname#1{#2}{#3}}}`,
		`\UTFviii@undefined@err{#1}`,
		`\fontencoding{U}\fontfamily{bedernmonou#2}\selectfont\char#3 `,
		`\AddToHook{begindocument/end}{\begingroup\makeatletter\input{bedernmono-setup.tex}\endgroup}`,
	} {
		if !strings.Contains(chars, want) {
			t.Errorf("the package lacks %s", want)
		}
	}
	if strings.Contains(pkg[:strings.Index(pkg, "\\else\n  \\RequirePackage[T1]{fontenc}")], "bedern@ufont") {
		t.Error("the further characters are set up for LuaTeX and XeTeX")
	}
	// the macros stand in a conditional of nomono
	before := pdf[:strings.Index(pdf, "\\def\\bedern@monofamily")]
	if i := strings.LastIndex(before, "\n  \\ifbedern@mono\n"); i < 0 || strings.Contains(before[i+1:], "\\fi") {
		t.Error("the macros of the further characters are not in a conditional of nomono")
	}
	mathtt := []string{
		`\DeclareMathAlphabet{\mathtt}{OT1}{bedernmono}{m}{n}`,
		`\SetMathAlphabet{\mathtt}{bold}{OT1}{bedernmono}{b}{n}`,
	}
	math := pdf[strings.Index(pdf, "  \\ifbedern@math\n"):]
	for _, want := range mathtt {
		i := strings.Index(math, want)
		if i < 0 {
			t.Errorf("the package lacks %s", want)
			continue
		}
		if j := strings.LastIndex(math[:i], "\n    \\ifbedern@mono\n"); j < 0 || strings.Contains(math[j+1:i], "\\fi") {
			t.Errorf("%s is not in a conditional of nomono", want)
		}
	}
	// without a bold font the bold version is not declared
	pkg = string(Package(fonts[:1], testNow))
	if strings.Contains(pkg, `\SetMathAlphabet{\mathtt}`) {
		t.Error("the package declares the bold \\mathtt without a bold font")
	}
}
