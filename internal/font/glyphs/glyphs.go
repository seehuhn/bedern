// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// Glyph is one glyph of a font.
type Glyph struct {
	Name    string       // glyph name
	Rune    rune         // Unicode code point, or 0 if the glyph has none
	Advance float64      // advance width
	Path    outline.Path // the outline, with integer coordinates

	// Base is the name of the base letter of a composed letter, and Like the
	// name of the glyph whose kerning the glyph takes (compose.go); both are
	// empty for the other glyphs.  Marks is the outline of the mark of a
	// composed letter as it stands in the letter, before it is joined to the
	// base.
	Base, Like string
	Marks      outline.Path

	// Anchors are the anchors of a base letter for the combining marks, and
	// the single anchor of a combining mark.
	Anchors []Anchor

	// Parts names, for a ligature, the letters for which it stands, in order
	// (liga.go); it is nil for the other glyphs.
	Parts []string

	// Height is the height which a glyph without ink has in the font metrics
	// of TeX: the compound word marks have the x-height, the cap height and
	// the height of the ascenders.  It is zero for all other glyphs.
	Height float64
}

// An Anchor is a point at which a combining mark is attached to a letter:
// Class names the anchor (top, bottom or ogonek).
type Anchor struct {
	Class string
	X, Y  float64
}

// A sideKind says what stands on one side of a glyph, which fixes the space
// between the edge of the advance and the ink.  The advance of a letter is
// the sum of its body and the side spaces of the kinds of its two sides, and
// the bounding-box check takes the least distance from the edge of the advance
// from the same kinds.  The zero value is no kind, and an entry with it fails
// the check.
type sideKind int

const (
	sideUnknown  sideKind = iota
	sideStem              // the edge of a stem with serifs: SideStemLeft or SideStemRight to the stem
	sideRound             // the extreme of a bowl: SideRoundLeft or SideRoundRight
	sideStemD             // the right edge of the stem of d: DSideRight
	sideStemBP            // the left edge of the stem of p, with the serifs: BPSideLeft
	sideStemB             // the left edge of the stem of b, with the serifs: BSideLeft
	sideBowlDQ            // the left extreme of the bowl of d and q: DQSideLeft
	sideBowlBP            // the right extreme of the bowl of b and p: BPSideRight
	sideBowlC             // the left extreme of c: CSideLeft
	sideStemR             // the left edge of the stem of r, with the serifs: RSideLeft
	sideStemQ             // the right edge of the stem of q, whose foot serif is at the descender line: QSideRight
	sideNarrow            // the stem of a narrow letter, which stands in the middle: NarrowSideLeft or NarrowSideRight
	sideBowlA             // the free extreme of the bowl of a: ASideLeft
	sideTailA             // the stem of a, which ends in a tail: ATailSideRight, measured from the end of the tail
	sideOpen              // a side without a stem or bowl, or with a frame of its own: no distance is required
	sideOverhang          // a side where ink may reach beyond the edge of the advance, by at most MaxOverhang: the hook of f on the right, the tail of j on the left
	sideBarF              // the left side of f: the end of the crossbar or the left foot serif, FInkLeft
	sideBarT              // the left side of t: the end of the crossbar, TInkLeft
	sideLoopG             // the left side of g: the left extreme of the loop, GSideLeft
	sideEarG              // the right side of g: the end of the ear, or the loop, GSideRight
	sideDiag              // a side of v, w, x or y: the tip of a serif at the x-height (at the baseline for x), DiagSideLeft or DiagSideRight, with the baseline ink far inside
	sideDiagTail          // the left side of y: the tip of the serif at the x-height, DiagSideLeft, as for the diagonal letters, with the end of the tail allowed up to the edge of the advance
	sideZ                 // a side of z: the corner of the diagonal at the baseline on the left, the end of the lower bar on the right, ZSideLeft or ZSideRight
	sideK                 // the right side of k: the tip of the foot serif of the leg, KSideRight

	// The side kinds of the capitals.
	sideCapStem  // the edge of a capital stem with serifs: Caps.SideStemLeft or Caps.SideStemRight to the stem
	sideCapRound // the extreme of O: Caps.SideRoundLeft or Caps.SideRoundRight
	sideCapArmE  // the right side of E: the end of the bottom arm, Caps.SideArmE
	sideCapArmF  // the right side of F: the end of the top arm, Caps.SideArmF
	sideCapArmL  // the right side of L: the end of the arm, Caps.SideArmL
	sideCapT     // a side of T: the end of an arm, Caps.SideT

	// The side kinds of C, G, S and J.
	sideCapC // the right side of C: the tip of the tail, CGSJQ.CSideRight
	sideCapG // the right side of G: the tip of the right serif of the stem, CGSJQ.GSideRight
	sideCapS // a side of S: the leftmost and rightmost ink, CGSJQ.SSideLeft and SSideRight
	sideCapJ // the left side of J: the ball, CGSJQ.JSideLeft
	// The side kinds of B, D, P, R and U.
	sideCapBowlStem // the left side of B, D, P and R: the edge of the stem with serifs, Caps.BowlSideLeft
	sideCapBowl     // the right side of P: the right extreme of the bowl, Caps.BowlSideRight
	sideCapBowlB    // the right side of B: the right extreme of the lower bowl, Caps.BSideRight
	sideCapBowlD    // the right side of D: the right extreme of the bowl, Caps.DSideRight
	sideCapR        // the right side of R: the tip of the right foot serif of the leg, Caps.RSideRight
	// The side kinds of the diagonal capitals A, V, W, X, Y, Z, K, M and N: the
	// outermost tip of the serifs (the end of the bar of Z), at the distance which
	// design.CapDiag gives for the letter, see capSideSpace.
	sideCapA
	sideCapV
	sideCapW
	sideCapX
	sideCapY
	sideCapZ
	sideCapK
	sideCapM
	sideCapN

	// The side kind of the figures, which have the common advance
	// Figures.Advance and stand centred in it (design.FigureLeft): the ink keeps
	// inside the advance and takes no part in the fit of the letters.
	sideFigure

	// The side kind of a combining mark, which has no advance: its ink may
	// stand anywhere.
	sideMark

	// The side kind of the right side of a tie, which stands as an accent
	// over the first of two letters: its ink reaches beyond the advance,
	// over the letter which follows, as far as it likes.
	sideTie
)

// An entry describes how one glyph is made: the code which draws it and the
// kinds of its left and right side.
type entry struct {
	name        string
	r           rune // 0 for glyphs without a code point
	left, right sideKind
	draw        func(p design.Params) (path outline.Path, advance float64)
}

// space returns the distance from the edge of the advance to the stem or the
// extreme of the bowl on a side of the given kind; for the left side if left
// is true.  It is 0 for an open side.
func (k sideKind) space(p design.Params, left bool) float64 {
	switch {
	case k == sideStem && left:
		return p.SideStemLeft
	case k == sideStem:
		return p.SideStemRight
	case k == sideRound && left:
		return p.SideRoundLeft
	case k == sideRound:
		return p.SideRoundRight
	case k == sideStemD:
		return p.DSideRight
	case k == sideStemBP:
		return p.BPSideLeft
	case k == sideStemB:
		return p.BSideLeft
	case k == sideStemQ:
		return p.QSideRight
	case k == sideBowlDQ:
		return p.DQSideLeft
	case k == sideBowlBP:
		return p.BPSideRight
	case k == sideBowlC:
		return p.CSideLeft
	case k == sideStemR:
		return p.RSideLeft
	case k == sideNarrow && left:
		return design.NarrowSideLeft(p)
	case k == sideNarrow:
		return design.NarrowSideRight(p)
	case k == sideBowlA:
		return p.ASideLeft
	case k == sideTailA:
		return p.ATailSideRight
	case k == sideOverhang:
		return -p.MaxOverhang
	case k == sideHang:
		return -hang(p)
	case k == sideBarF:
		return design.FInkLeft(p)
	case k == sideBarT:
		return design.TInkLeft(p)
	case k == sideLoopG:
		return p.GSideLeft
	case k == sideEarG:
		return p.GSideRight
	case k == sideZ && left:
		return p.ZSideLeft
	case k == sideZ:
		return p.ZSideRight
	case k == sideK:
		return p.KSideRight
	case k == sideDiagTail:
		return 0
	case k == sideDiag && left:
		return p.DiagSideLeft
	case k == sideDiag:
		return p.DiagSideRight

	// The capitals.
	case k == sideCapStem && left:
		return p.Caps.SideStemLeft
	case k == sideCapStem:
		return p.Caps.SideStemRight
	case k == sideCapRound && left:
		return p.Caps.SideRoundLeft
	case k == sideCapRound:
		return p.Caps.SideRoundRight
	case k == sideCapArmE:
		return p.Caps.SideArmE
	case k == sideCapArmF:
		return p.Caps.SideArmF
	case k == sideCapArmL:
		return p.Caps.SideArmL
	case k == sideCapT:
		return p.Caps.SideT

	// The capitals C, G, S and J.
	case k == sideCapC:
		return p.Caps.CGSJQ.CSideRight
	case k == sideCapG:
		return p.Caps.CGSJQ.GSideRight
	case k == sideCapS && left:
		return p.Caps.CGSJQ.SSideLeft
	case k == sideCapS:
		return p.Caps.CGSJQ.SSideRight
	case k == sideCapJ:
		return p.Caps.CGSJQ.JSideLeft
	// B, D, P, R and U.
	case k == sideCapBowlStem:
		return p.Caps.BowlSideLeft
	case k == sideCapBowl:
		return p.Caps.BowlSideRight
	case k == sideCapBowlB:
		return p.Caps.BSideRight
	case k == sideCapBowlD:
		return p.Caps.DSideRight
	case k == sideCapR:
		return p.Caps.RSideRight
	}
	if v, ok := capSideSpace(k, p, left); ok {
		return v
	}
	if v, ok := punctSideSpace(k, p, left); ok {
		return v
	}
	return 0
}

// inkMargins returns the least distance of the ink from the left and from the
// right edge of the advance.  The serifs of a stem reach SerifJut beyond it, and
// the margin of such a side is that much smaller than the space.  A bowl has no
// serifs, and an open side has no requirement.
func (e entry) inkMargins(p design.Params) (left, right float64) {
	margin := func(k sideKind, isLeft bool) float64 {
		m := k.space(p, isLeft)
		switch k {
		case sideStem, sideStemD, sideStemBP, sideStemB, sideStemQ, sideStemR, sideNarrow:
			m -= p.SerifJut
		case sideTailA:
			// the tail is the rightmost ink: nothing to take off, and where the
			// space is negative the tail overhangs the advance by that much
		case sideCapStem:
			m -= p.Caps.SerifJut
		case sideCapBowlStem:
			m -= p.Caps.SerifJut
		}
		if k == sideOverhang || k == sideHang || (k == sideTailA && m < 0) {
			return m // negative: the ink may stand beyond the edge by this much
		}
		if k == sideTie {
			return math.Inf(-1)
		}
		return math.Max(m, 0)
	}
	return margin(e.left, true), margin(e.right, false)
}

// table lists all glyphs in glyph order.  The glyph .notdef comes first.
var table = []entry{
	{".notdef", 0, sideOpen, sideOpen, notdef},
	{"space", ' ', sideOpen, sideOpen, space},
	{"a", 'a', sideBowlA, sideTailA, a},
	{"b", 'b', sideStemB, sideBowlBP, b},
	{"c", 'c', sideBowlC, sideOpen, c},
	{"d", 'd', sideBowlDQ, sideStemD, d},
	{"e", 'e', sideRound, sideOpen, e},
	{"f", 'f', sideBarF, sideOverhang, f},
	{"g", 'g', sideLoopG, sideEarG, g},
	{"h", 'h', sideStem, sideStem, h},
	{"i", 'i', sideNarrow, sideNarrow, i},
	{"j", 'j', sideOverhang, sideNarrow, j},
	{"k", 'k', sideStem, sideK, k},
	{"l", 'l', sideNarrow, sideNarrow, l},
	{"m", 'm', sideStem, sideStem, m},
	{"n", 'n', sideStem, sideStem, n},
	{"o", 'o', sideRound, sideRound, o},
	{"p", 'p', sideStemBP, sideBowlBP, p},
	{"q", 'q', sideBowlDQ, sideStemQ, q},
	{"r", 'r', sideStemR, sideOpen, r},
	{"s", 's', sideOpen, sideOpen, s},
	{"t", 't', sideBarT, sideOpen, t},
	{"u", 'u', sideStem, sideStem, u},
	{"v", 'v', sideDiag, sideDiag, v},
	{"w", 'w', sideDiag, sideDiag, w},
	{"x", 'x', sideDiag, sideDiag, x},
	{"y", 'y', sideDiagTail, sideDiag, y},
	{"z", 'z', sideZ, sideZ, z},

	// The capitals, in alphabetical order.
	{"A", 'A', sideCapA, sideCapA, capA},
	{"B", 'B', sideCapBowlStem, sideCapBowlB, capB},
	{"C", 'C', sideCapRound, sideCapC, capC},
	{"D", 'D', sideCapBowlStem, sideCapBowlD, capD},
	{"E", 'E', sideCapStem, sideCapArmE, capE},
	{"F", 'F', sideCapStem, sideCapArmF, capF},
	{"G", 'G', sideCapRound, sideCapG, capG},
	{"H", 'H', sideCapStem, sideCapStem, capH},
	{"I", 'I', sideCapStem, sideCapStem, capI},
	{"J", 'J', sideCapJ, sideCapStem, capJ},
	{"K", 'K', sideCapK, sideCapK, capK},
	{"L", 'L', sideCapStem, sideCapArmL, capL},
	{"M", 'M', sideCapM, sideCapM, capM},
	{"N", 'N', sideCapN, sideCapN, capN},
	{"O", 'O', sideCapRound, sideCapRound, capO},
	{"P", 'P', sideCapBowlStem, sideCapBowl, capP},
	{"Q", 'Q', sideCapRound, sideCapRound, capQ},
	{"R", 'R', sideCapBowlStem, sideCapR, capR},
	{"S", 'S', sideCapS, sideCapS, capS},
	{"T", 'T', sideCapT, sideCapT, capT},
	{"U", 'U', sideCapStem, sideCapStem, capU},
	{"V", 'V', sideCapV, sideCapV, capV},
	{"W", 'W', sideCapW, sideCapW, capW},
	{"X", 'X', sideCapX, sideCapX, capX},
	{"Y", 'Y', sideCapY, sideCapY, capY},
	{"Z", 'Z', sideCapZ, sideCapZ, capZ},

	// The figures, lining and tabular (figures.go); their other forms are
	// those of variantfigures.go.
	{"zero", '0', sideFigure, sideFigure, figure(0, false, false)},
	{"one", '1', sideFigure, sideFigure, figure(1, false, false)},
	{"two", '2', sideFigure, sideFigure, figure(2, false, false)},
	{"three", '3', sideFigure, sideFigure, figure(3, false, false)},
	{"four", '4', sideFigure, sideFigure, figure(4, false, false)},
	{"five", '5', sideFigure, sideFigure, figure(5, false, false)},
	{"six", '6', sideFigure, sideFigure, figure(6, false, false)},
	{"seven", '7', sideFigure, sideFigure, figure(7, false, false)},
	{"eight", '8', sideFigure, sideFigure, figure(8, false, false)},
	{"nine", '9', sideFigure, sideFigure, figure(9, false, false)},
	// The basic punctuation and the signs of ASCII mathematics (punct.go).
	{"period", '.', sidePeriod, sidePeriod, period},
	{"comma", ',', sideComma, sideComma, comma},
	{"colon", ':', sideColon, sideColon, colon},
	{"semicolon", ';', sideSemicolon, sideSemicolon, semicolon},
	{"exclam", '!', sideExclam, sideExclam, exclam},
	{"quotesingle", '\'', sideStraight, sideStraight, quotesingle},
	{"quoteleft", '\u2018', sideQuote, sideQuote, quoteleft},
	{"quoteright", '\u2019', sideQuote, sideQuote, quoteright},
	{"quotedbl", '"', sideStraightDouble, sideStraightDouble, quotedbl},
	{"quotedblleft", '\u201C', sideQuoteDouble, sideQuoteDouble, quotedblleft},
	{"quotedblright", '\u201D', sideQuoteDouble, sideQuoteDouble, quotedblright},
	{"hyphen", '-', sideHyphen, sideHyphen, hyphen},
	{"endash", '\u2013', sideDash, sideDash, endash},
	{"emdash", '\u2014', sideEmDash, sideEmDash, emdash},
	{"parenleft", '(', sideParen, sideParen, parenleft},
	{"parenright", ')', sideParenRight, sideParenRight, parenright},
	{"bracketleft", '[', sideBracket, sideBracket, bracketleft},
	{"bracketright", ']', sideBracketRight, sideBracketRight, bracketright},
	{"slash", '/', sideSlash, sideSlash, slash},
	{"backslash", '\\', sideBackslash, sideBackslash, backslash},
	{"bar", '|', sideBar, sideBar, verticalbar},
	{"underscore", '_', sideUnderscore, sideUnderscore, underscore},
	{"asterisk", '*', sideAsterisk, sideAsterisk, asterisk},
	{"plus", '+', sideMath, sideMath, plus},
	{"minus", '\u2212', sideMath, sideMath, minus},
	{"equal", '=', sideMath, sideMath, equal},
	{"less", '<', sideMath, sideMath, less},
	{"greater", '>', sideMath, sideMath, greater},
	// The question mark, the ampersand and the symbols of the basic set, see
	// internal/design/symbols.go.
	{"question", '?', sideOpen, sideOpen, question},
	{"braceleft", '{', sideOpen, sideOpen, braceleft},
	{"braceright", '}', sideOpen, sideOpen, braceright},
	{"asciitilde", '~', sideOpen, sideOpen, asciitilde},
	{"asciicircum", '^', sideOpen, sideOpen, asciicircum},
	{"grave", '`', sideOpen, sideOpen, grave},
	{"degree", '°', sideOpen, sideOpen, degree},
	{"percent", '%', sideOpen, sideOpen, percent},
	{"numbersign", '#', sideOpen, sideOpen, numbersign},
	{"dollar", '$', sideOpen, sideOpen, dollar},
	{"sterling", '£', sideOpen, sideOpen, sterling},
	{"Euro", '€', sideOpen, sideOpen, euro},
	{"section", '§', sideOpen, sideOpen, section},
	{"at", '@', sideOpen, sideOpen, at},
	{"ampersand", '&', sideOpen, sideOpen, ampersand},
}

// lookup returns the entry of the glyph with the given name.
func lookup(name string) (entry, bool) {
	for _, e := range table {
		if e.name == name {
			return e, true
		}
	}
	return entry{}, false
}

// Set returns all glyphs of the font.  The glyph .notdef comes first.  The
// outlines are rounded to integer coordinates.
func Set(p design.Params) []Glyph {
	gs := make([]Glyph, len(table))
	raws := make([]outline.Path, len(table))
	for i, e := range table {
		if composites[e.name] != nil {
			continue
		}
		path, adv := e.draw(p)
		gs[i] = Glyph{Name: e.name, Rune: e.r, Advance: adv, Path: path.Round(), Parts: LigatureParts(e.name)}
		raws[i] = path
	}
	finishSet(p, gs, raws)
	return gs
}

// Outline returns the unrounded outline and the advance width of the glyph
// with the given name.  The result is false if there is no such glyph.  The
// outline is what Set rounds.
func Outline(name string, p design.Params) (path outline.Path, advance float64, ok bool) {
	for _, e := range table {
		if e.name == name {
			path, advance = drawRemembered(e, p)
			return path, advance, true
		}
	}
	return nil, 0, false
}

// space draws the word space, which has no outline.
func space(p design.Params) (outline.Path, float64) {
	return nil, p.SpaceAdvance
}

// rect adds a rectangle to the path.
func rect(path *outline.Path, x0, y0, x1, y1 float64, ccw bool) {
	path.MoveTo(x0, y0)
	if ccw {
		path.LineTo(x1, y0)
		path.LineTo(x1, y1)
		path.LineTo(x0, y1)
	} else {
		path.LineTo(x0, y1)
		path.LineTo(x1, y1)
		path.LineTo(x1, y0)
	}
}
