// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// slotRunes are the code points of the symbols in the slots of the maths
// encodings OML, OMS, OMX, msam and msbm which the font has (slotarrows.go,
// slotrelations.go, slotsymbols.go, bigsets.go).
var slotRunes = []rune{
	0x03F6, 0x2035, 0x2132, 0x2136, 0x2137, 0x2138, 0x2141, 0x2196, 0x219A, 0x219E,
	0x21A2, 0x21A3, 0x21AB, 0x21AC, 0x21AD, 0x21AE, 0x21B0, 0x21B1, 0x21B6, 0x21B7,
	0x21BA, 0x21BB, 0x21BC, 0x21BD, 0x21BE, 0x21BF, 0x21C1, 0x21C2, 0x21C3, 0x21C4,
	0x21C6, 0x21C7, 0x21C8, 0x21CA, 0x21CB, 0x21CC, 0x21CD, 0x21CE, 0x21D5, 0x21DA,
	0x21DB, 0x21DD, 0x2214, 0x2221, 0x2222, 0x223D, 0x2240, 0x2242, 0x2247, 0x224A,
	0x224E, 0x224F, 0x2251, 0x2252, 0x2253, 0x2256, 0x2266, 0x2267, 0x2268, 0x2269,
	0x226C, 0x2276, 0x2277, 0x227C, 0x227D, 0x227E, 0x227F, 0x2280, 0x2281, 0x228F,
	0x2290, 0x2291, 0x2292, 0x2298, 0x229A, 0x229B, 0x229E, 0x229F, 0x22A0, 0x22A1,
	0x22A3, 0x22A9, 0x22AA, 0x22AC, 0x22AD, 0x22AE, 0x22AF, 0x22B4, 0x22B5, 0x22B8,
	0x22BB, 0x22BC, 0x22C4, 0x22C7, 0x22C9, 0x22CA, 0x22CB, 0x22CC, 0x22CD, 0x22CE,
	0x22CF, 0x22D0, 0x22D1, 0x22D2, 0x22D3, 0x22D4, 0x22D6, 0x22D7, 0x22D8, 0x22D9,
	0x22DA, 0x22DB, 0x22DE, 0x22DF, 0x22E6, 0x22E7, 0x22E8, 0x22E9, 0x22EA, 0x22EB,
	0x22EC, 0x22ED, 0x231C, 0x231D, 0x231E, 0x231F, 0x2322, 0x2323, 0x24C7, 0x24C8,
	0x25B4, 0x25B5, 0x25B6, 0x25B7, 0x25BD, 0x25BE, 0x25BF, 0x25C0, 0x25C1, 0x25CA,
	0x25CB, 0x2605, 0x2660, 0x2661, 0x2662, 0x2663, 0x266D, 0x266E, 0x266F, 0x2713,
	0x2720, 0x27CB, 0x27CD, 0x29EB, 0x2A00, 0x2A3F, 0x2A5E, 0x2A85, 0x2A86, 0x2A87,
	0x2A88, 0x2A89, 0x2A8A, 0x2A8B, 0x2A8C, 0x2A95, 0x2A96, 0x2AB5, 0x2AB6, 0x2AB9,
	0x2ABA, 0x2AC5, 0x2AC6, 0x2ACB, 0x2ACC, 0xE501, 0xE502, 0xE504, 0xE505, 0xEB65,
}

// slotNames are the names of the glyphs of the slots which have no code
// point.
var slotNames = []string{"slash.v1", "backslash.v1", "uni2191.top", "uni2193.bot"}

// TestSlotSymbolsHaveGlyphs requires a glyph with ink for every code point
// of slotRunes and every name of slotNames: in the routine tier among the
// derived signs, which hold all but ⨀, and in the full tier in the whole
// font.
func TestSlotSymbolsHaveGlyphs(t *testing.T) {
	gs := derivedSigns(derivedSets(0)[0])
	if !testing.Short() {
		var err error
		if gs, err = regularGlyphs(); err != nil {
			t.Fatal(err)
		}
	}
	m := map[rune]Glyph{}
	byName := map[string]Glyph{}
	for _, g := range gs {
		m[g.Rune] = g
		byName[g.Name] = g
	}
	for _, r := range slotRunes {
		if testing.Short() && (r == 0x2A00) {
			continue
		}
		if g, ok := m[r]; !ok || len(g.Path) == 0 {
			t.Errorf("%U has no glyph", r)
		}
	}
	for _, n := range slotNames {
		if g, ok := byName[n]; !ok || len(g.Path) == 0 {
			t.Errorf("%s has no glyph", n)
		}
	}
}

// TestLoopArrowHasAnOpenLoop requires the loop of ↬ to stand on the shaft
// with a round counter, as wide as high within a quarter, at least 1.3 times
// as high as the head rises above the axis, and the stroke to come down out
// of the loop across the shaft to the depth of the head.
func TestLoopArrowHasAnOpenLoop(t *testing.T) {
	for _, s := range derivedSets(1) {
		p := s.Params
		var path outline.Path
		for _, d := range slotArrowDerivations {
			if d.r == 0x21AC {
				path, _ = d.draw(newRoman(p))
			}
		}
		axis := p.Punct.MathAxis
		half := p.Punct.MathThick / 2
		_, _, x1, y1 := path.BBox()
		headTop, headBottom := axis, axis
		for x := x1 - headLength; x < x1; x += 2 {
			for _, r := range runsV(path, x) {
				headTop, headBottom = math.Max(headTop, r[1]), math.Min(headBottom, r[0])
			}
		}
		below := runsH(path, axis-half-10)
		if len(below) < 2 {
			t.Errorf("%s: ↬ has %d strokes below the shaft, want the tail and the head", s.Name, len(below))
			continue
		}
		stem := (below[0][0] + below[0][1]) / 2
		if tail := runsV(path, stem); tail[0][0]-headBottom > 2 || tail[0][1] < axis+half {
			t.Errorf("%s: the tail of ↬ runs from %.0f to %.0f, want from %.0f across the shaft", s.Name, tail[0][0], tail[0][1], headBottom)
		}
		mid := runsH(path, (axis+y1)/2)
		if len(mid) < 2 || mid[1][0] > stem {
			t.Errorf("%s: no counter in the loop of ↬ at its middle", s.Name)
			continue
		}
		w := mid[1][0] - mid[0][1]
		up := runsV(path, (mid[1][0]+mid[0][1])/2)
		if len(up) != 2 {
			t.Errorf("%s: %d strokes through the counter of ↬, want 2", s.Name, len(up))
			continue
		}
		h := up[1][0] - up[0][1]
		if rise := headTop - axis; h < 1.3*rise {
			t.Errorf("%s: the counter of ↬ is %.0f high, want at least 1.3 times the rise of the head, %.0f", s.Name, h, rise)
		}
		if w < 0.75*h || w > 1.25*h {
			t.Errorf("%s: the counter of ↬ is %.0f wide and %.0f high, want it round", s.Name, w, h)
		}
	}
}

// TestLessDotIsClearOfTheArms checks that the dot of ⋖ and ⋗ is a contour of
// its own, centred on the axis, with at least lessDotWhite of the stroke of
// white to each arm, in both weights.
func TestLessDotIsClearOfTheArms(t *testing.T) {
	for name, p := range map[string]design.Params{"regular": design.Regular(), "bold": design.Bold()} {
		build := regularGlyphs
		if name == "bold" {
			if !boldInRoutine() {
				continue
			}
			build = boldFontGlyphs
		}
		gs, err := build()
		if err != nil {
			t.Fatal(err)
		}
		m := byRune(gs)
		for _, c := range []rune{0x22D6, 0x22D7} {
			path := m[c].Path
			if len(path) != 2 {
				t.Fatalf("%s %U: %d contours, want 2", name, c, len(path))
			}
			dot, arms := path[:1], path[1:]
			if ax0, _, ax1, _ := arms.BBox(); true {
				if dx0, _, dx1, _ := dot.BBox(); (dx1-dx0)/(ax1-ax0) > 0.5 {
					dot, arms = arms, dot
				}
			}
			_, dy0, _, dy1 := dot.BBox()
			if mid := (dy0 + dy1) / 2; math.Abs(mid-p.Punct.MathAxis) > 1.5 {
				t.Errorf("%s %U: dot at %.1f, axis at %.1f", name, c, mid, p.Punct.MathAxis)
			}
			d := math.Inf(1)
			for _, q := range densePoints(dot, 1) {
				for _, ct := range arms {
					pts := ct.Flatten()
					for i, a := range pts {
						d = math.Min(d, segDist(q.X, q.Y, a, pts[(i+1)%len(pts)]))
					}
				}
			}
			if want := lessDotWhite * p.Punct.MathThick; d < want-1.5 {
				t.Errorf("%s %U: white %.1f to the arms, want at least %.1f", name, c, d, want)
			}
		}
	}
}
