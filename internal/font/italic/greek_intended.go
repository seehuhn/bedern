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
	leg := "the right leg of η turns from the shoulder of the arch into a slight bend the other way: each of its edges changes the sense of its turn once"
	intendedFindings["eta"] = []intended{
		{Kind: fair.Inflection, X: 303, Y: 137, Dir: -107.1, Reason: leg},
		{Kind: fair.Inflection, X: 373, Y: 121, Dir: 73.1, Reason: leg},
	}
	start := "the inner edge of the start of ζ and ξ, which turns to the left, runs into the half circle of the round end"
	intendedFindings["zeta"] = []intended{
		{Kind: fair.Inflection, X: 240, Y: 707, Dir: 69.7, Reason: start},
	}
	intendedFindings["xi"] = []intended{
		{Kind: fair.Inflection, X: 216, Y: 707, Dir: 69.7, Reason: start},
	}
	waist := "the stroke of β turns back at the waist: it leaves the upper bowl and enters the lower one turning against the bowls, and both edges change the sense of their turn"
	intendedFindings["beta"] = []intended{
		{Kind: fair.Inflection, X: 326, Y: 359, Dir: 159.8, Reason: waist},
		{Kind: fair.Inflection, X: 326, Y: 452, Dir: 19.5, Reason: waist},
		{Kind: fair.Inflection, X: 308, Y: 479, Dir: -160.4, Reason: waist},
		{Kind: fair.Inflection, X: 308, Y: 329, Dir: -19.9, Reason: waist},
	}
	intendedFindings["rho"] = []intended{
		{Kind: fair.Inflection, X: 118, Y: -63, Dir: 74.7, Reason: "the right edge of the tail of ρ runs nearly straight from the foot into the bend of the bowl, at a radius above 700 on both sides of its turn"},
	}
	flare := "the neck of δ widens as it rises out of the bowl, so that its edges bend outwards before they turn into the hook"
	intendedFindings["delta"] = []intended{
		{Kind: fair.Inflection, X: 262, Y: 550, Dir: 78.1, Reason: flare},
		{Kind: fair.Inflection, X: 185, Y: 492, Dir: -91.2, Reason: flare},
	}
	intendedFindings["thetaVar"] = []intended{
		{Kind: fair.Inflection, X: 119, Y: 327, Dir: -99.3, Reason: "the hook of ϑ turns into the oval: the sense of its turn changes"},
		{Kind: fair.Inflection, X: 180, Y: 203, Dir: 85.2, Reason: "the hook of ϑ turns into the oval: the sense of its turn changes"},
		{Kind: fair.Inflection, X: 436, Y: 376, Dir: -168.3, Reason: "the tail of ϑ crosses the oval: the edge turns the other way"},
	}
	intendedFindings["iota"] = []intended{
		{Kind: fair.Inflection, X: 63, Y: 189, Dir: -113.2, Reason: "the left edge of ι leaves the straight stem into the foot: the sense of its turn changes once"},
	}
	intendedFindings["mu"] = []intended{
		{Kind: fair.Inflection, X: 75, Y: -35, Dir: -101, Reason: "the left edge of the tail of μ turns at the end of the sway of the stem, at a radius of nearly 400 on both sides"},
	}
	cross := "the outer edge of the arm of ϰ, which runs straight from the foot a little steeper than the diagonal, leaves the straight upper left edge of the diagonal at that small angle"
	intendedFindings["kappaVar"] = []intended{{Kind: fair.Kink, X: 54, Y: 33, Dir: -128.2, Reason: cross}}
	intendedFindings["bold kappaVar"] = []intended{{Kind: fair.Kink, X: 54, Y: 33, Dir: -128.2, Reason: cross}}
}
