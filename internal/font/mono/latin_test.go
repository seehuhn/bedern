// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// TestComposedKeepTheBase checks that every composed letter which is not
// joined consists of its base as the monospace draws it, unchanged and in the
// same place, and its marks, which keep MinSide from the edges of the cell.
func TestComposedKeepTheBase(t *testing.T) {
	gs := trial(t)
	byName := map[string]Glyph{}
	for _, g := range gs {
		byName[g.Name] = g
	}
	r := Default()
	n := 0
	for _, g := range gs {
		if g.Base == "" || g.Marks == nil {
			continue
		}
		n++
		base, ok := byName[g.Base]
		if !ok {
			t.Errorf("%s: no base %s in the monospace", g.Name, g.Base)
			continue
		}
		if len(g.Path) != len(base.Path)+len(g.Marks) {
			t.Errorf("%s: %d contours, want %d of the base and %d of the marks", g.Name, len(g.Path), len(base.Path), len(g.Marks))
			continue
		}
		for i, c := range base.Path {
			if !sameContour(c, g.Path[i]) {
				t.Errorf("%s: contour %d differs from that of %s", g.Name, i, g.Base)
			}
		}
		x0, _, x1, _ := g.Marks.BBox()
		if x0 < r.MinSide-1 || r.Advance-x1 < r.MinSide-1 {
			t.Errorf("%s: the marks reach from %.0f to %.0f in a cell of %.0f", g.Name, x0, x1, r.Advance)
		}
	}
	if n < 100 {
		t.Errorf("only %d composed letters", n)
	}
}

func sameContour(a, b outline.Contour) bool {
	if a.Start != b.Start || len(a.Segs) != len(b.Segs) {
		return false
	}
	for i := range a.Segs {
		if a.Segs[i] != b.Segs[i] {
			return false
		}
	}
	return true
}

// latin1Missing names the characters of Latin-1 which the monospace does not
// have.
const latin1Missing = ""

// TestLatin1 checks that the monospace has every character of Latin-1 except
// those of latin1Missing, and that it has no ligatures.
func TestLatin1(t *testing.T) {
	gs := trial(t)
	have := map[rune]bool{}
	for _, g := range gs {
		have[g.Rune] = true
		if len(g.Parts) > 0 {
			t.Errorf("%s is a ligature", g.Name)
		}
	}
	for c := rune(0xA0); c <= 0xFF; c++ {
		missing := strings.ContainsRune(latin1Missing, c)
		if have[c] == missing {
			t.Errorf("U+%04X %c: in the monospace %v, listed as missing %v", c, c, have[c], missing)
		}
	}
}

// TestCoverageRuleCharacters checks that the monospace has the characters which
// the coverage rules of the monospace name beyond Latin-1: the capital
// schwa, the dashes, the per mille signs and the triple prime, and the
// fractions; and that the compound word mark has no width.
func TestCoverageRuleCharacters(t *testing.T) {
	gs := trial(t)
	have := map[rune]Glyph{}
	for _, g := range gs {
		have[g.Rune] = g
	}
	for _, c := range "Ə—―‰‱‴" {
		if _, ok := have[c]; !ok {
			t.Errorf("U+%04X %c: not in the monospace", c, c)
		}
	}
	if g, ok := have['\u200C']; !ok || g.Advance != 0 {
		t.Errorf("the compound word mark is %v with advance %v, want it present without width", ok, g.Advance)
	}
}
