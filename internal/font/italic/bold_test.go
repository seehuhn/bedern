// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "testing"

// boldLetters are the letters of the bold italic which are drawn.
const boldLetters = "abcdefghijklmnopqrstuvwxyz"

// TestBoldLettersAreSmooth asks the letters a to z of the bold italic for a
// clean build: no warning of the stroke tool and no finding of the italic
// profile of the smoothness check which is not marked as intended.
func TestBoldLettersAreSmooth(t *testing.T) {
	p := Bold(BoldDefault())
	for _, r := range boldLetters {
		name := string(r)
		g, err := Build(p, name)
		if err != nil {
			t.Error(err)
			continue
		}
		for _, w := range g.Warnings {
			t.Errorf("%s: warning: %s", name, w)
		}
		for _, f := range g.Findings {
			t.Errorf("%s: %s at %.0f,%.0f (dir %.1f): %s", name, f.Kind, f.X, f.Y, f.Dir, f.Detail)
		}
	}
}

// TestBoldStemsOnTheLattice asks of the stems of the bold italic what
// TestStemsOnTheLattice asks of those of the italic.
func TestBoldStemsOnTheLattice(t *testing.T) {
	p := Bold(BoldDefault())
	for _, r := range boldLetters {
		g, err := Build(p, string(r))
		if err != nil {
			t.Error(err)
			continue
		}
		checkLattice(t, p, string(r), g.Path)
	}
}

// TestLeftStemsStandFree asks that nothing shows left of the straight part
// of the left stem of b, h, k, l, n, m, r, p and i, in the italic and in the
// bold italic: between the foot (or the turn at the foot) and the entry the
// leftmost ink lies on one line of the slant.  A stroke which ends inside
// the stem must not come out on its far side.
func TestLeftStemsStandFree(t *testing.T) {
	for _, set := range []struct {
		name string
		p    Params
	}{{"italic", Default()}, {"bold italic", Bold(BoldDefault())}} {
		p := set.p
		xTop := p.XHeight + p.TopLift - p.EntryJoin
		aTop := xTop + p.AscenderEntryRise
		for _, c := range []struct {
			name   string
			y0, y1 float64
		}{
			{"b", p.XHeight - p.Shoulder, aTop}, {"h", 0, aTop}, {"k", 0, aTop}, {"l", p.ExitTurn, aTop},
			{"n", 0, xTop}, {"m", 0, xTop}, {"r", 0, xTop}, {"p", 0, xTop}, {"i", p.ExitTurn, xTop},
		} {
			g, err := Build(p, c.name)
			if err != nil {
				t.Errorf("%s: %v", set.name, err)
				continue
			}
			edge := func(y float64) float64 { return runs(g.Path, y)[0][0] - y*p.slant() }
			if c.name == "i" && p.ILean != 0 {
				// The stem of the leaning i is not on the slant: its
				// left edge moves to the right, measured from the
				// slant, all the way up.
				for y := c.y0 + 2; y <= c.y1-4; y += 2 {
					if edge(y+2) <= edge(y) {
						t.Errorf("%s i: at the height %.0f the stem does not lean more than the slant", set.name, y)
						break
					}
				}
				continue
			}
			mid := (c.y0 + c.y1) / 2
			ref := edge(mid)
			// The stem of h is straight and leans further than the slant
			// where HLean is set: its line is the one through its ends.
			var lean float64
			if c.name == "h" && p.HLean != 0 {
				lean = (edge(c.y1-2) - edge(c.y0+2)) / (c.y1 - c.y0 - 4)
				if lean <= 0 {
					t.Errorf("%s h: the stem leans by %.3f, want more than the slant", set.name, lean)
				}
			}
			for y := c.y0 + 2; y <= c.y1-2; y += 2 {
				if d := edge(y) - ref - lean*(y-mid); d < -0.6 || d > 0.6 {
					t.Errorf("%s %s: at the height %.0f the leftmost ink lies %.1f off the line of the stem (negative: left of it)", set.name, c.name, y, d)
					break
				}
			}
		}
	}
}

// TestBoldBranch asks of the arches of n, m and h and of the top of the bowl
// of b in the bold italic what TestNBranch and TestBBranch ask in the italic.
func TestBoldBranch(t *testing.T) {
	p := Bold(BoldDefault())
	n1 := p.SideStemLeft + p.Stem/2
	for _, cs := range []struct {
		name string
		c    float64
	}{{"n", n1}, {"m", n1}, {"m", n1 + p.Stem + p.MCounter}, {"h", n1 - p.HLeftLess}, {"b", n1 - p.BLeftLess}} {
		g, err := Build(p, cs.name)
		if err != nil {
			t.Error(err)
			continue
		}
		checkBranch(t, p, g, cs.c)
	}
}

// TestBoldPhiHasNoNotch asks the φ of the bold italic for a build without
// warning of the stroke tool: the arm turns into the left side of the bowl no
// tighter than the heavier pen is thick, or the inner edge has a notch there.
func TestBoldPhiHasNoNotch(t *testing.T) {
	gs, err := GreekGlyphs(Bold(BoldDefault()))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gs {
		if g.Name != "phiLoop" {
			continue
		}
		for _, w := range g.Warnings {
			t.Errorf("phiLoop: warning: %s", w)
		}
	}
}
