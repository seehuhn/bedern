// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// MonoFamily is the name of the family of the monospaced fonts in LaTeX, and
// the first part of the names of their files.
const MonoFamily = "bedernmono"

// The names of the monospaced fonts which the package for LaTeX sets with
// fontspec: the file of each without its ending.
const (
	MonoRegular     = "BedernMono-Regular"
	MonoBold        = "BedernMono-Bold"
	MonoOblique     = "BedernMono-Oblique"
	MonoBoldOblique = "BedernMono-BoldOblique"
)

// A MonoFont is one monospaced font as TeX uses it.  Every glyph has the
// advance of the cell.
type MonoFont struct {
	Style design.Style

	// Params are the parameters of the design of the font.
	Params design.Params

	// Glyphs holds the glyphs of the font; the first is .notdef.
	Glyphs []glyphs.Glyph

	// Slant is the slant of the outlines as a ratio, which is zero for an
	// upright font.  The outlines are already slanted: the slant is the
	// first parameter of the metric files.
	Slant float64

	// PFB is the file of the outlines.
	PFB []byte
}

// Series returns the series of the font in LaTeX, m or b.
func (f *MonoFont) Series() string {
	if f.Style.Bold {
		return "b"
	}
	return "m"
}

// MonoSetupFile is the name of the file which declares the subset of TS1 of
// the monospaced fonts and lists the code points of their further
// characters, for the package.
const MonoSetupFile = MonoFamily + "-setup.tex"

// MonoFirstFurther is the lowest code point of the further characters of the
// monospaced fonts: those with a code point from here upwards which T1 and
// TS1 do not hold.
const MonoFirstFurther = 0x250

// OT1Mono is the encoding OT1 as the typewriter fonts of LaTeX hold it, for
// \mathtt: the capital Greek letters at the positions 0 to 10, the arrows
// up and down, the spacing accents, the letters of the Nordic languages, the
// straight quotation mark and the visible space, and the printable ASCII
// characters at their codes except for the two quotes.  The monospaced fonts
// have metric files in it for the upright regular and bold only.
var OT1Mono = &Encoding{Name: "OT1", Scheme: "TEX TYPEWRITER TEXT", Slots: ot1MonoSlots()}

func ot1MonoSlots() [256]Slot {
	var s [256]Slot
	for c, r := range []rune{
		0x0393, 0x0394, 0x0398, 0x039B, 0x039E, 0x03A0, 0x03A3, 0x03A5,
		0x03A6, 0x03A8, 0x03A9, 0x2191, 0x2193, 0x0027, 0x00A1, 0x00BF,
		0x0131, 0x0237, 0x0060, 0x00B4, 0x02C7, 0x02D8, 0x00AF, 0x02DA,
		0x00B8, 0x00DF, 0x00E6, 0x0153, 0x00F8, 0x00C6, 0x0152, 0x00D8,
		0x2423,
	} {
		s[c].Rune = r
	}
	for c := 0x21; c <= 0x7E; c++ {
		s[c].Rune = rune(c)
	}
	s[0x27].Rune = 0x2019
	s[0x60].Rune = 0x2018
	s[0x7F].Rune = 0x00A8
	return s
}

// MonoFurther returns the encodings of the further characters of the
// monospaced fonts with the glyphs gs: the glyphs with a code point from
// MonoFirstFurther upwards which neither T1 nor TS1 holds, in the order of
// their code points, 256 to each encoding.  Their font families are
// MonoFamilyOf the encoding.
func MonoFurther(gs []glyphs.Glyph) []*Encoding {
	held := make(map[rune]bool)
	for _, e := range Encodings {
		index, _ := e.Resolve(gs)
		for _, i := range index {
			if i >= 0 {
				held[gs[i].Rune] = true
			}
		}
	}
	var runes []rune
	for i, g := range gs {
		if i > 0 && g.Rune >= MonoFirstFurther && !held[g.Rune] {
			held[g.Rune] = true
			runes = append(runes, g.Rune)
		}
	}
	slices.Sort(runes)
	var out []*Encoding
	for len(runes) > 0 {
		n := min(len(runes), 256)
		e := &Encoding{Name: "U", Scheme: "UNICODE", Part: strconv.Itoa(len(out) + 1)}
		for c, r := range runes[:n] {
			e.Slots[c].Rune = r
		}
		out = append(out, e)
		runes = runes[n:]
	}
	return out
}

// MonoFamilyOf returns the name of the family in LaTeX whose metric files are
// in the encoding e: the family of the monospaced fonts, or for each part of
// the encoding U a family of its own.
func MonoFamilyOf(e *Encoding) string {
	if e.Part != "" {
		return MonoFamily + strings.ToLower(e.Name) + e.Part
	}
	return MonoFamily
}

// monoHas says whether the monospaced font f has a metric file in the
// encoding e.
func (e *Encoding) monoHas(f *MonoFont) bool { return e != OT1Mono || !f.Style.Italic }

// TFM returns the name of the metric file of the font in the encoding e,
// without the ending: the family, the style and the encoding in lower case,
// joined by hyphens.
func (f *MonoFont) TFM(e *Encoding) string {
	name := strings.ToLower(strings.ReplaceAll(f.Style.Subfamily, " ", ""))
	return MonoFamily + "-" + name + "-" + e.fileTag()
}

// PFBName returns the name of the file of the outlines.
func (f *MonoFont) PFBName() string { return f.Style.PostScript + ".pfb" }

// MonoEncFile returns the name of the encoding file of e for the monospaced
// fonts.
func MonoEncFile(e *Encoding) string { return MonoFamily + "-" + e.fileTag() + ".enc" }

// MonoVectorName returns the name of the encoding vector of e in the encoding
// file of the monospaced fonts.
func MonoVectorName(e *Encoding) string { return "BedernMono" + e.Name + e.Part + "Encoding" }

// MonoFDFile returns the name of the font definition file of the encoding e
// for the monospaced fonts.
func MonoFDFile(e *Encoding) string { return FamilyFDFile(e, MonoFamilyOf(e)) }

// TypewriterFont is the metric file of the typewriter font of plain TeX, the
// regular monospaced font in T1.
const TypewriterFont = MonoFamily + "-regular-t1"

// TypewriterMathFont is the metric file of the typewriter font of plain TeX
// in mathematics, the regular monospaced font in OT1Mono.
const TypewriterMathFont = MonoFamily + "-regular-ot1"

// MonoMetrics returns the metrics of the monospaced font f in the encoding e:
// the width of a character is the advance of its glyph, no character has a
// ligature or a kern, and the interword space is the advance of the space,
// which neither stretches nor shrinks.  The extra space equals the space.
func MonoMetrics(e *Encoding, f *MonoFont) *Metrics {
	m := NewMetrics(e, f.Params, f.Glyphs, func(a, b int) int { return 0 })
	for _, ch := range m.Chars {
		if ch != nil {
			ch.Ligs, ch.Kerns = nil, nil
		}
	}
	m.Stretch, m.Shrink, m.ExtraSpace = 0, 0, m.Space
	m.Bold, m.Italic = f.Style.Bold, f.Style.Italic
	m.Slant = f.Slant
	return m
}

// AddMono adds the files of the monospaced fonts to files, the files which
// Files returned for the text fonts.  The files are a metric file of each
// font in the encodings T1 and TS1, and of each upright font in OT1Mono, and
// in the encodings of the further characters (MonoFurther), an encoding file
// and a font definition file for each of the encodings, the font programs,
// the opentype files, a line for each metric file in the map file, the
// mappings of their glyphs to Unicode, and the file MonoSetupFile.  The
// fonts are given as the OpenType files by their names.  The metric files
// have no ligature and no kern.  An oblique font is the shape sl and the
// shape it of the family, and every font stands at every size.
func AddMono(files map[string][]byte, fonts []*MonoFont, now time.Time) error {
	mapPath := DirMap + "/" + MapFile
	uniPath := DirGeneric + "/" + UnicodeFile
	mapFile, uniFile := string(files[mapPath]), string(files[uniPath])
	const end = "\\endinput\n"
	if mapFile == "" || !strings.HasSuffix(uniFile, end) {
		return fmt.Errorf("the files lack the map file or the mappings to Unicode")
	}
	if len(fonts) == 0 {
		return fmt.Errorf("no monospaced fonts")
	}
	var lines, uni strings.Builder
	subset := 0
	for _, f := range fonts {
		subset = max(subset, TS1Subset(f.Glyphs))
	}
	further := MonoFurther(fonts[0].Glyphs)
	encodings := slices.Concat(Encodings, []*Encoding{OT1Mono}, further)
	for _, e := range encodings {
		var have []*MonoFont
		for _, f := range fonts {
			if e.monoHas(f) {
				have = append(have, f)
			}
		}
		enc := monoEncFile(e, have[0].Glyphs)
		for _, f := range have[1:] {
			if !bytes.Equal(enc, monoEncFile(e, f.Glyphs)) {
				return fmt.Errorf("the monospaced fonts differ in their glyphs of the encoding %s", e.Name)
			}
		}
		files[DirEnc+"/"+MonoEncFile(e)] = enc
		for _, f := range have {
			m := MonoMetrics(e, f)
			m.Reduce(f.Params)
			data, err := m.TFM()
			if err != nil {
				return fmt.Errorf("%s: %w", f.TFM(e), err)
			}
			files[DirTFM+"/"+f.TFM(e)+".tfm"] = data
			fmt.Fprintf(&lines, "%s %s \"%s ReEncodeFont\" <%s <%s\n",
				f.TFM(e), f.Style.PostScript, MonoVectorName(e), MonoEncFile(e), f.PFBName())
			index, _ := e.Resolve(f.Glyphs)
			writeUnicode(&uni, f.TFM(e), f.Glyphs, index)
		}
		files[DirLaTeX+"/"+MonoFDFile(e)] = monoFD(e, have, subset, now)
	}
	for _, f := range fonts {
		files[DirPFB+"/"+f.PFBName()] = f.PFB
	}
	files[DirLaTeX+"/"+MonoSetupFile] = monoSetup(further, subset)
	files[mapPath] = []byte(mapFile + lines.String())
	files[uniPath] = []byte(strings.TrimSuffix(uniFile, end) + uni.String() + end)
	return nil
}

// monoEncFile returns the encoding file of e for the glyphs gs of the
// monospaced fonts: the vector of the 256 glyph names, with .notdef for a
// position without a glyph, under a name of its own.
func monoEncFile(e *Encoding, gs []glyphs.Glyph) []byte {
	full := string(EncFile(e, gs))
	_, body, ok := strings.Cut(full, "\n/"+e.VectorName()+" [")
	if !ok {
		panic("tex: unexpected encoding file")
	}
	return []byte(Header("%", MonoEncFile(e), "the encoding "+e.Name+" for the Bedern monospaced fonts") +
		"/" + MonoVectorName(e) + " [" + body)
}

// monoFD returns the font definition file of the encoding e for the
// monospaced fonts, given the fonts which have metric files in it: the
// family with the shapes n, sl and it in the series m and b, the series bx
// as the series b, each at every size, and no hyphen character except in
// TS1, where the file also declares the subset of TS1 of the fonts.  A font
// which is oblique is the shape sl and the shape it.
func monoFD(e *Encoding, fonts []*MonoFont, subset int, now time.Time) []byte {
	var b strings.Builder
	name, family := MonoFDFile(e), MonoFamilyOf(e)
	b.WriteString(Header("%%", name, "the Bedern monospaced fonts in the encoding "+e.Name))
	fmt.Fprintf(&b, "\\ProvidesFile{%s}[%s v%s Font definitions for %s/%s]\n",
		name, now.Format("2006/01/02"), Version, e.Name, family)
	hyphen := "\\hyphenchar\\font=-1 "
	if e == TS1 {
		hyphen = ""
	}
	fmt.Fprintf(&b, "\\DeclareFontFamily{%s}{%s}{%s}\n", e.Name, family, hyphen)
	for _, f := range fonts {
		shapes := []string{"n"}
		if f.Style.Italic {
			shapes = []string{"sl", "it"}
		}
		series := []string{f.Series()}
		if f.Style.Bold {
			series = append(series, "bx")
		}
		for _, s := range series {
			for _, shape := range shapes {
				fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{%s}{%s}{<-> %s}{}\n",
					e.Name, family, s, shape, f.TFM(e))
			}
		}
	}
	if e == TS1 {
		fmt.Fprintf(&b, "\\DeclareEncodingSubset{TS1}{%s}{%d}\n", MonoFamily, subset)
	}
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// monoSetup returns the file MonoSetupFile: the declaration of the subset of
// TS1 of the monospaced fonts, which LaTeX needs before the first symbol of
// TS1 in the family and which the font definition file only gives after it,
// and for each of the encodings of the further characters, the call of
// \bedern@ufont with the part and the code points of the characters in the
// order of their positions, as hexadecimal numbers in ranges.
func monoSetup(further []*Encoding, subset int) []byte {
	var b strings.Builder
	b.WriteString(Header("%", MonoSetupFile, "the setup of the Bedern monospaced fonts for the package"))
	fmt.Fprintf(&b, "\\DeclareEncodingSubset{TS1}{%s}{%d}\n", MonoFamily, subset)
	for _, e := range further {
		var ranges []string
		for c := 0; c < 256 && e.Slots[c].used(); {
			first := e.Slots[c].Rune
			last := first
			for c++; c < 256 && e.Slots[c].used() && e.Slots[c].Rune == last+1; c++ {
				last++
			}
			if last == first {
				ranges = append(ranges, fmt.Sprintf("%X", first))
			} else {
				ranges = append(ranges, fmt.Sprintf("%X-%X", first, last))
			}
		}
		fmt.Fprintf(&b, "\\bedern@ufont{%s}{%%\n", e.Part)
		line := ""
		for i, r := range ranges {
			if i < len(ranges)-1 {
				r += ","
			}
			if len(line)+len(r) > 72 {
				b.WriteString(line + "%\n")
				line = ""
			}
			line += r
		}
		b.WriteString(line + "}\n")
	}
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// monoWorkFiles returns the names of the files of the monospaced fonts which
// stand under the LaTeX Project Public License.
func monoWorkFiles() []string {
	var files []string
	for _, e := range []*Encoding{T1, TS1, OT1Mono} {
		files = append(files, MonoFDFile(e))
	}
	for _, e := range []*Encoding{T1, TS1, OT1Mono} {
		files = append(files, MonoEncFile(e))
	}
	return append(files, "u"+MonoFamily+"u*.fd", MonoFamily+"-u*.enc", MonoSetupFile)
}

// monoCharacters returns the lines of the package for pdfTeX which make the
// further characters of the monospaced fonts print in the monospaced family.
// The kernel keeps the meaning of a character of UTF-8 in the control
// sequence \u8: followed by its bytes.  At the end of \begin{document}, when
// the packages and the encodings have set theirs, each of the characters of
// the file MonoSetupFile gets a macro which prints the glyph of the font
// of the encoding U if the font family is that of the monospaced fonts and
// TeX is not in maths mode, and otherwise does what the character did before:
// the meaning which the control sequence had, or the error of the kernel for
// a character which is not set up.  The macro \bedern@ufont, which the file
// calls, takes the number of the encoding and the code points, as
// hexadecimal numbers and ranges separated by commas, in the order of the
// positions of the encoding.
func monoCharacters(indent string) string {
	var b strings.Builder
	for _, l := range []string{
		`\newcount\bedern@upos\newcount\bedern@uhi`,
		`\def\bedern@monofamily{` + MonoFamily + `}`,
		// the first parts of the bytes of the code point in \count@: the
		// byte a+(\count@/d) mod 64, appended to the name \bedern@name
		`\def\bedern@ubyte#1#2{\@tempcnta\count@\divide\@tempcnta#2\relax\@tempcntb\@tempcnta\divide\@tempcntb64\relax` +
			`\multiply\@tempcntb64\relax\advance\@tempcnta-\@tempcntb\advance\@tempcnta#1\relax\uccode` + "`" + `a\@tempcnta` +
			`\uppercase{\edef\bedern@name{\bedern@name\string a}}}`,
		// the macro of one character: #1 is the code point, #2 the number
		// of its encoding and #3 its position
		`\def\bedern@udef#1#2#3{\begingroup\count@#1\relax\def\bedern@name{u8:}%`,
		`  \ifnum\count@<"800 \bedern@ubyte{192}{64}\bedern@ubyte{128}{1}%`,
		`  \else\ifnum\count@<"10000 \bedern@ubyte{224}{4096}\bedern@ubyte{128}{64}\bedern@ubyte{128}{1}%`,
		`  \else\bedern@ubyte{240}{262144}\bedern@ubyte{128}{4096}\bedern@ubyte{128}{64}\bedern@ubyte{128}{1}%`,
		`  \fi\fi\expandafter\endgroup\expandafter\bedern@uname\expandafter{\bedern@name}{#2}{#3}}`,
		`\def\bedern@uname#1{\expandafter\bedern@uwrap\csname#1\endcsname}`,
		// #1 is the control sequence of the character: its meaning is kept
		// as \bedern@u#2:#3, and the macro takes its place
		`\def\bedern@uwrap#1#2#3{\ifx#1\relax\expandafter\gdef\csname bedern@u#2:#3\endcsname{\UTFviii@undefined@err{#1}}%`,
		`  \else\expandafter\global\expandafter\let\csname bedern@u#2:#3\endcsname#1\fi`,
		`  \gdef#1{\csname bedern@u\ifmmode old\else\ifx\f@family\bedern@monofamily print\else old\fi\fi\endcsname#1{#2}{#3}}}`,
		`\def\bedern@uold#1#2#3{\csname bedern@u#2:#3\endcsname}`,
		`\def\bedern@uprint#1#2#3{\leavevmode{\fontencoding{U}\fontfamily{` + MonoFamily + `u#2}\selectfont\char#3 }}`,
		`\def\bedern@urange#1-#2-#3\@nil{\count@"#1\relax\def\bedern@x{#2}\ifx\bedern@x\@empty\bedern@uhi\count@\else\bedern@uhi"#2\relax\fi\advance\bedern@uhi\@ne`,
		`  \loop\edef\bedern@y{\noexpand\bedern@udef{\the\count@}{\bedern@upart}{\the\bedern@upos}}\bedern@y\advance\bedern@upos\@ne\advance\count@\@ne\ifnum\count@<\bedern@uhi\repeat}`,
		`\def\bedern@ufont#1#2{\def\bedern@upart{#1}\bedern@upos\z@\@for\bedern@r:=#2\do{\expandafter\bedern@urange\bedern@r--\@nil}}`,
		`\AddToHook{begindocument/end}{\begingroup\makeatletter\input{` + MonoSetupFile + `}\endgroup}`,
	} {
		b.WriteString(indent + l + "\n")
	}
	return b.String()
}
