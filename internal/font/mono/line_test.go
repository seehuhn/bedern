// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"seehuhn.de/go/bedern/internal/build"
	"seehuhn.de/go/membudget"
	"seehuhn.de/go/sfnt"
	"seehuhn.de/go/sfnt/header"
	"seehuhn.de/go/sfnt/opentype/gtab"
)

// TestOneLine checks that the font has one line: the ascender and the
// descender of the typographic and the Windows metrics are those of the box
// geometry, without a line gap, and the box and block glyphs fill it exactly.
func TestOneLine(t *testing.T) {
	for _, r := range []Rules{Default(), BoldDefault()} {
		b := Params(r)
		geom := newBoxGeom(b, r)
		if b.LineGap != 0 || b.TypoAscender != geom.nhi || b.TypoDescender != geom.nlo {
			t.Errorf("the line is %v to %v with the gap %v, the box geometry has %v to %v",
				b.TypoDescender, b.TypoAscender, b.LineGap, geom.nlo, geom.nhi)
		}
		if geom.nhi-geom.nlo != 1200 {
			t.Errorf("the line is %v tall", geom.nhi-geom.nlo)
		}
		for _, c := range []rune{0x2502, 0x2551, 0x2588, 0x2593, 0x2591} {
			_, y0, _, y1 := boxGlyph(c, b, r).Path.BBox()
			if y0 < geom.nlo || y1 > geom.nhi {
				t.Errorf("%U: ink from %v to %v leaves the line", c, y0, y1)
			}
		}
		for _, c := range []rune{0x2502, 0x2551, 0x2588} {
			_, y0, _, y1 := boxGlyph(c, b, r).Path.BBox()
			if y0 != geom.nlo || y1 != geom.nhi {
				t.Errorf("%U: ink from %v to %v, not the line", c, y0, y1)
			}
		}
	}
}

// TestInkInLine checks that no glyph of the font reaches outside the line.
func TestInkInLine(t *testing.T) {
	r := Default()
	geom := newBoxGeom(Params(r), r)
	for _, g := range trial(t) {
		if len(g.Path) == 0 {
			continue
		}
		if _, y0, _, y1 := g.Path.BBox(); y0 < geom.nlo || y1 > geom.nhi {
			t.Errorf("%s: ink from %v to %v leaves the line %v to %v", g.Name, y0, y1, geom.nlo, geom.nhi)
		}
	}
}

// TestLineTables checks the line of the font file: the typographic metrics,
// the hhea metrics and the Windows metrics are the line of the box geometry
// with no line gap, and the OS/2 table has the space for its break character
// and the length of the longest context of the layout rules.
func TestLineTables(t *testing.T) {
	gs := trial(t)
	r := Default()
	geom := newBoxGeom(Params(r), r)
	f, err := Font(r, gs, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := build.Write(&buf, f); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	g, err := sfnt.Read(bytes.NewReader(data), membudget.New(math.MaxInt64))
	if err != nil {
		t.Fatal(err)
	}
	lo, hi := int(geom.nlo), int(geom.nhi)
	if int(g.Ascent) != hi || int(g.Descent) != lo || g.LineGap != 0 ||
		int(g.HheaAscent) != hi || int(g.HheaDescent) != lo || g.HheaLineGap != 0 {
		t.Errorf("typo %d %d %d, hhea %d %d %d, want %d %d 0", g.Ascent, g.Descent, g.LineGap, g.HheaAscent, g.HheaDescent, g.HheaLineGap, hi, lo)
	}
	if int(g.WinAscent) != hi || int(g.WinDescent) != -lo {
		t.Errorf("win %d %d, want %d %d", g.WinAscent, g.WinDescent, hi, -lo)
	}
	h, err := header.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	os2, err := h.ReadTableBytes(bytes.NewReader(data), "OS/2")
	if err != nil || len(os2) < 96 {
		t.Fatalf("OS/2: %d bytes, %v", len(os2), err)
	}
	if got := binary.BigEndian.Uint16(os2[92:]); got != ' ' {
		t.Errorf("usBreakChar is %d, want 32", got)
	}
	if got, want := binary.BigEndian.Uint16(os2[94:]), longestContext(f.Gsub, f.Gpos); got != want || got == 0 {
		t.Errorf("usMaxContext is %d, the longest context is %d", got, want)
	}
}

// longestContext returns the length of the longest context of the rules of
// the layout tables, counted as the OpenType specification does: a pair is
// two glyphs, a ligature its components, a chained context its input and
// its lookahead.
func longestContext(infos ...*gtab.Info) uint16 {
	n := 1
	for _, info := range infos {
		for _, l := range info.LookupList {
			for _, st := range l.Subtables {
				switch t := st.(type) {
				case *gtab.Gpos2_1, *gtab.Gpos2_2:
					n = max(n, 2)
				case *gtab.Gsub4_1:
					for _, ligs := range t.Repl {
						for _, lig := range ligs {
							n = max(n, 1+len(lig.In))
						}
					}
				case *gtab.ChainedSeqContext3:
					n = max(n, len(t.Input)+len(t.Lookahead))
				}
			}
		}
	}
	return uint16(n)
}
