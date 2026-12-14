// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

// GreekParams are the proportions of the Greek lowercase, in the upright description:
// the lengths, heights, directions and shares which the constructions of the
// letters (greek_*.go) use, as parameters.
type GreekParams struct {
	ThetaWidth       float64 // the bowl of θ between its outer extremes
	ThetaBar         float64 // the centre line of the bar of θ, over the x-height
	ThetaTurn        float64 // the top node of θ right of the middle, the lowest node left of it
	PhiWidth         float64 // the bowl of ϕ
	PhiLow           float64 // how far the stem of ϕ stays below the ascender
	ZetaCrossShift   float64 // the node of the lower strand of a loop along it from the crossing
	ZetaCrossIn      float64 // the direction of the lower strand at the crossing, down from the horizontal
	ZetaCrossOut     float64 // the direction of the upper strand at the crossing, down from the horizontal to the left
	ZetaLoop         float64 // the length of the loop of ζ from the crossing to the turn
	ZetaEye          float64 // the height of the eye of a loop, the distance of the strands less a thin
	ZetaTurnIn       float64 // the radius of the turn of a loop less than half the distance of the strands
	ZetaTurnDir      float64 // the direction of the strands at the start and the end of the turn
	ZetaLoopW        float64 // the thickness of a loop at its turn, over that of the pen across a horizontal stroke
	ZetaLoopTaper    float64 // the change of that thickness from one node of a loop to the next
	HookRunX         float64 // the start of the straight run of the hook right of the middle of the round
	HookRunY         float64 // its height
	HookRunDir       float64 // its direction
	HookRun          float64 // its length
	HookSide         float64 // the right extreme of the hook right of the middle of the round
	HookSideY        float64 // its height
	HookLow          float64 // the lowest node of the hook right of the middle of the round
	HookEnd          float64 // the end of the hook right of the middle of the round
	HookEndUp        float64 // the end of the hook above the depth of the tails
	HookEndDir       float64 // the direction of the end, up from the horizontal to the left
	ZetaWidth        float64 // the round of ζ and ξ
	ZetaSide         float64 // the height of the node of the back of ζ, over the x-height
	ZetaSideX        float64 // the node of the back right of the left extreme of a round
	ZetaSideDir      float64 // its direction
	ZetaSideW        float64 // the thickness of the back there, over that of the pen across a vertical stroke
	ZetaRunW         float64 // the thickness of the run of the hook of ζ and ξ, over that of the pen across a vertical stroke
	ZetaCross        float64 // the crossing of the loop of ζ right of the node of the back, after the shear
	ZetaLoopY        float64 // the height of the lower strand of the loop of ζ at the turn
	ZetaStart        float64 // the start of ζ right of the crossing, after the shear
	ZetaStartRise    float64 // its height above the ascender less half the thickness of the end of the exit
	ZetaStartDir     float64 // its direction, after the shear
	ZetaStartW       float64 // its thickness, over that of the pen across a horizontal stroke
	ZetaOver         float64 // the advance of ζ and ξ beyond the right side space of the round
	XiHead           float64 // the crossing of the upper loop of ξ right of that of ζ
	XiSide           float64 // the height of the node of the back of ξ, over the x-height
	XiBowX           float64 // the left extreme of the bow of ξ right of that of a round
	XiBowY           float64 // its height
	XiBowDir         float64 // its direction
	XiBowW           float64 // the thickness of the bow there, over that of the pen across a vertical stroke
	XiWaist          float64 // the height of the crossing of the lower loop of ξ
	XiCross          float64 // that crossing right of the crossing of the upper loop, after the shear
	XiCrossShift     float64 // the nodes of both strands of the lower loop along them from the crossing
	XiLoop           float64 // the length of the lower loop of ξ from the crossing to the turn
	ThetaVarLeft     float64 // the stem under the entry of ϑ left of that of n
	ThetaVarTopK     float64 // the curvature of the centre line at the top node of the entry of ϑ, turning right
	ThetaVarIn       float64 // the left extreme of ϑ left of the centre line of the stem under its entry
	ThetaVarLowSide  float64 // the height of the left extreme
	ThetaVarWidth    float64 // the outer edge of the right side right of the centre line of the stem
	ThetaVarSide     float64 // the height of the node of the right side
	ThetaVarLoop     float64 // the left side of the loop left of the outer edge of the right side
	ThetaVarLoopSide float64 // the height of the left side of the loop
	ThetaVarEnd      float64 // the end right of the outer edge of the right side
	ThetaVarEndY     float64 // its height
	ThetaVarEndDir   float64 // its direction
	ThetaVarEndW     float64 // its thickness over that of the end of the exit
	EtaLowIn         float64 // the node of the right leg left of the right of the arch
	EtaLowDir        float64 // its direction
	EtaEndIn         float64 // the end of the right leg left of the right of the arch
	EtaEndDir        float64 // its direction
	MuTopX           float64 // the top of the left stem right of its foot, in lengths per degree of lean
	MuSwayX          float64 // the node of the sway right of the stem
	MuSwayDir        float64 // its direction
	MuEndX           float64 // the end of the left stem left of the stem
	MuEndDir         float64 // its direction
	MuBowl0          float64 // the start of the bowl, as the angle of the parameter of its ellipse
	MuBowl2          float64 // the end of the bowl, as the angle of the parameter
	MuRightX         float64 // the top of the right stem right of the right of the bowl
	MuRightDir       float64 // its direction
	MuExit0          float64 // the start of the exit, as the angle of the parameter of its ellipse
	MuExit1          float64 // the direction of the middle node of the exit
	MuExit2          float64 // the direction of the end of the exit
	Narrow           float64 // the narrowing of the centre lines of α, ε, η, ι, μ and ρ, drawn in the frame of the upright Greek
	BearRound        float64 // the side bearing of a round side of these letters
	BearStem         float64 // of a stem at the left
	BearStemRight    float64 // of a stem at the right
	BearOpen         float64 // of an open side at the left
	BearOpenRight    float64 // of an open side at the right
	BearTerminal     float64 // of a terminal at the right
	StemW            float64 // the thickness of the vertical stems in the frame of the upright Greek, in thins of the pen
	RhoBowl          float64 // the half width of the bowl of ρ
	RhoTail          float64 // the start of the descender of ρ right of the left of the bowl
	RhoTailUp        float64 // the start above the depth of the tails
	RhoTailDir       float64 // its direction
	RhoTailW         float64 // its thickness, in thins
	RhoJoinDir       float64 // the direction of the centre line where the stem turns into the bowl
	RhoEndAngle      float64 // the end of the bowl inside the stem, as the angle of the parameter of its ellipse
	RhoMidT          float64 // the node of the stem between its start and the bowl, as a share of the way
	RhoMidDir        float64 // its direction
	RhoMidK          float64 // the curvature of the centre line there
	RhoTailK         float64 // the curvature of the centre line at the start of the descender
	RhoMidW          float64 // its thickness, in thins
	RhoEndW          float64 // the thickness of the end of the bowl of ρ inside the stem, in thins
	AlphaCrossX      float64 // the crossing of α right of the left of the ink, in heights of the bowl
	AlphaCrossY      float64 // its height over the bottom, in heights of the bowl
	AlphaLeanF       float64 // the lean of the falling line at the crossing, in degrees
	AlphaLeanR       float64 // the lean of the rising line at the crossing, in degrees
	AlphaBowl        float64 // the half width of the bowl of α, in the width from the left to the crossing
	AlphaShoulder    float64 // the direction of the centre line on the shoulder of the bowl of α
	AlphaExit        float64 // the half width of the exit of α
	AlphaExitMid     float64 // the direction of the middle node of the exit
	AlphaExitEnd     float64 // the direction of the end of the exit
	AlphaStemAt      float64 // where the falling line is heaviest, from the shoulder (0) to the crossing (1)
	AlphaStemIn      float64 // how far the falling line crosses left of the rising one
	AlphaSideIn      float64 // the curvature of the inside of the left side of the bowl of α
	AlphaSideOut     float64 // the curvature of its outside
	AlphaCrossEdge   float64 // the curvature of the edges of the hairline of α at the crossing
	AlphaTopW        float64 // the thickness of the top of the bowl of α, in thins
	AlphaBottomW     float64 // the thickness of the bottom of the bowl, in thins
	AlphaStemLen     float64 // the length of the straight piece of the falling line below the crossing
	AlphaTipW        float64 // the thickness of the tip of α, in thins
	AlphaStemW       float64 // the full thickness of the falling line of α, in thins
	AlphaExitW       float64 // the thickness of the end of the exit of α, in thins
	AlphaDrop        float64 // the top of the bowl of α below that of the other round letters
	AlphaTop         float64 // the tip of α above the x-height
	AlphaTipIn       float64 // the tip left of where the rising line meets the x-height
	AlphaTipTurn     float64 // how much the tip points less steeply down than the rising line
	EpsUpperA        float64 // the half width of the upper round of ε
	EpsUpperY        float64 // the height of its centre, in x-heights
	EpsLowerA        float64 // the half width of the lower round
	EpsLowerB        float64 // its half height
	EpsUp0           float64 // the start of the upper stroke, as the angle of the parameter of its ellipse
	EpsLoopX         float64 // the crossing of the loop of ε right of the centre line of the left side, after the shear
	EpsLoopY         float64 // the height of that crossing
	EpsLoop          float64 // the length of the loop from the crossing to the turn
	EpsCrossOut      float64 // the direction of the upper strand of the loop at the crossing, down from the horizontal to the left
	EpsLoopIn        float64 // the node of the lower strand along it from the crossing
	EpsLoopOut       float64 // the node of the upper strand back along it from the crossing
	EpsFillFrom      float64 // the start of the stroke which fills the eye of the loop, as a share of the strands from the crossing
	EpsLowOutK       float64 // the curvature of the outer edge of the lower stroke at its leftmost node
	EpsLowInK        float64 // and of the inner edge
	EpsLo4           float64 // its end, as the angle of the parameter
	EtaStem          float64 // the centre line of the stem of η, in the upright Greek frame
	EtaRight         float64 // the centre line of the right stem of the arch, where the leg begins, in the upright Greek frame
	EtaLowY          float64 // the node of the right leg above the baseline, in x-heights
	EtaFoot          float64 // the end of the right leg below the depth of the tails
	EtaEndAngle      float64 // the angle of its cut
	IotaTopW         float64 // the thickness of ι at the top, in thins
	IotaLowW         float64 // its thickness above the foot, in thins
	IotaLowY         float64 // the height of that place, in x-heights
	IotaFootY        float64 // where the foot begins, in x-heights
	IotaFootA        float64 // the half width of the exit of ι
	IotaFootStart    float64 // the start of the foot, as the angle of the parameter of its ellipse
	IotaFootMid      float64 // the direction of the middle node of the foot
	IotaFootEnd      float64 // the direction of the end of the foot
	IotaJoinW        float64 // the thickness where the foot begins, in thins
	IotaFootK        float64 // the curvature at the end of the exit
	MuRight          float64 // the right stem of μ
	MuLean           float64 // the lean of the left stem at the top, in degrees
	MuSwayY          float64 // the node of the sway of the left stem, in x-heights
	MuTailDrop       float64 // the end of the left stem below the depth of the tails
	MuEndW           float64 // its thickness, in thins
	MuBowlY          float64 // the centre of the bowl, in x-heights
	MuBowlA          float64 // the width from the left stem to the right one in half widths of the bowl
	MuStartW         float64 // the thickness of the bowl of μ inside the left stem, in thins
	MuExitY          float64 // where the right stem bends into the exit, in x-heights
	MuExitA          float64 // the half width of the exit, in thins
}

// defaultGreek returns the starting values of the Greek letters.
func defaultGreek() GreekParams {
	return GreekParams{
		EtaLowIn:         10,
		EtaLowDir:        -94,
		EtaEndIn:         3,
		EtaEndDir:        -84,
		MuTopX:           4.5,
		MuSwayX:          3,
		MuSwayDir:        -92,
		MuEndX:           12,
		MuEndDir:         -98,
		MuBowl0:          188,
		MuBowl2:          330,
		MuRightX:         16,
		MuRightDir:       -95,
		MuExit0:          202,
		MuExit1:          -30,
		MuExit2:          55,
		Narrow:           0.9,
		BearRound:        26,
		BearStem:         30,
		BearStemRight:    21,
		BearOpen:         17,
		BearOpenRight:    11,
		BearTerminal:     9,
		StemW:            1.8,
		RhoBowl:          155,
		RhoTail:          30,
		RhoTailUp:        16,
		RhoTailDir:       98.52,
		RhoTailW:         2.192,
		RhoJoinDir:       91.97,
		RhoEndAngle:      190,
		RhoMidT:          0.3153,
		RhoMidDir:        93.73,
		RhoMidK:          -0.001382,
		RhoTailK:         0,
		RhoMidW:          2.817,
		RhoEndW:          1.174,
		AlphaCrossX:      0.747,
		AlphaCrossY:      0.58,
		AlphaLeanF:       -15.5,
		AlphaLeanR:       22,
		AlphaBowl:        0.475,
		AlphaShoulder:    -55,
		AlphaExit:        105,
		AlphaExitMid:     0,
		AlphaExitEnd:     75,
		AlphaStemAt:      0.8,
		AlphaStemIn:      12,
		AlphaSideIn:      -0.001,
		AlphaSideOut:     -0.002,
		AlphaCrossEdge:   0.008,
		AlphaTopW:        1.3,
		AlphaBottomW:     1.2,
		AlphaStemLen:     80,
		AlphaTipW:        1.7,
		AlphaStemW:       2.0,
		AlphaExitW:       1.3,
		AlphaDrop:        4,
		AlphaTop:         -5,
		AlphaTipIn:       0,
		AlphaTipTurn:     21,
		EpsUpperA:        151.4,
		EpsUpperY:        0.718,
		EpsLowerA:        178.3,
		EpsLowerB:        110.2,
		EpsUp0:           24.43,
		EpsLoopX:         90,
		EpsLoopY:         215,
		EpsLoop:          140,
		EpsCrossOut:      27,
		EpsLoopIn:        0,
		EpsLoopOut:       -14,
		EpsFillFrom:      0.15,
		EpsLowOutK:       0.009,
		EpsLowInK:        0.012,
		EpsLo4:           334.7,
		EtaStem:          110,
		EtaRight:         390,
		EtaLowY:          0.0893,
		EtaFoot:          22,
		EtaEndAngle:      8,
		IotaTopW:         1.914,
		IotaLowW:         2.009,
		IotaLowY:         0.5564,
		IotaFootY:        0.2332,
		IotaFootA:        99.8,
		IotaFootStart:    200,
		IotaFootMid:      -37.7,
		IotaFootEnd:      40.38,
		IotaJoinW:        0,
		IotaFootK:        0.02502,
		MuRight:          335,
		MuLean:           2.5,
		MuSwayY:          0.2232,
		MuTailDrop:       20,
		MuEndW:           1.75,
		MuBowlY:          0.4241,
		MuBowlA:          1.966,
		MuStartW:         2.0,
		MuExitY:          0.3348,
		MuExitA:          3.509,
		ThetaWidth:       400.0,
		ThetaBar:         0.78,
		ThetaTurn:        4.0,
		PhiWidth:         470.0,
		PhiLow:           20.0,
		ZetaCrossShift:   -8.0,
		ZetaCrossIn:      34.0,
		ZetaCrossOut:     18.0,
		ZetaLoop:         220.0,
		ZetaEye:          30.0,
		ZetaTurnIn:       3.0,
		ZetaTurnDir:      16.0,
		ZetaLoopW:        1.0033,
		ZetaLoopTaper:    0.1003,
		HookRunX:         -26.0,
		HookRunY:         43.0,
		HookRunDir:       -21.0,
		HookRun:          70.0,
		HookSide:         151.0,
		HookSideY:        -90.0,
		HookLow:          50.0,
		HookEnd:          -80.0,
		HookEndUp:        64.0,
		HookEndDir:       35.0,
		ZetaWidth:        340.0,
		ZetaSide:         0.45,
		ZetaSideX:        -15.0,
		ZetaSideDir:      275.0,
		ZetaSideW:        0.7149,
		ZetaRunW:         0.7539,
		ZetaCross:        230.0,
		ZetaLoopY:        582.0,
		ZetaStart:        -55.0,
		ZetaStartRise:    30.0,
		ZetaStartDir:     -115.0,
		ZetaStartW:       0.7358,
		ZetaOver:         40.0,
		XiHead:           -24.0,
		XiSide:           0.44,
		XiBowX:           5.0,
		XiBowY:           495.0,
		XiBowDir:         265.0,
		XiBowW:           0.7539,
		XiWaist:          380.0,
		XiCross:          -80.0,
		XiCrossShift:     -10.0,
		XiLoop:           200.0,
		ThetaVarLeft:     20.0,
		ThetaVarTopK:     -0.02,
		ThetaVarIn:       -5.0,
		ThetaVarLowSide:  164.0,
		ThetaVarWidth:    369.0,
		ThetaVarSide:     340.0,
		ThetaVarLoop:     220.0,
		ThetaVarLoopSide: 566.0,
		ThetaVarEnd:      40.0,
		ThetaVarEndY:     307.0,
		ThetaVarEndDir:   0.0,
		ThetaVarEndW:     10.0,
	}
}

// withXHeight returns the proportions for the x-height x of a letter whose
// x-height is x0 and whose ascender is asc, as WithXHeight moves the Latin
// letters: a height inside the x-height grows with it in proportion, a
// height between the x-height and the ascender keeps its share of the
// distance between them, and the depths below the baseline, the heights of
// the turns at the baseline (the start of the turn of μ), as those of the
// exit, and the heights given as shares of the x-height stay.
func (g GreekParams) withXHeight(x0, x, asc float64) GreekParams {
	f := x / x0
	in := func(v *float64) { *v *= f }
	above := func(v *float64) { *v = x + (*v-x0)*(asc-x)/(asc-x0) }
	for _, v := range []*float64{&g.ThetaVarLowSide, &g.ThetaVarSide, &g.ThetaVarEndY} {
		in(v)
	}
	above(&g.ThetaVarLoopSide)
	return g
}
