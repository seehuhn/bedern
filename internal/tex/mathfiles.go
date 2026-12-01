// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import (
	"fmt"
	"strings"
	"time"
)

// AddMath adds the files of the fonts of mathematics m to files, the files
// which Files returned: the metric file, the encoding file and the font
// definition file of each encoding of MathEncodings, a line for each metric
// file in the map file and the mappings of their glyphs to Unicode.  The
// font program, MathPFB, is not among them.
func AddMath(files map[string][]byte, m *MathFonts, now time.Time) error {
	mapPath := DirMap + "/" + MapFile
	uniPath := DirGeneric + "/" + UnicodeFile
	mapFile, uniFile := string(files[mapPath]), string(files[uniPath])
	const end = "\\endinput\n"
	if mapFile == "" || !strings.HasSuffix(uniFile, end) {
		return fmt.Errorf("the files lack the map file or the mappings to Unicode")
	}
	var lines, uni strings.Builder
	for _, e := range MathEncodings {
		data, err := m.TFM(e)
		if err != nil {
			return err
		}
		files[DirTFM+"/"+MathTFM(e)+".tfm"] = data
		index := m.index(e)
		files[DirEnc+"/"+e.EncFile()] = encFile(e, m.Glyphs, index)
		files[DirLaTeX+"/"+FDFile(e)] = mathFD(e, now)
		fmt.Fprintf(&lines, "%s %s \"%s ReEncodeFont\" <%s <%s\n",
			MathTFM(e), MathStyle().PostScript, e.VectorName(), e.EncFile(), MathPFB)
		writeUnicode(&uni, MathTFM(e), m.Glyphs, index)
	}
	files[mapPath] = []byte(mapFile + lines.String())
	files[uniPath] = []byte(strings.TrimSuffix(uniFile, end) + uni.String() + end)
	return nil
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

// mathFD returns the font definition file of the font of mathematics in the
// encoding e: one shape, it for OML and n for the others, at every size,
// with the skew character of OML and OMS.
func mathFD(e *Encoding, now time.Time) []byte {
	var b strings.Builder
	name := FDFile(e)
	b.WriteString(Header("%%", name, "the Bedern font of mathematics in the encoding "+e.Name))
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
	fmt.Fprintf(&b, "\\DeclareFontShape{%s}{%s}{m}{%s}{<-> %s}{}\n", e.Name, Family, shape, MathTFM(e))
	b.WriteString("\\endinput\n")
	return []byte(b.String())
}
