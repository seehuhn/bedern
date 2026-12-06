// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/fair"

// The findings of the smoothness check which belong to the forms of the
// bold italic: those of the italic, at the places where the heavier strokes
// have them.
func init() {
	leg := "the leg of k bows out from the stem and turns the other way into the exit: each edge inflects once"
	end := "the arm of k thickens steadily to a round end: its edges run straight into the half circle"
	neck := "the inner edge of the free side of v and w turns from the stroke into the teardrop at its end"
	bar := "the bottom stroke of z is the wave of an S: each edge inflects once between the crest and the lowest point"
	intendedFindings["bold k"] = []intended{
		{Kind: fair.Inflection, X: 265, Y: 106, Dir: -71.8, Reason: leg},
		{Kind: fair.Inflection, X: 358, Y: 128, Dir: 105.9, Reason: leg},
		{Kind: fair.Jump, X: 523, Y: 387, Dir: 32.5, Reason: end},
		{Kind: fair.Jump, X: 488, Y: 443, Dir: -149, Reason: end},
	}
	intendedFindings["bold j"] = []intended{{
		Kind: fair.Wiggle, X: 121, Y: 315, Dir: -95.7,
		Reason: "the inner edge under the entry is that of the other stems; the check pairs the extremes of its curvature with those of the straight stem, which on j runs on into the tail",
	}}
	sNeck := "the inner edge of s turns from the stroke into the teardrop at its end"
	spine := "the spine of s turns from the upper half into the lower: each edge inflects once"
	intendedFindings["bold s"] = []intended{
		{Kind: fair.Inflection, X: 165, Y: 191, Dir: -27.2, Reason: spine},
		{Kind: fair.Inflection, X: 215, Y: 272, Dir: 153.4, Reason: spine},
		{Kind: fair.Inflection, X: 52, Y: 86, Dir: 67.1, Reason: sNeck},
		{Kind: fair.Inflection, X: 312, Y: 360, Dir: -110.1, Reason: sNeck},
	}
	lean := "the stem of the leaning i bends from the straight piece into the entry and into the exit: the edge changes its curvature at the nodes of the lean"
	intendedFindings["bold i"] = []intended{
		{Kind: fair.Jump, X: 180, Y: 100, Dir: 90, Reason: lean},
		{Kind: fair.Wiggle, X: 184, Y: 135, Dir: 74.7, Reason: lean},
		{Kind: fair.Jump, X: 184, Y: 135, Dir: 74.7, Reason: lean},
		{Kind: fair.Inflection, X: 185, Y: 140, Dir: 74.6, Reason: lean},
		{Kind: fair.Kink, X: 191, Y: 161, Dir: 76, Reason: lean},
	}
	intendedFindings["bold ff"] = []intended{{
		Kind: fair.Inflection, X: 478, Y: 567, Dir: -102.9,
		Reason: "the ball of the last f of ffi stands LigIIn nearer to the stem than in the f of fi, and the stalk into it is drawn from the stem to the ball at that place: its edge inflects once",
	}}
	intendedFindings["bold v"] = []intended{{Kind: fair.Inflection, X: 403, Y: 385, Dir: -81.6, Reason: neck}}
	intendedFindings["bold w"] = []intended{{Kind: fair.Inflection, X: 655, Y: 383, Dir: -81.7, Reason: neck}}
	intendedFindings["bold z"] = []intended{{Kind: fair.Inflection, X: 154, Y: -2, Dir: -6.9, Reason: bar}}
}
