// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"
	"sort"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// TestScriptLetters asks both weights for every script capital and every
// letter drawn with their pen, each with ink from the baseline or below up
// to the height of its kind, within the overhangs of the italic.
func TestScriptLetters(t *testing.T) {
	for i, name := range []string{"regular", "bold"} {
		fs, err := scriptFormsBy[i]()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		byRune := map[rune]scriptForm{}
		for _, f := range fs {
			byRune[f.Rune] = f
		}
		for _, l := range append(scriptLetters, scriptSpecials...) {
			f, ok := byRune[l.r]
			if !ok || len(f.Path) == 0 {
				t.Errorf("%s: no glyph with ink for %U", name, l.r)
				continue
			}
			x0, y0, x1, y1 := f.Path.BBox()
			if y0 > 1 || y1 < 400 {
				t.Errorf("%s %s: the ink reaches from %.0f to %.0f", name, f.Name, y0, y1)
			}
			if -x0 > maxOverhangLeft+0.5 || x1-f.Advance > maxOverhangRight+0.5 {
				t.Errorf("%s %s reaches %.0f before the origin and %.0f beyond the advance, want at most %d and %d",
					name, f.Name, -x0, x1-f.Advance, maxOverhangLeft, maxOverhangRight)
			}
		}
	}
}

// TestScriptItalicCorrections asks every script capital whose ink reaches
// beyond its advance in the upper half for an italic correction which
// takes a superscript past that ink.
func TestScriptItalicCorrections(t *testing.T) {
	fs, err := scriptFormsBy[0]()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		_, _, _, top := f.Path.BBox()
		_, hi := inkSpan(f.Path, top/2, top)
		if over := hi - f.Advance; over > 0 && f.Italic < over {
			t.Errorf("%s: the ink reaches %.0f beyond the advance, the italic correction is %.0f", f.Name, over, f.Italic)
		}
	}
}

// scriptPairWhite is the least white between the ink of two script capitals
// set side by side.
const scriptPairWhite = 40

// TestScriptPairWhite sets every pair of script capitals of both weights
// side by side and asks for at least scriptPairWhite between their ink.
func TestScriptPairWhite(t *testing.T) {
	for i, name := range []string{"regular", "bold"} {
		fs, err := scriptFormsBy[i]()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		gaps := scriptPairGaps(fs)
		for _, g := range gaps {
			if g.white < scriptPairWhite {
				t.Errorf("%s: %c%c are %.0f apart, want at least %d", name, g.a, g.b, g.white, scriptPairWhite)
			}
		}
	}
}

// A scriptGap is the white between the ink of two letters set side by side.
type scriptGap struct {
	a, b  rune
	white float64
}

// scriptPairGaps returns the white between every pair of the script
// capitals among fs, the narrowest first, up to a limit.
func scriptPairGaps(fs []scriptForm) []scriptGap {
	caps := map[rune]bool{}
	for _, l := range scriptLetters {
		caps[l.r] = true
	}
	type letter struct {
		r   rune
		pts []outline.Point
		adv float64
	}
	var ls []letter
	for _, f := range fs {
		if caps[f.Rune] {
			ls = append(ls, letter{f.Rune, densePoints(f.Path, 6), f.Advance})
		}
	}
	// only the right part of the first letter and the left part of the
	// second can come within pairReach of each other
	const pairReach = 250
	right := make([][]outline.Point, len(ls))
	left := make([][]outline.Point, len(ls))
	for i, l := range ls {
		for _, p := range l.pts {
			if p.X > l.adv-pairReach {
				right[i] = append(right[i], p)
			}
			if p.X < pairReach {
				left[i] = append(left[i], p)
			}
		}
	}
	var out []scriptGap
	for i, a := range ls {
		for j, b := range ls {
			d := float64(pairReach)
			for _, p := range right[i] {
				for _, q := range left[j] {
					dx := q.X + a.adv - p.X
					if math.Abs(dx) >= d {
						continue
					}
					d = math.Min(d, math.Hypot(dx, q.Y-p.Y))
				}
			}
			out = append(out, scriptGap{a.r, b.r, d})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].white < out[j].white })
	return out
}

// densePoints returns points along the outline p at most step apart.
func densePoints(p outline.Path, step float64) []outline.Point {
	var out []outline.Point
	for _, ct := range p {
		pts := ct.Flatten()
		for i, a := range pts {
			b := pts[(i+1)%len(pts)]
			n := math.Ceil(math.Hypot(b.X-a.X, b.Y-a.Y) / step)
			for k := 0.0; k < n; k++ {
				out = append(out, outline.Point{X: a.X + k/n*(b.X-a.X), Y: a.Y + k/n*(b.Y-a.Y)})
			}
		}
	}
	return out
}

// scriptContours is the number of contours of each script capital and of
// each letter drawn with their pen, in both weights: one for the outline
// and one for each closed counter.
var scriptContours = map[rune]int{
	'𝒜': 2, 'ℬ': 3, '𝒞': 1, '𝒟': 2, 'ℰ': 1, 'ℱ': 1, '𝒢': 1, 'ℋ': 1, 'ℐ': 1,
	'𝒥': 1, '𝒦': 1, 'ℒ': 2, 'ℳ': 1, '𝒩': 1, '𝒪': 2, '𝒫': 2, '𝒬': 2, 'ℛ': 2,
	'𝒮': 1, '𝒯': 1, '𝒰': 1, '𝒱': 1, '𝒲': 1, '𝒳': 1, '𝒴': 1, '𝒵': 1,
	'ℜ': 1, 'ℑ': 1, 'ℵ': 1, '℘': 2, 'ϝ': 1,
}

// TestScriptContours counts the contours of every script capital and every
// letter drawn with their pen in both weights, so that a counter which
// opens or closes does not go unnoticed.
func TestScriptContours(t *testing.T) {
	for i, name := range []string{"regular", "bold"} {
		fs, err := scriptFormsBy[i]()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		seen := map[rune]bool{}
		for _, f := range fs {
			want, ok := scriptContours[f.Rune]
			if !ok {
				continue
			}
			seen[f.Rune] = true
			if len(f.Path) != want {
				t.Errorf("%s %c: %d contours, want %d", name, f.Rune, len(f.Path), want)
			}
		}
		for r := range scriptContours {
			if !seen[r] {
				t.Errorf("%s: no glyph for %c", name, r)
			}
		}
	}
}

// alefBoldGrowth is the most the advance of ℵ may grow from the regular to
// the bold: as much as that of the script capitals.
const alefBoldGrowth = 1.15

// TestAlefBoldAdvance asks the bold ℵ for the proportions of the regular,
// grown by no more than alefBoldGrowth.
func TestAlefBoldAdvance(t *testing.T) {
	adv := [2]float64{}
	for i := range adv {
		fs, err := scriptFormsBy[i]()
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range fs {
			if f.Rune == 0x2135 {
				adv[i] = f.Advance
			}
		}
		if adv[i] == 0 {
			t.Fatalf("weight %d has no ℵ", i)
		}
	}
	if adv[1] > alefBoldGrowth*adv[0] {
		t.Errorf("the advance of ℵ is %.0f in the bold and %.0f in the regular, want at most %.2f times", adv[1], adv[0], alefBoldGrowth)
	}
}
