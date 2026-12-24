// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package build

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"golang.org/x/text/language"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs/glyphstest"
	"seehuhn.de/go/geom/matrix"
	"seehuhn.de/go/sfnt/cmap"
	"seehuhn.de/go/sfnt/header"
	"seehuhn.de/go/sfnt/opentype/gtab"
	"seehuhn.de/go/sfnt/os2"
)

// os2Of returns the OS/2 table of the font file data.
func os2Of(t *testing.T, data []byte) []byte {
	t.Helper()
	r := bytes.NewReader(data)
	h, err := header.Read(r)
	if err != nil {
		t.Fatal(err)
	}
	b, err := h.ReadTableBytes(r, "OS/2")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestOS2Fields checks the fields of the OS/2 table which Write sets: the
// strikeout, the subscripts and superscripts, the panose numbers, the Unicode
// ranges and the Windows metrics, for a font with a slant and for one without.
func TestOS2Fields(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		style design.Style
		p     design.Params
		angle float64
	}{
		{design.RegularStyle(), design.Regular(), 0},
		{design.BoldStyle(), design.Bold(), 0},
		{design.ItalicStyle(), design.Regular(), -14},
	} {
		f, err := FontWith(c.p, c.style, glyphstest.Set(c.p), testNow, Options{NoKern: true})
		if err != nil {
			t.Fatal(err)
		}
		f.ItalicAngle = c.angle
		var buf bytes.Buffer
		if _, err := Write(&buf, f); err != nil {
			t.Fatal(err)
		}
		os2 := os2Of(t, buf.Bytes())
		i16 := func(off int) int { return int(int16(binary.BigEndian.Uint16(os2[off:]))) }
		name := c.style.PostScript

		subX, subDrop := i16(14), i16(16)
		supX, supRise := i16(22), i16(24)
		if i16(10) <= 0 || i16(18) <= 0 || subDrop <= 0 || supRise <= 0 {
			t.Errorf("%s: the subscript and superscript fields are not set", name)
		}
		if c.angle != 0 && !(subX < 0 && supX > 0) {
			t.Errorf("%s: the x offsets are %d and %d, want a negative and a positive one", name, subX, supX)
		}
		if c.angle == 0 && (subX != 0 || supX != 0) {
			t.Errorf("%s: the x offsets are %d and %d, want 0", name, subX, supX)
		}

		cm, _ := f.CMapTable.GetBest()
		box := f.Outlines.GlyphBBox(matrix.Identity, cm.Lookup('\u2212'))
		if got, want := i16(26), int(math.Round(box.URy-box.LLy)); got != want {
			t.Errorf("%s: strikeout size %d, want %d", name, got, want)
		}
		if got, want := i16(28), int(math.Round((box.URy+box.LLy)/2)); got != want {
			t.Errorf("%s: strikeout position %d, want %d", name, got, want)
		}

		wantWeight := byte(5)
		if c.style.Bold {
			wantWeight = 8
		}
		if os2[32] != 2 || os2[34] != wantWeight || os2[35] != 0 {
			t.Errorf("%s: panose %v", name, os2[32:42])
		}
		// Basic Latin, Latin-1 Supplement and General Punctuation.
		if ur := binary.BigEndian.Uint32(os2[42:]); ur&3 != 3 || ur>>31 != 1 {
			t.Errorf("%s: ulUnicodeRange1 is %#x", name, ur)
		}
		if got := binary.BigEndian.Uint16(os2[92:]); got != ' ' {
			t.Errorf("%s: usBreakChar is %d, want 32", name, got)
		}
		if got, want := binary.BigEndian.Uint16(os2[94:]), maxContext(f.Gsub, f.Gpos); got != want || got < 2 {
			t.Errorf("%s: usMaxContext is %d, want %d (at least 2)", name, got, want)
		}
		m := FamilyWinMetrics["Bedern"]
		if a, d := binary.BigEndian.Uint16(os2[74:]), binary.BigEndian.Uint16(os2[76:]); a != m.Ascent || d != m.Descent {
			t.Errorf("%s: Windows metrics %d, %d, want %d, %d", name, a, d, m.Ascent, m.Descent)
		}
	}
}

// TestObliqueFlag checks that the style of an oblique sets the flag
// OBLIQUE in fsSelection, and that the style of a cursive italic does not.
func TestObliqueFlag(t *testing.T) {
	t.Parallel()
	p := design.Regular()
	for _, c := range []struct {
		sub  string
		want bool
	}{{"Italic", false}, {"Oblique", true}} {
		style := design.ItalicStyle()
		style.Subfamily = c.sub
		f, err := FontWith(p, style, glyphstest.Set(p), testNow, Options{NoKern: true})
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := Write(&buf, f); err != nil {
			t.Fatal(err)
		}
		sel := binary.BigEndian.Uint16(os2Of(t, buf.Bytes())[62:])
		if got := sel&0x200 != 0; got != c.want {
			t.Errorf("%s: fsSelection is %#x", c.sub, sel)
		}
		if sel&1 == 0 {
			t.Errorf("%s: the ITALIC bit is not set", c.sub)
		}
	}
}

// TestFamilyWinMetricsCover checks that the metrics of the text family cover
// the ink of the regular and bold fonts, which Write enforces, and that
// a font beyond them is refused.
func TestFamilyWinMetricsCover(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		style design.Style
		p     design.Params
	}{{design.RegularStyle(), design.Regular()}, {design.BoldStyle(), design.Bold()}} {
		f, err := FontWith(c.p, c.style, glyphstest.Set(c.p), testNow, Options{NoKern: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Write(io.Discard, f); err != nil {
			t.Errorf("%s: %v", c.style.PostScript, err)
		}
	}
	f, err := regularFont()
	if err != nil {
		t.Fatal(err)
	}
	g := *f
	g.FamilyName = "Bedern Math"
	if _, err := Write(io.Discard, &g); err != nil {
		t.Errorf("the metrics of Bedern Math are too small for the text font: %v", err)
	}
	FamilyWinMetrics["Bedern Test Small"] = WinMetrics{Ascent: 100, Descent: 100}
	defer delete(FamilyWinMetrics, "Bedern Test Small")
	g.FamilyName = "Bedern Test Small"
	if _, err := Write(io.Discard, &g); err == nil {
		t.Error("a font with ink beyond the metrics of its family was written")
	}
}

// TestUnicodeRangesFollowTheCMap checks that the Unicode and code page ranges
// are computed from the character map.
func TestUnicodeRangesFollowTheCMap(t *testing.T) {
	t.Parallel()
	cm := cmap.Format12{}
	for r := rune(0x20); r < 0x7F; r++ {
		cm[uint32(r)] = 1
	}
	cm[0x3B1] = 1  // Greek and Coptic
	cm[0x2500] = 1 // Box Drawing
	cm[0x0E3F] = 1 // the baht sign, which does not make a font a Thai one
	ur, cp := rangesOf(cm)
	for _, bit := range []os2.UnicodeRangeBit{os2.URBasicLatin, os2.URGreek, 43} {
		if ur[bit/32]>>(bit%32)&1 == 0 {
			t.Errorf("bit %d is not set", bit)
		}
	}
	for _, bit := range []os2.UnicodeRangeBit{os2.URLatin1Sup, os2.URCyrillic, os2.URThai} {
		if ur[bit/32]>>(bit%32)&1 != 0 {
			t.Errorf("bit %d is set", bit)
		}
	}
	if cp != 0 {
		t.Errorf("the code page range is %#x for a font without the letters of a code page", uint64(cp))
	}
}

// TestSortedFeatures checks that the features come in the order of their
// tags, with the language systems adjusted.
func TestSortedFeatures(t *testing.T) {
	t.Parallel()
	info := &gtab.Info{
		FeatureList: gtab.FeatureListInfo{{Tag: "locl"}, {Tag: "ccmp"}, {Tag: "case"}},
	}
	req := gtab.FeatureIndex(0)
	info.ScriptList = gtab.ScriptListInfo{
		language.MustParse("und-Latn"): {Required: &req, Optional: []gtab.FeatureIndex{1, 2}},
	}
	got := sortedFeatures(info)
	for i, tag := range []string{"case", "ccmp", "locl"} {
		if got.FeatureList[i].Tag != tag {
			t.Fatalf("feature %d is %s, want %s", i, got.FeatureList[i].Tag, tag)
		}
	}
	fs := got.ScriptList[language.MustParse("und-Latn")]
	if *fs.Required != 2 || fs.Optional[0] != 0 || fs.Optional[1] != 1 {
		t.Errorf("language system %v, %v", *fs.Required, fs.Optional)
	}
	if info.FeatureList[0].Tag != "locl" {
		t.Error("the argument was changed")
	}
}

// maxContext returns the length of the longest context of the lookups of the
// layout tables: the glyphs which a ligature replaces, the glyphs of the
// input and of the lookahead of a chained context, and two for a pair of
// glyphs.  A lookup of any other kind has the context 1.
func maxContext(infos ...*gtab.Info) uint16 {
	longest := 0
	for _, info := range infos {
		if info == nil {
			continue
		}
		for _, l := range info.LookupList {
			for _, st := range l.Subtables {
				n := 1
				switch t := st.(type) {
				case *gtab.Gpos2_1, *gtab.Gpos2_2:
					n = 2
				case *gtab.Gsub4_1:
					for _, rules := range t.Repl {
						for _, lig := range rules {
							n = max(n, 1+len(lig.In))
						}
					}
				case *gtab.ChainedSeqContext3:
					n = max(n, len(t.Input)+len(t.Lookahead))
				}
				longest = max(longest, n)
			}
		}
	}
	return uint16(longest)
}
