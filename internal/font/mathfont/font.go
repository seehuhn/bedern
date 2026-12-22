// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

// Package mathfont builds Bedern Math, the mathematics font of the family:
// the glyphs of the regular which mathematics takes as they are (roman.go),
// the signs derived from them (derived.go), the constants of the MATH table
// computed from the parameters of the regular (constants.go), the per-glyph
// data of the table, the script math of the GSUB table, and the character maps
// of format 12 and 4.
package mathfont

import (
	"fmt"
	"math"
	"sync"
	"time"

	"golang.org/x/text/language"

	"seehuhn.de/go/geom/matrix"
	"seehuhn.de/go/postscript/funit"
	"seehuhn.de/go/postscript/type1"

	"seehuhn.de/go/sfnt"
	"seehuhn.de/go/sfnt/cff"
	"seehuhn.de/go/sfnt/cmap"
	"seehuhn.de/go/sfnt/glyph"
	"seehuhn.de/go/sfnt/head"
	"seehuhn.de/go/sfnt/opentype/coverage"
	"seehuhn.de/go/sfnt/opentype/gtab"
	"seehuhn.de/go/sfnt/opentype/mathtable"
	"seehuhn.de/go/sfnt/os2"

	"seehuhn.de/go/bedern/internal/build"
	bedern "seehuhn.de/go/bedern/internal/font"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// File is the name of the font file, BoldFile that of the bold, and
// RangesFile the name of the file of the ranges of the code points of the
// font for unicode-math.
const (
	File       = "BedernMath-Regular.otf"
	BoldFile   = "BedernMath-Bold.otf"
	RangesFile = "bedern-math-ranges.tex"
)

// The names of the font and of the bold.
const (
	Family         = "Bedern Math"
	PostScript     = "BedernMath-Regular"
	BoldPostScript = "BedernMath-Bold"
)

// Style returns the style of the font.
func Style() design.Style {
	return design.Style{Family: Family, Subfamily: "Regular", PostScript: PostScript, Weight: 400}
}

// BoldStyle returns the style of the bold.
func BoldStyle() design.Style {
	return design.Style{Family: Family, Subfamily: "Bold", PostScript: BoldPostScript, Weight: 700, Bold: true}
}

// Glyphs returns the glyphs of the maths font, in the order of the font:
// .notdef, the space, the roman glyphs, the derived signs and the sizes and
// parts of the delimiters (delims.go).  The accents
// are moved to start their ink at the origin, with an advance equal to
// their ink.
func Glyphs(p design.Params) ([]Glyph, error) {
	// The groups of glyphs are built side by side and joined in the order of
	// the font.  The larger sizes of the delimiters change the glyphs of the
	// first groups and are made when these are done.  An error or a panic is
	// reported for the first group, in this order, which has one.
	r := newRoman(p)
	// The italic set is made once, by the first group which needs it.
	set := func() italicSet { return italicSetOf(p) }
	var (
		gs     [16][]Glyph
		errs   [16]error
		dparts map[string][]Part
		hc     map[string]construction
	)
	first := []func(){
		func() { gs[0] = romanGlyphs(r) },
		func() { gs[1] = derived(r) },
		func() { gs[2] = greekCaps(r) },
		func() { gs[3], errs[3] = italicGlyphs(set()) },
		func() { gs[4], errs[4] = greekItalicGlyphs(set()) },
		func() { gs[5], errs[5] = greekLower(set()) },
		func() { gs[6], errs[6] = greekUpright(p) },
	}
	var firstPanics []any
	rest := []func(){
		func() {
			firstPanics = sideBySide(first...)
			for i := range first {
				if firstPanics[i] != nil || errs[i] != nil {
					return
				}
			}
			var out []Glyph
			for i := range first {
				out = append(out, gs[i]...)
			}
			gs[7], errs[7] = sizeDelimiters(out, p)
			gs[0] = out // sizeDelimiters has given these their sizes
			for i := 1; i < len(first); i++ {
				gs[i] = nil
			}
		},
		func() { gs[8], errs[8] = operatorGlyphs(p) },
		func() { gs[9], errs[9] = bigSetGlyphs(p) },
		func() { gs[10] = dsGlyphs(p) },
		func() { gs[11] = []Glyph{partialItalic(set())} },
		func() { gs[12], errs[12] = scriptGlyphs(set()) },
		func() { gs[13], errs[13] = tierTwoGlyphs(p) },
		func() { gs[14], dparts, errs[14] = extraGlyphs(p, set()) },
		func() { gs[15], hc, errs[15] = horizontalGlyphs(p) },
	}
	restPanics := sideBySide(rest...)
	for i := range first {
		if firstPanics != nil && firstPanics[i] != nil {
			panic(firstPanics[i])
		}
		if errs[i] != nil {
			return nil, errs[i]
		}
	}
	if restPanics[0] != nil {
		panic(restPanics[0])
	}
	for i := 7; i <= 15; i++ {
		if j := i - 7; j > 0 && restPanics[j] != nil {
			panic(restPanics[j])
		}
		if errs[i] != nil {
			return nil, errs[i]
		}
	}
	var out []Glyph
	for i := 0; i <= 14; i++ {
		out = append(out, gs[i]...)
	}
	for i := range out {
		if ps, ok := dparts[out[i].Name]; ok {
			out[i].Parts = ps
		}
	}
	out = append(out, gs[15]...)
	for i := range out {
		if c, ok := hc[out[i].Name]; ok {
			out[i].Variants, out[i].Parts, out[i].Horizontal = c.Variants, c.Parts, true
		}
	}
	return out, nil
}

type nameRune struct {
	name string
	r    rune
}

// glyphTable returns the names and code points of the glyphs of the regular,
// read from its set once.
var glyphTable = sync.OnceValue(func() []nameRune {
	var out []nameRune
	for _, g := range glyphs.Set(design.Regular()) {
		out = append(out, nameRune{g.Name, g.Rune})
	}
	return out
})

// isEmptySegment says whether the segment, which starts at the point at, has
// no length: a line which ends where it starts, or a curve of which all four
// points agree.
func isEmptySegment(s outline.Segment, at outline.Point) bool {
	return s.P3 == at && (!s.IsCurve || s.P1 == at && s.P2 == at)
}

// Font assembles the maths font of the given style (Style or BoldStyle)
// from the glyphs.  The time is used for the creation and modification
// dates.
func Font(p design.Params, style design.Style, gs []Glyph, now time.Time) (*sfnt.Font, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := style.Validate(); err != nil {
		return nil, err
	}
	full := style.Family
	if style.Bold {
		full += " " + style.Subfamily
	}
	if len(gs) == 0 || gs[0].Name != ".notdef" {
		return nil, fmt.Errorf("mathfont: the first glyph must be .notdef")
	}
	outlines := &cff.Outlines{}
	cm := cmap.Format12{}
	cm4 := cmap.Format4{}
	id := map[string]glyph.ID{}
	gs, marks := withMarks(gs)
	info := &mathtable.Info{
		Constants:           Constants(p),
		ItalicsCorrection:   map[glyph.ID]mathtable.Value{},
		TopAccent:           map[glyph.ID]mathtable.Value{},
		Kerns:               map[glyph.ID]*mathtable.KernInfo{},
		Vertical:            map[glyph.ID]*mathtable.Construction{},
		Horizontal:          map[glyph.ID]*mathtable.Construction{},
		MinConnectorOverlap: funit.Uint16(math.Round(MinConnectorOverlap(p))),
	}
	for i, g := range gs {
		gid := glyph.ID(i)
		if _, dup := id[g.Name]; dup {
			return nil, fmt.Errorf("mathfont: two glyphs %s", g.Name)
		}
		id[g.Name] = gid
		path := g.Path.Round()
		cg := cff.NewGlyph(g.Name, g.Advance)
		for _, c := range path {
			cg.MoveTo(c.Start.X, c.Start.Y)
			at := c.Start
			for _, s := range c.Segs {
				if isEmptySegment(s, at) {
					continue
				}
				at = s.P3
				if s.IsCurve {
					cg.CurveTo(s.P1.X, s.P1.Y, s.P2.X, s.P2.Y, s.P3.X, s.P3.Y)
				} else {
					cg.LineTo(s.P3.X, s.P3.Y)
				}
			}
		}
		outlines.Glyphs = append(outlines.Glyphs, cg)
		if g.Rune != 0 {
			if _, dup := cm[uint32(g.Rune)]; dup {
				return nil, fmt.Errorf("mathfont: two glyphs for %U", g.Rune)
			}
			cm[uint32(g.Rune)] = gid
			if g.Rune <= 0xFFFF {
				cm4[uint16(g.Rune)] = gid
			}
		}
		switch {
		case g.Attached:
			info.TopAccent[gid] = mathtable.Value{V: funit.Int16(math.Round(g.Attach))}
		case len(path) > 0:
			info.TopAccent[gid] = mathtable.Value{V: funit.Int16(math.Round(topAccent(path)))}
		}
		if g.Italic != 0 {
			info.ItalicsCorrection[gid] = mathtable.Value{V: funit.Int16(math.Round(g.Italic))}
		}
		if g.Kern != nil {
			info.Kerns[gid] = g.Kern
		}
	}
	info.ExtendedShapes = coverage.Set{}
	for _, g := range gs {
		if len(g.Variants) == 0 && len(g.Parts) == 0 {
			continue
		}
		c := &mathtable.Construction{}
		names := append([]string{g.Name}, g.Variants...)
		if _, ok := marks[g.Name]; ok {
			// A mark starts with the wide glyph it stands for.
			names = g.Variants
		}
		for _, n := range names {
			v, ok := id[n]
			if !ok {
				return nil, fmt.Errorf("mathfont: no glyph %s", n)
			}
			x0, y0, x1, y1 := gs[v].Path.Round().BBox()
			extent := y1 - y0
			if g.Horizontal {
				extent = x1 - x0
			}
			c.Variants = append(c.Variants, mathtable.Variant{Glyph: v, Advance: funit.Uint16(math.Round(extent))})
			info.ExtendedShapes[v] = true
		}
		if len(g.Parts) > 0 {
			a := &mathtable.Assembly{}
			for _, pt := range g.Parts {
				v, ok := id[pt.Name]
				if !ok {
					return nil, fmt.Errorf("mathfont: no glyph %s", pt.Name)
				}
				a.Parts = append(a.Parts, mathtable.Part{
					Glyph:          v,
					StartConnector: funit.Uint16(math.Round(pt.StartConn)),
					EndConnector:   funit.Uint16(math.Round(pt.EndConn)),
					FullAdvance:    funit.Uint16(math.Round(pt.FullAdvance)),
					Extender:       pt.Extender,
				})
				info.ExtendedShapes[v] = true
			}
			c.Assembly = a
		}
		if g.Horizontal {
			info.Horizontal[id[g.Name]] = c
		} else {
			info.Vertical[id[g.Name]] = c
		}
	}
	outlines.Private = []*type1.PrivateDict{build.PrivateDict(p)}
	outlines.FDSelect = func(glyph.ID) int { return 0 }

	scale := 1 / p.UnitsPerEm
	font := &sfnt.Font{
		FontName:   style.PostScript,
		FamilyName: style.Family,
		Subfamily:  style.Subfamily,
		FullName:   full,
		Weight:     os2.Weight(style.Weight),
		Width:      os2.WidthNormal,
		IsRegular:  !style.Bold,
		IsBold:     style.Bold,
		IsSerif:    true,

		Version:          head.Version(0x42),
		CreationTime:     now,
		ModificationTime: now,

		Copyright:  bedern.Copyright,
		License:    bedern.License,
		LicenseURL: bedern.LicenseURL,
		PermUse:    os2.PermInstall,

		UnitsPerEm: uint16(p.UnitsPerEm),
		FontMatrix: matrix.Matrix{scale, 0, 0, scale, 0, 0},

		UnderlinePosition:  -120,
		UnderlineThickness: funit.Float64(build.UnderlineThickness(p, style.Bold)),

		Ascent:      funit.Int16(p.TypoAscender),
		Descent:     funit.Int16(p.TypoDescender),
		LineGap:     funit.Int16(p.LineGap),
		HheaAscent:  funit.Int16(p.TypoAscender),
		HheaDescent: funit.Int16(p.TypoDescender),
		HheaLineGap: funit.Int16(p.LineGap),

		CapHeight: funit.Int16(p.CapHeight),
		XHeight:   funit.Int16(p.XHeight),

		Outlines: outlines,
		Math:     info,
	}
	// The character map is written by hand: Font.InstallCMap writes a
	// format 12 subtable without the format 4 subtable of the Basic
	// Multilingual Plane, and under (0, 3) and (3, 1) when its code points
	// lie in that plane.  The format 12 subtable stands under (0, 4) and
	// (3, 10), the format 4 subtable under (0, 3) and (3, 1).
	sub12, err := cm.Encode(0)
	if err != nil {
		return nil, err
	}
	sub4, err := cm4.Encode(0)
	if err != nil {
		return nil, err
	}
	font.CMapTable = cmap.Table{
		{PlatformID: 0, EncodingID: 4}:  sub12,
		{PlatformID: 3, EncodingID: 10}: sub12,
		{PlatformID: 0, EncodingID: 3}:  sub4,
		{PlatformID: 3, EncodingID: 1}:  sub4,
	}
	font.CodePageRange.Set(os2.CP1252)
	font.UnicodeRange.Set(os2.URBasicLatin)
	font.UnicodeRange.Set(os2.URLatin1Sup)
	font.UnicodeRange.Set(os2.URCombiningDiacriticalMarks)
	font.UnicodeRange.Set(os2.URGeneralPunctuation)
	// The library names the bits up to 33; 38 is Mathematical Operators and
	// 39 Miscellaneous Technical.
	font.UnicodeRange.Set(os2.UnicodeRangeBit(38))
	font.UnicodeRange.Set(os2.UnicodeRangeBit(39))
	font.Gsub = gsubInfo(id)
	font.Gdef = markClasses(gs, marks)
	return font, nil
}

// MinConnectorOverlap returns the least overlap of two parts of an assembly,
// the value of the MATH table: half the rule.
func MinConnectorOverlap(p design.Params) float64 { return p.Punct.MathThick / 2 }

// topAccent returns the attachment of a top accent: the middle of the ink.
func topAccent(path outline.Path) float64 {
	x0, _, x1, _ := path.BBox()
	return (x0 + x1) / 2
}

// gsubInfo returns the GSUB table: the script math and the script DFLT, each
// with its default language system and the feature ccmp, whose one lookup
// replaces the space by itself.  The table changes no glyph.  fontspec sees
// a script of a font only through a feature with a lookup, and unicode-math
// refuses a first maths font without the script math.  The library writes the
// script math from the tag und-Zmth.
func gsubInfo(id map[string]glyph.ID) *gtab.Info {
	feat := &gtab.Features{Optional: []gtab.FeatureIndex{0}}
	return &gtab.Info{
		ScriptList: gtab.ScriptListInfo{
			language.MustParse("und-Zmth"): feat,
			language.MustParse("und-Zzzz"): feat,
		},
		FeatureList: []*gtab.Feature{{Tag: "ccmp", Lookups: []gtab.LookupIndex{0}}},
		LookupList: []*gtab.LookupTable{{
			Meta:      &gtab.LookupMetaInfo{LookupType: 1},
			Subtables: []gtab.Subtable{&gtab.Gsub1_1{Cov: coverage.Set{id["space"]: true}}},
		}},
	}
}
