// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	bedern "seehuhn.de/go/bedern/internal/font"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// Family is the name of the font family in LaTeX, and the first part of the
// names of the files.
const Family = "bedern"

// Version is the version of the files for TeX.
const Version = "0.001"

// MapFile is the name of the map file.
const MapFile = Family + ".map"

// UnicodeFile is the name of the file which maps the glyphs to Unicode.
const UnicodeFile = Family + "-glyphtounicode.tex"

// A Font is one font of the family as TeX uses it.
type Font struct {
	Style design.Style

	// Series is the series of the font in LaTeX, m or b.
	Series string

	// Glyphs holds the glyphs of the font; the first is .notdef.
	Glyphs []glyphs.Glyph

	// Slant is the slant of the font as a ratio, which is zero for an
	// upright font.  A font with a slant is the outline file of an upright
	// font which the map file slants, with a metric file of its own.
	Slant float64

	// Angle is the slant of a font whose outlines are drawn slanted, as a
	// ratio: the first parameter of its metric files.  It is zero for an
	// upright font and for a slanted instance.
	Angle float64

	// Correction, if it is not nil, gives the italic correction of a glyph
	// of the font, in place of the one which NewMetrics computes.
	Correction func(glyphs.Glyph) float64

	// Sizes, if it is not nil, is the range of the sizes for which the font
	// is meant.  The font definition files then declare the shape of the
	// font with one metric file for each range, in place of one for all
	// sizes, and the metric file is named after the PostScript name of the
	// font.
	Sizes *SizeRange

	// Variant says that the font is one of several designs of the same
	// series and shape for different sizes, other than the one the package
	// and the macro file for plain TeX use.
	Variant bool
}

// A SizeRange is the range of the sizes in points from Lower up to, but
// excluding, Upper.  A Lower of zero stands for no lower limit and an Upper
// of zero for no upper limit.
type SizeRange struct {
	Lower, Upper float64
}

// spec returns the range as the size specification of a font definition file:
// <-5.5>, <5.5-6.5> or <14.5->.
func (r SizeRange) spec() string {
	return "<" + r.bounds() + ">"
}

// bounds returns the range as lower-upper, with a bound left out where there
// is no limit, as the font definition files and the option SizeFeatures of
// fontspec take it.
func (r SizeRange) bounds() string {
	var lower, upper string
	if r.Lower != 0 {
		lower = strconv.FormatFloat(r.Lower, 'g', -1, 64)
	}
	if r.Upper != 0 {
		upper = strconv.FormatFloat(r.Upper, 'g', -1, 64)
	}
	return lower + "-" + upper
}

// sizeFeatures returns the option SizeFeatures of fontspec for the fonts of
// the series with Sizes, upright or italic as italic says and not slanted,
// each for its range of sizes and named by Font unless it is the font main,
// or "" if there are none.
func sizeFeatures(fonts []*Font, series string, italic bool, main string) string {
	var group []*Font
	for _, f := range fonts {
		if f.Sizes != nil && f.Series == series && f.Slant == 0 && f.Style.Italic == italic {
			group = append(group, f)
		}
	}
	if len(group) == 0 {
		return ""
	}
	sort.SliceStable(group, func(i, j int) bool { return group[i].Sizes.Lower < group[j].Sizes.Lower })
	parts := make([]string, len(group))
	for i, g := range group {
		parts[i] = "{Size=" + g.Sizes.bounds()
		if g.Style.PostScript != main {
			parts[i] += ",Font=" + g.Style.PostScript
		}
		parts[i] += "}"
	}
	return "SizeFeatures={" + strings.Join(parts, ",") + "}"
}

// SlantRatio is the slant of the slanted instances of the fonts, a ratio.
const SlantRatio = 1.0 / 6

// Slanted returns the slanted instances of the fonts which are upright, in the
// order of the fonts, with the slant SlantRatio.  A font which is an italic
// has none.
func Slanted(fonts []*Font) []*Font {
	var out []*Font
	for _, f := range fonts {
		if f.Slant == 0 && !f.Style.Italic {
			g := *f
			g.Slant = SlantRatio
			out = append(out, &g)
		}
	}
	return out
}

// Shape returns the shape of the font in LaTeX: n for an upright font, sl for
// a slanted instance and it for an italic.
func (f *Font) Shape() string {
	switch {
	case f.Slant != 0:
		return "sl"
	case f.Style.Italic:
		return "it"
	}
	return "n"
}

// TFM returns the name of the metric file of the font in the encoding e,
// without the ending: the family, the style, sl for a slanted font and the
// encoding in lower case, joined by hyphens.  The family and the style are the
// PostScript name in lower case for a font with Sizes.
func (f *Font) TFM(e *Encoding) string {
	name := Family + "-" + strings.ToLower(strings.ReplaceAll(f.Style.Subfamily, " ", ""))
	if f.Sizes != nil {
		name = strings.ToLower(f.Style.PostScript)
	}
	if f.Slant != 0 {
		name += "-sl"
	}
	return name + "-" + e.fileTag()
}

// mathItalic says whether the font has a metric file of OT1Italic, for
// \mathit: whether it is an italic.
func (f *Font) mathItalic() bool { return f.Style.Italic && f.Slant == 0 }

// encodings returns the encodings of the metric files of the font:
// TextEncodings, and OT1Italic for an italic.
func (f *Font) encodings() []*Encoding {
	es := TextEncodings()
	if f.mathItalic() {
		es = append(es, OT1Italic)
	}
	return es
}

// PFB returns the name of the file of the outlines.
func (f *Font) PFB() string { return f.Style.PostScript + ".pfb" }

// Header returns the first lines of a generated file, each started by the
// comment sign: the name and purpose of the file, the copyright, and the
// notice of the LaTeX Project Public License, under which the files for TeX
// stand, with the list of the files of the work.
func Header(comment, name, what string) string {
	var b strings.Builder
	line := func(format string, args ...any) {
		if format == "" {
			b.WriteString(comment + "\n")
			return
		}
		fmt.Fprintf(&b, "%s %s\n", comment, fmt.Sprintf(format, args...))
	}
	line("%s: %s", name, what)
	line("%s", bedern.Copyright)
	line("SPDX-License-Identifier: LPPL-1.3c")
	line("")
	line("This work may be distributed and/or modified under the")
	line("conditions of the LaTeX Project Public License, either version 1.3c")
	line("of this license or (at your option) any later version.")
	line("The latest version of this license is in")
	line("  %s", LPPLURL)
	line("and version 1.3c or later is part of all distributions of LaTeX")
	line("version 2008 or later.")
	line("")
	line("This work has the LPPL maintenance status \"maintained\".")
	line("The Current Maintainer of this work is Jochen Voss <voss@seehuhn.de>.")
	line("This work consists of the files %s.", strings.Join(workFiles(), ", "))
	line("The fonts of the family, in every format, are not part of this work;")
	line("they are released under the SIL Open Font License, see OFL.txt.")
	line("")
	line("This file is generated by the command bedern.")
	return b.String()
}

// MathRangesFile is the name of the file of the code points of Bedern Math.
const MathRangesFile = "bedern-math-ranges.tex"

// LPPLURL is the address of the text of the LaTeX Project Public License.
const LPPLURL = "https://www.latex-project.org/lppl.txt"

// workFiles returns the names of the files which stand under the LaTeX
// Project Public License.
func workFiles() []string {
	files := []string{Family + ".sty", PlainFile, UnicodeFile, MathRangesFile}
	all := slices.Concat(Encodings, MathEncodings)
	for _, e := range all {
		if !e.isAMS() {
			files = append(files, FDFile(e))
		}
	}
	for _, e := range all {
		files = append(files, e.EncFile())
	}
	for _, st := range FigureStyles {
		for _, e := range Encodings {
			files = append(files, FamilyFDFile(e, st.FamilyName()))
		}
	}
	for _, e := range FigureEncodings {
		files = append(files, e.EncFile())
	}
	files = append(files, monoWorkFiles()...)
	return append(files, OT1Italic.EncFile(), MapFile)
}

// EncFile returns the encoding file of e for the glyphs gs: the vector of
// the 256 glyph names, with .notdef for a position without a glyph.
func EncFile(e *Encoding, gs []glyphs.Glyph) []byte {
	index, _ := e.Resolve(gs)
	return encFile(e, gs, index)
}

// encFile returns the encoding file of e in which the position c holds the
// glyph gs[index[c]], or .notdef where index[c] is negative.
func encFile(e *Encoding, gs []glyphs.Glyph, index [256]int) []byte {
	var b strings.Builder
	b.WriteString(Header("%", e.EncFile(), "the encoding "+e.Name+" for the Bedern fonts"))
	fmt.Fprintf(&b, "/%s [\n", e.VectorName())
	for c, i := range index {
		name := ".notdef"
		if i >= 0 {
			name = gs[i].Name
		}
		b.WriteString("/" + name)
		if c%8 == 7 {
			b.WriteString("\n")
		} else {
			b.WriteString(" ")
		}
	}
	b.WriteString("] def\n")
	return []byte(b.String())
}

// Map returns the map file, which has one line for each font in each
// encoding.
func Map(fonts []*Font) []byte {
	var b strings.Builder
	b.WriteString(Header("%", MapFile, "the fonts of the Bedern family for TeX"))
	for _, f := range fonts {
		for _, e := range f.encodings() {
			slant := ""
			if f.Slant != 0 {
				slant = fmt.Sprintf("%.4f SlantFont ", f.Slant)
			}
			fmt.Fprintf(&b, "%s %s \"%s%s ReEncodeFont\" <%s <%s\n",
				f.TFM(e), f.Style.PostScript, slant, e.VectorName(), e.EncFile(), f.PFB())
		}
	}
	return []byte(b.String())
}

// FDFile returns the name of the font definition file of the encoding e.
func FDFile(e *Encoding) string { return FamilyFDFile(e, Family) }

// FamilyFDFile returns the name of the font definition file of the encoding e
// for the family.
func FamilyFDFile(e *Encoding, family string) string {
	return e.Tag() + strings.ToLower(family) + ".fd"
}

// FD returns the font definition file of the encoding e.
func FD(e *Encoding, fonts []*Font, now time.Time) []byte {
	return FamilyFD(e, e, Family, fonts, now)
}

// FamilyFD returns the font definition file of the encoding e for the
// family, whose metric files are those of the encoding te (e itself, or a
// variant of it with other figures): the family with one shape for each font,
// at every size, the shape it as a substitute for sl in a series which has no
// italic, and the series bx as a substitute for b.  The fonts of one series
// and shape with Sizes share one shape, with the metric file of each font for
// its range of sizes.  The file of TS1 also declares which glyphs of TS1 the
// family has.
func FamilyFD(e, te *Encoding, family string, fonts []*Font, now time.Time) []byte {
	var b strings.Builder
	name := FamilyFDFile(e, family)
	b.WriteString(Header("%%", name, "the Bedern fonts in the encoding "+e.Name))
	fmt.Fprintf(&b, "\\ProvidesFile{%s}[%s v%s Font definitions for %s/%s]\n",
		name, now.Format("2006/01/02"), Version, e.Name, family)
	fmt.Fprintf(&b, "\\DeclareFontFamily{%s}{%s}{}\n", e.Name, family)
	bold := false
	slanted, italic := make(map[string]bool), make(map[string]bool)
	for i, f := range fonts {
		if f.Sizes != nil && slices.ContainsFunc(fonts[:i], f.sameShape) {
			continue
		}
		fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{%s}{%s}{%s}{}\n",
			e.Name, family, f.Series, f.Shape(), sizedFonts(fonts, f, te))
		bold = bold || f.Series == "b"
		if f.Slant != 0 {
			slanted[f.Series] = true
		}
		if f.Style.Italic {
			italic[f.Series] = true
		}
	}
	for _, f := range fonts {
		if f.Slant != 0 && !italic[f.Series] {
			fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{%s}{it}{<->ssub * %s/%s/sl}{}\n",
				e.Name, family, f.Series, family, f.Series)
		}
	}
	if bold {
		for _, shape := range []string{"n", "sl", "it"} {
			if shape == "n" || slanted["b"] {
				fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{bx}{%s}{<->ssub * %s/b/%s}{}\n",
					e.Name, family, shape, family, shape)
			}
		}
	}
	if e == TS1 {
		fmt.Fprintf(&b, "\\DeclareEncodingSubset{TS1}{%s}{%d}\n", family, ts1SubsetOf(fonts))
	}
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// withoutVariants returns the fonts which are not a Variant.
func withoutVariants(fonts []*Font) []*Font {
	return slices.DeleteFunc(slices.Clone(fonts), func(f *Font) bool { return f.Variant })
}

// sameShape says whether g has the series and the shape of f and is meant for
// a range of sizes, as f is.
func (f *Font) sameShape(g *Font) bool {
	return g.Sizes != nil && g.Series == f.Series && g.Shape() == f.Shape()
}

// sizedFonts returns the fonts of the shape of f as the argument of
// \DeclareFontShape lists them, with the metric files of the encoding te: one
// font for all sizes, or, if f has Sizes, the fonts of its series and shape
// with their ranges of sizes in the order of the ranges.
func sizedFonts(fonts []*Font, f *Font, te *Encoding) string {
	if f.Sizes == nil {
		return "<-> " + f.TFM(te)
	}
	var group []*Font
	for _, g := range fonts {
		if f.sameShape(g) {
			group = append(group, g)
		}
	}
	sort.SliceStable(group, func(i, j int) bool { return group[i].Sizes.Lower < group[j].Sizes.Lower })
	parts := make([]string, len(group))
	for i, g := range group {
		parts[i] = g.Sizes.spec() + " " + g.TFM(te)
	}
	return strings.Join(parts, " ")
}

// ts1Levels gives the positions of TS1 which LaTeX uses only in a font whose
// subset of TS1 has a number below the level.  The positions which are not
// listed and which LaTeX tests have the level 2.
var ts1Levels = map[int]int{
	0x4F: 1,
	0x3C: 3, 0x3E: 3,
	0x18: 4, 0x19: 4, 0x5E: 4, 0x5F: 4, 0x8D: 4, 0x8E: 4, 0x92: 4, 0x96: 4,
	0x9B: 5, 0x9D: 5,
	0x8C: 6, 0xA4: 6,
	0x2F: 7, 0x3D: 7, 0x57: 7, 0xB5: 7,
	0x20: 8, 0xBF: 8,
	0xB2: 9, 0xB3: 9, 0xB9: 9,
}

// ts1Always lists the positions of TS1 which LaTeX uses in every font.
var ts1Always = map[int]bool{
	0x0D: true, 0x12: true, 0x17: true, 0x1F: true, 0x24: true, 0x27: true,
	0x2A: true, 0x2C: true, 0x2E: true, 0x84: true, 0x85: true, 0x87: true,
	0x88: true, 0x97: true, 0xA2: true, 0xA3: true, 0xA5: true, 0xA6: true,
	0xA7: true, 0xA9: true, 0xAA: true, 0xAC: true, 0xAE: true, 0xB0: true,
	0xB1: true, 0xB6: true, 0xB7: true, 0xBA: true, 0xBC: true, 0xBD: true,
	0xBE: true, 0xD6: true, 0xF6: true,
	// The following positions have no command in LaTeX.
	0x51: true, 0x71: true,
}

// ts1SubsetOf returns the greatest TS1Subset of the glyphs of fonts.
func ts1SubsetOf(fonts []*Font) int {
	sub := 0
	for _, f := range fonts {
		sub = max(sub, TS1Subset(f.Glyphs))
	}
	return sub
}

// TS1Subset returns the number of the subset of TS1 which LaTeX is told the
// glyphs gs have: the least number at which LaTeX uses no position of TS1
// for which gs has no glyph, from 0, when every position has a glyph, to 9.
func TS1Subset(gs []glyphs.Glyph) int {
	_, missing := TS1.Resolve(gs)
	sub := 0
	for _, c := range missing {
		if ts1Always[c] {
			continue
		}
		level, ok := ts1Levels[c]
		if !ok {
			level = 2
		}
		sub = max(sub, level)
	}
	return sub
}

// A puCommand is the command of a glyph in the Private Use Area which the
// font has: the command, the code point, and the encoding and the position at
// which pdfTeX finds the glyph.
type puCommand struct {
	cmd  string
	r    rune
	enc  string
	slot int
}

// privateUseCommands returns the commands of the glyphs of gs in the Private
// Use Area which stand in a position of T1 or TS1 and whose command starts
// with \text.
func privateUseCommands(gs []glyphs.Glyph) []puCommand {
	byRune := make(map[rune]int, len(gs))
	for i, g := range gs {
		if g.Rune != 0 {
			byRune[g.Rune] = i
		}
	}
	var out []puCommand
	for _, pu := range glyphs.PrivateUseTable() {
		i, ok := byRune[pu.Rune]
		if !ok || !strings.HasPrefix(pu.Command, `\text`) {
			continue
		}
	encodings:
		for _, e := range Encodings {
			index, _ := e.Resolve(gs)
			for c, j := range index {
				if j == i {
					out = append(out, puCommand{pu.Command, pu.Rune, e.Name, c})
					break encodings
				}
			}
		}
	}
	return out
}

// Package returns the LaTeX package bedern.sty.  Under LuaTeX and XeTeX the
// package loads the OpenType fonts through fontspec.  Under any other engine
// it selects the encoding T1 and makes Bedern the roman family, and when
// pdfTeX writes a PDF file it reads the map file and the mappings to Unicode.
// For every glyph of the first font in the Private Use Area which stands in
// T1 or TS1, the package declares the command of the glyph: under LuaTeX and
// XeTeX at the code point, under the other engines at the position, unless
// LaTeX has the command.
//
// The options lining, oldstyle, proportional and tabular choose the figures:
// under LuaTeX and XeTeX through the feature Numbers of fontspec; under the
// other engines the figures of the fonts are the lining and tabular ones, and
// the options oldstyle and proportional give a warning.  An option which the
// package does not know gives a warning.  Under LuaTeX and XeTeX the italic
// shape is the italic font if there is one, else the slanted regular, which
// fontspec makes by slanting the outlines; the bold italic is the bold italic
// font if there is one, else the slanted bold.  The upright and the slanted
// shapes take the fonts with Sizes of their series, each for its range of
// sizes (fontspec's option SizeFeatures).
//
// The monospaced fonts are the family bedernmono for \texttt under pdfTeX
// (\ttdefault) and the font of \setmonofont under LuaTeX and XeTeX, unless
// the option nomono is given.
//
// Under pdfTeX the symbol fonts operators, letters, symbols and largesymbols
// are the fonts of mathematics, unless the option nomath is given; if there
// is a bold font, the four are the bold fonts of mathematics in the
// version bold and \mathbf is the bold font of OT1, and \mathit is the
// shape it of OT1, from the italic and, in the version bold, the bold
// italic.  The symbol fonts which the package bm, if it is loaded before,
// has made of the bold fonts of mathematics become the bold fonts of
// Bedern.  The fonts U/msa/m/n and U/msb/m/n, which amssymb and amsfonts use
// for their symbols, are bedern-msam and bedern-msbm, with the glyphs of
// Bedern Math in the positions of msam10 and msbm10, and \mathbb is the font
// bedern-bb.
func Package(fonts []*Font, now time.Time) []byte {
	all := fonts
	fonts = withoutVariants(fonts)
	var b strings.Builder
	b.WriteString(Header("%%", Family+".sty", "the Bedern fonts for LaTeX"))
	b.WriteString("\\NeedsTeXFormat{LaTeX2e}\n")
	fmt.Fprintf(&b, "\\ProvidesPackage{%s}[%s v%s The Bedern fonts]\n",
		Family, now.Format("2006/01/02"), Version)
	b.WriteString("\\newif\\ifbedern@opentype\n")
	b.WriteString("\\def\\bedern@numbers{}\n")
	b.WriteString("\\newif\\ifbedern@old\\newif\\ifbedern@prop\n")
	for _, o := range []struct{ name, value, state string }{
		{"lining", "Lining", "\\bedern@oldfalse"}, {"tabular", "Monospaced", "\\bedern@propfalse"},
		{"oldstyle", "OldStyle", "\\bedern@oldtrue"}, {"proportional", "Proportional", "\\bedern@proptrue"},
	} {
		fmt.Fprintf(&b, "\\DeclareOption{%s}{\\edef\\bedern@numbers{\\bedern@numbers,Numbers=%s}%s}\n", o.name, o.value, o.state)
	}
	b.WriteString("\\newif\\ifbedern@math\\bedern@mathtrue\n")
	b.WriteString("\\DeclareOption{nomath}{\\bedern@mathfalse}\n")
	b.WriteString("\\newif\\ifbedern@mono\\bedern@monotrue\n")
	b.WriteString("\\DeclareOption{nomono}{\\bedern@monofalse}\n")
	fmt.Fprintf(&b, "\\DeclareOption*{\\PackageWarning{%s}{Unknown option `\\CurrentOption'}}\n", Family)
	b.WriteString("\\ProcessOptions\\relax\n")
	b.WriteString("\\ifdefined\\directlua\\bedern@opentypetrue\\fi\n")
	b.WriteString("\\ifdefined\\XeTeXversion\\bedern@opentypetrue\\fi\n")
	b.WriteString("\\ifbedern@opentype\n")
	b.WriteString("  \\RequirePackage{fontspec}\n")
	commands := privateUseCommands(fonts[0].Glyphs)
	var regular, bold, italic, boldItalic string
	for _, f := range fonts {
		if f.Slant != 0 {
			continue
		}
		switch {
		case f.Series == "m" && f.Style.Italic:
			italic = f.Style.PostScript
		case f.Series == "m":
			regular = f.Style.PostScript
		case f.Series == "b" && !f.Style.Italic:
			bold = f.Style.PostScript
		case f.Series == "b":
			boldItalic = f.Style.PostScript
		}
	}
	// Every shape takes the fonts of the optical sizes of its series and
	// shape, if there are any, for their ranges of sizes; the slanted shapes
	// those of the upright.  An italic without them names its one range of
	// all sizes, since fontspec would otherwise give it the fonts of the
	// sizes of a shape declared before it.
	sizes := sizeFeatures(all, "m", false, regular)
	boldSizes := sizeFeatures(all, "b", false, bold)
	italicSizes := sizeFeatures(all, "m", true, italic)
	boldItalicSizes := sizeFeatures(all, "b", true, boldItalic)
	if sizes != "" || boldSizes != "" {
		if italicSizes == "" {
			italicSizes = "SizeFeatures={{Size=-}}"
		}
		if boldItalicSizes == "" {
			boldItalicSizes = "SizeFeatures={{Size=-}}"
		}
	}
	features := func(fs ...string) string {
		fs = slices.DeleteFunc(fs, func(f string) bool { return f == "" })
		return "{" + strings.Join(fs, ",") + "}"
	}
	fakeSlant := fmt.Sprintf("FakeSlant=%.4f", SlantRatio)
	// LuaTeX takes the italic corrections of the italic fonts, which the
	// fonts have no table for, from the outlines (luaotfload, feature itlc).
	b.WriteString("  \\def\\bedern@itlc{}\\def\\bedern@bitlc{}\n")
	if italic != "" {
		b.WriteString("  \\ifdefined\\directlua\\def\\bedern@itlc{RawFeature=+itlc}\\fi\n")
	}
	if boldItalic != "" {
		b.WriteString("  \\ifdefined\\directlua\\def\\bedern@bitlc{RawFeature=+itlc}\\fi\n")
	}
	italicFont := "*,ItalicFeatures=" + features(fakeSlant, sizes)
	if italic != "" {
		italicFont = italic + ",ItalicFeatures=" + features("\\bedern@itlc", italicSizes)
	}
	fmt.Fprintf(&b, "  \\edef\\bedern@do{\\noexpand\\setmainfont{%s}[Extension=.otf,UprightFont=*,ItalicFont=%s", regular, italicFont)
	if sizes != "" {
		fmt.Fprintf(&b, ",UprightFeatures=%s", features(sizes))
	}
	if bold != "" {
		fmt.Fprintf(&b, ",BoldFont=%s", bold)
		if boldSizes != "" {
			fmt.Fprintf(&b, ",BoldFeatures=%s", features(boldSizes))
		}
		if boldItalic != "" {
			fmt.Fprintf(&b, ",BoldItalicFont=%s,BoldItalicFeatures=%s", boldItalic, features("\\bedern@bitlc", boldItalicSizes))
		} else {
			fmt.Fprintf(&b, ",BoldItalicFont=%s,BoldItalicFeatures=%s", bold, features(fakeSlant, boldSizes))
		}
	}
	// The slanted shapes of pdfLaTeX (\textsl) are the slanted upright fonts.
	fmt.Fprintf(&b, ",SlantedFont=*,SlantedFeatures=%s", features(fakeSlant, sizes))
	if bold != "" {
		fmt.Fprintf(&b, ",BoldSlantedFont=%s,BoldSlantedFeatures=%s", bold, features(fakeSlant, boldSizes))
	}
	b.WriteString("\\bedern@numbers]}\\bedern@do\n")
	b.WriteString("  \\ifbedern@mono\n")
	fmt.Fprintf(&b, "    \\setmonofont{%s}[Extension=.otf,UprightFont=*,BoldFont=%s,ItalicFont=%s,BoldItalicFont=%s,SlantedFont=%s,BoldSlantedFont=%s]\n",
		MonoRegular, MonoBold, MonoOblique, MonoBoldOblique, MonoOblique, MonoBoldOblique)
	b.WriteString("  \\fi\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "  \\DeclareTextSymbol{%s}{TU}{\"%04X}\n", c.cmd, c.r)
	}
	// The maths fonts are set up late, so that amssymb, mathtools and the
	// like, loaded after this package, are redefined by unicode-math and not
	// the other way round.  \bm and \boldsymbol of bm and amsmath do not work
	// with unicode-math; they set their argument in the version bold.
	// A \setmathfont of the preamble of the document is replaced by the maths
	// fonts set here, which is why the option nomath leaves them out.
	b.WriteString("  \\ifbedern@math\n")
	b.WriteString("    \\AddToHook{begindocument/before}{%\n")
	b.WriteString("      \\RequirePackage{unicode-math}\n")
	fmt.Fprintf(&b, "      \\input{%s}\n", MathRangesFile)
	b.WriteString("      \\setmathfont{latinmodern-math.otf}\n")
	b.WriteString("      \\setmathfont{latinmodern-math.otf}[version=bold]\n")
	b.WriteString("      \\setBedernMath\n")
	b.WriteString("      \\setBedernMathBold\n")
	// \bm keeps the class of a single character in its argument (a relation
	// stays a relation), and sets any other argument as an ordinary symbol.
	// It is defined whether or not bm is loaded.
	for _, l := range []string{
		`\def\bedern@bmclass#1#2\@nil{\let\bedern@bmcls\mathord\ifx\@nil#2\@nil\bedern@bmparse#1\fi}`,
		`\def\bedern@bmparse#1{\edef\bedern@bmm{\meaning#1}\expandafter\bedern@bmsplit\bedern@bmm\@nil}`,
		`\def\bedern@bmsplit#1 #2 #3\@nil{\def\bedern@bmx{#1 #2}\edef\bedern@bmy{\detokenize{the character}}\ifx\bedern@bmx\bedern@bmy\bedern@bmof#3\fi}`,
		`\def\bedern@bmof#1{\begingroup\count@\Umathcodenum` + "`" + `#1\relax\divide\count@ 2097152\relax\@tempcnta\count@\divide\@tempcnta 8\relax\multiply\@tempcnta 8\relax\advance\count@-\@tempcnta\relax\edef\x{\endgroup\noexpand\bedern@bmset\the\count@}\x}`,
		`\def\bedern@bmset#1{\ifnum#1>1 \ifnum#1<7 \expandafter\let\expandafter\bedern@bmcls\csname math\ifcase#1 ord\or op\or bin\or rel\or open\or close\else punct\fi\endcsname\fi\fi}`,
	} {
		fmt.Fprintf(&b, "      %s\n", l)
	}
	b.WriteString("      \\DeclareRobustCommand\\bm[1]{\\bedern@bmclass#1\\@nil\\bedern@bmcls{\\mathchoice\n")
	for _, st := range []string{"display", "text", "script", "scriptscript"} {
		fmt.Fprintf(&b, "        {\\hbox{\\mathversion{bold}$\\%sstyle#1$}}\n", st)
	}
	b.WriteString("      }}\n")
	b.WriteString("      \\let\\boldsymbol\\bm\n")
	// \mathrm, \mathsf and \mathtt set their argument in a text font.  The
	// capital Greek letters of unicode-math are the italic letters of the
	// Mathematical Alphanumeric Symbols, which these fonts lack: inside the
	// commands they are the letters at their own code points, those of \mathsf
	// and \mathtt in the font of the alphabet and those of \mathrm, whose font
	// has none, upright from Bedern Math.
	b.WriteString("      \\AddToHook{begindocument/end}{%\n")
	b.WriteString("        \\protected\\def\\bedern@mathgreek#1#2#3{#1{#2#3}}\n")
	for _, a := range []struct{ name, greek string }{{"rm", "up"}, {"sf", "text"}, {"tt", "text"}} {
		if a.name == "tt" {
			b.WriteString("        \\ifbedern@mono\n")
		}
		fmt.Fprintf(&b, "        \\let\\bedern@math%[1]s\\math%[1]s\n", a.name)
		fmt.Fprintf(&b, "        \\protected\\def\\math%[1]s{\\bedern@mathgreek\\bedern@math%[1]s\\bedern@%[2]sgreek}\n", a.name, a.greek)
		if a.name == "tt" {
			b.WriteString("        \\fi\n")
		}
	}
	for _, g := range []struct{ name, spec string }{
		{"up", `\Umathchar"0 \BedernMathFamily `}, {"text", `\Umathchar"7 0 `},
	} {
		fmt.Fprintf(&b, "        \\def\\bedern@%sgreek{%%\n", g.name)
		for i, name := range ot1CapitalGreek {
			fmt.Fprintf(&b, "          \\protected\\def\\%s{%s\"%04X }%%\n", name, g.spec, OT1Mono.Slots[i].Rune)
		}
		b.WriteString("        }\n")
	}
	// \mathrm of the version bold is the bold font of the text, where the
	// kernel has set it in another font.
	if bold != "" {
		b.WriteString("        \\SetMathAlphabet\\mathrm{bold}{TU}{\\rmdefault}{b}{n}\n")
	}
	b.WriteString("      }\n")
	// amsmath asks for the sizes of \big to \Bigg by a box whose height
	// follows the parenthesis of the font; the delimiter test is made exact,
	// as under pdfTeX (see mathCommands).
	b.WriteString("      \\ifcsname ver@amsmath.sty\\endcsname\n")
	b.WriteString("        \\let\\bedern@bBigg\\bBigg@\n")
	b.WriteString("        \\def\\bBigg@#1#2{{\\delimiterfactor\\@m\\bedern@bBigg{#1}{#2}}}\n")
	b.WriteString("      \\fi\n")
	b.WriteString("    }\n")
	b.WriteString("  \\fi\n")
	b.WriteString("\\else\n")
	b.WriteString("  \\RequirePackage[T1]{fontenc}\n")
	b.WriteString("  \\RequirePackage{textcomp}\n")
	fmt.Fprintf(&b, "  \\DeclareEncodingSubset{TS1}{%s}{%d}\n", Family, ts1SubsetOf(fonts))
	for _, st := range FigureStyles {
		fmt.Fprintf(&b, "  \\DeclareEncodingSubset{TS1}{%s}{%d}\n", st.FamilyName(), ts1SubsetOf(fonts))
	}
	b.WriteString("  \\ifdefined\\pdfoutput\\ifnum\\pdfoutput>0\n")
	fmt.Fprintf(&b, "    \\pdfmapfile{=%s}\n", MapFile)
	fmt.Fprintf(&b, "    \\input{%s}\n", UnicodeFile)
	b.WriteString("    \\pdfgentounicode=1\n")
	b.WriteString("  \\fi\\fi\n")
	// The three dots of \textellipsis follow each other at the advance of the
	// period, as the dots of the ellipsis of the font, without the space of
	// the kernel.
	b.WriteString("  \\DeclareTextCommand{\\textellipsis}{T1}{.\\kern\\z@.\\kern\\z@.}\n")
	fmt.Fprintf(&b, "  \\ifbedern@mono\\renewcommand{\\ttdefault}{%s}\\fi\n", MonoFamily)
	b.WriteString("  \\ifbedern@mono\n")
	b.WriteString(monoCharacters("    "))
	b.WriteString("  \\fi\n")
	b.WriteString("  \\ifbedern@old\n")
	fmt.Fprintf(&b, "    \\ifbedern@prop\\renewcommand{\\rmdefault}{%s}\\else\\renewcommand{\\rmdefault}{%s}\\fi\n", Family+"OsF", Family+"TOsF")
	b.WriteString("  \\else\n")
	fmt.Fprintf(&b, "    \\ifbedern@prop\\renewcommand{\\rmdefault}{%s}\\else\\renewcommand{\\rmdefault}{%s}\\fi\n", Family+"LF", Family)
	b.WriteString("  \\fi\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "  \\ifdefined%s\\else\n", c.cmd)
		fmt.Fprintf(&b, "    \\DeclareTextSymbol{%s}{%s}{%d}\n", c.cmd, c.enc, c.slot)
		fmt.Fprintf(&b, "    \\DeclareTextSymbolDefault{%s}{%s}\n", c.cmd, c.enc)
		b.WriteString("  \\fi\n")
	}
	b.WriteString("  \\ifbedern@math\n")
	hasBold, hasItalic, hasBoldItalic := false, false, false
	for _, f := range fonts {
		hasBold = hasBold || f.Series == "b"
		hasItalic = hasItalic || f.mathItalic() && f.Series == "m"
		hasBoldItalic = hasBoldItalic || f.mathItalic() && f.Series == "b"
	}
	for _, f := range [][3]string{
		{"operators", "OT1", "n"}, {"letters", "OML", "it"},
		{"symbols", "OMS", "n"}, {"largesymbols", "OMX", "n"},
	} {
		fmt.Fprintf(&b, "    \\DeclareSymbolFont{%s}{%s}{%s}{m}{%s}\n", f[0], f[1], Family, f[2])
		if hasBold {
			fmt.Fprintf(&b, "    \\SetSymbolFont{%s}{bold}{%s}{%s}{b}{%s}\n", f[0], f[1], Family, f[2])
			// bm, loaded before, has made a symbol font of the bold font
			// for its \bm
			fmt.Fprintf(&b, "    \\ifcsname symbold%s\\endcsname\\DeclareSymbolFont{bold%s}{%s}{%s}{b}{%s}\\fi\n",
				f[0], f[0], f[1], Family, f[2])
		}
	}
	// amssymb and amsfonts set the symbols of the American Mathematical
	// Society in the fonts U/msa/m/n and U/msb/m/n.  Declaring the families
	// here keeps their font definition files, which name the fonts msam
	// and msbm, from being read, whichever package comes first.
	for _, e := range []*Encoding{MSA, MSB, BB} {
		fam := strings.ToLower(e.Name)
		fmt.Fprintf(&b, "    \\DeclareFontFamily{U}{%s}{}\n", fam)
		fmt.Fprintf(&b, "    \\DeclareFontShape{U}{%s}{m}{n}{<-> %s}{}\n", fam, MathTFM(e))
	}
	if hasBold {
		// bm, loaded before, has found no bold font of the large symbols
		// and sets them twice with a shift; its table is made again.  The
		// setup of bm uses the name of its main command for a note.
		b.WriteString("    \\@ifundefined{bm@setup}{}{\\let\\bedern@bmgeneral\\bm@general\\bm@setup{bold}\\bmmax\\let\\bm@general\\bedern@bmgeneral}\n")
		fmt.Fprintf(&b, "    \\DeclareMathAlphabet{\\mathbf}{OT1}{%s}{b}{n}\n", Family)
	}
	// \mathtt is the monospaced font in the encoding OT1, which has the
	// capital Greek letters at the positions 0 to 10.
	b.WriteString("    \\ifbedern@mono\n")
	fmt.Fprintf(&b, "      \\DeclareMathAlphabet{\\mathtt}{OT1}{%s}{m}{n}\n", MonoFamily)
	if hasBold {
		fmt.Fprintf(&b, "      \\SetMathAlphabet{\\mathtt}{bold}{OT1}{%s}{b}{n}\n", MonoFamily)
	}
	b.WriteString("    \\fi\n")
	if hasItalic {
		fmt.Fprintf(&b, "    \\DeclareMathAlphabet{\\mathit}{OT1}{%s}{m}{it}\n", Family)
		if hasBoldItalic {
			fmt.Fprintf(&b, "    \\SetMathAlphabet{\\mathit}{bold}{OT1}{%s}{b}{it}\n", Family)
		}
	}
	// \mathbb is the font BB, which has the figures and lowercase letters in
	// their ASCII positions, where amsfonts has set it in msbm.  amsfonts,
	// loaded before or after this package, sets it first.
	fmt.Fprintf(&b, "    \\@ifpackageloaded{amsfonts}{\\DeclareMathAlphabet{\\mathbb}{U}{%s}{m}{n}}{\\AddToHook{package/amsfonts/after}{\\DeclareMathAlphabet{\\mathbb}{U}{%s}{m}{n}}}\n", strings.ToLower(BB.Name), strings.ToLower(BB.Name))
	// The symbols font holds the script capitals in the positions of A to Z.
	fmt.Fprintf(&b, "    \\DeclareMathAlphabet{\\mathcal}{OMS}{%s}{m}{n}\n", Family)
	if hasBold {
		fmt.Fprintf(&b, "    \\SetMathAlphabet{\\mathcal}{bold}{OMS}{%s}{b}{n}\n", Family)
	}
	boldLarge := ""
	if hasBold {
		boldLarge = fmt.Sprintf("\\SetSymbolFont{largesymbols}{bold}{OMX}{%s}{b}{n}", Family)
	}
	fmt.Fprintf(&b, "    \\AddToHook{package/exscale/after}{\\DeclareSymbolFont{largesymbols}{OMX}{%s}{m}{n}%s}\n", Family, boldLarge)
	b.WriteString(mathCommands("    "))
	b.WriteString("  \\fi\n")
	b.WriteString("\\fi\n")
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// nameRune returns the code point which the glyph named name stands for: that
// of the glyph of the list with the name, or the code point which a name of
// the form uniXXXX (four hexadecimal digits) or uXXXX to uXXXXXX (four to six)
// gives.  It returns 0 if there is none.
func nameRune(gs []glyphs.Glyph, byName map[string]int, name string) rune {
	if j, ok := byName[name]; ok && gs[j].Rune != 0 {
		return gs[j].Rune
	}
	digits := ""
	switch {
	case strings.HasPrefix(name, "uni") && len(name) == 7:
		digits = name[3:]
	case strings.HasPrefix(name, "u") && len(name) >= 5 && len(name) <= 7:
		digits = name[1:]
	}
	if digits == "" || strings.ToUpper(digits) != digits {
		return 0
	}
	v, err := strconv.ParseUint(digits, 16, 32)
	if err != nil || v == 0 || v > 0x10FFFF || (v >= 0xD800 && v < 0xE000) {
		return 0
	}
	return rune(v)
}

// formBases names the glyph of the character for a base name of a form which
// is not the name of a glyph.
var formBases = map[string]string{"hyphendbl": "uni2E40"}

// unicodeOf returns the code points for which the glyph with the index i
// stands in copied text: its code point, the code points of the letters of a
// ligature, or the code point of the glyph whose name is the part of the
// name before the first full stop (a form of a character, which may have a
// code point in the Private Use Area of its own, copies out as the character),
// or its own code point.  Names of the forms uniXXXX and uXXXX
// stand for their code point.  It returns nil if there is none.
func unicodeOf(gs []glyphs.Glyph, byName map[string]int, i int) []rune {
	g := gs[i]
	if len(g.Parts) > 0 {
		var rs []rune
		for _, part := range g.Parts {
			r := nameRune(gs, byName, part)
			if r == 0 {
				return nil
			}
			rs = append(rs, r)
		}
		return rs
	}
	if base, _, ok := strings.Cut(g.Name, "."); ok {
		if alias, ok := formBases[base]; ok {
			base = alias
		}
		if r := nameRune(gs, byName, base); r != 0 {
			return []rune{r}
		}
	}
	if g.Rune != 0 {
		return []rune{g.Rune}
	}
	if strings.Contains(g.Name, "_") {
		var rs []rune
		for _, part := range strings.Split(g.Name, "_") {
			r := nameRune(gs, byName, part)
			if r == 0 {
				return nil
			}
			rs = append(rs, r)
		}
		return rs
	}
	return nil
}

// GlyphToUnicode returns the file which gives pdfTeX, for every glyph of
// every font in every encoding, the code points of the glyph.
func GlyphToUnicode(fonts []*Font) []byte {
	var b strings.Builder
	b.WriteString(Header("%", UnicodeFile, "the code points of the glyphs of the Bedern fonts"))
	for _, f := range fonts {
		es := Encodings
		if f.mathItalic() {
			es = append(slices.Clone(es), OT1Italic)
		}
		for _, e := range es {
			index, _ := e.Resolve(f.Glyphs)
			writeUnicode(&b, f.TFM(e), f.Glyphs, index)
		}
	}
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// writeUnicode writes the lines of the file of the mappings to Unicode for
// the metric file tfm, whose position c holds the glyph gs[index[c]] where
// index[c] is not negative.
func writeUnicode(b *strings.Builder, tfm string, gs []glyphs.Glyph, index [256]int) {
	byName := make(map[string]int, len(gs))
	for i, g := range gs {
		byName[g.Name] = i
	}
	seen := make(map[int]bool)
	names := make(map[string]bool)
	for _, i := range index {
		if i >= 0 {
			names[gs[i].Name] = true
		}
	}
	for _, i := range index {
		if i < 0 || seen[i] {
			continue
		}
		seen[i] = true
		rs := unicodeOf(gs, byName, i)
		if rs == nil {
			continue
		}
		var codes []string
		for _, r := range rs {
			codes = append(codes, fmt.Sprintf("%04X", r))
		}
		fmt.Fprintf(b, "\\pdfglyphtounicode{tfm:%s/%s}{%s}\n",
			tfm, gs[i].Name, strings.Join(codes, " "))
		// pdfTeX takes the name of a form without its suffix before it
		// looks for the glyph, so that the base has to be a key too, unless
		// it is the name of another glyph of the encoding
		if base, _, ok := strings.Cut(gs[i].Name, "."); ok && base != "" && !names[base] {
			names[base] = true
			fmt.Fprintf(b, "\\pdfglyphtounicode{tfm:%s/%s}{%s}\n",
				tfm, base, strings.Join(codes, " "))
		}
	}
}

// plainAccents lists the accent commands of plain TeX and LaTeX for the
// encoding T1: the command, the combining mark and the position of the accent
// in T1.
var plainAccents = []struct {
	cmd  string
	mark rune
	slot int
}{
	{"`", 0x0300, 0x00}, {"'", 0x0301, 0x01}, {"^", 0x0302, 0x02},
	{"~", 0x0303, 0x03}, {"\"", 0x0308, 0x04}, {"H", 0x030B, 0x05},
	{"r", 0x030A, 0x06}, {"v", 0x030C, 0x07}, {"u", 0x0306, 0x08},
	{"=", 0x0304, 0x09}, {".", 0x0307, 0x0A}, {"c", 0x0327, 0x0B},
	{"k", 0x0328, 0x0C},
}

// plainLetters lists the commands of plain TeX and LaTeX for the letters of
// T1 which are not accented letters, with their positions.
var plainLetters = []struct {
	cmd  string
	slot int
}{
	{"i", 0x19}, {"j", 0x1A}, {"ss", 0xFF}, {"SS", 0xDF},
	{"ae", 0xE6}, {"AE", 0xC6}, {"oe", 0xF7}, {"OE", 0xD7},
	{"o", 0xF8}, {"O", 0xD8}, {"l", 0xAA}, {"L", 0x8A},
	{"aa", 0xE5}, {"AA", 0xC5}, {"dh", 0xF0}, {"DH", 0xD0},
	{"dj", 0x9E}, {"DJ", 0xD0}, {"th", 0xFE}, {"TH", 0xDE},
	{"ng", 0xAD}, {"NG", 0x8D}, {"ij", 0xBC}, {"IJ", 0x9C},
}

// t1Case returns the positions of T1 which hold the lowercase and the
// uppercase form of the letter at the position c, and false if the position
// holds no letter.
func t1Case(slotOf map[rune]int, c int) (lower, upper int, ok bool) {
	r := T1.Slots[c].Rune
	switch c {
	case 0xDF: // the two letters S
		return 0xFF, 0xDF, true
	case 0xFF: // ß
		return 0xFF, 0xDF, true
	case 0x9E: // đ
		return 0x9E, 0xD0, true
	case 0x1A: // the dotless j
		return 0x1A, 'J', true
	case 0x7F, 0x17:
		return 0, 0, false
	}
	if !unicode.IsLetter(r) || (r >= 0xFB00 && r <= 0xFB06) {
		return 0, 0, false
	}
	lower, okL := slotOf[unicode.ToLower(r)]
	upper, okU := slotOf[unicode.ToUpper(r)]
	if !okL {
		lower = c
	}
	if !okU {
		upper = c
	}
	return lower, upper, true
}

// PlainFile is the name of the macro file for plain TeX.
const PlainFile = Family + ".tex"

// Plain returns the macro file for plain TeX.  The file reads the map file
// and the mappings to Unicode when pdfTeX writes a PDF file, loads the fonts
// in the encoding T1 at 10 pt as the fonts of \rm, \bf, \sl, \it and \tt (the
// regular monospaced font; the slanted font stands for the italic if there is no
// italic font), makes
// them the fonts \tenrm, \tenbf, \tensl, \tenit and \tentt, so that the
// footline and every other command of plain TeX which names them uses them,
// sets the families 0 to 3 of mathematics to the fonts of mathematics of
// Bedern and the family \ttfam to the regular monospaced font in OT1Mono, and
// defines the commands of the accents and of the special letters, the
// lowercase codes and the uppercase codes for T1.
// An accent command with a letter which T1 holds with that accent gives the
// character of T1, and the accent is set over the letter otherwise.
func Plain(fonts []*Font) []byte {
	fonts = withoutVariants(fonts)
	var b strings.Builder
	b.WriteString(Header("%", PlainFile, "the Bedern fonts in the encoding T1 for plain TeX"))
	b.WriteString("\\ifx\\pdfoutput\\undefined\\else\\ifnum\\pdfoutput>0\n")
	fmt.Fprintf(&b, "  \\pdfmapfile{=%s}\n", MapFile)
	fmt.Fprintf(&b, "  \\input %s\n", UnicodeFile)
	b.WriteString("  \\pdfgentounicode=1\n")
	b.WriteString("\\fi\\fi\n")
	b.WriteString("\\catcode`\\@=11\n")
	hasItalic := false
	for _, f := range fonts {
		hasItalic = hasItalic || (f.Style.Italic && f.Series == "m")
	}
	for _, f := range fonts {
		cmd := "rm"
		switch {
		case f.Style.Italic && f.Series == "m":
			cmd = "it"
		case f.Style.Italic:
			continue
		case f.Series == "b" && f.Slant == 0:
			cmd = "bf"
		case f.Series == "m" && f.Slant != 0:
			cmd = "sl"
		case f.Slant != 0 || f.Series != "m":
			continue
		}
		fmt.Fprintf(&b, "\\font\\bedern%s=%s\n", cmd, f.TFM(T1))
		fmt.Fprintf(&b, "\\let\\ten%s=\\bedern%s\n", cmd, cmd)
		switch cmd {
		case "rm":
			b.WriteString("\\def\\rm{\\fam\\z@\\bedernrm}\n")
		case "bf":
			b.WriteString("\\def\\bf{\\fam\\bffam\\bedernbf}\n")
		case "it":
			b.WriteString("\\def\\it{\\fam\\itfam\\bedernit}\n")
		case "sl":
			b.WriteString("\\def\\sl{\\fam\\slfam\\bedernsl}\n")
			if !hasItalic {
				b.WriteString("\\let\\tenit=\\bedernsl\n")
				b.WriteString("\\def\\it{\\fam\\itfam\\bedernsl}\n")
			}
		}
	}
	// The families of mathematics: the fonts of mathematics of Bedern at 10,
	// 7 and 5 pt as the families 0 to 3 of plain TeX.
	for fam, e := range []*Encoding{OT1, OML, OMS, OMX} {
		letters := []string{"rm", "mi", "sy", "ex"}[fam]
		for i, size := range []string{"10", "7", "5"} {
			name := fmt.Sprintf("\\bedernmath%s%c", letters, 'a'+i)
			fmt.Fprintf(&b, "\\font%s=%s at %spt\n", name, MathTFM(e), size)
			if c := skewChar(e); c >= 0 {
				fmt.Fprintf(&b, "\\skewchar%s=%d\n", name, c)
			}
		}
		for i, kind := range []string{"text", "script", "scriptscript"} {
			fmt.Fprintf(&b, "\\%sfont%d=\\bedernmath%s%c\n", kind, fam, letters, 'a'+i)
		}
	}
	fmt.Fprintf(&b, "\\font\\bedernttfont=%s\n", TypewriterFont)
	b.WriteString("\\let\\tentt=\\bedernttfont\n")
	fmt.Fprintf(&b, "\\font\\bedernmathtt=%s\n", TypewriterMathFont)
	b.WriteString("\\textfont\\ttfam=\\bedernmathtt \\scriptfont\\ttfam=\\bedernmathtt \\scriptscriptfont\\ttfam=\\bedernmathtt\n")
	b.WriteString("\\def\\tt{\\fam\\ttfam\\bedernttfont}\n")
	for _, l := range plainLetters {
		fmt.Fprintf(&b, "\\chardef\\%s=\"%02X\n", l.cmd, l.slot)
	}
	b.WriteString("\\def\\bedern@acc#1#2{\\expandafter\\ifx\\csname bedern@#1@\\string#2\\endcsname\\relax\n")
	b.WriteString("  {\\accent#1 #2}\\else\\csname bedern@#1@\\string#2\\endcsname\\fi}\n")
	b.WriteString("\\def\\bedern@low#1#2#3{\\leavevmode\\expandafter\\ifx\\csname bedern@#1@\\string#3\\endcsname\\relax\n")
	b.WriteString("  {\\ooalign{\\null#3\\crcr\\hidewidth\\char#1#2}}\\else\\csname bedern@#1@\\string#3\\endcsname\\fi}\n")
	b.WriteString("\\def\\bedern@def#1#2#3{\\expandafter\\chardef\\csname bedern@#1@#2\\endcsname=#3\\relax}\n")
	for _, a := range plainAccents {
		switch a.slot {
		case 0x0B:
			fmt.Fprintf(&b, "\\def\\%s#1{\\bedern@low{%d}{\\hidewidth}{#1}}\n", a.cmd, a.slot)
		case 0x0C:
			fmt.Fprintf(&b, "\\def\\%s#1{\\bedern@low{%d}{}{#1}}\n", a.cmd, a.slot)
		default:
			fmt.Fprintf(&b, "\\def\\%s#1{\\bedern@acc{%d}{#1}}\n", a.cmd, a.slot)
		}
	}
	b.WriteString("\\def\\b#1{\\oalign{#1\\crcr\\hidewidth\\vbox to.2ex{\\hbox{\\char9}\\vss}\\hidewidth}}\n")
	slotOf := make(map[rune]int)
	for c := 255; c >= 0; c-- {
		if r := T1.Slots[c].Rune; r != 0 {
			slotOf[r] = c
		}
	}
	accentOf := make(map[rune]int)
	for _, a := range plainAccents {
		accentOf[a.mark] = a.slot
	}
	type entry struct {
		accent int
		key    string
		slot   int
	}
	var entries []entry
	for c := 0x80; c < 256; c++ {
		r := T1.Slots[c].Rune
		if r == 0 {
			continue
		}
		d := []rune(norm.NFD.String(string(r)))
		if len(d) != 2 {
			continue
		}
		accent, ok := accentOf[d[1]]
		if !ok {
			continue
		}
		entries = append(entries, entry{accent, string(d[0]), c})
		if d[0] == 'i' || d[0] == 'j' {
			entries = append(entries, entry{accent, "\\string\\" + string(d[0]), c})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].accent != entries[j].accent {
			return entries[i].accent < entries[j].accent
		}
		return entries[i].slot < entries[j].slot
	})
	seen := make(map[string]bool)
	for _, e := range entries {
		key := fmt.Sprintf("%d@%s", e.accent, e.key)
		if seen[key] {
			continue
		}
		seen[key] = true
		fmt.Fprintf(&b, "\\bedern@def{%d}{%s}{\"%02X}\n", e.accent, e.key, e.slot)
	}
	for c := 0; c < 256; c++ {
		if c >= 0x21 && c <= 0x7E {
			continue
		}
		lower, upper, ok := t1Case(slotOf, c)
		if !ok {
			continue
		}
		fmt.Fprintf(&b, "\\lccode\"%02X=\"%02X \\uccode\"%02X=\"%02X\n", c, lower, c, upper)
	}
	b.WriteString("\\catcode`\\@=12\n")
	b.WriteString("\\rm\n")
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// ot1CapitalGreek names the commands of the capital Greek letters in the
// order of the positions 0 to 10 of OT1.
var ot1CapitalGreek = [...]string{"Gamma", "Delta", "Theta", "Lambda", "Xi", "Pi", "Sigma", "Upsilon", "Phi", "Psi", "Omega"}
