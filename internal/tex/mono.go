// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"bytes"
	"fmt"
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
func MonoVectorName(e *Encoding) string { return "BedernMono" + e.Name + "Encoding" }

// MonoFDFile returns the name of the font definition file of the encoding e
// for the monospaced fonts.
func MonoFDFile(e *Encoding) string { return FamilyFDFile(e, MonoFamily) }

// TypewriterFont is the metric file of the typewriter font of plain TeX, the
// regular monospaced font in T1.
const TypewriterFont = MonoFamily + "-regular-t1"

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
// font in the encodings T1 and TS1, an encoding file and a font definition
// file for each of the encodings, the font programs, the opentype files, a
// line for each metric file in the map file and the mappings of their glyphs
// to Unicode.  The fonts are given as the OpenType files by their names.  The
// metric files have no ligature and no kern.  An oblique font is the shape sl
// and the shape it of the family, and every font stands at every size.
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
	for _, e := range Encodings {
		enc := monoEncFile(e, fonts[0].Glyphs)
		for _, f := range fonts[1:] {
			if !bytes.Equal(enc, monoEncFile(e, f.Glyphs)) {
				return fmt.Errorf("the monospaced fonts differ in their glyphs of the encoding %s", e.Name)
			}
		}
		files[DirEnc+"/"+MonoEncFile(e)] = enc
		for _, f := range fonts {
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
	}
	for _, f := range fonts {
		subset = max(subset, TS1Subset(f.Glyphs))
		files[DirPFB+"/"+f.PFBName()] = f.PFB
	}
	for _, e := range Encodings {
		files[DirLaTeX+"/"+MonoFDFile(e)] = monoFD(e, fonts, subset, now)
	}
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
// monospaced fonts: the family with the shapes n, sl and it in the series m
// and b, the series bx as the series b, each at every size, no hyphen
// character in T1, and for TS1 the subset of TS1 of the fonts.  A font which
// is oblique is the shape sl and the shape it.
func monoFD(e *Encoding, fonts []*MonoFont, subset int, now time.Time) []byte {
	var b strings.Builder
	name := MonoFDFile(e)
	b.WriteString(Header("%%", name, "the Bedern monospaced fonts in the encoding "+e.Name))
	fmt.Fprintf(&b, "\\ProvidesFile{%s}[%s v%s Font definitions for %s/%s]\n",
		name, now.Format("2006/01/02"), Version, e.Name, MonoFamily)
	hyphen := ""
	if e == T1 {
		hyphen = "\\hyphenchar\\font=-1 "
	}
	fmt.Fprintf(&b, "\\DeclareFontFamily{%s}{%s}{%s}\n", e.Name, MonoFamily, hyphen)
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
					e.Name, MonoFamily, s, shape, f.TFM(e))
			}
		}
	}
	if e == TS1 {
		fmt.Fprintf(&b, "\\DeclareEncodingSubset{TS1}{%s}{%d}\n", MonoFamily, subset)
	}
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}

// monoWorkFiles returns the names of the files of the monospaced fonts which
// stand under the LaTeX Project Public License.
func monoWorkFiles() []string {
	var files []string
	for _, e := range Encodings {
		files = append(files, MonoFDFile(e))
	}
	for _, e := range Encodings {
		files = append(files, MonoEncFile(e))
	}
	return files
}
