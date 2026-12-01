// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"cmp"
	"fmt"
	"slices"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
	"seehuhn.de/go/bedern/internal/font/italic/upper"
)

// The italic Greek capitals of the maths italic at U+1D6E2 to U+1D6FA.  The
// eleven which differ from the Latin capitals are the upright Greek capitals
// (greekcaps.go) drawn with the parameters by which the italic draws its
// capitals upright (upper.Params.Roman) and made italic by the steps of the
// italic capitals (upper.Italicised).  The thirteen which are Latin capitals
// upright are the capitals of the maths italic, and the theta symbol is the
// italic Θ.
//
// Each of the eleven follows the Latin capital whose parts it is made from
// (the field like of greekCapitals): its side spaces are those of its italic
// form changed by what the maths italic changes in the italic form of that
// capital (the fit of the italic and capLeft), and the italics correction,
// the top accent attachment and the math kerns are those of the maths italic
// for that capital.

// sigmaThick is the factor by which the thick diagonal of Σ is given to the
// roman code over the thick diagonal of A in the parameters of the italic.
// The narrowing and the shear keep the vertical thickness of a stroke and
// lighten the flatter diagonal of Σ less than that of A; with the factor it
// has the weight of the thick diagonal of A at right angles.
const sigmaThick = 0.94

// greekItalicRune returns the code point of the italic form of an upright
// Greek capital.
func greekItalicRune(r rune) rune { return 0x1D6E2 + r - 0x391 }

// greekItalicRounds returns the inner edges of the rounds of an upright Greek
// capital which turn to the stress of the italic: the counter of O in Θ,
// without the bar inside it, the inner edge of the oval of Φ and the inner
// edge of the round of Ω above its widest place.
func greekItalicRounds(name string, path outline.Path, p design.Params) []upper.Round {
	c := p.Caps
	cap := p.CapHeight
	x0, _, x1, _ := path.BBox()
	cx := (x0 + x1) / 2
	switch name {
	case "uni0398":
		return []upper.Round{{C: pt(cx, cap/2), A: (x1-x0)/2 - c.Round, B: cap/2 + p.OvershootUpper - c.RoundThin,
			From: 0, To: 360, Depth: 0.15}}
	case "uni03A6":
		y1 := phiTop * cap
		return []upper.Round{{C: pt(cx, cap/2), A: (x1-x0)/2 - phiSide*c.Stem, B: y1 - cap/2 - c.RoundThin,
			From: 0, To: 360}}
	case "uni03A9":
		mid := 0.6 * cap
		return []upper.Round{{C: pt(cx, mid), A: omegaRound*(x1-x0)/2 - c.Round, B: cap + p.OvershootUpper - c.RoundThin - mid,
			From: 0, To: 360}}
	}
	return nil
}

// greekItalicFormsBy holds the italic Greek capitals of each set of the
// italic, made once.
var greekItalicFormsBy = [2]func() ([]italicForm, error){
	sync.OnceValues(func() ([]italicForm, error) { return buildGreekItalicForms(italicSets[0]()) }),
	sync.OnceValues(func() ([]italicForm, error) { return buildGreekItalicForms(italicSets[1]()) }),
}

// greekItalicForms returns the italic Greek capitals of the regular in the
// order of their code points.
func greekItalicForms() ([]italicForm, error) { return greekItalicFormsBy[0]() }

// buildGreekItalicForms builds the italic Greek capitals of the set s in
// the order of their code points.
func buildGreekItalicForms(set italicSet) ([]italicForm, error) {
	latin, err := italicFormsOf(set)
	if err != nil {
		return nil, err
	}
	latinOf := map[string]italicForm{}
	for _, f := range latin[:26] {
		latinOf[f.From] = f
	}
	up := set.asm.Caps
	rp := up.Roman()
	r := newRoman(rp)
	sp := rp
	sp.CapDiag.Thick *= sigmaThick
	rs := newRoman(sp)
	// shift returns what the maths italic adds to the side spaces of the
	// italic form of a Latin capital.
	var mu sync.Mutex
	shifts := map[string]assembly.Sides{}
	shift := func(like string) (assembly.Sides, error) {
		mu.Lock()
		defer mu.Unlock()
		if s, ok := shifts[like]; ok {
			return s, nil
		}
		u, err := upper.Build(up, like)
		if err != nil {
			return assembly.Sides{}, err
		}
		drawn, _ := assembly.SidesOf(glyphs.Glyph{Name: like, Rune: rune(like[0]), Advance: u.Advance, Path: u.Path})
		fit, ok := set.asm.Fits[like]
		if !ok {
			return assembly.Sides{}, fmt.Errorf("mathfont: the italic has no side spaces for %s", like)
		}
		s := assembly.Sides{Left: fit.Left + capLeft[like] - drawn.Left, Right: fit.Right - drawn.Right}
		shifts[like] = s
		return s, nil
	}

	out := make([]italicForm, len(greekCapitals))
	errs := make([]error, len(out))
	var wg sync.WaitGroup
	for i, d := range greekCapitals {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ir := greekItalicRune(d.r)
			f := italicForm{From: d.like}
			if i >= 11 {
				f = latinOf[d.like]
				f.Name, f.Rune = glyphName(ir), ir
				out[i] = f
				return
			}
			f.Name, f.Rune, f.Class = glyphName(ir), ir, Ord
			dr := r
			if d.name == "uni03A3" {
				dr = rs
			}
			path, adv := d.draw(dr)
			u := upper.Italicised(up, path, adv, greekItalicRounds(d.name, path, rp))
			s, err := shift(d.like)
			if err != nil {
				errs[i] = err
				return
			}
			g := glyphs.Glyph{Name: d.like, Rune: rune(d.like[0]), Advance: u.Advance, Path: u.Path}
			now, _ := assembly.SidesOf(g)
			g = assembly.Fitted(g, assembly.Sides{Left: now.Left + s.Left, Right: now.Right + s.Right})
			f.Path, f.Advance = clearOfBrackets(withinOverhang(g.Path, g.Advance))
			finish(&f)
			out[i] = f
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	// The theta symbol is Θ.
	theta := out[2]
	theta.Name, theta.Rune = glyphName(0x1D6F3), 0x1D6F3
	out = append(out, theta)
	slices.SortFunc(out, func(a, b italicForm) int { return cmp.Compare(a.Rune, b.Rune) })
	return out, nil
}

// greekItalicGlyphs returns the glyphs of the italic Greek capitals of the
// set s in the order of their code points.
func greekItalicGlyphs(s italicSet) ([]Glyph, error) {
	fs, err := greekItalicFormsBy[s.index()]()
	if err != nil {
		return nil, err
	}
	out := make([]Glyph, len(fs))
	for i, f := range fs {
		out[i] = f.Glyph
	}
	return out, nil
}

// intendedItalicCapFinding returns the reason if a finding of the italic
// profile of the smoothness check on an italic Greek capital belongs to its
// form or to the method of the italic capitals, and "" otherwise.  upright
// is the name of the upright capital and like the findings on the maths
// italic form of the Latin capital it is made from.
func intendedItalicCapFinding(upright string, like []fair.Finding, p design.Params, f fair.Finding) string {
	if r := intendedCapFinding(upright, p, f); r != "" {
		return r
	}
	for _, l := range like {
		if fair.Same(l.Kind, l.X, l.Y, l.Dir, f) {
			return "the italic Latin capital has it at the same place, on the part which the Greek capital takes from it"
		}
	}
	if f.Kind == extremeFinding && f.Size <= 0.7 && (f.Y < beakZone || f.Y > p.CapHeight-beakZone) {
		return "the curve between a bar and the straight inner edge of its serif, which the shear turns past the vertical, runs less than 0.7 beyond its nodes, as under the arms of the italic E and F"
	}
	return ""
}

// extremeFinding is the kind of the findings of the italic profile on
// extremes without a node.
const extremeFinding fair.Kind = "extreme"

// beakZone is the height above the baseline and below the cap height within
// which the serifs of the bars lie.
const beakZone = 100
