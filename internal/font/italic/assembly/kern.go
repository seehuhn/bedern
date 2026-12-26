// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package assembly

import (
	"slices"
	"strings"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/kern"
)

// ReadingFloor is the least distance between the outlines of two lowercase
// letters set with their kern, higher than the KernFloor of the capitals and
// the signs.  45 is 0.10 of the x-height.
const ReadingFloor = 45

// RBallKern is the kern of r before the letters without an entry: the ball of
// r hangs at 0.75 of the x-height, where only the entries of the following
// letter come near it (TestRBallClearsTheNext keeps 30 clear without a kern
// there).
const RBallKern = -30

// roundAfterR are the letters before which r takes RBallKern.
const roundAfterR = "acdegoqs"

// roundDiagonal reports whether the roman closes the pair a, b of v, w or
// y with a round letter by design.DiagonalRoundKern.  The v, w and y of the
// italic are rounded at their sides and take no kern there.
func roundDiagonal(a, b rune) bool {
	return strings.ContainsRune("vwy", a) && strings.ContainsRune("oecdqags", b) ||
		strings.ContainsRune("oecbp", a) && strings.ContainsRune("vwy", b)
}

// closingMarks are the marks before which f takes no negative kern.  The
// floor still applies.
var closingMarks = []rune{'.', ',', ':', ';', '!', '?', '’', '”'}

// KernTable computes the kerns of the glyphs of the italic: the model of the
// roman with the floor of the italic, the ReadingFloor for the pairs of
// lowercase letters, no negative kern for f before the closing marks and
// none for the pairs of roundDiagonal.
//
// The pairs which the reading floor, the closing marks and roundDiagonal set by hand are
// passed to the kerning as extra exceptions.
func KernTable(gs []glyphs.Glyph) *kern.Table { return kernTable(Kerning(), gs) }

// KernTable computes the kerns of the glyphs of the font p, as the
// function KernTable does for the italic.
func (p Params) KernTable(gs []glyphs.Glyph) *kern.Table { return kernTable(p.Kern, gs) }

func kernTable(kp design.Params, gs []glyphs.Glyph) *kern.Table {
	first := kern.Compute(kp, gs)
	f := first.Font
	var exc []design.KernException
	var f1, r1 *kern.Glyph
	var marks []*kern.Glyph
	for _, g := range f.Glyphs {
		switch {
		case g.Rune == 'f' && g.Like < 0:
			f1 = g
		case g.Rune == 'r' && g.Like < 0 && g.First < 0:
			r1 = g
		case g.Kind == kern.Punct && slices.Contains(closingMarks, g.Rune):
			marks = append(marks, g)
		}
	}
	if f1 != nil {
		for _, m := range marks {
			exc = append(exc, design.KernException{Left: f1.Name, Right: m.Name, Value: 0,
				Reason: "f takes no negative kern before a closing mark"})
		}
	}
	for _, a := range f.Glyphs {
		if a.Kind != kern.Lower || a.Like >= 0 || a.First >= 0 {
			continue
		}
		for _, b := range f.Glyphs {
			if b.Kind != kern.Lower || b.Like >= 0 || b.First >= 0 {
				continue
			}
			k := first.Kern(a.Index, b.Index)
			tight := a == r1 && strings.ContainsRune(roundAfterR, b.Rune)
			if tight {
				k = min(k, RBallKern)
			}
			diag := roundDiagonal(a.Rune, b.Rune)
			if diag {
				k = 0
			}
			if f.Distance(a, b, float64(k)) >= ReadingFloor {
				if tight {
					exc = append(exc, design.KernException{Left: a.Name, Right: b.Name, Value: float64(k),
						Reason: "r before a letter without an entry stands closer, below its ball"})
				}
				if diag {
					exc = append(exc, design.KernException{Left: a.Name, Right: b.Name, Value: 0,
						Reason: "v, w and y of the italic are round at their sides"})
				}
				continue
			}
			// The least kern which clears the floor.
			lo, hi := k, 400
			for lo < hi {
				mid := lo + (hi-lo)/2
				if f.Distance(a, b, float64(mid)) >= ReadingFloor {
					hi = mid
				} else {
					lo = mid + 1
				}
			}
			exc = append(exc, design.KernException{Left: a.Name, Right: b.Name, Value: float64(lo),
				Reason: "the closest approach of two lowercase letters is at least the reading floor"})
		}
	}
	return kern.ComputeWith(kp, gs, exc)
}
