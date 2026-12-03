// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The Greek letters of a bowl with a bar or a stem: θ, ϕ, ρ and α.

func init() {
	addGreek("theta", 'θ', theta)
	addGreek("phi", 'ϕ', phiStroked)
}

// theta draws θ: the bowl of o drawn tall, from the baseline to the
// ascender with the overshoot, and a straight bar of the hairline across
// its middle, whose ends lie inside the sides.
func theta(p Params) letter {
	l := p.SideRoundLeft
	r := l + p.Gk.ThetaWidth
	top, bottom := p.Ascender+p.Overshoot, -p.Overshoot
	wv := p.nibWidth(90)
	y := p.Gk.ThetaBar * p.XHeight
	bar := stroke.Stroke{
		Nodes: []stroke.Node{
			{P: pt(l+wv/2, y), Dir: 0, W: p.Hair},
			{P: pt(r-wv/2, y), Dir: 0, W: p.Hair},
		},
		Start: hidden, End: hidden,
	}
	return letter{
		strokes: []stroke.Stroke{p.roundBowl(l, r, bottom, top, p.Gk.ThetaTurn), bar},
		advance: r + p.SideRoundRight,
	}
}

// phiStroked draws ϕ, the closed form: the bowl of o, wider, and a straight
// stem through its middle from the height of the ascender less p.Gk.PhiLow
// down to the tails, in flat cuts.
func phiStroked(p Params) letter {
	l := p.SideRoundLeft
	r := l + p.Gk.PhiWidth
	top, bottom := p.XHeight+p.Overshoot, -p.Overshoot
	c := (l + r) / 2
	stem := stroke.Stroke{
		Nodes: []stroke.Node{p.stemNode(c, p.Ascender-p.Gk.PhiLow), p.stemNode(c, -p.TailDepth)},
		Start: flatTop, End: foot,
	}
	return letter{
		strokes: []stroke.Stroke{p.roundBowl(l, r, bottom, top, oTurn), stem},
		advance: r + p.SideRoundRight,
	}
}

// The proportions of θ, ϕ, ρ and α, in the upright description.
const ()

// cosd and sind return the cosine and the sine of an angle in degrees.
func cosd(a float64) float64 { return math.Cos(a * math.Pi / 180) }
func sind(a float64) float64 { return math.Sin(a * math.Pi / 180) }
