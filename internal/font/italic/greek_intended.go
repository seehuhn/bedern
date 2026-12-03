// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/fair"

// The inflections of the edges of four Greek letters which a search over the
// values of the Greek letters (a random search of the 180 values in 40
// minutes at a time, three times, which cleaned γ, ς, ξ and ζ) did not
// remove, and which belong to the forms: a stroke which changes the sense of
// its turn changes the sense of the turn of both its edges.
func init() {
	kappaEnd := "the arm of ϰ, that of k, thickens steadily to a round end: its edges run straight into the half circle"
	intendedFindings["kappaVar"] = []intended{
		{Kind: fair.Inflection, X: 43, Y: 380, Dir: 69.9, Reason: "the curved stem of ϰ turns out of the hook into its bow: the sense of its turn changes"},
		{Kind: fair.Inflection, X: 96, Y: 296, Dir: -111.3, Reason: "the curved stem of ϰ turns back at the bow"},
		{Kind: fair.Inflection, X: 59, Y: 159, Dir: -100.5, Reason: "the curved stem of ϰ turns again where it runs down to the foot"},
		{Kind: fair.Inflection, X: 251, Y: 104, Dir: -73, Reason: "the leg of ϰ leaves the stem against the sense of the turn of the stem"},
		{Kind: fair.Inflection, X: 313, Y: 88, Dir: 97.4, Reason: "the end of the leg of ϰ turns up against the sense of the leg"},
		{Kind: fair.Jump, X: 371, Y: 408, Dir: 44.6, Reason: kappaEnd},
		{Kind: fair.Jump, X: 338, Y: 442, Dir: -135, Reason: kappaEnd},
		{Kind: fair.Wiggle, X: 338, Y: 442, Dir: -135, Reason: kappaEnd},
		{Kind: fair.Inflection, X: 338, Y: 442, Dir: -135, Reason: kappaEnd},
	}
	leg := "the right leg of η turns from the shoulder of the arch into a slight bend the other way: each of its edges changes the sense of its turn once"
	intendedFindings["eta"] = []intended{
		{Kind: fair.Inflection, X: 303, Y: 137, Dir: -107.1, Reason: leg},
		{Kind: fair.Inflection, X: 373, Y: 121, Dir: 73.1, Reason: leg},
	}
	intendedFindings["nu"] = []intended{
		{Kind: fair.Inflection, X: 243, Y: 132, Dir: 27.1, Reason: "the light rise of ν leaves the point of the stem straight and turns into the free side: the sense of its turn changes once"},
	}
	start := "the inner edge of the start of ζ and ξ, which turns to the left, runs into the half circle of the round end"
	intendedFindings["zeta"] = []intended{
		{Kind: fair.Inflection, X: 240, Y: 707, Dir: 69.7, Reason: start},
	}
	intendedFindings["xi"] = []intended{
		{Kind: fair.Inflection, X: 216, Y: 707, Dir: 69.7, Reason: start},
	}
	intendedFindings["rhoVar"] = []intended{
		{Kind: fair.Inflection, X: 161, Y: -183, Dir: 109.5, Reason: "the end of the hook of ϱ turns back against the sense of the hook, at a radius of 5 to 18"},
	}
	intendedFindings["thetaVar"] = []intended{
		{Kind: fair.Inflection, X: 84, Y: 240, Dir: -108.3, Reason: "the loop of ϑ turns from the bowl into the loop: the sense of its turn changes"},
		{Kind: fair.Inflection, X: 559, Y: 490, Dir: 69.3, Reason: "the right side of ϑ turns into the loop"},
		{Kind: fair.Inflection, X: 137, Y: 155, Dir: 75.9, Reason: "the loop of ϑ crosses the bowl: the edge turns the other way"},
	}
	intendedFindings["iota"] = []intended{
		{Kind: fair.Inflection, X: 63, Y: 189, Dir: -113.2, Reason: "the left edge of ι leaves the straight stem into the foot: the sense of its turn changes once"},
	}
	intendedFindings["mu"] = []intended{
		{Kind: fair.Inflection, X: 75, Y: -35, Dir: -101, Reason: "the left edge of the tail of μ turns at the end of the sway of the stem, at a radius of nearly 400 on both sides"},
	}
}
