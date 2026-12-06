// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The big operators ⋁ ⋀ ⨄ ⨆ at text and display size, drawn as ⋃ is
// (bigsets.go): the construction of ∨, ∪ with a plus, and ∪ with square
// corners run with the strokes of the law of the big operators, centred on
// the axis, with MathSide on each side.  The width of ⋁ and ⨆ is that of ⋃
// (cupOpWidthText and cupOpWidthDisplay); the vertex of ⋁ is flat by the
// flat of ∨ grown by the same law.

// bigRule returns the roman of the parameters p with the rule and the flat of
// a vertex as they are for a big operator h high.
func bigRule(p design.Params, h float64) *roman {
	s := newOpSize(p, h)
	q := p
	q.Punct.MathThick = math.Round(cupOpStem * s.thick)
	q.Punct.MathVertexFlat = math.Round(p.Punct.MathVertexFlat * s.grow)
	return newRoman(q)
}

// veeOp draws ⋁ h high, wShare of h wide.
func veeOp(p design.Params, h, wShare float64) (outline.Path, float64) {
	r := bigRule(p, h)
	path := shifted(veeOf(r, math.Round(wShare*h), h), 0, p.Punct.MathAxis)
	return withSides(path, p.Punct.MathSide, p.Punct.MathSide)
}

// sqcupOp draws ⨆ h high, wShare of h wide.
func sqcupOp(p design.Params, h, wShare float64) (outline.Path, float64) {
	r := bigRule(p, h)
	path := shifted(sqcupOf(r, math.Round(wShare*h), h), 0, p.Punct.MathAxis)
	return withSides(path, p.Punct.MathSide, p.Punct.MathSide)
}

// upOp draws ⨄ h high: ⋃ with the plus of the rule of ⋃ in its bowl.
func upOp(p design.Params, h, wShare float64) (outline.Path, float64) {
	cup, adv := cupOp(p, h, wShare)
	r := bigRule(p, h)
	t := r.p.Punct.MathThick
	x0, y0, x1, _ := cup.BBox()
	half := math.Round(plusInCup * (x1 - x0 - 2*t) / 2)
	xm := (x0 + x1) / 2
	yc := y0 + cupOpRound*t + subsetGap + half
	plus := outline.Path{box(xm-half, yc-t/2, xm+half, yc+t/2), box(xm-t/2, yc-half, xm+t/2, yc+half)}
	return glyphs.Union(cup, plus), adv
}

func init() {
	pick := func(draw func(p design.Params, h, w float64) (outline.Path, float64)) func(p design.Params, d bool) (outline.Path, float64) {
		return func(p design.Params, d bool) (outline.Path, float64) {
			if d {
				return draw(p, opDisplayHeight, cupOpWidthDisplay)
			}
			return draw(p, opTextHeight, cupOpWidthText)
		}
	}
	bigSetOps = append(bigSetOps,
		bigOp{"uni22C1", 0x22C1, pick(veeOp)},
		bigOp{"uni22C0", 0x22C0, func(p design.Params, d bool) (outline.Path, float64) {
			path, adv := pick(veeOp)(p, d)
			return mirroredY(path, p.Punct.MathAxis), adv
		}},
		bigOp{"uni2A04", 0x2A04, pick(upOp)},
		bigOp{"uni2A06", 0x2A06, pick(sqcupOp)},
	)
}
