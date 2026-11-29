// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/outline"

// The side bearings, in font units, by the kind of side: a round side, a
// straight stem at the left or at the right, and an open side (a diagonal,
// an entry hook, the end of a bar or a terminal).
const (
	sbRound     = 26
	sbStemLeft  = 30
	sbStemRight = 21
	sbOpen      = 17
	sbOpenRight = 11
	sbTerminal  = 9
)

// bearings gives the left and right side bearings of each letter.  A letter
// is moved so that its ink begins at the left side bearing, and its advance
// ends at the right side bearing beyond its ink.  A letter without an entry
// keeps its position and advance.
var bearings = map[rune][2]float64{
	'α': {sbRound, sbOpenRight},
	'β': {sbStemLeft, sbRound},
	'γ': {sbOpen, sbOpenRight},
	'δ': {sbRound, sbRound},
	'ε': {sbRound, sbTerminal},
	'ζ': {sbRound, sbTerminal},
	'η': {sbOpen, sbStemRight},
	'θ': {sbRound, sbRound},
	'ι': {sbStemLeft, sbOpenRight},
	'κ': {sbOpen, sbOpenRight},
	'λ': {sbOpen, sbOpenRight},
	'μ': {sbStemLeft, sbOpenRight},
	'ν': {sbOpen, sbOpenRight},
	'ξ': {sbRound, sbTerminal},
	'ο': {sbRound, sbRound},
	'π': {sbOpen, sbOpenRight},
	'ρ': {sbStemLeft, sbRound},
	'σ': {sbRound, sbOpenRight},
	'ς': {sbRound, sbTerminal},
	'τ': {sbOpen, sbOpenRight},
	'υ': {sbOpen, sbStemRight},
	'φ': {sbRound, sbRound},
	'χ': {sbOpen, sbOpenRight},
	'ψ': {sbOpen, sbStemRight},
	'ω': {sbRound, sbRound},
	'ϵ': {sbRound, sbTerminal},
	'ϑ': {sbRound, sbRound},
	'ϰ': {sbOpen, sbOpenRight},
	'ϕ': {sbRound, sbRound},
	'ϱ': {sbRound, sbRound},
	'ϖ': {sbOpen, sbOpen},
}

// space moves the path p of the letter r to its left side bearing and
// returns the moved path and the advance.
func space(r rune, p outline.Path, adv float64) (outline.Path, float64) {
	sb, ok := bearings[r]
	if !ok {
		return p, adv
	}
	x0, _, x1, _ := p.BBox()
	dx := sb[0] - x0
	q := make(outline.Path, len(p))
	for i, c := range p {
		d := outline.Contour{Start: outline.Point{X: c.Start.X + dx, Y: c.Start.Y}, Segs: make([]outline.Segment, len(c.Segs))}
		for j, s := range c.Segs {
			s.P1.X += dx
			s.P2.X += dx
			s.P3.X += dx
			d.Segs[j] = s
		}
		q[i] = d
	}
	return q, x1 + dx + sb[1]
}
