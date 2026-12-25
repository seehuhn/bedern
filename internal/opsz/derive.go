// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

// Package opsz holds the optical sizes of the text fonts: the rules which
// derive the parameters of a master at another design size from those of
// the master at 10 pt, the test whether the outlines of the masters can be
// interpolated, and the interpolation which a variable font applies to them.
package opsz

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
)

// Factors holds the factors from which the parameters of a master at another
// design size are derived from those of the master at 10 pt.  Every factor
// is 1 at 10 pt.  The heights and the overshoots are those of 10 pt.
type Factors struct {
	// Stem is the factor of the straight heavy strokes of the lowercase and
	// the figures, of the thick diagonals and of the strokes of the accents,
	// and CapStem that of the stems and thick diagonals of the capitals.
	Stem, CapStem float64
	// Round is the factor of the thickest parts of the round strokes of the
	// lowercase and the figures, and CapRound that of the capitals.
	Round, CapRound float64
	// Thin is the factor of the thin strokes: the thinnest parts of the
	// rounds, the hairlines, the bars and the tips of the serifs.
	Thin float64
	// Join is the factor of the thickness of a thin stroke where it leaves a
	// stem: the arches of n, m, h and r, the turn of u and the bowls of a,
	// b, d, p and q.
	Join float64
	// Ball is the factor of the balls of the terminals and of the heads of
	// the comma and the accents, and Dot that of the dot of i and j and of
	// the full stop.
	Ball, Dot float64
	// Jut is the factor of the length of the serifs beyond the stem.
	Jut float64
	// Sign is the factor of the strokes of the hyphen, the dashes, the
	// mathematical signs and the heavy strokes of the symbols, HyphenWidth
	// that of the length of the hyphen and SignWidth that of the width of
	// the mathematical signs.
	Sign, HyphenWidth, SignWidth float64
	// Counter is the factor of the white between straight strokes: the
	// counters of n, m, u and H, the arms and the reaches of the hooks.
	// RoundWidth is the factor of the white inside the rounds and the
	// bowls, of the white between the strokes of the diagonal letters and of
	// that of the figures.  The weight which the strokes gain is added to
	// the width of a letter in full, so that these two factors alone say what
	// the counters do.
	Counter, RoundWidth float64
	// Side is the factor of the side spaces at stems, diagonals and open
	// sides.  A side space at a round gains RoundSide of the units which the
	// side space of a stem gains.
	Side, RoundSide float64
	// Space is the factor of the word space, and Figure that of the advance
	// of the figures.
	Space, Figure float64
	// MarkWidth is the factor of the widths of the accents; their heights
	// and their gaps above the letters are those of 10 pt.
	MarkWidth float64
	// Kern is the factor of the amounts of the kerning: the limits of the
	// negative kerns and the allowances of the white of a pair.  The side
	// spaces of the pairs follow from the outlines.
	Kern float64
}

// Identity returns the factors of the master at 10 pt.
func Identity() Factors {
	return Factors{
		Stem: 1, CapStem: 1, Round: 1, CapRound: 1, Thin: 1, Join: 1, Ball: 1, Dot: 1, Jut: 1,
		Sign: 1, HyphenWidth: 1, SignWidth: 1, Counter: 1, RoundWidth: 1, Side: 1, RoundSide: 0.7,
		Space: 1, Figure: 1, MarkWidth: 1, Kern: 1,
	}
}

// deriver applies factors to a parameter set.
type deriver struct {
	f Factors
}

// mul multiplies the lengths by k and rounds them to whole units.
func mul(k float64, fs ...*float64) {
	for _, f := range fs {
		*f = math.Round(*f * k)
	}
}

// add adds d to the lengths and rounds them to whole units.
func add(d float64, fs ...*float64) {
	for _, f := range fs {
		*f = math.Round(*f + d)
	}
}

// widen changes widths which contain strokes of the total thickness strokes
// in the base and gain the weight added: the white, which is the rest of
// the width, is multiplied by the factor k.
func widen(k, added, strokes float64, fs ...*float64) {
	for _, f := range fs {
		*f = math.Round(*f + added + (k-1)*(*f-strokes))
	}
}

// From returns the parameters derived from the parameters base, those of a
// font at 10 pt, by the factors f.  Every length is rounded to whole units.
// The heights are those of the base.
//
// A part whose length is a fixed number of units does not follow the width of
// its glyph.  The lengths measured from the ink of a figure follow its ink
// (figureLengths and oldFigures); the lengths of serifs and of the arms of
// brackets follow Jut and not the ink; the slash of a fraction has the height
// of the figures and a fixed lean, so its width is the same at every master;
// and a ring of the symbols is of one size at every master.  The test
// TestAuditFixedLengths finds the other parts and lists the exceptions with
// the reason of each.
func From(base design.Params, f Factors) design.Params {
	// At 10 pt the parameters are those of the base, whatever RoundSide is.
	g := f
	g.RoundSide = Identity().RoundSide
	if g == Identity() {
		return base
	}
	d := deriver{f}
	p := base
	p.Figures.ThreeSplit = true
	whole := math.Round
	grow := func(w, k float64) float64 { return w * (k - 1) }

	dS := grow(base.Stem, f.Stem)
	dR := grow(base.CurveLower, f.Round)
	dH := grow(base.Hair, f.Thin)
	dBall := grow(base.BallDiameter, f.Ball)

	// Lowercase weights.
	mul(f.Stem, &p.Stem, &p.AscenderStem, &p.XThick, &p.ZDiag, &p.KLeg)
	mul(f.Round, &p.CurveLower, &p.ECurveExtra, &p.OCurveCut, &p.SSpineThick, &p.SSideThick,
		&p.GLoopLeftThick, &p.GLoopRightThick, &p.ABowl.Thick, &p.GBowlThick)
	mul(f.Thin, &p.ThinLower, &p.Hair,
		&p.ETerminalTip, &p.ATailTipThick, &p.TTipThick, &p.SArcThick, &p.SUpperArcThick,
		&p.SBeakArc, &p.SSerifThick, &p.GLinkThick, &p.GLoopTopThick,
		&p.ZUpperBeakThick, &p.ZLowerBeakThick, &p.SerifThick, &p.DiagVertexFlat,
		&p.EBarThick)
	mul(f.Ball, &p.BallDiameter, &p.GEarBall, &p.FSmallBall)
	mul(f.Join, &p.GEarThick, &p.FSmallStalk, &p.ArchThinJoin, &p.BowlJoinThick)
	mul((f.Ball+f.Thin)/2, &p.BallStalk)
	p.DotDiameter = 2 * whole(base.DotDiameter*f.Dot/2)
	mul(f.Jut, &p.SerifJut, &p.BracketReach, &p.SerifJutInner, &p.FFootRight, &p.RFootRight,
		&p.DiagOverThick, &p.DiagOverThin, &p.XOverThick, &p.XOverThin, &p.KOverArm, &p.KOverLeg)

	// The edges of the hook of f leave the stem lower by the growth of the
	// ball, as in the bold.
	add(dBall, &p.FInnerDrop, &p.FOuterDrop)
	// The end of the ear of g keeps its white, as in the bold.
	p.GEarReach = whole(base.GEarReach*f.Counter + grow(base.GEarBall, f.Ball))

	// Widths.
	rw := f.RoundWidth
	mul(f.Counter, &p.NCounter, &p.MCounter, &p.UCounter)
	widen(rw, 2*dR, 2*base.CurveLower, &p.OBowlWidth, &p.EBowlWidth, &p.CBowlWidth,
		&p.GBowlWidth, &p.GLoopWidth, &p.SLowerWidth, &p.SUpperWidth)
	for _, b := range []*design.Bowl{&p.DBowl, &p.BBowl, &p.PBowl, &p.QBowl, &p.ABowl} {
		widen(rw, dR, base.CurveLower, &b.Width)
	}
	widen(f.Counter, dBall, base.BallDiameter, &p.RReach)
	mul(f.Counter, &p.FReach, &p.TReach, &p.JReach, &p.YReach, &p.FBarRight, &p.TBarRight)
	widen(rw, dS+dH, base.Stem+base.Hair, &p.VInk, &p.XInk)
	widen(rw, 2*dS+2*dH, 2*base.Stem+2*base.Hair, &p.WInk)
	widen(rw, grow(base.ZDiag, f.Stem), base.ZDiag, &p.ZInk, &p.ZInkTop)
	widen(rw, grow(base.KLeg, f.Stem)+dH, base.KLeg+base.Hair, &p.KReach)

	// Side spaces and the word space.  A side at a round gains RoundSide of
	// the units which the side of a stem gains.
	gain := f.RoundSide * (f.Side - 1) * (base.SideStemLeft + base.SideStemRight) / 2
	mul(f.Side, &p.SideStemLeft, &p.SideStemRight, &p.DSideRight, &p.SideOpenRight,
		&p.BPSideLeft, &p.QSideRight, &p.RSideLeft, &p.RSideRight,
		&p.DiagSideLeft, &p.DiagSideRight, &p.ZSideLeft, &p.ZSideRight, &p.KSideRight,
		&p.FSideRight, &p.TSideRight)
	add(gain, &p.SideRoundLeft, &p.SideRoundRight, &p.DQSideLeft, &p.BPSideRight,
		&p.CSideLeft, &p.CSideRight, &p.ASideLeft, &p.SSideLeft, &p.SSideRight,
		&p.GSideLeft, &p.GSideRight)
	mul(f.Space, &p.SpaceAdvance)

	// The thin strokes thicken into the counters; the tail of j deepens by the
	// weight added to its thin stroke, as in the bold.  The loop of g keeps
	// its depth, as in the bold: it hangs no lower than the descender of p.
	add(grow(base.ThinLower, f.Thin), &p.JDepth)

	d.caps(&p, base)
	d.figures(&p, base)
	d.signs(&p, base)
	d.diagSerifs(&p, base)
	d.kerning(&p)
	d.brackets(&p)
	return p
}

// BracketRiseMin is the least rise of the bracket of a serif over the tip, in
// units: the height at which the bracket leaves the stem less the thickness of
// the tip.  Below it the brackets of the serifs of the diagonals have no
// solution (the construction needs a rise above zero for their extreme), so
// that a heavier tip lifts the bracket.
const BracketRiseMin = 14

// brackets lifts the brackets of the stems where the heavier tips of the
// serifs would leave them a rise below BracketRiseMin.
func (d deriver) brackets(p *design.Params) {
	p.BracketHeight = math.Max(p.BracketHeight, p.SerifThick+BracketRiseMin)
	c := &p.Caps
	c.BracketHeight = math.Max(c.BracketHeight, c.SerifThick+BracketRiseMin)
}

// kerning scales the amounts of the kerning model: the soft limit and the
// largest of the negative kerns, and the allowances of the white of a pair.
// The floor and the clearances of the dashes are distances between outlines
// and stay.
func (d deriver) kerning(p *design.Params) {
	k := &p.Kern
	mul(d.f.Kern, &k.Soft, &k.MaxNegative)
}

// diagSerifs sets the overhangs of the serifs of x, k and the leg of R as
// the bold does: the overhang of the base times the factor of the serifs,
// but with a flat of at least design.DiagBracketFlatMin beside the tip.
func (d deriver) diagSerifs(p *design.Params, base design.Params) {
	for _, s := range []struct {
		v          *float64
		over, lean float64
	}{
		{&p.XOverThick, base.XOverThick, design.XLeanThick(*p)},
		{&p.XOverThin, base.XOverThin, design.XLeanThin(*p)},
		{&p.KOverArm, base.KOverArm, design.KArmLean(*p)},
		{&p.KOverLeg, base.KOverLeg, design.KLegLean(*p)},
	} {
		*s.v = math.Round(math.Max(d.f.Jut*s.over, design.DiagBracketFlatMin+p.SerifThick*math.Abs(s.lean)))
	}
	br := design.CapDiagBracket(*p)
	b, rb := &p.Caps.CapBowls, base.Caps.CapBowls
	for _, s := range []struct {
		v    *float64
		over float64
	}{{&b.RLegSerifLeft, rb.RLegSerifLeft}, {&b.RLegSerifRight, rb.RLegSerifRight}} {
		*s.v = math.Round(math.Max(d.f.Jut*s.over, design.DiagBracketFlatMin+math.Max(br.Reach, br.ReachAcute)))
	}
}

// caps applies the factors to the capitals.
func (d deriver) caps(p *design.Params, base design.Params) {
	f := d.f
	grow := func(w, k float64) float64 { return w * (k - 1) }
	c, rc := &p.Caps, base.Caps
	g, b, dg := &c.CGSJQ, &c.CapBowls, &p.CapDiag
	rd := base.CapDiag

	dS := grow(rc.Stem, f.CapStem)
	dR := grow(rc.Round, f.CapRound)
	dThick := grow(rd.Thick, f.CapStem)
	dThin := grow(rd.Thin, f.Thin)

	mul(f.CapStem, &c.Stem, &dg.Thick, &dg.WThick, &dg.XThick, &dg.MThick, &dg.NThick, &dg.KLeg,
		&dg.ZDiag, &dg.MStem, &b.RLeg)
	mul(f.CapRound, &c.Round, &b.BowlRound, &b.BUpperRound, &b.BLowerRound, &b.RBowlRound,
		&g.SSpineThick, &g.SSideThick)
	mul(f.Thin, &c.RoundThin, &c.Bar, &c.TBar, &c.SerifThick, &c.ArmSerifThick,
		&g.BeakArc, &g.CTailCut, &g.SArcThick, &g.SUpperArcThick, &g.QTailTip,
		&b.UThin, &dg.Thin, &dg.ThinStem, &dg.VertexFlat, &dg.ApexFlat)
	mul(f.Ball, &g.JBall)
	// The tail of C and the dollar group follow the signs at the masters; the
	// bold gives them the lighter factor Light.
	mul(f.Sign, &g.CTailArc)
	mul(f.Jut, &c.SerifJut, &c.BracketReach, &g.GSerifLeft, &g.GSerifRight, &g.JHeadRight,
		&dg.OverThick, &dg.OverThin, &dg.KOverLeg, &dg.KOverArm,
		&b.RLegSerifLeft, &b.RLegSerifRight)

	rw := f.RoundWidth
	mul(f.Counter, &c.HCounter)
	widen(rw, 2*dR, 2*rc.Round, &c.OWidth, &g.SLowerWidth, &g.SUpperWidth, &g.BeakX)
	mul(f.Counter, &c.ETopArm, &c.EMiddleArm, &c.EBottomArm, &c.FTopArm, &c.FMiddleArm, &c.LArm, &c.TArm)
	widen(rw, dR, rc.Round, &b.BUpper, &b.BLower, &b.PWidth, &b.RWidth, &b.DWidth)
	widen(f.Counter, dS, rc.Stem, &g.JReach)
	widen(rw, dThick+dThin, rd.Thick+rd.Thin, &dg.AInk, &dg.VInk, &dg.XInk, &dg.YInk)
	widen(rw, 2*dThick+2*dThin, 2*rd.Thick+2*rd.Thin, &dg.WInk)
	widen(rw, grow(rd.ZDiag, f.CapStem), rd.ZDiag, &dg.ZInk, &dg.ZInkTop)
	widen(rw, dS+grow(rd.KLeg, f.CapStem), rc.Stem+rd.KLeg, &dg.KInk)
	widen(rw, 2*grow(rd.ThinStem, f.Thin)+grow(rd.MThick, f.CapStem)+dThin,
		2*rd.ThinStem+rd.MThick+rd.Thin, &dg.MInk)

	gain := f.RoundSide * (f.Side - 1) * (rc.SideStemLeft + rc.SideStemRight) / 2
	mul(f.Side, &c.SideStemLeft, &c.SideStemRight,
		&c.SideArmE, &c.SideArmF, &c.SideArmL, &c.SideT,
		&g.GSideRight, &b.BowlSideLeft, &b.RSideRight)
	add(gain, &c.SideRoundLeft, &c.SideRoundRight,
		&g.CSideRight, &g.SSideLeft, &g.SSideRight, &g.JSideLeft,
		&b.BowlSideRight, &b.BSideRight, &b.DSideRight)
	for _, s := range []*design.CapSides{&dg.SideA, &dg.SideV, &dg.SideW, &dg.SideX, &dg.SideY,
		&dg.SideZ, &dg.SideK, &dg.SideM, &dg.SideN} {
		mul(f.Side, &s.Left, &s.Right)
	}
}

// figures applies the factors to the figures, which share one advance.
func (d deriver) figures(p *design.Params, base design.Params) {
	f := d.f
	fg, rf := &p.Figures, base.Figures
	dR := rf.Round * (f.Round - 1)
	mul(f.Stem, &fg.Stem, &fg.EightGap)
	// The beaks at the ends of the base of 2 and of the bar of 7 and the left
	// end of the base of 2 follow the weight of the bars, as in the bold.
	dHeavy := rf.Heavy * (f.Round - 1)
	add(dHeavy/2, &fg.TwoRise, &fg.SevenDrop)
	add(dHeavy, &fg.TwoBaseEnd)
	mul(f.Round, &fg.Heavy, &fg.Round, &fg.Bowl, &fg.ThreeUpperBowl, &fg.TwoNeckThick,
		&fg.SixStemThick, &fg.SevenTopThick, &fg.SevenFoot, &fg.EightLL, &fg.EightLR,
		&fg.EightUL, &fg.EightUR)
	mul(f.Thin, &fg.Thin, &fg.OneFlagThick, &fg.TwoSerifThick, &fg.FiveStroke, &fg.SixBowlTopThin,
		&fg.SixTopThin, &fg.SevenSerifThick, &fg.FourDiag, &fg.FourBar, &fg.EightJoin)
	mul((f.Ball+f.Thin)/2, &fg.CurlStalk)
	mul(f.Ball, &fg.Ball, &fg.CurlNeck)
	mul(f.Jut, &fg.OneFoot, &fg.FourFoot)
	rw := f.RoundWidth
	for i := range fg.Ink {
		if fg.Ink[i] != 0 {
			widen(rw, 2*dR, 2*rf.Round, &fg.Ink[i])
		}
	}
	widen(rw, 2*dR, 2*rf.Round, &fg.ThreeUpperWidth, &fg.ThreeUpperRight,
		&fg.EightUpperWidth, &fg.SixArcWidth)
	d.figureLengths(&p.Figures, base.Figures)
	d.oldFigures(&p.Figures, base.Figures)
	mul(f.Figure, &fg.Advance)
	dBall := rf.Ball * (f.Ball - 1)
	add(dBall/2, &fg.CurlHeight, &fg.ThreeLowerLeft)
	// The ball of 6 and 9 stands further in than the ink right by half the
	// change of its diameter, so that the spiral which winds into it leaves
	// the circle at the same place of the shape at every size.
	add(dBall, &fg.SixBallIn)
}

// signs applies the factors to the punctuation, the symbols and the accents.
func (d deriver) signs(p *design.Params, base design.Params) {
	f := d.f
	q, s, a := &p.Punct, &p.Sym, &p.Acc
	mul(f.Stem, &q.ExclamTopWidth, &q.BracketStem, &q.SlashThick, &q.BarThick,
		&s.SterStem, &s.PctSlash, &s.QStem, &s.AtRing)
	mul(f.Round, &q.ParenThick, &s.BraceArm, &s.BraceTip, &s.BraceEnd,
		&s.AmpBowlThick, &s.SectHookThick, &s.PctZeroThick)
	mul(f.Sign, &s.DollarSpine, &s.DollarSideThick, &s.EuroThick, &s.AtBowlThick,
		&s.SterBase, &s.AtStem, &s.AmpThick, &s.SectSpine,
		&q.HyphenThick, &q.DashThick, &q.UnderThick, &q.MathThick, &q.LightThick)
	mul(f.Thin, &q.ExclamBottomWidth, &q.CommaTip, &q.ParenEnd, &q.BracketArm,
		&q.StraightBottomWidth, &q.PrimeBottomWidth, &q.AsteriskInner, &q.NotdefThick,
		&s.DegThick, &s.TildeThick, &s.TildeThin, &s.CircThick, &s.GraveTip,
		&s.PctZeroThin, &s.NumStroke, &s.NumBar, &s.DollarArc,
		&s.DollarUpperArc, &s.DollarTip, &s.DollarStroke, &s.SterBar, &s.EuroBar,
		&s.AmpTail, &s.AmpArmThick,
		&a.CircThin, &a.TildeThin, &a.BreveThin, &a.RingThin,
		&a.OgoNeck, &a.OgoThin, &a.OgoTip, &a.AcuteTip, &a.DblTip)
	// The strokes of the accents take the factor of the stems.
	mul(f.Stem, &a.CircThick, &a.TildeThick, &a.MacronThick, &a.BreveThick, &a.RingThick,
		&a.CedThick, &a.OgoThick)
	mul(f.Ball, &q.CommaHead, &q.StraightTopWidth, &q.PrimeTopWidth, &q.AsteriskOuter,
		&s.GraveHead, &a.AcuteHead, &a.DblHead)
	mul(f.MarkWidth, &a.AcuteWidth, &a.CircWidth, &a.TildeWidth, &a.DiaPitch,
		&a.DiaPitchNarrow, &a.MacronWidth, &a.MacronWidthCap, &a.BreveWidth,
		&a.DblWidth, &a.DblPitch)
	mul(f.HyphenWidth, &q.HyphenLength)
	mul(f.SignWidth, &q.MathWidth, &q.MathAngleWidth)
}

// figureLengths makes the lengths of the parts of the figures which are
// measured from the ink left follow the width of the ink, which fg has
// already.  The base of 2 ends where its bowl does, so it grows with the
// ink; the stem of 4 keeps its place in the ink, which the lean of the
// diagonal sets, so that the bar beyond the stem does not take all of the
// growth.
func (d deriver) figureLengths(fg *design.Figures, rf design.Figures) {
	fg.TwoBase = math.Round(rf.TwoBase + fg.Ink[2] - rf.Ink[2])
	fg.TwoDiagFoot = math.Round(rf.TwoDiagFoot * fg.Ink[2] / rf.Ink[2])
	fg.FiveFlag = math.Round(rf.FiveFlag + fg.Ink[5] - rf.Ink[5])
	fg.SevenFootX = math.Round(rf.SevenFootX * fg.Ink[7] / rf.Ink[7])

	reach := (rf.Height-rf.FourBarLow)*math.Tan(rf.FourAngle*math.Pi/180) + rf.FourTopFlat
	reach *= fg.Ink[4] / rf.Ink[4]
	fg.FourAngle = math.Atan((reach-rf.FourTopFlat)/(rf.Height-rf.FourBarLow)) * 180 / math.Pi
}

// oldFigures derives the parameters of the old-style 0, 1 and 2, which the
// lining figures do not share: their strokes follow the factors of the
// lining figures, as in the bold, and the ink of the 2 widens with the ink of
// the lining figures, its base with it.
func (d deriver) oldFigures(fg *design.Figures, rf design.Figures) {
	f := d.f
	o, ro := &fg.Old, rf.Old
	dR := rf.Round * (f.Round - 1)
	mul(f.Round, &o.ZeroRound, &o.TwoHeavy)
	mul(f.Thin, &o.ZeroThin)
	mul(f.Jut, &o.OneFoot)
	mul(f.Ball, &o.TwoBall)
	widen(f.RoundWidth, 2*dR, 2*rf.Round, &o.TwoInk)
	o.TwoBase = math.Round(ro.TwoBase + o.TwoInk - ro.TwoInk)
	dHeavy := o.TwoHeavy - ro.TwoHeavy
	add(dHeavy/2, &o.TwoRise)
	add(dHeavy, &o.TwoBaseEnd)
	add((fg.Thin-rf.Thin)/math.Cos(ro.TwoDiagAngle*math.Pi/180), &o.TwoDiagFoot)
}
