// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// ASCII lists the names of the printable ASCII glyphs, in the order of their
// code points, from space to asciitilde.
var ASCII = []string{
	"space", "exclam", "quotedbl", "numbersign", "dollar", "percent", "ampersand", "quotesingle",
	"parenleft", "parenright", "asterisk", "plus", "comma", "hyphen", "period", "slash",
	"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
	"colon", "semicolon", "less", "equal", "greater", "question", "at",
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M",
	"N", "O", "P", "Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
	"bracketleft", "backslash", "bracketright", "asciicircum", "underscore", "grave",
	"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m",
	"n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z",
	"braceleft", "bar", "braceright", "asciitilde",
}

// A knob makes a glyph wider or narrower: it sets the widths of the glyph in
// p from those of the base parameters b, scaled by k (k = 1 keeps them).
type knob func(p *design.Params, b design.Params, k float64)

// scale returns the knob which scales the parameters which the selectors
// pick.
func scale(sel ...func(p *design.Params) *float64) knob {
	return func(p *design.Params, b design.Params, k float64) {
		for _, s := range sel {
			*s(p) = *s(&b) * k
		}
	}
}

// A fit says how one glyph is made to fit the cell: the ink width it aims at
// and the knob which reaches it, and a tweak of the parameters which is
// applied first.  A glyph without a fit keeps the widths of the regular.
type fit struct {
	ink   float64
	knob  knob
	tweak func(p *design.Params, r Rules)
}

// fits holds the fit of each glyph which is made to fit the cell by its
// widths.  The ink widths are in units.
var fits = map[string]fit{
	"n": {440, scale(func(p *design.Params) *float64 { return &p.NCounter }), innerTweak},
	"h": {440, scale(func(p *design.Params) *float64 { return &p.NCounter }), innerTweak},
	"u": {440, scale(func(p *design.Params) *float64 { return &p.UCounter }), innerTweak},
	"m": {CellInk, scale(func(p *design.Params) *float64 { return &p.MCounter }), mTweak},
	"o": {404, scale(func(p *design.Params) *float64 { return &p.OBowlWidth }), nil},
	"c": {380, scale(func(p *design.Params) *float64 { return &p.CBowlWidth }), nil},
	"e": {400, scale(func(p *design.Params) *float64 { return &p.EBowlWidth }), eTweak},
	"a": {420, scale(func(p *design.Params) *float64 { return &p.ABowl.Width }), aTweak},
	"b": {430, scale(func(p *design.Params) *float64 { return &p.BBowl.Width }, oBowl), bowlTweak},
	"d": {430, scale(func(p *design.Params) *float64 { return &p.DBowl.Width }, oBowl), bowlTweak},
	"p": {430, scale(func(p *design.Params) *float64 { return &p.PBowl.Width }, oBowl), bowlTweak},
	"q": {430, scale(func(p *design.Params) *float64 { return &p.QBowl.Width }, oBowl), bowlTweak},
	"g": {420, scale(func(p *design.Params) *float64 { return &p.GBowlWidth },
		func(p *design.Params) *float64 { return &p.GLoopWidth }), gTweak},
	"s": {360, scale(func(p *design.Params) *float64 { return &p.SLowerWidth },
		func(p *design.Params) *float64 { return &p.SUpperWidth }), sTweak},
	"r": {403, scale(func(p *design.Params) *float64 { return &p.RReach }), rTweak},
	"t": {400, scale(func(p *design.Params) *float64 { return &p.TBarLeft },
		func(p *design.Params) *float64 { return &p.TBarRight }), tTweak},
	"f": {400, scale(func(p *design.Params) *float64 { return &p.FBarLeft },
		func(p *design.Params) *float64 { return &p.FBarRight },
		func(p *design.Params) *float64 { return &p.FReach }), fTweak},
	"i": {330, scale(func(p *design.Params) *float64 { return &p.SerifJut }), nil},
	"l": {330, scale(func(p *design.Params) *float64 { return &p.SerifJut }), nil},
	"j": {380, scale(func(p *design.Params) *float64 { return &p.JReach },
		func(p *design.Params) *float64 { return &p.SerifJut }), nil},
	"k": {440, scale(func(p *design.Params) *float64 { return &p.KReach }), kTweak},
	"v": {450, scale(func(p *design.Params) *float64 { return &p.VInk }), diagTweak},
	"y": {460, scale(func(p *design.Params) *float64 { return &p.VInk }), yTweak},
	"x": {450, xKnob, xTweak},
	"w": {CellInk, scale(func(p *design.Params) *float64 { return &p.WInk }), wTweak},
	"z": {390, scale(func(p *design.Params) *float64 { return &p.ZInk },
		func(p *design.Params) *float64 { return &p.ZInkTop }), nil},

	"H": {440, scale(func(p *design.Params) *float64 { return &p.Caps.HCounter }), capTweak},
	"N": {440, scale(func(p *design.Params) *float64 { return &p.Caps.HCounter }), nCapTweak},
	"U": {440, scale(func(p *design.Params) *float64 { return &p.Caps.HCounter }), capTweak},
	"O": {430, scale(func(p *design.Params) *float64 { return &p.Caps.OWidth }), capTweak},
	"Q": {430, scale(func(p *design.Params) *float64 { return &p.Caps.OWidth },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.QTailStart },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.QTailJoin },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.QTailEnd }), qCapTweak},
	"C": {410, scale(func(p *design.Params) *float64 { return &p.Caps.OWidth },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.BeakX },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.CTailReach }), capTweak},
	"G": {420, scale(func(p *design.Params) *float64 { return &p.Caps.OWidth },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.BeakX }), gCapTweak},
	"D": {420, scale(func(p *design.Params) *float64 { return &p.Caps.CapBowls.DWidth }), capTweak},
	"B": {410, scale(func(p *design.Params) *float64 { return &p.Caps.CapBowls.BUpper },
		func(p *design.Params) *float64 { return &p.Caps.CapBowls.BLower }), capTweak},
	"P": {410, scale(func(p *design.Params) *float64 { return &p.Caps.CapBowls.PWidth }), capTweak},
	"R": {440, scale(func(p *design.Params) *float64 { return &p.Caps.CapBowls.RLegTop },
		func(p *design.Params) *float64 { return &p.Caps.CapBowls.RLegFoot }), rCapTweak},
	"E": {400, scale(func(p *design.Params) *float64 { return &p.Caps.ETopArm },
		func(p *design.Params) *float64 { return &p.Caps.EMiddleArm },
		func(p *design.Params) *float64 { return &p.Caps.EBottomArm }), capTweak},
	"F": {400, scale(func(p *design.Params) *float64 { return &p.Caps.FTopArm },
		func(p *design.Params) *float64 { return &p.Caps.FMiddleArm }), capTweak},
	"L": {390, scale(func(p *design.Params) *float64 { return &p.Caps.LArm }), capTweak},
	"T": {440, scale(func(p *design.Params) *float64 { return &p.Caps.TArm }), capTweak},
	"S": {380, scale(func(p *design.Params) *float64 { return &p.Caps.CGSJQ.SLowerWidth },
		func(p *design.Params) *float64 { return &p.Caps.CGSJQ.SUpperWidth }), capTweak},
	"J": {380, scale(func(p *design.Params) *float64 { return &p.Caps.CGSJQ.JReach }), capTweak},
	"I": {380, scale(func(p *design.Params) *float64 { return &p.Caps.SerifJut }), nil},
	"A": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.AInk }), capTweak},
	"V": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.VInk }), capTweak},
	"W": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.WInk }), wCapTweak},
	"X": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.XInk }), capTweak},
	"Y": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.YInk }), capTweak},
	"Z": {400, scale(func(p *design.Params) *float64 { return &p.CapDiag.ZInk },
		func(p *design.Params) *float64 { return &p.CapDiag.ZInkTop }), capTweak},
	"K": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.KInk }), kCapTweak},
	"M": {CellInk, scale(func(p *design.Params) *float64 { return &p.CapDiag.MInk }), mCapTweak},

	"bullet":     {0, nil, bulletTweak},
	"openbullet": {0, nil, bulletTweak},

	"plus": {422, scale(func(p *design.Params) *float64 { return &p.Punct.MathWidth }), nil},
	"divide": {422, scale(func(p *design.Params) *float64 { return &p.Punct.MathWidth }),
		divideTweak},
	"equal":   {410, scale(func(p *design.Params) *float64 { return &p.Punct.MathWidth }), nil},
	"less":    {380, scale(func(p *design.Params) *float64 { return &p.Punct.MathAngleWidth }), nil},
	"greater": {380, scale(func(p *design.Params) *float64 { return &p.Punct.MathAngleWidth }), nil},
	"numbersign": {430, scale(func(p *design.Params) *float64 { return &p.Sym.NumInk },
		func(p *design.Params) *float64 { return &p.Sym.NumPitch }), nil},
	"percent": {PctInk, scale(func(p *design.Params) *float64 { return &p.Sym.PctInk },
		func(p *design.Params) *float64 { return &p.Sym.PctZeroW }), pctTweak},
	"ampersand": {450, scale(func(p *design.Params) *float64 { return &p.Sym.AmpInk }), ampTweak},
	"at": {CellInk, scale(func(p *design.Params) *float64 { return &p.Sym.AtInk },
		func(p *design.Params) *float64 { return &p.Sym.AtBowlW }), atTweak},
	"asciicircum":     {400, scale(func(p *design.Params) *float64 { return &p.Sym.CircWidth }), nil},
	"asciitilde":      {420, scale(func(p *design.Params) *float64 { return &p.Sym.TildeWidth }), nil},
	"three":           {0, nil, threeTweak},
	"six":             {0, nil, sixTweak},
	"nine":            {0, nil, sixTweak},
	"uni00B3":         {0, nil, superThreeTweak},
	"yen":             {0, nil, yenTweak},
	"uni018F":         {410, scale(func(p *design.Params) *float64 { return &p.Caps.OWidth }), capTweak},
	"one":             {0, nil, oneTweak},
	"colon":           {0, nil, roomyColon},
	"ordfeminine":     {0, nil, aTweak},
	"uni203D":         {0, nil, interroTweak},
	"uni2E18":         {0, nil, interroTweak},
	"dollar.oldstyle": {0, nil, dollarTweak},
	"semicolon":       {0, nil, roomyColon},
	"emdash":          {CellInk, scale(func(p *design.Params) *float64 { return &p.Punct.EmLength }), nil},
	"uni2015":         {CellInk, scale(func(p *design.Params) *float64 { return &p.Punct.EmLength }), nil},
	"underscore":      {510, scale(func(p *design.Params) *float64 { return &p.Punct.UnderLength }), nil},
}

// boldInks are the ink widths of the bold where they differ from those of
// fits: the letters with two stems or a stem and a diagonal take the width
// of the cell, which their heavy strokes need for their counters.
var boldInks = map[string]float64{
	"n": CellInk, "h": CellInk, "u": CellInk, "k": CellInk, "x": CellInk,
}

// oBowl selects the width of o, whose half is the free side of the bowls of
// b, d, p and q: it narrows with the bowl, so that the connection to the
// stem keeps its run.
func oBowl(p *design.Params) *float64 { return &p.OBowlWidth }

// bowlTweak makes the free side of the bowls of b, d, p and q 0.9 of the o
// before the fit scales both, so that the connections to the stem are long
// enough to take the curvature of the free side at the top and the bottom.
func bowlTweak(p *design.Params, r Rules) {
	p.OBowlWidth = whole(p.OBowlWidth * 0.9)
}

// tTweak lengthens the tail of t by a fixed share and raises its tip with
// it, so that the tail curls up from the stem without a flat valley; the
// crossbar then fills the cell.
func tTweak(p *design.Params, r Rules) {
	p.TReach = whole(p.TReach * 1.2)
	p.TTipHeight = 150
	p.TTipScale = 1.6
}

// sTweak sets the arcs of s at the end of its spine to 50 and 54, the
// heaviest at which they join the narrowed spine without jumps of
// curvature.
func sTweak(p *design.Params, r Rules) {
	p.SArcThick, p.SUpperArcThick = 50, 54
}

// mTweak narrows the three stems and shortens the serifs of m, which has
// three stems and two counters in one cell; the brackets of its short serifs
// are those at which its edges run without short pieces.  Each arch is the
// arch of n for a counter MArchWidth wide, compressed in x into the narrow
// counter of m, so that it keeps the round top of n and its stroke grows
// steadily from the branch to the stem.  With stems heavier than MArchStem
// (the bold, and the small letters, which are drawn with heavier stems) m
// keeps the arch of the regular's code with its peak near the next stem.
func mTweak(p *design.Params, r Rules) {
	p.Stem = whole(p.Stem * 0.86)
	p.AscenderStem = p.Stem
	p.SerifJut = whole(p.SerifJut * 0.55)
	p.SerifJutInner = whole(p.SerifJutInner * 0.4)
	p.BracketReach = whole(math.Min(p.BracketReach, p.SerifJutInner*0.4))
	if p.Stem > MArchStem {
		// The counters are too narrow for the compressed arch.
		p.ArchPeak = 0.8
		return
	}
	p.ArchPeak = 0.7
	p.MArchWidth = MArchWidth
}

// MArchWidth is the width of the counter of the arch of n from which the
// arches of m are made (mTweak): about that of the n of the regular.
// MArchStem is the heaviest stem of m for which they are made so.
const (
	MArchWidth = 148
	MArchStem  = 70
)

// eTweak rounds the eye of e: its bar is thick and sits high, and the eye
// above it is low, so that with the squareness of the regular the stroke
// is thinner at the two shoulders than at the top.
func eTweak(p *design.Params, r Rules) {
	p.EEyeSuperness = 0.72
}

// capTweak shortens the serifs of the capitals, which stand closer in the
// cell than in the regular.
func capTweak(p *design.Params, r Rules) {
	c := &p.Caps
	c.SerifJut = whole(c.SerifJut * 0.42)
	c.BracketReach = whole(c.BracketReach * 0.42)
	d := &p.CapDiag
	d.OverThick = whole(d.OverThick * 0.6)
	d.OverThin = whole(d.OverThin * 0.6)
}

// divideTweak gives the dots of ÷ the diameter DivideDot, in the bold as
// much larger as the dots of the bold are than those of the regular.
func divideTweak(p *design.Params, r Rules) {
	k := p.DotDiameter / paramsOf(regularOf(r)).DotDiameter
	p.DotDiameter = whole(DivideDot * k)
}

// DivideDot is the diameter of the dots of ÷.
const DivideDot = 120

// aTweak moves the ball of a in the bold by BoldABall to the left, away
// from the top of the heavier bowl, and lowers the notch below the bowl
// (ANotch).
func aTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.AArcReach -= BoldABall
	}
	p.ABowl.NotchLower = whole(p.ABowl.NotchLower * ANotch)
}

// ANotch lowers the notch where the outer edge of the bowl of a meets the
// stem, which the narrow bowl of the cell makes a slit.
const ANotch = 0.5

// BoldABall is how far the bold moves the ball of a to the left.
const BoldABall = 18.0

// innerTweak shortens the inner foot serifs of n, h and u, whose counter is
// narrower than in the regular, to InnerJut of their length, or BoldInnerJut
// in the bold, whose heavy stems leave the counter narrower still.
func innerTweak(p *design.Params, r Rules) {
	k := InnerJut
	if r.Bold {
		k = BoldInnerJut
	}
	p.SerifJutInner = whole(p.SerifJutInner * k)
	p.BracketReach = whole(math.Min(p.BracketReach, p.SerifJutInner*0.625))
}

// InnerJut and BoldInnerJut are the shares of the inner foot serifs of n, h
// and u which the regular and the bold keep (innerTweak).
const (
	InnerJut     = 0.75
	BoldInnerJut = 0.5
)

// diagTweak shortens the head serifs of v and y in the bold (BoldDiagJut),
// whose heavy diagonals leave little room between the serifs at the
// x-height.
func diagTweak(p *design.Params, r Rules) {
	if !r.Bold {
		return
	}
	p.DiagOverThick = whole(p.DiagOverThick * BoldDiagJut)
	p.DiagOverThin = whole(p.DiagOverThin * BoldDiagJut)
}

// BoldDiagJut is the share of the head serifs of v and y which the bold
// keeps.
const BoldDiagJut = 0.7

// yTweak is diagTweak with the inner head serifs of y shortened (InnerOver).
func yTweak(p *design.Params, r Rules) {
	diagTweak(p, r)
	p.InnerOver = math.Min(InnerOver, p.DiagOverThick)
}

// InnerOver is the overhang of the inner head serifs of x and y, which face
// each other across the narrow top of the letter.
const InnerOver = 40.0

// gTweak gives the link of g the weight of the thin strokes of the bowl.
func gTweak(p *design.Params, r Rules) {
	p.GLinkThick = p.ThinLower
}

// interroTweak gives the ball of the hook of the bold ‽ and ⸘
// BoldInterroBall of its diameter: at its full size it leaves too little
// white between itself and the stem, which is as wide as the foot of the
// exclamation mark.
func interroTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.BallDiameter = whole(p.BallDiameter * BoldInterroBall)
	}
}

// BoldInterroBall is the diameter of the ball of the bold ‽ and ⸘ over
// that of the question mark.
const BoldInterroBall = 0.92

// dollarTweak gives the strokes of the old-style dollar of the bold
// BoldDollarStroke of their weight: at their full weight the right one
// meets the upper terminal of the S.
func dollarTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.Sym.DollarStroke = whole(p.Sym.DollarStroke * BoldDollarStroke)
	}
}

// BoldDollarStroke is the weight of the strokes of the bold old-style
// dollar over that of the dollar.
const BoldDollarStroke = 0.7

// kTweak gives the leg of the bold k BoldKLeg of its weight and lowers the
// junction by BoldKJunction, and xTweak gives the thick diagonal of the bold
// x BoldDiagonal of its weight: at the weight of the stems the leg of k runs
// into the stem below the arm, and the serifs of x meet at the x-height.
// The serifs of both keep their overhang (topOver).
func kTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.KLeg = whole(p.KLeg * BoldKLeg)
		p.KJunction = whole(p.KJunction * BoldKJunction)
	}
	topOver(&p.KOverArm, design.KArmLean(*p), p.SerifThick)
	topOver(&p.KOverLeg, design.KLegLean(*p), p.SerifThick)
}

func xTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.XThick = whole(p.XThick * BoldDiagonal)
	}
	p.InnerOver = math.Min(InnerOver, p.XOverThick)
}

// BoldDiagonal is the weight of the thick diagonals of k and x of the bold
// over that of the stems.
const BoldDiagonal = 0.85

// BoldKJunction is the height of the junction of the arm and the leg of the
// bold k over that of the regular: lower, so that the leg leaves the arm
// and not the stem.
const BoldKJunction = 0.96

// BoldKLeg is the weight of the leg of the bold k over that of the stems:
// lighter than the diagonal of x, since the leg leaves room for the white
// between it and the stem.
const BoldKLeg = 0.75

// xKnob widens x by XInk; its serifs keep their overhang where they face
// the ink (topOver).
func xKnob(p *design.Params, b design.Params, k float64) {
	p.XInk = b.XInk * k
	topOver(&p.XOverThick, design.XLeanThick(*p), p.SerifThick)
	topOver(&p.XOverThin, design.XLeanThin(*p), p.SerifThick)
}

// topOver lengthens the overhang over of the serifs of a diagonal leaning
// by lean, measured at the face of the serif which meets the diagonal, so
// that the serif overhangs the edge by DiagTopOver at least at its other
// face, where the diagonal leans over it: a serif as thick as the heavy
// slabs of the bold on a steep diagonal would otherwise end inside the
// edge there.
func topOver(over *float64, lean, thick float64) {
	if m := math.Ceil(math.Abs(lean)*thick + DiagTopOver); *over < m {
		*over = m
	}
}

// DiagTopOver is the least overhang of a serif of a diagonal at its face
// away from the diagonal.
const DiagTopOver = 4.0

// diagCapTweak is capTweak with lighter diagonals, for the capitals with
// two or more diagonals or a diagonal between stems.
func diagCapTweak(p *design.Params, r Rules) {
	capTweak(p, r)
	d := &p.CapDiag
	for _, v := range []*float64{&d.Thick, &d.WThick, &d.MThick, &d.NThick, &d.KLeg, &d.Thin, &d.ThinStem, &d.MStem} {
		*v = whole(*v * 0.85)
	}
}

// ampTweak shortens the serifs of the arm of the ampersand and lowers the
// arm, so that the arm keeps its white against the diagonal when the
// ampersand is narrowed to two thirds of its width.
func ampTweak(p *design.Params, r Rules) {
	p.Sym.AmpSerifLeft = 30
	p.Sym.AmpSerifRight = 30
	p.Sym.AmpArm = 360
	p.Sym.AmpThick = whole(p.Sym.AmpThick * 0.82)
	p.Sym.AmpBowlThick = whole(p.Sym.AmpBowlThick * 0.82)
}

// superThreeTweak thins the thin strokes of ³ to 44, the most at which its
// construction reaches the tip of the wedge.
func superThreeTweak(p *design.Params, r Rules) {
	p.Figures.Thin = math.Min(p.Figures.Thin, 44)
}

// threeTweak thins the thin strokes of 3 a little below those of the other
// figures: its construction reaches the tip of the wedge with the inner edge
// of the stalk only up to about 62, and is fair up to 59.
func threeTweak(p *design.Params, r Rules) {
	p.Figures.Thin = math.Min(p.Figures.Thin, 59)
}

// atTweak lightens the ring of the at sign in the bold, which leaves the
// bowl room inside it in the cell.
func atTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.Sym.AtRing = whole(p.Sym.AtRing * 0.9)
	}
}

// PctInk is the ink width of the percent sign.
const PctInk = 450

// pctTweak lightens the sides of the zeros of the percent sign, as far as
// the zeros, narrowed to the cell, keep a counter as wide as the thinnest
// stroke of the letters (ThinLower), so that they read as rings.
func pctTweak(p *design.Params, r Rules) {
	s := &p.Sym
	zero := s.PctZeroW * PctInk / s.PctInk
	s.PctZeroThick = math.Min(s.PctZeroThick, math.Floor((zero-p.ThinLower)/2))
}

// sixTweak gives the bold 6 and 9 the head of the bold roman, a large ball
// on a thin neck: it thins the stroke at the top of 6 and the bottom of 9
// and enlarges the ball.  (Their construction runs the inner edge of the
// stem into the arch only for a stroke up to about 82 there.)
func sixTweak(p *design.Params, r Rules) {
	if r.Bold {
		p.Figures.SixTopThin = math.Min(p.Figures.SixTopThin, 66)
		p.Figures.Ball = 126
	}
}

// yenTweak makes the ink of the yen sign 450 wide, which is the advance of
// the figures that its construction takes for its width, and shortens the
// serifs of its Y as those of the capitals.
func yenTweak(p *design.Params, r Rules) {
	capTweak(p, r)
	p.Figures.Advance = 450
}

// rCapTweak gives R the bowl of the fitted P, in the proportion of the
// regular, so that the leg alone fits the ink to the cell; the narrow bowl
// runs straight over a shorter run and the leg starts nearer the bowl, the
// values at which the bowl and the foot of the leg run without jumps and
// short pieces.
func rCapTweak(p *design.Params, r Rules) {
	reg := r.base().Caps.CapBowls
	fp := fitP(*p, r).Params.Caps.CapBowls.PWidth
	capTweak(p, r)
	b := &p.Caps.CapBowls
	b.RWidth = whole(fp * reg.RWidth / reg.PWidth)
	b.BowlFlat = 0.12
	b.RLegTop = 80
	// The foot serif of the leg is shortened as the serifs of the stems
	// are, to the length at which the leg runs into it without a jump.
	b.RLegSerifLeft, b.RLegSerifRight = 40, 40
}

// fitP is Fit for P, set by init, which breaks the cycle of fits and Fit.
var fitP func(b design.Params, r Rules) Glyph

func init() { fitP = func(b design.Params, r Rules) Glyph { return Fit("P", b, r) } }

// nCapTweak lightens the diagonal of N as diagCapTweak does.
func nCapTweak(p *design.Params, r Rules) {
	diagCapTweak(p, r)
	// The diagonal leaves the left stem half a thin stem further in than in
	// the regular, so that with the shorter serifs its top stays on the stem.
	p.CapDiag.NShift = 0.5
}

// mCapTweak raises the vertex of M to 0.30 of the cap height, the median of
// the measured faces, which keeps the white between the diagonals and the stems open
// in the narrow cell.
func mCapTweak(p *design.Params, r Rules) {
	diagCapTweak(p, r)
	p.CapDiag.MHeight = whole(0.30 * p.CapHeight)
	d := &p.CapDiag
	d.MThick = whole(d.MThick * mCapLight)
	d.MStem = whole(d.MStem * mCapLight)
}

// mCapLight lightens the thick diagonal and the thick stem of M further,
// so that its ink is about that of H: four strokes meet in one cell.
const mCapLight = 0.88

// gCapTweak gives G a longer serif into the counter on a higher stem, so
// that G does not read as C at small sizes.
func gCapTweak(p *design.Params, r Rules) {
	capTweak(p, r)
	g := &p.Caps.CGSJQ
	g.GSerifLeft = 130
	if r.Bold {
		// The heavier bowl and stem of the bold leave less room in the
		// counter.
		g.GSerifLeft = 60
	}
	g.GStemTop = whole(0.48 * p.CapHeight)
	// The serifs of the short stem form a bar as heavy as those of E, F
	// and H.
	p.Caps.SerifThick = p.Caps.Bar
}

// qCapTweak gives the tail of Q the weight of the thin strokes of the
// capitals at its join (QTailWide) and its end, and ends it QTailRaise of
// its depth below the baseline.
func qCapTweak(p *design.Params, r Rules) {
	capTweak(p, r)
	g := &p.Caps.CGSJQ
	g.QTailTip = p.Caps.RoundThin
	g.QTailJoin = whole(g.QTailStart + (g.QTailJoin-g.QTailStart)*QTailWide)
	g.QTailDepth = whole(g.QTailDepth * QTailRaise)
}

// QTailWide widens the join of the tail of Q to the bowl, QTailRaise is
// the share of its depth which the tail keeps.
const (
	QTailWide  = 1.4
	QTailRaise = 0.75
)

// wCapTweak lowers the middle apex of W to WApex of the cap height.  In the
// bold, whose heavier diagonals close the whites inside the W at that
// apex, the apex stands at WBoldApex of the cap height and the diagonals
// are lightened further, the thick ones by WBoldThick and the thin ones by
// WBoldThin, so that the W does not read as V.
func wCapTweak(p *design.Params, r Rules) {
	diagCapTweak(p, r)
	d := &p.CapDiag
	d.WApexHeight = whole(WApex * p.CapHeight)
	if r.Bold {
		d.WApexHeight = whole(WBoldApex * p.CapHeight)
		d.WThick = whole(d.WThick * WBoldThick)
		d.Thin = whole(d.Thin * WBoldThin)
		d.ThinStem = whole(d.ThinStem * WBoldThin)
	}
}

// WApex is the height of the middle apex of W over the cap height.
const WApex = 0.66

// The apex and the lighter diagonals of the W of the bold (wCapTweak).
const (
	WBoldApex  = 0.80
	WBoldThick = 0.80
	WBoldThin  = 0.70
)

// kCapTweak makes the arm and the leg of K steeper, so that they meet in
// front of the stem in the narrow cell.
func kCapTweak(p *design.Params, r Rules) {
	diagCapTweak(p, r)
	p.CapDiag.KArmAngle = 36
	p.CapDiag.KLegAngle = 28
}

// wTweak narrows the strokes of w, which has four diagonals in one cell.
func wTweak(p *design.Params, r Rules) {
	p.Stem = whole(p.Stem * 0.88)
	p.Hair = whole(p.Hair * 0.85)
	p.DiagOverThick = whole(p.DiagOverThick * 0.6)
	p.DiagOverThin = whole(p.DiagOverThin * 0.6)
}

// fTweak lengthens the crossbar of f against its hook and gives f the foot
// of r on the left of its stem and FFoot stems on the right.
func fTweak(p *design.Params, r Rules) {
	p.SerifJut = whole(p.SerifJut * RJut)
	p.FFootRight = whole(FFoot * p.Stem)
	p.FBarLeft = whole(p.FBarLeft * 1.25)
	p.FBarRight = whole(p.FBarRight * 1.25)
}

// FFoot is the length of the foot of f right of its stem, in stems.
const FFoot = 1.5

// oneTweak gives 1 a longer flag which falls further from the top, so that
// its top differs from the head serif of l.
func oneTweak(p *design.Params, r Rules) {
	f := &p.Figures
	f.OneFlag, f.OneFlagDrop, f.OneFlagAngle, f.OneFlagLean = 190, 190, 30, 40
}

// RJut is the factor of the serifs on the left of the stem of r, and
// RFoot that of the right half of its foot: the foot reaches equally far
// on both sides.
const (
	RJut  = 1.33
	RFoot = 1.15
)

// rTweak gives r its foot, see RJut.
func rTweak(p *design.Params, r Rules) {
	p.SerifJut = whole(p.SerifJut * RJut)
	p.RFootRight = whole(p.RFootRight * RFoot)
}

// bulletTweak draws the bullets from the dot of the roman times the factor
// of the signs, not from the dot of the monospace: the bullets are signs.
func bulletTweak(p *design.Params, r Rules) {
	p.DotDiameter = whole(r.base().DotDiameter * r.Sign)
}

// A Glyph is one glyph of the monospace with its parameters and the result of
// its fit.
type Glyph struct {
	glyphs.Glyph
	Params design.Params
	Target float64 // the ink width aimed at, or 0
	Ink    float64 // the ink width reached
	Err    error   // the construction or the structural checks fail

	// Step is the step towards the lighter weights of the rules at which
	// the glyph is drawn, 0 for the weights of the rules, and StepErr the
	// failure at those weights which made it step (placeWith); for a
	// script capital, the steps of ScriptLighter (fitExtra).
	Step    int
	StepErr error
	// Narrow says that the outline has a white narrower than its drawing
	// lets it be: a glyph which takes a lighter step takes the heaviest
	// of them at which it is not Narrow (placeWith).
	Narrow error `json:"-"`

	// Placeholder is true when the outline is the glyph of the regular,
	// centred in the cell, in place of a glyph which does not build.
	Placeholder bool
}

// checkGlyph runs the structural checks of the regular on the glyph.  The
// check of the bounding box measures the ink against the side spaces of the
// regular, which the cell replaces: where it fails, the checks run again
// with every side space of the lowercase and the capitals 150 units wider,
// which moves the ink and keeps its shape, and a glyph which fails it then
// too is reported by the test of the cell, not here.
func checkGlyph(p design.Params, name string) error {
	err := glyphs.CheckGlyph(p, name)
	if err == nil || !strings.Contains(err.Error(), "check bbox") {
		return err
	}
	q := p
	for _, v := range []*float64{&q.SideStemLeft, &q.SideStemRight, &q.SideRoundLeft,
		&q.SideRoundRight, &q.DSideRight, &q.BPSideLeft, &q.BSideLeft, &q.QSideRight,
		&q.DQSideLeft, &q.BPSideRight, &q.CSideLeft, &q.RSideLeft, &q.ASideLeft,
		&q.DiagSideLeft, &q.DiagSideRight, &q.ZSideLeft, &q.ZSideRight,
		&q.Caps.SideStemLeft, &q.Caps.SideStemRight, &q.Caps.SideRoundLeft,
		&q.Caps.SideRoundRight, &q.Caps.CapBowls.BowlSideLeft} {
		*v += 150
	}
	err = glyphs.CheckGlyph(q, name)
	if err != nil && strings.Contains(err.Error(), "check bbox") {
		return nil
	}
	return err
}

// draw draws the glyph name from p, with a refusal of the construction
// turned into an error (safely), and two feet which stand closer than the
// clearance floor joined into one (joinedFeet).
func draw(name string, p design.Params) (path outline.Path, adv float64, err error) {
	err = safely("glyph "+name, func() error {
		var ok bool
		if path, adv, ok = glyphs.Outline(name, p); !ok {
			return fmt.Errorf("glyph %s: no such glyph", name)
		}
		return nil
	})
	if err == nil {
		path, err = joinedFeet(path, design.ClearanceFloor(p))
	}
	return path, adv, err
}

func inkWidth(path outline.Path) float64 {
	if len(path) == 0 {
		return 0
	}
	x0, _, x1, _ := path.BBox()
	return x1 - x0
}

// scanGate limits the drawings of the scans of all fits which run at one
// time to the number of processors.
var scanGate = make(chan struct{}, runtime.GOMAXPROCS(0))

// Fit builds the glyph name for the rules r from the base parameters b and
// places it in the cell.  Each fit is made once in a run (fitted), and each
// call has a copy of it.
func Fit(name string, b design.Params, r Rules) Glyph {
	v, _ := fitted.LoadOrStore(fitKey{name, fmt.Sprintf("%v", b), r, fitStore.Load() != nil}, new(fitDone))
	d := v.(*fitDone)
	d.once.Do(func() {
		defer func() {
			// A refusal of the construction panics again in every call.
			if v := recover(); v != nil {
				d.panicked, d.panicValue = true, v
			}
		}()
		d.g = fitOnce(name, b, r)
	})
	if d.panicked {
		panic(d.panicValue)
	}
	return d.g.clone()
}

// fitted holds the fits made in this run: the glyphs, the signs and the
// letters which take the weights of another fit the same glyph from the
// same parameters again and again.  The key holds the parameters as fmt
// prints them, which tells every value, -0 too, apart.
var fitted sync.Map // fitKey to *fitDone

type fitKey struct {
	name   string
	b      string
	r      Rules
	stored bool // made while GlyphsStored runs, with the table of fits
}

type fitDone struct {
	once       sync.Once
	g          Glyph
	panicked   bool
	panicValue any
}

// clone returns a copy of g which shares no slices with it.
func (g Glyph) clone() Glyph {
	if g.Path != nil {
		path := make(outline.Path, len(g.Path))
		for i, c := range g.Path {
			path[i] = outline.Contour{Start: c.Start, Segs: slices.Clone(c.Segs)}
		}
		g.Path = path
	}
	g.Marks = slices.Clone(g.Marks)
	g.Anchors = slices.Clone(g.Anchors)
	g.Parts = slices.Clone(g.Parts)
	return g
}

// fitOnce is Fit without the memory of the fits.
func fitOnce(name string, b design.Params, r Rules) Glyph {
	f, ok := fits[name]
	if w, isBold := boldInks[name]; isBold && r.Bold {
		f.ink = w
	}
	if capHeads[name] {
		// The ink of fits is that of the letter with the serifs of the
		// other capitals.
		f.ink = math.Min(f.ink+CapHeadInk, CellInk)
	}
	fitted := func(f fit) Glyph {
		return fitBy("fit", name, f, ok, b, r, func(q design.Params) (outline.Path, error) {
			path, _, err := draw(name, q)
			if err == nil && capHeads[name] {
				path = headSerif(path, q, CapHead)
			}
			return path, err
		}, func(q design.Params) error { return checkGlyph(q, name) })
	}
	g := fitted(f)
	if name != "a" || !r.Bold {
		return g
	}
	// The ball of a keeps the clearance floor from the bowl, and RoundSlack
	// beyond it: where it would come closer, it moves further to the left,
	// by ABallStep at a time, as far as its diameter.
	want := design.ClearanceFloor(b) + RoundSlack
	for move := ABallStep; g.Err == nil && minWhite(g.Path) < want && move <= b.BallDiameter; move += ABallStep {
		m := move
		f.tweak = func(p *design.Params, r Rules) {
			aTweak(p, r)
			p.AArcReach -= m
		}
		if h := fitted(f); h.Err == nil {
			g = h
		}
	}
	return g
}

// ABallStep is the step by which the ball of the bold a moves to the left
// to keep its white (fitOnce).
const ABallStep = 2.0

// fitBy is Fit for the glyph which draw draws from the parameters, with
// the fit f if ok; check, if not nil, runs the structural checks on the
// parameters of the fit.  The search of the factor of the knob takes the
// factor of the table of fits of the package, unless r.Fresh, or else,
// while GlyphsStored runs, of that of the store, where the glyph still draws
// as it did (fitTable); tag tells the callers of fitBy apart there.
func fitBy(tag, name string, f fit, ok bool, b design.Params, r Rules, draw func(q design.Params) (outline.Path, error), check func(q design.Params) error) Glyph {
	p := b
	if ok && f.tweak != nil {
		f.tweak(&p, r)
	}
	tb := p
	out := Glyph{Glyph: glyphs.Glyph{Name: name}}
	if ok && f.knob != nil {
		out.Target = f.ink
		t := fitStore.Load()
		var (
			key   string
			bestK float64
			found bool
		)
		if !r.Fresh || t != nil {
			key = fitsKey(tag, name, f.ink, drawingHash(tb, f.knob, 1, draw))
		}
		if !r.Fresh {
			if e, has := fitsTable[key]; has && e.holds(tb, f.knob, draw) {
				bestK, found = e.K, true
			} else {
				missed.Store(name, true)
			}
		}
		if !found && t != nil {
			bestK, found = t.valid(key, tb, f.knob, draw)
		}
		if !found {
			bestK = searchK(f, tb, draw)
			if t != nil {
				t.record(key, tag, name, bestK, tb, f.knob, draw)
			}
		}
		f.knob(&p, tb, bestK)
	}
	out.Params = p
	path, err := draw(p)
	if err != nil {
		out.Err = err
		return out
	}
	if check != nil {
		if err := check(p); err != nil {
			out.Err = err
		}
	}
	rounded := path.Round()
	out.Ink = inkWidth(rounded)
	if len(rounded) > 0 {
		x0, _, x1, _ := rounded.BBox()
		rounded = shift(rounded, math.Round((r.Advance-x0-x1)/2))
	}
	out.Path = rounded
	out.Advance = r.Advance
	out.Rune = runeOf(name)
	return out
}

// joinedFeet returns the path with the feet on its baseline which stand
// closer than floor apart joined into one foot: the white between them is
// filled from the baseline up to where it is floor wide or closed.  The
// contours which the fill joins come first, the others, the marks below
// the baseline among them, follow in their order.
func joinedFeet(path outline.Path, floor float64) (outline.Path, error) {
	if len(path) == 0 {
		return path, nil
	}
	_, _, _, y1 := path.BBox()
	// white returns the white at the height y around x, or false where x
	// lies in the ink.
	white := func(x, y float64) (float64, bool) {
		xs := path.CrossingsX(y)
		for i := 1; i+1 < len(xs); i += 2 {
			if xs[i] <= x && x <= xs[i+1] {
				return xs[i+1] - xs[i], true
			}
		}
		return 0, false
	}
	var fills []outline.Path
	xs := path.CrossingsX(0.5)
	for i := 1; i+1 < len(xs); i += 2 {
		a, b := xs[i], xs[i+1]
		if b-a >= floor {
			continue
		}
		top := 0.0
		for y := 0.5; y < y1; y++ {
			if w, ok := white((a+b)/2, y); !ok || w >= floor {
				break
			}
			top = y
		}
		// The fill reaches a unit below the baseline, so that its edges
		// do not lie on those of the feet, and is cut back to it.
		fills = append(fills, rectPath(math.Floor(a)-1, -1, math.Ceil(b)+1, math.Ceil(top)+1))
	}
	if len(fills) == 0 {
		return path, nil
	}
	var joined, rest outline.Path
	for _, c := range path {
		if _, c0, _, c1 := (outline.Path{c}).BBox(); c0 <= 0.5 && c1 >= 0.5 {
			joined = append(joined, c)
		} else {
			rest = append(rest, c)
		}
	}
	out, err := unionSafe(append([]outline.Path{joined}, fills...)...)
	if err != nil {
		return nil, err
	}
	out = tidy(mapPath(out, func(q outline.Point) outline.Point {
		if q.Y < 0 && q.Y >= -1 {
			q.Y = 0
		}
		return q
	}))
	return append(out, rest...), nil
}

// searchK returns the factor of the knob of f, applied to tb, at which the
// ink of the drawing comes nearest to the ink of f.
func searchK(f fit, tb design.Params, draw func(q design.Params) (outline.Path, error)) float64 {
	at := func(k float64) (float64, bool) {
		q := tb
		f.knob(&q, tb, k)
		path, err := draw(q)
		if err != nil {
			return 0, false
		}
		return inkWidth(path), true
	}
	// A coarse scan finds the bracket of factors in which the ink
	// crosses the target with the construction working at both ends;
	// bisection then narrows it.
	best, bestK := math.Inf(1), 1.0
	prevK, prevW, prevOK := 0.0, 0.0, false
	lo, hi := 0.0, 0.0
	// The drawings of the scan do not depend on each other and are
	// made side by side; the scan itself then reads them in order.
	var ks []float64
	for k := 0.25; k <= 2.5; k += 0.05 {
		ks = append(ks, k)
	}
	type scanned struct {
		w  float64
		ok bool
	}
	drawn := make([]scanned, len(ks))
	var wg sync.WaitGroup
	for i, k := range ks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			scanGate <- struct{}{}
			defer func() { <-scanGate }()
			drawn[i].w, drawn[i].ok = at(k)
		}()
	}
	wg.Wait()
	for i, k := range ks {
		w, ok := drawn[i].w, drawn[i].ok
		if ok {
			if d := math.Abs(w - f.ink); d < best {
				best, bestK = d, k
			}
			if prevOK && prevW < f.ink && w >= f.ink && hi == 0 {
				lo, hi = prevK, k
			}
		}
		prevK, prevW, prevOK = k, w, ok
	}
	if hi > 0 {
		for range 10 {
			mid := (lo + hi) / 2
			w, ok := at(mid)
			if !ok {
				break
			}
			if d := math.Abs(w - f.ink); d < best {
				best, bestK = d, mid
			}
			if w < f.ink {
				lo = mid
			} else {
				hi = mid
			}
		}
	}
	return bestK
}

// shift moves the path by dx.
func shift(path outline.Path, dx float64) outline.Path {
	out := make(outline.Path, len(path))
	for i, c := range path {
		d := outline.Contour{Start: outline.Point{X: c.Start.X + dx, Y: c.Start.Y}}
		for _, s := range c.Segs {
			s.P1.X += dx
			s.P2.X += dx
			s.P3.X += dx
			d.Segs = append(d.Segs, s)
		}
		out[i] = d
	}
	return out
}

// runeOf returns the code point of the glyph name.
func runeOf(name string) rune {
	if c, ok := markRunes()[name]; ok {
		return c
	}
	if c, ok := mathRuneOf()[name]; ok {
		return c
	}
	for i, n := range ASCII {
		if n == name {
			return rune(' ' + i)
		}
	}
	for _, g := range regularNames() {
		if g.Name == name {
			return g.Rune
		}
	}
	return 0
}

// ColonGap is the least white between the dots of the colon over the dot.
const ColonGap = 0.5

// roomyColon raises the upper dot of the colon and the semicolon, if need
// be, so that the white between the dots is ColonGap dots.
func roomyColon(b *design.Params, _ Rules) {
	d := b.DotDiameter
	if need := ColonGap*d + d + b.PeriodCentre() + d/2 - b.XHeight; b.Punct.ColonOver < need {
		b.Punct.ColonOver = math.Ceil(need)
	}
}
