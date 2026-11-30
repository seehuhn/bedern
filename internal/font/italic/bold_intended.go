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
		{Kind: fair.Inflection, X: 361, Y: 106, Dir: 97.9, Reason: leg},
		{Kind: fair.Jump, X: 523, Y: 387, Dir: 32.5, Reason: end},
		{Kind: fair.Jump, X: 488, Y: 443, Dir: -149, Reason: end},
	}
	spine := "the spine of s turns from the upper half into the lower: each edge inflects once"
	sNeck := "the inner edge of s turns from the stroke into the teardrop at its end"
	intendedFindings["bold s"] = []intended{
		{Kind: fair.Inflection, X: 173, Y: 204, Dir: -17.9, Reason: spine},
		{Kind: fair.Inflection, X: 203, Y: 260, Dir: 166, Reason: spine},
		{Kind: fair.Inflection, X: 54, Y: 87, Dir: 68.1, Reason: sNeck},
		{Kind: fair.Inflection, X: 319, Y: 362, Dir: -109.9, Reason: sNeck},
		{Kind: fair.Kink, X: 203, Y: 260, Dir: 162.9, Reason: "the rounding to whole units turns the handle of 4 units with which the inner edge of the upper half leaves the spine by 3.1 degrees"},
	}
	intendedFindings["bold v"] = []intended{{Kind: fair.Inflection, X: 403, Y: 385, Dir: -81.6, Reason: neck}}
	intendedFindings["bold w"] = []intended{{Kind: fair.Inflection, X: 655, Y: 383, Dir: -81.7, Reason: neck}}
	intendedFindings["bold z"] = []intended{{Kind: fair.Inflection, X: 154, Y: -2, Dir: -6.9, Reason: bar}}
}
