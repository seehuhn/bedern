// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// AddMath adds the files of the fonts of mathematics to files, the files
// which Files returned for the text fonts fonts.  math holds the fonts of
// mathematics, the regular first and then the bold, if there is one.  The
// files are the metric file of each font in each of its encodings, an
// encoding file and a font definition file for each encoding of
// MathEncodings, a line for each metric file in the map file and the
// mappings of their glyphs to Unicode.  The font programs are not among
// them.
func AddMath(files map[string][]byte, fonts []*Font, math []*MathFonts, now time.Time) error {
	mapPath := DirMap + "/" + MapFile
	uniPath := DirGeneric + "/" + UnicodeFile
	mapFile, uniFile := string(files[mapPath]), string(files[uniPath])
	const end = "\\endinput\n"
	if mapFile == "" || !strings.HasSuffix(uniFile, end) {
		return fmt.Errorf("the files lack the map file or the mappings to Unicode")
	}
	if len(math) == 0 || math[0].bold {
		return fmt.Errorf("the fonts of mathematics lack the regular")
	}
	var lines, uni strings.Builder
	for _, m := range math {
		for _, e := range m.Encodings() {
			data, err := m.TFM(e)
			if err != nil {
				return err
			}
			files[DirTFM+"/"+m.TFMName(e)+".tfm"] = data
			fmt.Fprintf(&lines, "%s %s \"%s ReEncodeFont\" <%s <%s\n",
				m.TFMName(e), m.Style().PostScript, e.VectorName(), e.EncFile(), m.PFB())
			writeUnicode(&uni, m.TFMName(e), m.Glyphs, m.index(e))
		}
	}
	for _, e := range MathEncodings {
		enc, err := mathEncFile(e, math)
		if err != nil {
			return err
		}
		files[DirEnc+"/"+e.EncFile()] = enc
		if !e.isAMS() {
			files[DirLaTeX+"/"+FDFile(e)] = mathFD(e, fonts, math, now)
		}
	}
	files[mapPath] = []byte(mapFile + lines.String())
	files[uniPath] = []byte(strings.TrimSuffix(uniFile, end) + uni.String() + end)
	return nil
}

// mathEncFile returns the encoding file of e which the fonts of mathematics
// share: the names of the glyphs of the regular, and of the bold where the
// regular has no glyph.  It fails if two fonts name the glyph of a position
// differently.
func mathEncFile(e *Encoding, math []*MathFonts) ([]byte, error) {
	var gs []glyphs.Glyph
	var index [256]int
	for c := range index {
		index[c] = -1
	}
	for _, m := range math {
		if _, ok := m.layouts[e]; !ok {
			continue
		}
		for c, i := range m.index(e) {
			switch {
			case i < 0:
			case index[c] < 0:
				index[c] = len(gs)
				gs = append(gs, m.Glyphs[i])
			case gs[index[c]].Name != m.Glyphs[i].Name:
				return nil, fmt.Errorf("%s, position %#02x: the fonts of mathematics name the glyph %s and %s",
					e.Name, c, gs[index[c]].Name, m.Glyphs[i].Name)
			}
		}
	}
	return encFile(e, gs, index), nil
}

// index returns, for each position of e, the index of its glyph in m.Glyphs,
// or -1 for a position without a glyph.
func (m *MathFonts) index(e *Encoding) [256]int {
	var index [256]int
	for c, ch := range m.layouts[e].Chars {
		index[c] = -1
		if ch != nil {
			index[c] = ch.Glyph
		}
	}
	return index
}

// mathFD returns the font definition file of the fonts of mathematics in the
// encoding e: a shape of each font of math which has e, it for OML and n for
// the others, in the series of the font, at every size, with the skew
// character of OML and OMS, and the series bx as a substitute for b.  The
// file of OT1 also declares the shape it of each italic text font of fonts,
// with the metric file of OT1Italic, for \mathit; the fonts of one series
// with Sizes share one shape, with the metric file of each for its range of
// sizes.
func mathFD(e *Encoding, fonts []*Font, math []*MathFonts, now time.Time) []byte {
	var b strings.Builder
	name := FDFile(e)
	b.WriteString(Header("%%", name, "the Bedern fonts of mathematics in the encoding "+e.Name))
	fmt.Fprintf(&b, "\\ProvidesFile{%s}[%s v%s Font definitions for %s/%s]\n",
		name, now.Format("2006/01/02"), Version, e.Name, Family)
	skew := ""
	if c := skewChar(e); c >= 0 {
		skew = fmt.Sprintf("\\skewchar\\font=%d ", c)
	}
	fmt.Fprintf(&b, "\\DeclareFontFamily{%s}{%s}{%s}\n", e.Name, Family, skew)
	shape := "n"
	if e == OML {
		shape = "it"
	}
	var bold []string
	declare := func(series, shape, tfm string) {
		fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{%s}{%s}{<-> %s}{}\n", e.Name, Family, series, shape, tfm)
		if series == "b" {
			bold = append(bold, shape)
		}
	}
	for _, m := range math {
		if _, ok := m.layouts[e]; ok {
			declare(m.Series(), shape, m.TFMName(e))
		}
	}
	if e == OT1 {
		for i, f := range fonts {
			if !f.Style.Italic || f.Slant != 0 || f.Sizes != nil && slices.ContainsFunc(fonts[:i], f.sameShape) {
				continue
			}
			fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{%s}{it}{%s}{}\n", e.Name, Family, f.Series, sizedFonts(fonts, f, OT1Italic))
			if f.Series == "b" {
				bold = append(bold, "it")
			}
		}
	}
	for _, shape := range bold {
		fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{bx}{%s}{<->ssub * %s/b/%s}{}\n",
			e.Name, Family, shape, Family, shape)
	}
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// mathClass gives the class of \DeclareMathSymbol for a class of mathSymbol.
var mathClass = map[string]string{"ord": "\\mathord", "op": "\\mathop", "rel": "\\mathrel"}

// notNegations are the symbols which the command \not of bedern.sty puts in
// place of \not and the token after it, by that token.
var notNegations = [][2]string{
	{"=", "neq"}, {"\\in", "notin"}, {"\\ni", "nni"}, {"\\approx", "napprox"},
	{"\\equiv", "nequiv"}, {"\\subset", "nsubset"}, {"\\supset", "nsupset"},
}

// mathCommands returns the lines of bedern.sty which give commands to the
// positions 128 to 255 of the fonts of mathematics under pdfTeX, each
// indented by indent.  The package declares each glyph under an internal
// name, \bedern@NAME, and at the beginning of the document, after the
// packages, it lets the commands be these:
//
//   - the symbols of omsUpper under their names, \ne as \neq, and the
//     commands \coloneqq and \eqqcolon of mathtools as ≔ and ≕ if mathtools
//     is loaded;
//   - \not followed by a token of notNegations as the negated symbol, and
//     as the slash of the kernel otherwise;
//   - \mathellipsis and \cdots (or, under amsmath, the dots of \cdots,
//     \dotsb and \dotsi) as the inner atoms … and ⋯; \vdots in mathematics
//     as ⋮, and the \vdots of the kernel in text; \ddots and \adots as the
//     inner atoms ⋱ and ⋰;
//   - the integrals of omxIntegrals as operators with the limits of \int:
//     \nolimits, or under amsmath those which its options intlimits and
//     nointlimits choose;
//   - the accents of omxWideAccents, and the upright Greek of ot1Greek as
//     symbols of the class ord in the font operators, which \mathsf and
//     \mathtt do not change.
//
// At once it declares \lgroup and \rgroup as ⟮ and ⟯ with their sizes, and
// it lets \downbracefill and \upbracefill, which \overbrace and
// \underbrace set, put the middle of the brace between the rules where the
// kernel puts two tips back to back.
func mathCommands(indent string) string {
	var b strings.Builder
	line := func(format string, args ...any) {
		b.WriteString(indent)
		fmt.Fprintf(&b, format, args...)
		b.WriteString("\n")
	}
	for i, m := range omsUpper {
		line("\\DeclareMathSymbol{\\bedern@%s}{%s}{symbols}{\"%02X}", m.Name, mathClass[m.Class], 0x80+i)
	}
	for i, m := range omxIntegrals {
		line("\\DeclareMathSymbol{\\bedern@%s}{%s}{largesymbols}{\"%02X}", m.Name, mathClass[m.Class], 0xC8+2*i)
	}
	for _, a := range omxWideAccents {
		line("\\DeclareMathAccent{\\bedern@%s}{\\mathord}{largesymbols}{\"%02X}", a.Name, a.Pos)
	}
	line("\\DeclareMathDelimiter{\\lgroup}{\\mathopen}{largesymbols}{\"%02X}{largesymbols}{\"%02X}", omxLgroup, omxLgroup)
	line("\\DeclareMathDelimiter{\\rgroup}{\\mathclose}{largesymbols}{\"%02X}{largesymbols}{\"%02X}", omxRgroup, omxRgroup)
	line("\\DeclareMathSymbol{\\bedern@bracemd}{\\mathord}{largesymbols}{\"%02X}", omxBraceMd)
	line("\\DeclareMathSymbol{\\bedern@bracemu}{\\mathord}{largesymbols}{\"%02X}", omxBraceMu)
	rule := "\\leaders\\vrule\\@height\\ht\\z@\\@depth\\z@\\hfill"
	line("\\DeclareRobustCommand\\downbracefill{$\\m@th\\setbox\\z@\\hbox{$\\braceld$}\\braceld%s\\bedern@bracemd%s\\bracerd$}", rule, rule)
	line("\\DeclareRobustCommand\\upbracefill{$\\m@th\\setbox\\z@\\hbox{$\\braceld$}\\bracelu%s\\bedern@bracemu%s\\braceru$}", rule, rule)
	for _, m := range ot1Greek() {
		line("\\DeclareMathSymbol{\\bedern@%s}{%s}{operators}{\"%02X}", m.Name, mathClass[m.Class], m.Rune&0xFF)
	}
	line("\\DeclareMathSymbol{\\bedern@notchar}{\\mathrel}{symbols}{\"36}")
	line("\\protected\\def\\bedern@not{\\futurelet\\bedern@next\\bedern@not@}")
	var not strings.Builder
	for _, n := range notNegations {
		fmt.Fprintf(&not, "\\ifx\\bedern@next%s\\bedern@notuse\\bedern@%s\\fi", n[0], n[1])
	}
	line("\\def\\bedern@not@{%s\\bedern@notchar}", not.String())
	// \csname fi\endcsname, since a \fi of its own would end the
	// conditional in which the package skips these lines under nomath
	line("\\def\\bedern@notuse#1#2\\bedern@notchar#3{\\csname fi\\endcsname#1}")
	line("\\NewCommandCopy\\bedern@textvdots\\vdots")
	line("\\def\\bedern@mathcommands{%%")
	for _, m := range omsUpper {
		if m.Class == "rel" {
			line("  \\let\\%s\\bedern@%s", m.Name, m.Name)
		}
	}
	line("  \\let\\ne\\bedern@neq")
	line("  \\let\\not\\bedern@not")
	line("  \\let\\unicodeellipsis\\bedern@unicodeellipsis")
	line("  \\let\\unicodecdots\\bedern@unicodecdots")
	line("  \\protected\\def\\mathellipsis{\\mathinner{\\bedern@unicodeellipsis}}%%")
	line("  \\protected\\def\\vdots{\\ifmmode\\bedern@vdots\\else\\bedern@textvdots\\fi}%%")
	line("  \\protected\\def\\ddots{\\mathinner{\\bedern@ddots}}%%")
	line("  \\protected\\def\\adots{\\mathinner{\\bedern@adots}}%%")
	for _, a := range omxWideAccents {
		line("  \\let\\%s\\bedern@%s", a.Name, a.Name)
	}
	for _, m := range ot1Greek() {
		line("  \\let\\%s\\bedern@%s", m.Name, m.Name)
	}
	line("  \\ifcsname ver@amsmath.sty\\endcsname")
	line("    \\def\\@cdots{\\mathinner{\\bedern@unicodecdots}}%%")
	line("    \\let\\dotsb@\\@cdots")
	// amsmath asks for the sizes of \big to \Bigg by a box whose height
	// follows the parenthesis of the font.  With seven sizes in the lists
	// a size between two of the four classical ones can pass TeX's test
	// for a delimiter (nine tenths of the box), so the test is made exact
	// here and the four commands keep the first, third, fifth and seventh
	// size.
	line("    \\let\\bedern@bBigg\\bBigg@")
	line("    \\def\\bBigg@##1##2{{\\delimiterfactor\\@m\\bedern@bBigg{##1}{##2}}}%%")
	for _, m := range omxIntegrals {
		line("    \\def\\%s{\\DOTSI\\bedern@%s\\ilimits@}%%", m.Name, m.Name)
	}
	line("  \\else")
	line("    \\protected\\def\\cdots{\\mathinner{\\bedern@unicodecdots}}%%")
	for _, m := range omxIntegrals {
		line("    \\def\\%s{\\bedern@%s\\nolimits}%%", m.Name, m.Name)
	}
	line("  \\fi")
	line("  \\ifcsname ver@mathtools.sty\\endcsname")
	line("    \\let\\coloneqq\\bedern@coloneq")
	line("    \\let\\eqqcolon\\bedern@eqcolon")
	line("  \\fi")
	line("}")
	line("\\AddToHook{begindocument/end}{\\bedern@mathcommands}")
	return b.String()
}
