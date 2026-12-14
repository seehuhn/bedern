// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package build

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strings"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/geom/matrix"
	"seehuhn.de/go/membudget"
	"seehuhn.de/go/postscript/funit"
	"seehuhn.de/go/sfnt"
	"seehuhn.de/go/sfnt/header"
	"seehuhn.de/go/sfnt/name"
	"seehuhn.de/go/sfnt/opentype/gtab"
)

// Undated returns the font file data with the date removed from the unique
// identifier (name ID 3) of every name table, which then reads "full name;
// version".  The other tables are copied unchanged.
func Undated(data []byte) ([]byte, error) {
	return editNames(data, func(t *name.Table) {
		if i := strings.LastIndex(t.Identifier, "; "); i >= 0 {
			t.Identifier = t.Identifier[:i]
		}
	})
}

// Write writes the font file of f to w.  The Unicode and code page ranges
// of the OS/2 table are those of the character map, the Windows metrics are
// those of the family (see FamilyWinMetrics), and the features of the GSUB
// and GPOS tables are sorted by tag.  If the font has a stylistic set, the
// name tables of the file hold the names of StylisticSetNames.
func Write(w io.Writer, f *sfnt.Font) (int64, error) {
	g := *f
	if err := prepare(&g); err != nil {
		return 0, err
	}
	var buf bytes.Buffer
	if _, err := g.Write(&buf); err != nil {
		return 0, err
	}
	data, err := patchOS2(buf.Bytes(), &g)
	if err != nil {
		return 0, err
	}
	if hasStylisticSet(&g) {
		data, err = editNames(data, func(t *name.Table) {
			if t.Extra == nil {
				t.Extra = map[name.ID]string{}
			}
			maps.Copy(t.Extra, StylisticSetNames)
		})
		if err != nil {
			return 0, err
		}
	}
	n, err := w.Write(data)
	return int64(n), err
}

// WinMetrics are the Windows ascent and descent of a family: the same for
// all of its fonts, so that the line height does not change with the weight,
// and large enough for the ink of all of them.
type WinMetrics struct{ Ascent, Descent uint16 }

// FamilyWinMetrics holds the Windows metrics of the families, by family name.
// A font of another family has those of its own bounding box.  Write fails if
// the ink of a font lies outside the metrics of its family.
var FamilyWinMetrics = map[string]WinMetrics{
	"Bedern":            {930, 350},
	"Bedern Math":       {2230, 1260},
	"Bedern Mono Trial": {906, 294},
}

// prepare sets the fields of f which Write derives: the ranges of the OS/2
// table, the Windows metrics, and the order of the features.
func prepare(f *sfnt.Font) error {
	cm, _ := f.CMapTable.GetBest()
	if cm != nil {
		f.UnicodeRange, f.CodePageRange = rangesOf(cm)
	}
	if m, ok := FamilyWinMetrics[f.FamilyName]; ok {
		box := f.FontBBox()
		if up, down := math.Ceil(box.URy), math.Ceil(-box.LLy); up > float64(m.Ascent) || down > float64(m.Descent) {
			return fmt.Errorf("build: the ink of %s (%g above, %g below the baseline) exceeds the Windows metrics of the family (%d, %d)",
				f.FontName, up, down, m.Ascent, m.Descent)
		}
		f.WinAscent, f.WinDescent = funit.Uint16(m.Ascent), funit.Uint16(m.Descent)
	}
	f.Gsub = sortedFeatures(f.Gsub)
	f.Gpos = sortedFeatures(f.Gpos)
	return nil
}

// sortedFeatures returns the layout table info with the features in the order
// of their tags, and the language systems adjusted to it.  The result shares
// the lookups with info.
func sortedFeatures(info *gtab.Info) *gtab.Info {
	if info == nil {
		return nil
	}
	order := make([]int, len(info.FeatureList))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return strings.Compare(info.FeatureList[a].Tag, info.FeatureList[b].Tag)
	})
	renumber := make([]gtab.FeatureIndex, len(order))
	out := *info
	out.FeatureList = make(gtab.FeatureListInfo, len(order))
	for newIdx, oldIdx := range order {
		out.FeatureList[newIdx] = info.FeatureList[oldIdx]
		renumber[oldIdx] = gtab.FeatureIndex(newIdx)
	}
	out.ScriptList = make(gtab.ScriptListInfo, len(info.ScriptList))
	for tag, fs := range info.ScriptList {
		c := &gtab.Features{}
		if fs.Required != nil {
			r := renumber[*fs.Required]
			c.Required = &r
		}
		for _, i := range fs.Optional {
			c.Optional = append(c.Optional, renumber[i])
		}
		slices.Sort(c.Optional)
		out.ScriptList[tag] = c
	}
	return &out
}

// patchOS2 returns the font file data with the panose, strikeout, subscript
// and superscript fields, the break character and the maximal context of the
// OS/2 table set, which the library does not write.  The panose numbers give the family type (Latin text), the weight
// and, for a fixed pitch font, the proportion.  The strikeout is the minus
// (or else the hyphen) of the font: its thickness and the height of its
// middle.  The sizes of the subscripts and superscripts are subSuperSize of
// the em, their vertical offsets subscriptDrop and superscriptRise of the em,
// and their horizontal offsets those of the slant of the font along the
// offset.
func patchOS2(data []byte, f *sfnt.Font) ([]byte, error) {
	r := bytes.NewReader(data)
	h, err := header.Read(r)
	if err != nil {
		return nil, err
	}
	tables := make(map[string][]byte, len(h.Toc))
	for tag := range h.Toc {
		b, err := h.ReadTableBytes(r, tag)
		if err != nil {
			return nil, err
		}
		tables[tag] = b
	}
	os2 := tables["OS/2"]
	if len(os2) < 42 {
		return data, nil
	}
	panose := [10]byte{2, 0, 5}
	if f.IsBold {
		panose[2] = 8
	}
	if f.IsFixedPitch() {
		panose[3] = 9
	}
	copy(os2[32:], panose[:])
	if len(os2) >= 96 {
		// The break character is the space, and the largest context is
		// that of the rules of the layout tables.
		binary.BigEndian.PutUint16(os2[92:], ' ')
		binary.BigEndian.PutUint16(os2[94:], maxContext(f.Gsub, f.Gpos))
	}
	if cm, _ := f.CMapTable.GetBest(); cm != nil && len(os2) >= 30 {
		gid := cm.Lookup('\u2212')
		if gid == 0 {
			gid = cm.Lookup('-')
		}
		if gid != 0 {
			box := f.Outlines.GlyphBBox(matrix.Identity, gid)
			upm := float64(f.UnitsPerEm)
			tan := math.Tan(-f.ItalicAngle * math.Pi / 180)
			drop := math.Round(subscriptDrop * upm)
			rise := math.Round(superscriptRise * upm)
			size := math.Round(subSuperSize * upm)
			for i, v := range []float64{
				size, size, math.Round(-drop * tan), drop,
				size, size, math.Round(rise * tan), rise,
				math.Round(box.URy - box.LLy), math.Round((box.URy + box.LLy) / 2),
			} {
				binary.BigEndian.PutUint16(os2[10+2*i:], uint16(int16(v)))
			}
		}
	}
	var buf bytes.Buffer
	if _, err := header.Write(&buf, h.ScalerType, tables); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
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

// The subscripts and superscripts of the OS/2 table, as fractions of the em.
const (
	subSuperSize    = 0.65
	subscriptDrop   = 0.14
	superscriptRise = 0.35
)

// UnderlineThickness returns the thickness of the underline of a font with
// the parameters p: that of the regular font, scaled with the stem in a bold.
func UnderlineThickness(p design.Params, bold bool) float64 {
	const regular = 46
	if !bold {
		return regular
	}
	return math.Round(regular * p.Stem / design.Regular().Stem)
}

// hasStylisticSet says whether the GSUB table of f has a stylistic set with a
// name.
func hasStylisticSet(f *sfnt.Font) bool {
	if f.Gsub == nil {
		return false
	}
	for _, feat := range f.Gsub.FeatureList {
		if _, ok := feat.Params.(*gtab.FeatureParamsStylisticSet); ok {
			return true
		}
	}
	return false
}

// editNames returns the font file data with edit applied to every name
// table.  The other tables are copied unchanged.
func editNames(data []byte, edit func(*name.Table)) ([]byte, error) {
	r := bytes.NewReader(data)
	h, err := header.Read(r)
	if err != nil {
		return nil, err
	}
	tables := make(map[string][]byte, len(h.Toc))
	for tag := range h.Toc {
		b, err := h.ReadTableBytes(r, tag)
		if err != nil {
			return nil, err
		}
		tables[tag] = b
	}
	info, err := name.Decode(tables["name"], membudget.New(math.MaxInt64))
	if err != nil {
		return nil, err
	}
	for _, ts := range []name.Tables{info.Mac, info.Windows} {
		for _, t := range ts {
			edit(t)
		}
	}
	tables["name"], err = info.Encode(1)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if _, err := header.Write(&buf, h.ScalerType, tables); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
