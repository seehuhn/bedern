// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
)

// BoldFactors holds the values from which the parameters of the lowercase of
// the bold italic are derived from those of the italic.
type BoldFactors struct {
	Stem     float64 // the stem, measured horizontally
	Thin     float64 // the factor of the thin strokes: the minor axis of the pen, the hairline and the ends
	Curve    float64 // the factor of the major axis of the pen
	Out      float64 // the share of the weight added to a stem which widens the letter; the rest goes into the counters
	RoundOut float64 // the same share for the round strokes
	Ball     float64 // the factor of the balls of the terminals
}

// BoldDefault returns the factors of the bold italic: the stem which keeps
// the ratio of the italic's stem to the roman's, and the other factors those
// of Bedern Bold.
func BoldDefault() BoldFactors {
	return BoldFactors{Stem: 118, Thin: 1.40, Curve: 1.53, Out: 0.6, RoundOut: 0.40, Ball: 1.22}
}

// Bold returns the parameters of the lowercase of the bold italic.
func Bold(b BoldFactors) Params {
	p := Default()
	old := p
	p.Set = "bold"
	p = p.WithStem(b.Stem)
	f := b.Stem / old.Stem
	for _, v := range []*float64{&p.Thin, &p.Hair, &p.EntryTopW, &p.EndW, &p.ExitEndW, &p.ExitLowW} {
		*v *= b.Thin / f
	}
	p.Curve *= b.Curve / f
	// WithStem keeps the centre lines of the stems.  The sides return to
	// those of the italic, and of the weight added to the strokes which a
	// horizontal line crosses the share Out (RoundOut for the rounds) widens
	// a letter.
	ds := b.Stem - old.Stem
	dc := p.Curve - old.Curve
	h := math.Round(ds / 2)
	in := math.Round((1 - b.Out) * ds)
	rw := math.Round(2 * b.RoundOut * dc)
	p.SideStemLeft, p.SideStemRight = old.SideStemLeft, old.SideStemRight
	p.NCounter = old.NCounter - 2*in
	p.MCounter = old.MCounter - in
	for _, v := range []*float64{&p.RCounter, &p.YCounter, &p.WCounter, &p.KLegCounter} {
		*v -= 2 * in
	}
	for _, v := range []*float64{&p.OBowlWidth, &p.CBowlWidth, &p.EBowlWidth, &p.CWidth, &p.EWidth} {
		*v += rw
	}
	mix := math.Round(b.RoundOut*dc + b.Out*ds/2)
	p.BowlReach += mix
	for _, v := range []*float64{&p.BWidth, &p.PWidth, &p.QWidth} {
		*v += mix + h
	}
	for _, v := range []*float64{&p.TWidth, &p.JWidth, &p.FWidth} {
		*v += math.Round(ds)
	}
	p.FSideLeft += h
	// The heavier pen needs wider turns in the Greek as well: the heavy
	// stroke of χ runs straight from lower down, and the hook of ζ, ξ and ς
	// turns lower on its right side, and the exit of α is wider.
	p.Gk.ChiHigh -= h / 2
	p.Gk.HookSideY -= h / 4
	p.Gk.AlphaExit += h / 4
	// The free ends of r, s, x and z reach into the white beside them: these
	// letters widen by half the weight added to one stem.
	for _, v := range []*float64{&p.RWidth, &p.SWidth, &p.ZWidth} {
		*v += h
	}
	// The two arcs of x gain their weight where they meet as well, and
	// reach further out from there.
	p.XMeetW *= f
	p.XOverlap *= f
	out := math.Round(b.Out * ds)
	p.XTopIn += out
	p.XBotIn += out
	p.XWidth += 2 * out
	p.VWidth += math.Round(ds + b.Out*ds)
	// The balls and the dot grow as those of the bold upright.
	rb := design.Bold()
	p.Ball = math.Round(p.Ball * b.Ball)
	p.BallStalk = rb.Figures.CurlStalk
	p.BallNeck = rb.Figures.CurlNeck
	p.Dot = rb.DotDiameter
	p.DotOffset = design.DotOffset(rb)
	boldShapes(&p)
	return p
}

// boldShapes sets the values which the heavier pen needs: its turns are
// wider, so that the entry reaches further left and runs deeper into the
// stem, the exit reaches further right and leaves the stem higher, and the
// arches branch lower.
func boldShapes(p *Params) {
	p.EntryTopShift = -65
	p.EntryReach = 108
	p.EntryVert = 116
	p.EntryJoin = 192
	p.AscWedgeReach = 72
	p.AscWedgeTipW = 44
	p.AscWedgeW = 50
	p.AscBracket = 42
	p.AscBracketDown = 63

	// The drawn ligatures of f: the stems stand as far apart as those of n,
	// and the bridge, with its heavier pen, crests sooner and turns down into
	// the next stem from higher up.
	p.LigPitch = 260
	p.LigBowlPitch = 285
	p.LigCrestAt = 0.5
	p.LigVert = 100
	p.LigIIn = 68
	p.LigBarRun = 190
	p.LigFCrestAt = 0.4
	p.LigFJoin = 0
	p.LigFLJoin = -4
	p.LigFLDrop = 90

	p.ExitLowShift = 110
	p.ExitReach = 124
	p.ExitVert = 100
	p.ExitTurn = 176
	p.ILean = 5
	p.ILeanDir = -1.5
	p.ILeanStraight = 0.9
	p.ILeanDot = -9
	p.ExitLowW = 70
	p.ExitLowDW = -0.45
	p.ExitTipHeight = 120
	p.ExitAngle = 87

	// The right stems of n and m stand further in.
	p.NLegIn = 8
	p.NFootLean = 2
	p.NShoulderLean = 1
	p.MLegIn = 6

	p.Branch = 224
	p.ArchStartW = 36
	p.ArchStartBack = 35
	p.ArchStartDir = 65
	p.ArchPeak = 0.56
	p.Shoulder = 264
	p.ShoulderTop = 360
	p.ShoulderW = 112

	// The turn of u starts higher on the left stem than the arch of n ends,
	// and is still thinning at its bottom.
	p.URise = 180
	p.URiseDir = 74
	p.URiseBack = 15
	p.URiseW = 38
	p.UPeak = 0.54
	p.UShoulder = 236
	p.UShoulderTop = 316
	p.UShoulderW = 116
	p.UBottomW = 70
	p.UBottomDW = -0.2

	// r
	p.RCounter = 60
	p.RStalkW = 46
	p.RStartDir = 74
	p.RStartW = 46
	p.RStartBack = 50
	p.RBallTop = 60
	p.RBallReach = 190
	p.RWidth = 452

	// The bowl of a, d, g and q
	p.BowlPlain = true
	p.BowlTopJoin = 30
	p.BowlTop = 50
	p.BowlSideY = 0.5
	p.BowlBottom = 42
	p.BowlLowJoin = 134
	p.BowlLowDir = 73
	p.BowlJoinW = 27
	p.BowlDepth = 68
	p.BowlTopW = 36
	p.BowlPlainJoin = 95
	p.BowlPlainDir = 57

	// The turn of the stem of æ into the top of its e is a little longer, so that the wider pen turns with room.
	p.AeTopIn = 36

	// The tails
	p.TailTurn = 40
	p.TailReach = 170
	p.TailBallDepth = 104
	p.TailLow = 96
	p.GTailWider = 130
	p.GTailTurn = -26

	// f
	p.FStem = 106 / p.Stem
	p.FLean = -5

	// y
	p.YStem = 108 / p.Stem
	p.YEntryVert = 100
	p.YEntryJoin = 200
	p.YTailWider = 4
	p.YRiseDir = 60
	p.YRise = 172
	p.YPeak = 0.46
	p.YShoulder = 244
	p.YShoulderTop = 332
	p.YShoulderW = 100
	p.YTurnBack = 8
	p.YRiseIn = 34
	p.YTurnW = 70
	p.YTurnDW = -0.2
	p.YCounter = 139

	// b and p
	p.BBranch = 280
	p.BBackDir = 64
	p.BTopAt = 0.48
	p.BSideY = 0.46
	p.BTopK = 0.018
	p.BTopW = 1
	p.BTurnW = 0.94
	p.BTurnVert = 0.3
	p.BBottomAt = 0.45
	p.BBottomW = 72
	p.BBottomDW = 0
	p.PStartDir = 68
	p.PBottomAt = 0.54
	p.PSideY = 0.48

	// The rounds.  The heavier pen is so much longer than it is wide that
	// its end shows in the outer edge of o; the o is drawn without it.
	p.OPlain = true
	p.OBowlWidth = 415
	p.CBallLow = 150
	p.CTipInk = 336
	p.RoundLowShift = 29
	p.RoundLowW = 66
	p.RoundLowThin = 0.25
	p.CBowlWidth = 374
	p.CWidth = 394
	p.EBarW = 40
	p.EEye = 324
	p.ETipInk = 334
	p.EBarRise = 13

	// s, drawn without the pen as the o is: the end of the pen shows in the
	// inner edges of its two counters.
	p.SPlain = true
	p.SSideW = 0.7
	p.SSpineW = 1.4
	p.SArcW = 1.2
	p.SSideAt = 0.58
	p.SSpineAngle = 24
	p.SUpperShift = -8
	p.SLower = 338
	p.SUpper = 320
	p.STopShift = -14
	p.SDropW = 64
	p.SEndDir = 86

	// v and w
	p.VTurn = 208
	p.VVert = 106
	p.VVertIn = 0.01
	p.VVertOut = 0.002
	p.VBottomW = 60
	p.VBottom = 0.44
	p.VSideW = 0.71
	p.VDropW = 96
	p.WFree = 328
	p.WBottom = 0.53

	// k
	p.KLegY = 252
	p.KLegStartW = 70
	p.KLegMid = 124
	p.KLegLean = 20
	p.KLegW = 0.82
	p.KLegK = -0.002
	p.KLegLowShift = -1
	p.KLegLowDW = 0.24
	p.KArmY = 222
	p.KArmX = 260

	// x
	p.XMeetW = 81
	p.XOverlap = 49
	p.XTopIn = 176
	p.XBotIn = 115
	p.XEndY = 75
	p.XEndDir = 112
	p.XDropW = 52
	p.XThickAt = 46
	p.XMeetDir = -11
	p.XEntryDir = 4
	p.XEntryReach = 10
	p.XExitRun = 65
	p.XExitTip = 97

	// z
	p.ZWidth = 477
	p.ZBarW = 1.6
	p.ZDiagW = 0.9
	p.ZTopRight = 442
	p.ZTopLeft = 124
	p.ZBotLeft = 12
	p.ZExitRun = 140
	p.ZStartY = 350
	p.ZStartDir = 88
	p.ZCrestIn = 130
	p.ZCrestOver = 14
	p.ZLowX = 270
	p.ZTopDir = -13
	p.ZBotDir = 14
	p.ZDip = 11
	p.ZLowW = 1.5
	p.ZCornerCut = 9
	p.ZBotCut = 17
}
