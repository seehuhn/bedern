// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "math"

// GreekParams are the proportions of the Greek lowercase, in the upright description:
// the lengths, heights, directions and shares which the constructions of the
// letters (greek_*.go) use, as parameters.
type GreekParams struct {
	ThetaWidth       float64 // the bowl of θ between its outer extremes
	ThetaBar         float64 // the centre line of the bar of θ, over the x-height
	ThetaTurn        float64 // the top node of θ right of the middle, the lowest node left of it
	PhiWidth         float64 // the bowl of ϕ
	PhiLow           float64 // how far the stem of ϕ stays below the ascender
	RhoWidth         float64 // the bowl of ρ
	RhoStemIn        float64 // the centre line of the stem of ρ right of the middle of the left side
	RhoClose         float64 // the height of the start of the stroke inside the stem
	RhoCloseDir      float64 // its direction
	LambdaLeft       float64 // the left edge of the stem under the entry of λ right of that of n
	LambdaDir        float64 // the direction of the long stroke of λ, against the slant
	LambdaOut        float64 // the long stroke at greekLambdaHigh right of the centre line of the stem
	LambdaHigh       float64 // the height from which the long stroke runs straight
	LambdaSide       float64 // the side space right of the foot
	LambdaLegY       float64 // the height at which the leg leaves the long stroke
	LambdaLegDir     float64 // the direction of the leg, upward
	LambdaLegW       float64 // the thickness of the leg, in stems
	NuFoot           float64 // the height of the end node of the stem of ν
	NuCut            float64 // the direction of the cut at the foot of ν
	NuWidth          float64 // the free side of ν right of the centre line of its stem
	NuRiseW          float64 // the thickness of the rise of ν at the foot, in hairlines
	NuRiseDir        float64 // its direction there
	NuSide           float64 // the height of the node of the free side, over the x-height
	NuSideW          float64 // the thickness there, in stems
	NuBack           float64 // the end of ν left of the node of its free side
	NuEndDir         float64 // the direction of the end
	NuSideRight      float64 // the side space right of the free side
	ChiLeft          float64 // the left of χ against that of o
	ChiHook          float64 // the top of the hook of χ right of the left of its ink
	ChiRun           float64 // the heavy stroke at greekChiHigh right of the top of the hook
	ChiHigh          float64 // the height from which the heavy stroke runs straight
	ChiDir           float64 // its direction, against the slant
	ChiThin          float64 // the light stroke, in stems
	ChiThinDir       float64 // its direction, upward
	ChiCross         float64 // the height at which the strokes cross
	ChiSide          float64 // the side space right of the ink
	PsiWidth         float64 // ψ between the outer extremes of its cup
	PsiTop           float64 // the top of the stem of ψ
	PsiStemShift     float64 // the stem right of the middle of the cup
	KappaVarBow      float64 // the left extreme of the stroke of ϰ left of the centre line of the stem of κ
	KappaVarBowY     float64 // its height
	KappaVarEnd      float64 // the end of the curl left of the centre line
	KappaVarEndUp    float64 // its centre above the baseline, over half its thickness
	KappaVarEndDir   float64 // its direction, down from the horizontal to the left
	KappaVarEndW     float64 // its thickness over that of the end of the exit
	HiddenStart      float64 // the thickness of a stroke which starts inside another, over that of the other there
	DeltaWidth       float64 // the bowl of δ
	DeltaStart       float64 // the start of the neck right of the middle of the bowl
	DeltaStartDir    float64 // its direction
	DeltaNeck        float64 // the left extreme of the neck left of the middle of the bowl
	DeltaNeckY       float64 // its height
	DeltaCrest       float64 // the crest of the neck right of the middle of the bowl
	DeltaBall        float64 // the centre of the ball below the tangent at the crest
	PhiLoopWidth     float64 // the round of φ
	PhiLoopStart     float64 // the start of φ right of the left of the round
	PhiLoopStartDir  float64 // its direction
	PhiLoopSide      float64 // the height of the left extreme, over the x-height
	PhiLoopStem      float64 // the stem right of the middle of the round
	PhiLoopTop       float64 // the top node right of the stem
	PhiLoopJoin      float64 // the height from which the stem runs straight
	OmegaWidth       float64 // ω between its outer extremes
	OmegaTip         float64 // the tips inside the outer extremes
	OmegaTipDir      float64 // the direction of the right tip, and that of the left one reversed
	OmegaSide        float64 // the height of the outer extremes, over the x-height
	OmegaWaist       float64 // the height of the waist, over the x-height
	OmegaWaistDir    float64 // the direction of the left stroke at the waist
	OmegaJoin        float64 // the start of the right stroke back from the end of the left one, on its centre line
	BetaLeft         float64 // the stem of β against that of n
	BetaUpper        float64 // the outer right of the upper bowl right of the stem
	BetaLower        float64 // the outer right of the lower bowl right of the stem
	BetaWaist        float64 // the height of the waist
	BetaWaistIn      float64 // the start of the upper stroke at the waist right of the stem's centre line
	BetaWaistDir     float64 // its direction
	BetaWaistW       float64 // the thickness at the waist, in thins of the pen
	BetaJoinBack     float64 // how far inside the upper stroke the lower one starts
	BetaTopShift     float64 // the top node of the upper bowl right of its middle
	BetaJoin         float64 // the height from which the stem runs straight
	BetaLowSide      float64 // the height of the right extreme of the lower bowl, over the waist
	BetaClose        float64 // the height of the end of the lower bowl inside the stem
	BetaCloseDir     float64 // its direction
	GammaLean        float64 // the turn of the down stroke of γ to the right from the vertical, in degrees after the shear
	GammaBow         float64 // the turn of its direction to the right from the top to the crossing, in degrees
	GammaWeight      float64 // the factor of all thicknesses of γ
	GammaFall        float64 // the place of the fastest thinning, as a fraction of the down stroke
	GammaDownShift   float64 // the last node of the down stroke before the crossing
	GammaCrossShift  float64 // the first node of the rise beyond the crossing
	GammaCrossY      float64 // the height of the crossing of the loop
	GammaLoopW       float64 // the thickness of the loop, over that of the pen across a horizontal stroke
	GammaLoopTurn    float64 // the turn of the loop to the right from pointing straight down, in degrees
	GammaEye         float64 // the white between the strands of the loop
	GammaTurnIn      float64 // the radius of the turn less half the distance of the strands
	GammaTurnDir     float64 // the direction of the strands at the start and the end of the turn
	GammaRiseDir     float64 // the direction of the rise at the crossing
	GammaRiseChord   float64 // the direction from the start of the rise to the right side of the flourish
	GammaRiseW       float64 // its thickness, over that of the pen across a horizontal stroke
	GammaFlW         float64 // the thickness of the flourish at the top, over that of the pen across a horizontal stroke
	GammaFlTop       float64 // the top of its outer edge above the x-height
	GammaFlH         float64 // the height of the eye of its loop
	GammaFlEye       float64 // the width of the eye of its loop
	GammaFlBottom    float64 // the bottom of the loop right of its middle
	GammaLeg         float64 // the node of the leg right of the bottom of the loop
	GammaLegUp       float64 // its height above that bottom
	GammaLegDir      float64 // its direction
	GammaLegX        float64 // the end right of the bottom of the loop
	GammaLegY        float64 // its height above that bottom
	GammaEndDir      float64 // the direction at the end
	GammaEndW        float64 // the thickness at the end, over that of the pen across a horizontal stroke
	GammaSpan        float64 // the longest span between two nodes along the centre line
	GammaSide        float64 // the side space right of the leg
	SigmaBar         float64
	SigmaClose       float64
	SigmaDip         float64
	SigmaCloseDir    float64
	SigmaFall        float64
	SigmaFallDir     float64
	BarW             float64 // the bar of τ and π, in thins of the pen
	BarDrop          float64 // how far below the bar its start lies
	BarRise          float64 // how far right of its start the bar runs level
	BarStartDir      float64 // the direction of the start of the bar
	TauWidth         float64 // the bar of τ, from the left of its ink to its end
	TauStem          float64 // the left edge of the stem of τ right of the left of the bar
	PiLeft           float64 // the left edge of the left leg of π right of the left of the bar
	PiCounter        float64 // the white between the legs of π
	PiOver           float64 // the bar of π beyond the right edge of its right leg
	UpsilonLeft      float64 // the left of υ right of that of o
	UpsilonWidth     float64 // υ between its outer extremes
	UpsilonTip       float64 // the tip at the upper left right of the left extreme
	UpsilonTipDir    float64 // the direction of the tip, reversed
	UpsilonSide      float64 // the height of the extremes, over the x-height
	UpsilonBack      float64 // the end of υ left of the right extreme
	UpsilonEndDir    float64 // the direction of the end of υ
	UpsilonRaise     float64 // how far the end of υ stands above the x-height less half its thickness
	LunateWidth      float64 // the round of ϵ
	LunateTip        float64 // the rightmost ink of its ends right of the left of the ink
	LunateTop        float64 // the top end of ϵ below the top, as the end of the exit stands above the bottom
	LunateBar        float64 // the height of the bar, over the x-height
	LunateBarEnd     float64 // the end of the bar right of the left of the ink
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
	SigmaFinalLow    float64 // the bottom of the round of ς, above the baseline
	ZetaWidth        float64 // the round of ζ and ξ
	ZetaSide         float64 // the height of the node of the back of ζ, over the x-height
	ZetaSideX        float64 // the node of the back right of the left extreme of a round
	ZetaSideDir      float64 // its direction
	ZetaSideW        float64 // the thickness of the back there, over that of the pen across a vertical stroke
	ZetaRunW         float64 // the thickness of the run of the hook of ζ and ξ, over that of the pen across a vertical stroke
	ZetaCross        float64 // the crossing of the loop of ζ right of the node of the back, after the shear
	ZetaCrossShift   float64 // the node of the lower strand of a loop along it from the crossing
	ZetaCrossIn      float64 // the direction of the lower strand at the crossing, down from the horizontal
	ZetaCrossOut     float64 // the direction of the upper strand at the crossing, down from the horizontal to the left
	ZetaLoopY        float64 // the height of the lower strand of the loop of ζ at the turn
	ZetaLoop         float64 // the length of the loop of ζ from the crossing to the turn
	ZetaEye          float64 // the height of the eye of a loop, the distance of the strands less a thin
	ZetaTurnIn       float64 // the radius of the turn of a loop less than half the distance of the strands
	ZetaTurnDir      float64 // the direction of the strands at the start and the end of the turn
	ZetaLoopW        float64 // the thickness of a loop at its turn, over that of the pen across a horizontal stroke
	ZetaLoopTaper    float64 // the change of that thickness from one node of a loop to the next
	ZetaStart        float64 // the start of ζ right of the crossing, after the shear
	ZetaStartRise    float64 // its height above the ascender less half the thickness of the end of the exit
	ZetaStartDir     float64 // its direction, after the shear
	ZetaStartW       float64 // its thickness, over that of the pen across a horizontal stroke
	ZetaOver         float64 // the advance of ζ and ξ beyond the right side space of the round
	ZetaHookSide     float64 // the right extreme of the hook of ζ and ξ right of that of ς
	ZetaHookSideY    float64 // its height above that of ς
	ZetaHookSideW    float64 // its thickness over that of the pen across a vertical stroke, or 0 for that of the hook of ς
	ZetaHookLow      float64 // the lowest node of the hook of ζ and ξ right of that of ς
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
	RhoVarSide       float64 // the height of the left extreme of the hook of ϱ
	RhoVarLow        float64 // its lowest node left of the middle of the round
	RhoVarEnd        float64 // its end right of the middle of the round
	RhoVarEndUp      float64 // the end above the depth of the tails
	RhoVarEndDir     float64 // the direction of the end, up from the horizontal to the right
	PiVarOver        float64 // how far the bar of ϖ reaches beyond the ω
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
	EtaBeak          float64 // the start of the beak, as the direction of its ellipse
	EtaStemX         float64 // the foot of the stem right of its centre
	EtaStemDir       float64 // its direction
	EtaStartDir      float64 // the direction of the arch where it leaves the stem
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
	EpsUp3           float64 // the direction of its fourth node
	EpsUp4           float64 // and of its fifth
	EpsLo0           float64 // the start of the lower stroke, as the angle of the parameter of its ellipse
	EpsLo2           float64 // the direction of its third node
	EpsLo4           float64 // its end, as the angle of the parameter
	EpsTipX          float64 // the end of the upper stroke right of the left of the ink
	EpsTipDown       float64 // its height below the centre of the upper round
	EpsTipDir        float64 // its direction
	EpsTipW          float64 // its thickness, in thins
	EtaDrop          float64 // the top of the beak of η below the top of the round letters
	EtaArchDrop      float64 // the top of the arch of η below the top of the round letters
	EtaStem          float64 // the stem of η
	EtaBowlA         float64 // the half width of its beak
	EtaBowlB         float64 // its half height
	EtaRight         float64 // the right leg
	EtaArchY         float64 // the centre of the arch, in x-heights
	EtaJoinY         float64 // where the arch leaves the stem, in x-heights
	EtaLowY          float64 // the node of the right leg above the baseline, in x-heights
	EtaFoot          float64 // the end of the right leg below the depth of the tails
	EtaStartW        float64 // the thickness of the arch at the stem, in thins
	EtaEndW          float64 // the thickness of the end of the right leg, in thins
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
		EtaBeak:          30,
		EtaStemX:         3,
		EtaStemDir:       -91,
		EtaStartDir:      62,
		EtaLowIn:         10,
		EtaLowDir:        -94,
		EtaEndIn:         3,
		EtaEndDir:        -88,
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
		EpsUp3:           -33.02,
		EpsUp4:           -8.778,
		EpsLo0:           124.4,
		EpsLo2:           -46.27,
		EpsLo4:           334.7,
		EpsTipX:          248,
		EpsTipDown:       84.21,
		EpsTipDir:        36.22,
		EpsTipW:          1.803,
		EtaDrop:          2,
		EtaArchDrop:      1,
		EtaStem:          110,
		EtaBowlA:         80,
		EtaBowlB:         130,
		EtaRight:         390,
		EtaArchY:         0.4799,
		EtaJoinY:         0.3013,
		EtaLowY:          0.0893,
		EtaFoot:          22,
		EtaStartW:        1.05,
		EtaEndW:          1.26,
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
		RhoWidth:         377.0,
		RhoStemIn:        4.0,
		RhoClose:         60.0,
		RhoCloseDir:      -40.0,
		LambdaLeft:       -80.0,
		LambdaDir:        -56.0,
		LambdaOut:        80.0,
		LambdaHigh:       580.0,
		LambdaSide:       20.0,
		LambdaLegY:       380.0,
		LambdaLegDir:     72.0,
		LambdaLegW:       0.6,
		NuFoot:           -7.0,
		NuCut:            35.0,
		NuWidth:          250.0,
		NuRiseW:          1.12,
		NuRiseDir:        72.0,
		NuSide:           0.64,
		NuSideW:          0.46,
		NuBack:           17.0,
		NuEndDir:         101.0,
		NuSideRight:      30.0,
		ChiLeft:          -40.0,
		ChiHook:          60.0,
		ChiRun:           90.0,
		ChiHigh:          400.0,
		ChiDir:           -60.0,
		ChiThin:          0.5,
		ChiThinDir:       59.0,
		ChiCross:         160.0,
		ChiSide:          20.0,
		PsiWidth:         480.0,
		PsiTop:           652.0,
		PsiStemShift:     0.0,
		KappaVarBow:      5.0,
		KappaVarBowY:     210.0,
		KappaVarEnd:      63.0,
		KappaVarEndUp:    10.0,
		KappaVarEndDir:   26.0,
		KappaVarEndW:     15.0,
		HiddenStart:      0.64,
		DeltaWidth:       380.0,
		DeltaStart:       20.0,
		DeltaStartDir:    130.0,
		DeltaNeck:        60.0,
		DeltaNeckY:       580.0,
		DeltaCrest:       20.0,
		DeltaBall:        90.0,
		PhiLoopWidth:     500.0,
		PhiLoopStart:     60.0,
		PhiLoopStartDir:  240.0,
		PhiLoopSide:      0.45,
		PhiLoopStem:      30.0,
		PhiLoopTop:       50.0,
		PhiLoopJoin:      320.0,
		OmegaWidth:       607.0,
		OmegaTip:         60.0,
		OmegaTipDir:      110.0,
		OmegaSide:        0.68,
		OmegaWaist:       0.64,
		OmegaWaistDir:    88.0,
		OmegaJoin:        40.0,
		BetaLeft:         -20.0,
		BetaUpper:        200.0,
		BetaLower:        270.0,
		BetaWaist:        400.0,
		BetaWaistIn:      70.0,
		BetaWaistDir:     10.0,
		BetaWaistW:       1.2,
		BetaJoinBack:     10.0,
		BetaTopShift:     -20.0,
		BetaJoin:         520.0,
		BetaLowSide:      0.5,
		BetaClose:        50.0,
		BetaCloseDir:     135.0,
		GammaLean:        7.0,
		GammaBow:         12.0,
		GammaWeight:      1.1,
		GammaFall:        0.75,
		GammaDownShift:   13.0,
		GammaCrossShift:  30.0,
		GammaCrossY:      46.0,
		GammaLoopW:       0.88,
		GammaLoopTurn:    10.0,
		GammaEye:         24.0,
		GammaTurnIn:      0.0,
		GammaTurnDir:     10.0,
		GammaRiseDir:     58.0,
		GammaRiseChord:   70.0,
		GammaRiseW:       0.94,
		GammaFlW:         0.85,
		GammaFlTop:       0.0,
		GammaFlH:         41.0,
		GammaFlEye:       23.0,
		GammaFlBottom:    5.0,
		GammaLeg:         49.0,
		GammaLegUp:       13.0,
		GammaLegDir:      38.0,
		GammaLegX:        85.0,
		GammaLegY:        68.0,
		GammaEndDir:      73.0,
		GammaEndW:        0.77,
		GammaSpan:        150.0,
		GammaSide:        30.0,
		SigmaBar:         480.0,
		SigmaClose:       90.0,
		SigmaDip:         4.0,
		SigmaCloseDir:    145.0,
		SigmaFall:        6.0,
		SigmaFallDir:     0.0,
		BarW:             1.3,
		BarDrop:          40.0,
		BarRise:          70.0,
		BarStartDir:      50.0,
		TauWidth:         440.0,
		TauStem:          170.0,
		PiLeft:           90.0,
		PiCounter:        210.0,
		PiOver:           50.0,
		UpsilonLeft:      10.0,
		UpsilonWidth:     400.0,
		UpsilonTip:       40.0,
		UpsilonTipDir:    70.0,
		UpsilonSide:      0.45,
		UpsilonBack:      80.0,
		UpsilonEndDir:    110.0,
		UpsilonRaise:     20.0,
		LunateWidth:      330.0,
		LunateTip:        290.0,
		LunateTop:        120.0,
		LunateBar:        0.5,
		LunateBarEnd:     220.0,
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
		SigmaFinalLow:    20.0,
		ZetaWidth:        340.0,
		ZetaSide:         0.45,
		ZetaSideX:        -15.0,
		ZetaSideDir:      275.0,
		ZetaSideW:        0.7149,
		ZetaRunW:         0.7539,
		ZetaCross:        230.0,
		ZetaCrossShift:   -8.0,
		ZetaCrossIn:      34.0,
		ZetaCrossOut:     18.0,
		ZetaLoopY:        582.0,
		ZetaLoop:         220.0,
		ZetaEye:          30.0,
		ZetaTurnIn:       3.0,
		ZetaTurnDir:      16.0,
		ZetaLoopW:        1.0033,
		ZetaLoopTaper:    0.1003,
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
		RhoVarSide:       -40.0,
		RhoVarLow:        24.0,
		RhoVarEnd:        57.0,
		RhoVarEndUp:      64.0,
		RhoVarEndDir:     35.0,
		PiVarOver:        50.0,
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

// withStem returns the proportions for a stem d lighter than before (d is
// negative for a heavier stem), as WithStem moves the Latin letters: the
// centre lines of the stems stay where they are: a stem given by its
// left edge moves by half the change and a white between two stems takes
// the whole of it, and the widths between outer extremes, the side spaces,
// the directions and the heights stay.  Weights given in stems, thins and
// hairlines of the pen move with the pen.
func (g GreekParams) withStem(d float64) GreekParams {
	// τ and π: the edges of the stems right of the left of the bar, and
	// the bar beyond the right edge of the right leg.
	g.TauStem += d / 2
	g.PiLeft += d / 2
	g.PiCounter += d
	g.PiOver += d / 2
	// γ: the loop and the end of the rise, given from the left edge of the
	// stem under the entry, which WithStem moves by half the change.
	return g
}

// withXHeight returns the proportions for the x-height x of a letter whose
// x-height is x0 and whose ascender is asc, as WithXHeight moves the Latin
// letters: a height inside the x-height grows with it in proportion, a
// height between the x-height and the ascender keeps its share of the
// distance between them, a height at which a stroke runs into a straight
// stem is a multiple of SlantDen (den) as the stems' lattice needs, and
// the depths below the baseline, the heights of the turns at the baseline
// (the start of the turn of μ, the closing strokes of ρ and β), as those of
// the exit, and the heights given as shares of the x-height stay.
func (g GreekParams) withXHeight(x0, x, asc, den float64) GreekParams {
	f := x / x0
	in := func(v *float64) { *v *= f }
	above := func(v *float64) { *v = x + (*v-x0)*(asc-x)/(asc-x0) }
	lat := func(v *float64) { *v = math.Round(*v/den) * den }
	for _, v := range []*float64{
		&g.LambdaLegY, &g.ChiCross, &g.KappaVarBowY,
		&g.BetaWaist, &g.GammaCrossY, &g.ThetaVarLowSide, &g.ThetaVarSide, &g.ThetaVarEndY,
	} {
		in(v)
	}
	for _, v := range []*float64{&g.ChiHigh, &g.PhiLoopJoin} {
		in(v)
		lat(v)
	}
	for _, v := range []*float64{&g.PsiTop, &g.DeltaNeckY, &g.SigmaBar, &g.ThetaVarLoopSide} {
		above(v)
	}
	for _, v := range []*float64{&g.LambdaHigh, &g.BetaJoin} {
		above(v)
		lat(v)
	}
	return g
}
