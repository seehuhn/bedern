// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"bytes"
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

// monoGlyphs returns the glyphs of allGlyphs and the space, which no encoding
// holds.
func monoGlyphs() []glyphs.Glyph {
	return append(allGlyphs(), glyphs.Glyph{Name: "space", Rune: 0x20, Advance: 500})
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
}
