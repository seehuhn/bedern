// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

// Package mono builds the monospace of Bedern Mono, the monospace member of the
// family, from the glyph code of Bedern Regular, by rules.  The parameters of the
// regular are changed by rules for the weights and the heights (Params), and
// each glyph is then built with widths of its own so that its ink fits the
// common cell (fit.go) and stands centred in it.  The few glyphs which the
// regular's code cannot give are drawn in draw.go.
package mono

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
)

// Rules holds the values from which the monospace parameters are derived.
// Rules are the keys of caches (paramsCache, cells): they must stay
// comparable, without slices or maps.
// The values lie in the ranges measured in twenty monospaced faces.
type Rules struct {
	// Advance is the common advance of every glyph.
	Advance float64
	// MinSide is the least distance from the ink of a letter to the edge of
	// the cell.
	MinSide float64

	// Stem is the factor of the straight heavy strokes of the lowercase, the
	// figures and the signs; CapStem that of the capitals.
	Stem, CapStem float64
	// Round is the thickest part of the round strokes over the stem of the
	// monospace (the regular has 94/81 = 1.16).
	Round float64
	// Thin is the factor of the thin strokes: the thinnest parts of the
	// rounds, the hairlines, the bars, the joins and the tips of the serifs.
	Thin float64
	// Serif is the factor of the thickness of the serifs, and Jut that of
	// the length of the serifs of the lowercase beyond the stem.
	Serif, Jut float64
	// Ball and Dot are the factors of the balls of the terminals and of the
	// dot of i and j and the full stop.
	Ball, Dot float64
	// Sign is the factor of the strokes of the hyphen, the dashes, the
	// mathematical signs and the rules.
	Sign float64
	// CapHeight is the cap height over that of the regular.  The figures
	// stand at the cap height, as in fifteen of the twenty measured faces.
	CapHeight float64

	// Bold says that the weights are those of Bedern Bold, which the
	// factors above then scale.
	Bold bool
	// Oblique says that the glyphs are slanted by the tangent Slant
	// (oblique.go).
	Oblique bool
	Slant   float64
	// Draft keeps the drawn outline of a letter which fails only a
	// structural check, in place of the placeholder.
	Draft bool
	// Fresh searches the factor of every fit, without the table of fits of
	// the package (fitstable.go).
	Fresh bool

	// Signs holds the weights of the mathematical signs drawn from Bedern
	// Math (mathGlyph): the cell spreads them less than the narrow
	// letters, and they keep the weights at which their strokes match those
	// of + and =.  Zero factors keep the weights above.
	Signs Weights

	// Light holds the lightest weights of the glyphs which the cell does
	// not let pass at the weights above: whose construction or structural
	// checks fail.  Such a glyph takes the heaviest of the steps towards
	// them at which it passes (lighter, placeWith).  Zero factors keep the
	// weights above.
	Light Weights
}

// Weights are factors of the weights, as those of Rules.
type Weights struct {
	Stem, CapStem, Serif, Sign float64
	Round, Thin                float64
}

// lightest returns the rules at the weights of r.Light, the last of the
// steps of lighter, or false if r has none.  The double-struck letters of
// the bold take them: at heavier weights their doubled strokes meet the
// bowls in spurs, which the structural checks do not catch.
func (r Rules) lightest() (Rules, bool) {
	ls := r.lighter()
	if len(ls) == 0 {
		return r, false
	}
	return ls[len(ls)-1], true
}

// signs returns the rules of the mathematical signs, or false if they are
// those of r.
func (r Rules) signs() (Rules, bool) {
	if r.Signs == (Weights{}) {
		return r, false
	}
	s := r
	set := func(f *float64, v float64) {
		if v != 0 {
			*f = v
		}
	}
	set(&s.Stem, r.Signs.Stem)
	set(&s.CapStem, r.Signs.CapStem)
	set(&s.Serif, r.Signs.Serif)
	set(&s.Sign, r.Signs.Sign)
	s.Signs = Weights{}
	return s, true
}

// LightSteps is the number of steps from the weights of the rules to their
// lighter weights.
const LightSteps = 4

// lighter returns the rules on LightSteps even steps from the weights of r
// to those of r.Light, the heaviest first, or none if r has no lighter
// weights.
func (r Rules) lighter() []Rules {
	if r.Light == (Weights{}) {
		return nil
	}
	var ls []Rules
	for i := 1; i <= LightSteps; i++ {
		t := float64(i) / LightSteps
		step := func(heavy, light float64) float64 {
			if light == 0 {
				return heavy
			}
			return heavy + t*(light-heavy)
		}
		// The weights of the signs step down as well where they are
		// heavier than the lightest ones.
		stepSign := func(sign, light float64) float64 {
			if sign == 0 || light == 0 || light >= sign {
				return sign
			}
			return step(sign, light)
		}
		l := r
		l.Stem, l.CapStem = step(r.Stem, r.Light.Stem), step(r.CapStem, r.Light.CapStem)
		l.Serif, l.Sign = step(r.Serif, r.Light.Serif), step(r.Sign, r.Light.Sign)
		l.Round, l.Thin = step(r.Round, r.Light.Round), step(r.Thin, r.Light.Thin)
		l.Signs = Weights{
			Stem: stepSign(r.Signs.Stem, r.Light.Stem), CapStem: stepSign(r.Signs.CapStem, r.Light.CapStem),
			Serif: stepSign(r.Signs.Serif, r.Light.Serif), Sign: stepSign(r.Signs.Sign, r.Light.Sign)}
		l.Light = Weights{}
		ls = append(ls, l)
	}
	return ls
}

// The cell of the monospace is CellAdvance wide, with sides of at least
// CellSide; CellInk is the widest ink it holds.
const (
	CellAdvance = 510.0
	CellSide    = 24.0
	CellInk     = CellAdvance - 2*CellSide
)

// Default returns the rules of the monospace.
func Default() Rules {
	return Rules{
		Advance: CellAdvance,
		MinSide: CellSide,
		Stem:    0.95,
		CapStem: 0.83,
		Round:   1.06,
		Thin:    1.80,
		Serif:   1.50,
		Jut:     1,
		Ball:    1.00,
		Dot:     1.07,
		Sign:    1.25,

		CapHeight: 0.91,
		Slant:     1.0 / 6,
	}
}

// BoldDefault returns the rules of the bold monospace: those of the monospace,
// applied to the weights of Bedern Bold.  The bold is lighter than Bedern
// Bold (TestBoldColour): its stems are lighter than the cell
// would hold, so that the counters stay open at small sizes.  The stems of
// the lowercase are one weight (TestBoldStemsEven); the round strokes are
// heavier against them than in the regular, and the thin strokes, already
// heavier, are strengthened less than those of the regular; together they
// give the bold its colour.  The mathematical signs keep lighter stems
// (Signs).  The glyphs which the cell does not let pass at these weights
// take the heaviest of the steps towards Light at which they pass.
func BoldDefault() Rules {
	r := Default()
	r.Bold = true
	r.Stem = 0.92
	r.CapStem = 0.83
	r.Round = 1.12
	r.Thin = 1.42
	r.Serif = 1.30
	r.Jut = 0.85
	r.Dot = r.Stem // the dots follow the stems, as in the regular
	r.Sign = 1.07
	r.Signs = Weights{Stem: 0.88, CapStem: 0.82}
	r.Light = Weights{Stem: 0.80, CapStem: 0.74, Serif: 1.10, Sign: 0.95, Round: 1.06, Thin: 1.35}
	return r
}

// regularOf returns the rules of the regular which shares the cell and the
// heights of r: r itself, or, for the bold, the rules of Default with the
// cell, the cap height and the draft of r.
func regularOf(r Rules) Rules {
	if !r.Bold {
		return r
	}
	q := Default()
	q.Advance, q.MinSide, q.CapHeight, q.Draft = r.Advance, r.MinSide, r.CapHeight, r.Draft
	return q
}

// base returns the parameters of the roman from which those of the
// monospace are derived.
func (r Rules) base() design.Params {
	if r.Bold {
		return design.Bold()
	}
	return design.Regular()
}

// heights sets the cap height to k times that of the regular and the figure
// height to the cap height.  The heights inside the capitals and the figures
// (bars, waists, junctions, drops) are scaled with their height, but for the
// hook of J, which keeps its drops so that it leaves the stem smoothly; the
// brackets, the slash and the bar keep their place, and the signs which
// stand at the cap height (!, ?, &, #) follow it.
func heights(p *design.Params, reg design.Params, k float64) {
	h := whole(reg.CapHeight * k)
	s := h / reg.CapHeight
	sc := func(fs ...*float64) {
		for _, f := range fs {
			*f = whole(*f * s)
		}
	}
	d := h - reg.CapHeight
	p.CapHeight = h
	c, g, b, dg := &p.Caps, &p.Caps.CGSJQ, &p.Caps.CapBowls, &p.CapDiag
	sc(&c.HBarHeight, &c.EMiddleHeight, &c.FMiddleHeight, &c.TopDrop, &c.BottomRise, &c.TDrop,
		&b.BWaist, &b.PBar, &b.RBar, &b.RLegTop,
		&g.BeakDrop, &g.CTailHeight, &g.GStemTop, &g.GJoin, &g.SUpperDrop, &g.SLowerDrop,
		&dg.ABar, &dg.XCross, &dg.YJunction, &dg.KJunction, &dg.MHeight)
	dg.WApexHeight = whole(dg.WApexHeight + d)
	q := &p.Punct
	q.BracketOver = whole(q.BracketOver - d)
	q.SlashOver = whole(q.SlashOver - d)

	sy := &p.Sym
	sc(&sy.AmpTop, &sy.NumHeight)
	// The hook of ? stands 14 above the cap height and is 330 wide, the
	// nearest values at which its edges run without jumps.
	sy.QTop, sy.QInk = h+14, 330
	sy.NumCentre = whole(sy.NumCentre * s)

	f := &p.Figures
	sf := h / reg.Figures.Height
	scf := func(fs ...*float64) {
		for _, v := range fs {
			*v = whole(*v * sf)
		}
	}
	f.Height = h
	// The bowl of 5 keeps its height: its construction reaches the tip of
	// the wedge with rising curvature only for the larger bowl.
	scf(&f.TwoBowlMid, &f.TwoShoulder, &f.ThreeWaist, &f.FourBarLow, &f.FiveFlag,
		&f.SixBowlTop, &f.SixLeftY, &f.CurlHeight, &f.SevenDrop, &f.EightWaist)
}

func whole(v float64) float64 { return math.Round(v) }

// EthBarLength and EthBarAngle are the length and the angle of the bar of
// ð, and EthBarHeight the height at which it crosses the arm, as a share of
// the height from the x-height to the ascender: low, where the arm is steep.
const (
	EthBarLength = 200.0
	EthBarAngle  = 18.0
	EthBarHeight = 0.55
)

// GLoopDepthMax is the greatest depth of the loop of g below the baseline.
const GLoopDepthMax = 215

// Params returns the base parameters of the monospace: those of the regular
// with the weights of the rules.  The widths are set for each glyph by fit.go.
func Params(r Rules) design.Params {
	reg := r.base()
	p := reg
	// The strokes of e and c are as thick as those of o.
	p.ECurveExtra = 0
	mul := func(k float64, fs ...*float64) {
		for _, f := range fs {
			*f = whole(*f * k)
		}
	}
	join := func(notch, j, k float64) float64 { return whole(notch + (j-notch)*k) }

	// Lowercase weights.
	mul(r.Stem, &p.Stem, &p.AscenderStem, &p.XThick, &p.ZDiag, &p.KLeg)
	round := whole(p.Stem * r.Round)
	k := round / reg.CurveLower
	mul(k, &p.CurveLower, &p.SSpineThick, &p.SSideThick, &p.GLoopLeftThick, &p.GLoopRightThick,
		&p.ABowl.Thick, &p.GBowlThick)
	mul(r.Thin, &p.ThinLower, &p.Hair, &p.EBarThick,
		&p.ETerminalTip, &p.ATailTipThick, &p.TTipThick, &p.SArcThick, &p.SUpperArcThick,
		&p.SBeakArc, &p.SSerifThick, &p.GLinkThick, &p.GLoopTopThick,
		&p.ZUpperBeakThick, &p.ZLowerBeakThick, &p.DiagVertexFlat)
	mul(r.Serif, &p.SerifThick)
	mul(r.Jut, &p.SerifJut, &p.SerifJutInner, &p.DiagOverThick, &p.DiagOverThin,
		&p.XOverThick, &p.XOverThin, &p.KOverLeg)
	mul(r.Ball, &p.BallDiameter, &p.GEarBall)
	mul((r.Ball+r.Thin)/2, &p.BallStalk)
	mul(r.Dot, &p.DotDiameter)
	p.TTipScale = r.Thin
	p.ATailScale = r.Thin
	p.BowlMatch = 0.4
	p.TerminalMatch = 0.5
	// The arches of the narrowed n, h and m take their peak a little
	// further from the stem, where they run without a spike.
	p.ArchPeak = 0.7
	// The joins of the thin strokes to the stems grow with the thin
	// strokes, which keeps the angle at which they leave the stem.
	mul(r.Thin, &p.ArchThinJoin, &p.BowlJoinThick)
	p.ArchJoin = join(reg.ArchNotch, reg.ArchJoin, r.Thin)
	p.RJoin = join(reg.RNotch, reg.RJoin, r.Thin)
	p.UJoin = join(reg.UNotch, reg.UJoin, r.Thin)
	for _, b := range []*design.Bowl{&p.DBowl, &p.BBowl, &p.PBowl, &p.QBowl, &p.ABowl} {
		if b.NotchUpper != 0 {
			b.JoinUpper = join(b.NotchUpper, b.JoinUpper, r.Thin)
		}
		b.JoinLower = join(b.NotchLower, b.JoinLower, r.Thin)
	}
	// The bar of e keeps the height of the eye.
	eyeTop := func(q design.Params) float64 { return q.XHeight + q.OvershootLower - q.ThinLower }
	eye := eyeTop(reg) - reg.EBarHeight - reg.EBarThick/2
	p.EBarHeight = whole(eyeTop(p) - eye - p.EBarThick/2)
	dThin := reg.ThinLower * (r.Thin - 1)
	p.JDepth = whole(reg.JDepth + dThin)
	// The loop of g grows downwards with its top stroke, to at most
	// GLoopDepthMax below the baseline.
	p.GLoopDepth = whole(math.Min(reg.GLoopDepth+reg.GLoopTopThick*(r.Thin-1), GLoopDepthMax))

	// The bar of ð is short and flat, so that it does not darken the arm
	// where it crosses it.
	p.EthBarLength, p.EthBarAngle = EthBarLength, EthBarAngle
	p.EthBarHeight = whole(p.XHeight + EthBarHeight*(p.Ascender-p.XHeight))

	capsWeights(&p, reg, r)
	figureWeights(&p, reg, r)
	signWeights(&p, reg, r)
	heights(&p, reg, r.CapHeight)
	markWeights(&p, r)

	// The space is a cell like every other glyph.
	p.SpaceAdvance = r.Advance

	// One line: the line gap of the regular is shared between the ascender
	// and the descender, so that the line has the same height in every
	// table and the box and block glyphs (boxes.go) fill it exactly.
	p.TypoAscender = reg.TypoAscender + whole(reg.LineGap/2)
	p.TypoDescender = reg.TypoDescender - whole(reg.LineGap/2)
	p.LineGap = 0
	return p
}

// capsWeights applies the rules to the capitals.
func capsWeights(p *design.Params, reg design.Params, r Rules) {
	mul := func(k float64, fs ...*float64) {
		for _, f := range fs {
			*f = whole(*f * k)
		}
	}
	c := &p.Caps
	g, b, d := &c.CGSJQ, &c.CapBowls, &p.CapDiag
	mul(r.CapStem, &c.Stem, &d.Thick, &d.WThick, &d.XThick, &d.MThick, &d.NThick, &d.KLeg,
		&d.ZDiag, &d.MStem, &b.RLeg)
	k := whole(c.Stem*r.Round) / reg.Caps.Round
	mul(k, &c.Round, &b.BowlRound, &b.BUpperRound, &b.BLowerRound, &b.RBowlRound,
		&g.SSpineThick, &g.SSideThick)
	mul(r.Thin, &c.RoundThin, &c.Bar, &c.TBar, &c.ArmSerifThick,
		&g.BeakArc, &g.CTailCut, &g.SArcThick, &g.SUpperArcThick, &g.QTailTip,
		&b.UThin, &d.Thin, &d.ThinStem, &d.VertexFlat, &d.ApexFlat)
	mul(r.Serif, &c.SerifThick)
	// The brackets of the thin stems of M, N and U rise 0.7 of those of
	// the capital stems (glyphs.thinStemBracket); they leave the stem at
	// least 8 units above the serif.
	c.BracketHeight = math.Max(c.BracketHeight, whole((c.SerifThick+8)/0.7))
	mul(r.Ball, &g.JBall)
	mul(r.Sign, &g.CTailArc)
	// The bowls of B, D, P and R, narrowed for the cell, run straight over
	// a quarter of their width, so that the round which follows can start
	// without a jump of curvature.
	b.BowlFlat, b.DFlat = 0.25, 0.25
}

// markWeights applies the rules to the marks of the composed letters: their
// strokes take the factor of the signs and their tips that of the thin
// strokes, so that a mark is as dark as the punctuation of the face.
func markWeights(p *design.Params, r Rules) {
	mul := func(k float64, fs ...*float64) {
		for _, f := range fs {
			*f = whole(*f * k)
		}
	}
	a := &p.Acc
	// The dot above is the dot of i; the dots of the dieresis keep the
	// share of the dot of i which they have in the regular.
	a.DotAboveScale = 1
	// The comma above and below is CommaMark of the comma, with a tail
	// CommaMarkTail deep, and the apostrophe of ď, ľ and ť keeps ApoGap
	// from the stem.
	a.CommaScale = CommaMark
	a.CommaTail = CommaMarkTail
	a.ApoGap = ApoGap
	mul(r.Sign, &a.AcuteHead, &a.CircThick, &a.CircThin, &a.TildeThick, &a.MacronThick,
		&a.BreveThick, &a.RingThick, &a.DblHead, &a.CedThick, &a.OgoThick, &a.OgoNeck)
	mul(r.Thin, &a.AcuteTip, &a.TildeThin, &a.BreveThin, &a.RingThin, &a.DblTip,
		&a.OgoTip)
	// The hook of the ogonek turns without running beyond its tip only up
	// to this thin stroke.
	mul(math.Min(r.Thin, 1.4), &a.OgoThin)
	if r.Bold {
		// A mark above of the bold stands centred where that of the
		// regular stands: it is as high, with heavier strokes, and the
		// macron and the dots of the capital forms, which grow with
		// their strokes, grow about their middle.
		reg := paramsOf(regularOf(r))
		ra := reg.Acc
		a.AcuteHeight, a.AcuteHeightCap = ra.AcuteHeight, ra.AcuteHeightCap
		a.CircHeight, a.CircHeightCap = ra.CircHeight, ra.CircHeightCap
		a.TildeHeight, a.TildeHeightCap = ra.TildeHeight, ra.TildeHeightCap
		a.BreveHeight, a.BreveHeightCap = ra.BreveHeight, ra.BreveHeightCap
		a.DblHeight, a.DblHeightCap = ra.DblHeight, ra.DblHeightCap
		a.RingDiam, a.RingDiamCap = ra.RingDiam, ra.RingDiamCap
		a.MacronLift = whole(ra.MacronLift - (a.MacronThick-ra.MacronThick)/2)
		a.DotLiftCap = whole(ra.DotLiftCap + ra.GapCap - a.GapCap + reg.CapHeight - p.CapHeight -
			(a.DotAboveScale*p.DotDiameter-ra.DotAboveScale*reg.DotDiameter)/2)
		// The dot below likewise: its gap from the baseline shrinks by
		// half of what the dot gains.
		a.DotBelowGap = whole(ra.DotBelowGap -
			(a.DotAboveScale*p.DotDiameter-ra.DotAboveScale*reg.DotDiameter)/2)
	}
}

// CommaMark is the size of the comma above and below over that of the comma,
// and CommaMarkTail the depth of its tail before the scaling: the head keeps
// the weight of the dots of the dieresis, and the shorter tail keeps the
// comma above near the height of the acute and the comma below no deeper
// than j.  ApoGap is the least white between the stem and the apostrophe
// of ď, ľ and ť.
const (
	CommaMark     = 0.85
	CommaMarkTail = 85.0
	ApoGap        = 55.0
)

// figureWeights applies the rules to the figures.
func figureWeights(p *design.Params, reg design.Params, r Rules) {
	mul := func(k float64, fs ...*float64) {
		for _, f := range fs {
			*f = whole(*f * k)
		}
	}
	f := &p.Figures
	mul(r.Stem, &f.Stem)
	k := whole(f.Stem*r.Round) / reg.Figures.Round
	mul(k, &f.Round, &f.Bowl, &f.Heavy, &f.ThreeUpperBowl, &f.TwoNeckThick, &f.SixStemThick,
		&f.SevenTopThick, &f.SevenFoot, &f.EightLL, &f.EightLR, &f.EightUL, &f.EightUR)
	mul(r.Thin, &f.Thin, &f.OneFlagThick, &f.TwoSerifThick, &f.FiveStroke, &f.SixBowlTopThin,
		&f.SixTopThin, &f.SevenSerifThick, &f.FourDiag, &f.FourBar, &f.EightWaistThin,
		&f.EightSpine)
	// The stalks of the balls of 3, 6 and 9 carry the ball, as the stalk of
	// the ball terminal does.
	mul((r.Ball+r.Thin)/2, &f.CurlStalk, &f.CurlNeck)
	mul(r.Ball, &f.Ball)
	// The figures stand centred in the cell; the zero is 0.88 of the width
	// of the capital O (measured 0.75 to 1.04, median 0.93).
	f.Advance = r.Advance
	// No figure of the bold is wider than the widest of the regular, which
	// shares its cell.
	if r.Bold {
		widest := 0.0
		for _, w := range design.Regular().Figures.Ink {
			widest = math.Max(widest, w)
		}
		for i := range f.Ink {
			f.Ink[i] = math.Min(f.Ink[i], widest)
		}
	}
	f.Ink[0] = 380
	// The foot of 1 spans 2.9 stems, the median of the measured faces.
	f.OneFoot = whole(0.95 * f.Stem)
}

// The straight quotes and the primes of the regular monospace are QuoteTop
// wide at the top and QuoteBottom at the foot, the heads of the double
// quote QuotePitch apart, and the head of the backtick is GraveHead wide.
const (
	QuoteTop    = 110.0
	QuoteBottom = 66.0
	QuotePitch  = 165.0
	GraveHead   = 106.0
)

// signWeights applies the rules to the punctuation and the symbols.
func signWeights(p *design.Params, reg design.Params, r Rules) {
	mul := func(k float64, fs ...*float64) {
		for _, f := range fs {
			*f = whole(*f * k)
		}
	}
	q, s := &p.Punct, &p.Sym
	mul(r.Thin, &q.ExclamBottomWidth, &q.CommaTip, &q.ParenEnd, &q.BracketArm,
		&q.StraightBottomWidth, &q.PrimeBottomWidth, &q.AsteriskInner,
		&s.DegThick, &s.TildeThick, &s.TildeThin, &s.CircThick, &s.GraveTip,
		&s.PctZeroThin, &s.AmpTail, &s.AmpArmThick)
	mul(r.Sign, &q.HyphenThick, &q.DashThick, &q.UnderThick, &q.MathThick)
	if r.Bold {
		// The bars of = and of the signs made like it keep the middle
		// lines of the regular's: they grow about them, into the white.
		rq := paramsOf(regularOf(r)).Punct
		q.EqualsGap = rq.EqualsGap + rq.MathThick - q.MathThick
	}

	// Sizes and weights of the punctuation and the signs against the
	// letters, from the medians of the measured faces.
	q.CommaHead = whole(p.DotDiameter * 0.95)
	// The heads of a double quotation mark have 30 units of white between
	// them, which the larger heads of the bold need too.
	q.QuotePitch = q.CommaHead + 30
	q.CommaDepth = 205
	// The stem of the pound sign of the bold, that of the bold roman, is a
	// stem of the figures, which leaves the sign room in the cell.
	if r.Bold {
		s.SterStem = whole(s.SterStem * r.Stem)
	}
	// The quotes, the primes and the backtick of the bold are as much
	// heavier than those of the regular as in the roman; the heads of the
	// double quote keep their white.
	rq, rs := design.Regular().Punct, design.Regular().Sym
	heavy := func(v, regular, bold float64) float64 { return whole(v * bold / regular) }
	q.StraightTopWidth = heavy(QuoteTop, rq.StraightTopWidth, reg.Punct.StraightTopWidth)
	q.StraightBottomWidth = heavy(QuoteBottom, rq.StraightBottomWidth, reg.Punct.StraightBottomWidth)
	q.PrimeTopWidth = heavy(QuoteTop, rq.PrimeTopWidth, reg.Punct.PrimeTopWidth)
	q.PrimeBottomWidth = heavy(QuoteBottom, rq.PrimeBottomWidth, reg.Punct.PrimeBottomWidth)
	q.StraightPitch = QuotePitch + q.StraightTopWidth - QuoteTop
	s.GraveHead = heavy(GraveHead, rs.GraveHead, reg.Sym.GraveHead)
	q.HyphenLength = 340
	q.MathAngle = 30
	q.AsteriskSize = 450
	q.AsteriskTop = 539
	q.SlashThick = whole(p.Stem * 0.9)
	q.BarThick = whole(p.Stem * 0.93)
	q.BracketUnder = -53
	q.BracketReach = 150
	q.ParenThick = whole(p.Stem * 1.04)
	s.BraceInk = 325
	s.BraceArm = whole(p.Stem * 1.0)
	s.CircHeight = 310
	s.NumStroke = whole(p.Stem * 0.82)
	s.NumBar = whole(p.Stem * 0.82)
	s.AtRing = whole(p.Stem * 0.72)
	s.DollarStroke = whole(p.Stem * 0.8)
	s.TildeThick, s.TildeThin, s.TildeHeight = whole(p.Stem*0.9), whole(p.Stem*0.78), 160
	s.CircThick = whole(p.Stem * 0.8)
	q.BracketStem = whole(p.Stem * 1.04)
}
