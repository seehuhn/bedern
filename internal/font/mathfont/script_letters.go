// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The drawings of the script capitals, upright, in font units: the
// baseline at 0, the cap height H.  Every stroke is a stroke of the pen.
// The strokes which rise to the right are hairlines; where a hairline and
// a thick stroke meet at an apex or a vertex, one stroke turns there
// tightly in the thickness of the hairline, so that the join comes to a
// point.  The free ends are teardrops at the starts of the strokes and at
// the turned feet, and tapered hairlines at the exits.

// scriptLetters are the script capitals A to Z.
var scriptLetters = []scriptLetter{
	{0x1D49C, "A", scriptA, 60, 30},
	{0x212C, "B", scriptB, 60, 30},
	{0x1D49E, "C", scriptC, 60, 30},
	{0x1D49F, "D", scriptD, 60, 30},
	{0x2130, "E", scriptE, 60, 30},
	{0x2131, "F", scriptF, 60, 30},
	{0x1D4A2, "G", scriptG, 60, 30},
	{0x210B, "H", scriptH, 60, 30},
	{0x2110, "I", scriptI, 60, 30},
	{0x1D4A5, "J", scriptJ, 60, 30},
	{0x1D4A6, "K", scriptK, 60, 30},
	{0x2112, "L", scriptL, 60, 30},
	{0x2133, "M", scriptM, 60, 30},
	{0x1D4A9, "N", scriptN, 60, 30},
	{0x1D4AA, "O", scriptO, 60, 30},
	{0x1D4AB, "P", scriptP, 60, 30},
	{0x1D4AC, "Q", scriptQ, 60, 30},
	{0x211B, "R", scriptR, 60, 30},
	{0x1D4AE, "S", scriptS, 60, 30},
	{0x1D4AF, "T", scriptT, 60, 30},
	{0x1D4B0, "U", scriptU, 60, 30},
	{0x1D4B1, "V", scriptV, 60, 30},
	{0x1D4B2, "W", scriptW, 60, 30},
	{0x1D4B3, "X", scriptX, 60, 30},
	{0x1D4B4, "Y", scriptY, 60, 30},
	{0x1D4B5, "Z", scriptZ, 60, 30},
}

// h returns a node of a hairline.
func (f scriptPen) h(x, y, dir float64) stroke.Node { return f.nw(x, y, dir, f.hair) }

// tip returns the node of a thick stroke at a pointed join, where it
// starts or ends as thin as a hairline, which grows to w over apexRun, the
// fastest at the tip, as under a pen which starts a stroke; out tells
// whether the stroke leaves the node.
func (f scriptPen) tip(x, y, dir, w float64, out bool) stroke.Node {
	nd := f.h(x, y, dir)
	nd.DW = 2 * (w - f.hair) / apexRun
	if !out {
		nd.DW = -nd.DW
	}
	return nd
}

// tipEnd is the end of a thick stroke at a pointed join, which the round
// end of the hairline covers.
var tipEnd = stroke.End{Kind: stroke.Cut}

// foot returns the nodes of a straight stem whose centre stands at x from
// the height y down to its foot, which turns to the left into a teardrop.
func (f scriptPen) foot(x, y float64) []stroke.Node {
	return append([]stroke.Node{f.stemNode(x, f.lat(y))}, f.stemFoot(x)...)
}

// exit returns the nodes of a straight stem whose centre stands at x from
// the height y down to its exit.
func (f scriptPen) exit(x, y float64) []stroke.Node {
	return append([]stroke.Node{f.stemNode(x, f.lat(y))}, f.stemExit(x)...)
}

// fromApex returns the nodes of a hairline which rises straight in the
// direction in and turns at the cap height at x into a stem, which falls
// to its exit.
func (f scriptPen) fromApex(x, in float64) []stroke.Node {
	d, c := f.stemOut(x)
	t := f.turn(x, f.H-f.hair/2, in-joinBend, d, true)
	return append(append(f.lead(t[0], in, f.hair), t...), f.exit(c, f.H-joinRun)...)
}

// joinBend is the angle by which the centre line turns between a straight
// piece and a tight turn, so that the edges turn one way only on either
// side of the straight piece; leadRun is the length of a straight hairline
// which leads into a turn.
const (
	joinBend = 20.0
	leadRun  = 60.0
)

// downBend is the angle by which the centre line turns between a tight
// turn and the straight middle of a thick stroke, over joinRun.
const downBend = 8.0

// joinCurve returns the length over which the centre line turns by
// joinBend between a straight piece and a turn: that over which its
// curvature grows evenly from nothing to that of the turn.
func (f scriptPen) joinCurve() float64 {
	return 2 * turnRadius * f.hair * joinBend * math.Pi / 180
}

// chord returns the point at the distance l from p in the direction
// halfway between the directions a and b.
func chord(p stroke.Point, a, b, l float64) stroke.Point {
	c := (a + math.Remainder(b-a, 360)/2) * math.Pi / 180
	return pt(p.X+l*math.Cos(c), p.Y+l*math.Sin(c))
}

// straight returns a node of a straight piece in the direction d, w thick.
func straight(p stroke.Point, d, w float64) stroke.Node {
	return stroke.Node{P: p, Dir: d, K: 0, W: w, DW: 0}
}

// lead returns the two nodes of a straight piece, leadRun long and w thick,
// in the direction d, from which the centre line runs over joinCurve into
// the node nd, the first of a turn.
func (f scriptPen) lead(nd stroke.Node, d, w float64) []stroke.Node {
	b := chord(nd.P, d+180, nd.Dir+180, f.joinCurve())
	a := pt(b.X-leadRun*math.Cos(d*math.Pi/180), b.Y-leadRun*math.Sin(d*math.Pi/180))
	return []stroke.Node{straight(a, d, w), straight(b, d, w)}
}

// link returns the two nodes of the straight piece, w thick, between the
// end of one turn, a, and the start of the next, b: the centre line runs
// over joinCurve from a into it and from it into b.
func (f scriptPen) link(a, b stroke.Node, w float64) []stroke.Node {
	d := math.Atan2(b.P.Y-a.P.Y, b.P.X-a.P.X) * 180 / math.Pi
	var p, q stroke.Point
	for range 4 {
		p = chord(a.P, a.Dir, d, f.joinCurve())
		q = chord(b.P, d+180, b.Dir+180, f.joinCurve())
		d = math.Atan2(q.Y-p.Y, q.X-p.X) * 180 / math.Pi
	}
	return []stroke.Node{straight(p, d, w), straight(q, d, w)}
}

// hanging returns the nodes of a stem whose centre stands at x, which
// starts in the thickness of a hairline at the height y inside the stroke
// it hangs from and falls to its foot.
func (f scriptPen) hanging(x, y float64) []stroke.Node {
	return append([]stroke.Node{f.tip(x, y, -90, f.across(f.stem), true)}, f.foot(x, y-apexRun)...)
}

// apexRun is the length over which a stem grows from the hairline at an
// apex to its thickness.
const apexRun = 150

// leftStem returns the stroke of the left stem of ℋ and 𝒦: the entry at
// its top and the foot.
func (f scriptPen) leftStem(c float64) stroke.Stroke {
	return f.st(scRound, scRound, append(f.stemEntry(c), f.stemFoot(c)...)...)
}

// rising returns the nodes of the hairline which rises from a teardrop at
// the lower left, as at the start of 𝒜, ℳ and 𝒩, to the apex at x, and
// turns there into the direction out.
func (f scriptPen) rising(x float64, out float64) []stroke.Node {
	t := f.thin
	x0, y0 := 190.0, 110.0
	d := math.Atan2(f.H-y0, x-x0) * 180 / math.Pi
	tn := f.turn(x, f.H-f.hair/2, d-joinBend, out, true)
	l := f.lead(tn[0], d, f.hair)
	r := d * math.Pi / 180
	l[0].P = pt(l[1].P.X-(l[1].P.Y-y0)/math.Tan(r), y0)
	return append(append([]stroke.Node{
		f.dropStart(40, 90, 270, f.drop),
		f.n(100, t/2+2, 0),
	}, l...), tn...)
}

// turn returns the nodes of the tight turn of a pointed join, where the
// stroke runs in the thickness of a hairline round a circle from the
// direction in to the direction out: over the top, turning right, with the
// highest point of its centre line at (x, y), if top; under the bottom,
// turning left, with the lowest point there, if not.  The stroke is a
// hairline in the turn; after a turn at the top it grows into a thick
// stroke, into a turn at the bottom it comes from one.
func (f scriptPen) turn(x, y, in, out float64, top bool) []stroke.Node {
	return f.turnR(x, y, in, out, top, turnRadius*f.hair)
}

// turnR is turn with the radius r.
func (f scriptPen) turnR(x, y, in, out float64, top bool, r float64) []stroke.Node {
	k, side, cy := 1/r, -90.0, y+r
	if top {
		k, side, cy = -1/r, 90, y-r
	}
	at := func(phi float64) stroke.Node {
		a := (phi + side) * math.Pi / 180
		return stroke.Node{P: pt(x+r*math.Cos(a), cy+r*math.Sin(a)), Dir: phi, K: k, W: f.hair, DW: 0}
	}
	first, mid, last := at(in), at((in+out)/2), at(out)
	mid.Hairpin = true
	// the thick stroke shrinks into a turn at the bottom the fastest at the
	// turn, as under a pen which ends a stroke
	if !top {
		first.DW = -2 * (0.9*f.thick - f.hair) / joinRun
	}
	return []stroke.Node{first, mid, last}
}

// turnAt returns the nodes of a tight turn, as turn, with its middle node
// at (x, y), turning right if cw and left if not.
func (f scriptPen) turnAt(x, y, in, out float64, cw bool) []stroke.Node {
	r := turnRadius * f.hair
	m := (in + out) / 2
	k, side := 1/r, -90.0
	if cw {
		k, side = -1/r, 90
	}
	cx := x - r*math.Cos((m+side)*math.Pi/180)
	cy := y - r*math.Sin((m+side)*math.Pi/180)
	at := func(phi float64) stroke.Node {
		a := (phi + side) * math.Pi / 180
		return stroke.Node{P: pt(cx+r*math.Cos(a), cy+r*math.Sin(a)), Dir: phi, K: k, W: f.hair, DW: 0}
	}
	mid := at(m)
	mid.Hairpin = true
	return []stroke.Node{at(in), mid, at(out)}
}

// turnOut returns the x of the centre line where it leaves a turn of
// turn(x, …) at the top, straight down.
func (f scriptPen) turnOut(x float64) float64 { return x + turnRadius*f.hair }

// stemOut returns, for a turn at the top at x, the direction in which the
// centre line leaves it and the centre of the stem below, so that the
// outer edge of the stem runs straight down from the turn and the stem
// grows inwards, as under a pen pressed down.
func (f scriptPen) stemOut(x float64) (dir, c float64) {
	grow := (f.across(f.stem) - f.hair) / 2
	return -90 - math.Atan(grow/joinRun)*180/math.Pi, f.turnOut(x) - grow
}

// turnRadius is the radius of the centre line in the turn of a pointed
// join, in hairlines.
const turnRadius = 1.0

// joinRun is the length over which a stroke grows from the hairline at a
// pointed join to its thickness.
const joinRun = 200

// down returns the nodes of a straight thick stroke which leaves a turn at
// its last node t and runs into the turn whose first node is b: it grows
// over joinRun from the hairline to w (Auto: the thickness of the pen) and
// shrinks again over joinRun at its end.
func (f scriptPen) down(t, b stroke.Node, w float64) []stroke.Node {
	x0, y0, x1, y1 := t.P.X, t.P.Y, b.P.X, b.P.Y
	d := math.Atan2(y1-y0, x1-x0) * 180 / math.Pi
	l := math.Hypot(x1-x0, y1-y0)
	at := func(s float64) stroke.Point { return pt(x0+s*(x1-x0), y0+s*(y1-y0)) }
	return []stroke.Node{straight(at(joinRun/l), d, w), straight(at(1-joinRun/l), d, w)}
}

// scriptA draws 𝒜: a hairline which rises from a teardrop at the lower
// left, turns at the apex and falls as the thick right leg to its exit, and
// a hairline bar.
func scriptA(f scriptPen) []stroke.Stroke {
	apex := 410.0
	d, c := f.stemOut(apex)
	return []stroke.Stroke{
		f.st(scRound, scCut, append(f.rising(apex, d), f.exit(c, f.H-joinRun)...)...),
		f.st(scRound, scRound, f.h(220, 250, 8), f.h(540, 285, 0)),
	}
}

// scriptB draws ℬ: the entry over the top into the upper bowl, which ends
// in the stem at the waist, the stem with its foot, which starts inside the
// entry, and the lower bowl from the waist.
func scriptB(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(scRound, scHidden,
			f.dropStart(50, H-170, 60, f.drop),
			f.n(300, H+O-t/2, 0),
			f.n(480, H*0.76, 270),
			f.n(360, H*0.535, 200),
			f.h(230, H*0.52, 190),
		),
		f.st(tipEnd, scRound, f.hanging(240, H-20)...),
		f.st(scHidden, scHidden,
			f.h(230, H*0.53, -10),
			f.n(385, H*0.50, 5),
			f.n(540, H*0.26, 270),
			f.n(340, -O+t/2, 180),
			f.n(215, 90, 150),
		),
	}
}

// scriptC draws 𝒞: one stroke which starts in a teardrop inside the curl
// at the upper right, rises and turns over the top, falls down the left
// side, turns round the bottom and rises to a hairline end.
func scriptC(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 520.0
	return []stroke.Stroke{f.st(scRound, scCut,
		f.dropStart(w-120, H-210, 30, f.drop),
		f.n(w-30, H-115, 85),
		f.n(w-150, H+O-t/2, 180),
		f.n(f.thick/2, H*0.47, 270),
		f.n(w*0.47, -O+t/2, 0),
		f.hairEnd(w-10, 150, 55),
	)}
}

// scriptD draws 𝒟: the stem, which starts inside the bowl and ends in it
// at the foot, and the bowl, which comes in from a teardrop at the left
// over the top, round the right and along the bottom to the left, where it
// ends in a teardrop beyond the stem.
func scriptD(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.h(250, H-25, 265),
			f.n(222, H*0.45, 261),
			f.h(183, 15, 254),
		),
		f.st(scRound, scRound,
			f.dropStart(50, H-170, 60, f.drop),
			f.n(300, H+O-t/2, 0),
			f.n(580, H*0.5, 270),
			f.n(330, -O+t/2, 180),
			f.dropEnd(f.drop/2, 150, 85, f.drop),
		),
	}
}

// scriptE draws ℰ: the upper bowl from a teardrop at the upper right over
// the top and down the left into a teardrop at the waist, and the lower
// bowl from the waist round the bottom into a hairline end.
func scriptE(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 500.0
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(w-f.drop/2, H-160, 85, f.drop),
			f.n((w+170)/2, H+O-t/2, 180),
			f.n(170, H*0.77, 270),
			f.n(280, H*0.54+t/2, 0),
			f.dropEnd(350, H*0.56, 20, 0.7*f.drop),
		),
		f.st(scHidden, scCut,
			f.nw(300, H*0.54+t/2, 180, 0.6*f.hair),
			f.n(f.thick/2, H*0.27, 270),
			f.n(w*0.47, -O+t/2, 0),
			f.hairEnd(w-10, 150, 55),
		),
	}
}

// scriptTop returns the top stroke of 𝒯, ℱ, ℐ and 𝒥: a wave from a
// teardrop at the left to a hairline end at x1.
func scriptTop(f scriptPen, x1 float64) stroke.Stroke {
	H := f.H
	return f.st(scRound, scCut,
		f.dropStart(30, H-110, 70, f.drop),
		f.n(140, H-35, 5),
		f.ns(330, H-55, -3),
		f.hairEnd(x1, H-10, 25),
	)
}

// scriptF draws ℱ: the top of 𝒯, its stem, which starts inside the top,
// and a hairline bar.
func scriptF(f scriptPen) []stroke.Stroke {
	H := f.H
	return []stroke.Stroke{
		scriptTop(f, 620),
		f.st(tipEnd, scRound, f.hanging(350, H-55)...),
		f.st(scCut, scCut,
			f.hairEnd(220, H*0.40, 15),
			f.h(300, H*0.43, 0),
			f.hairEnd(440, H*0.45, 15),
		),
	}
}

// scriptG draws 𝒢: the round of 𝒞, which rises on the right and ends in
// a hairline inside the stem, and the stem, which comes in from a teardrop
// at the left, falls below the baseline and turns to the left into a
// teardrop.
func scriptG(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 540.0
	return []stroke.Stroke{
		f.st(scRound, scHidden,
			f.dropStart(w-f.drop/2, H-160, 85, f.drop),
			f.n(w*0.55, H+O-t/2, 180),
			f.n(f.thick/2, H*0.47, 270),
			f.n(w*0.45, -O+t/2, 0),
			f.h(w-30, H*0.27, 80),
		),
		f.st(scRound, scRound,
			f.dropStart(w-215, H*0.43, 30, 0.7*f.drop),
			f.n(w-100, H*0.5, 0),
			f.n(w-25, H*0.28, 268),
			f.n(w-60, -30, 255),
			f.n(w-170, -100, 190),
			f.dropEnd(w-290, -60, 120, 0.8*f.drop),
		),
	}
}

// scriptH draws ℋ: the left stem with its entry and foot, the right stem,
// which a short hairline rises to and turns into at the top, with its exit,
// and a hairline bar.
func scriptH(f scriptPen) []stroke.Stroke {
	H := f.H
	return []stroke.Stroke{
		f.leftStem(230),
		f.st(scRound, scCut, f.fromApex(520, 62)...),
		f.st(scRound, scRound, f.h(160, H*0.48, 5), f.h(540, H*0.50, 0)),
	}
}

// scriptI draws ℐ: one stroke from a teardrop at the left along the top,
// round into the stem and down to its foot, which turns to the left.
func scriptI(f scriptPen) []stroke.Stroke {
	H := f.H
	x, r := 380.0, 1.2*f.hair
	nodes := []stroke.Node{
		f.dropStart(40, H-110, 70, f.drop),
		f.n(150, H-30, 5),
		f.h(270, H-40, -4),
	}
	nodes = append(nodes, f.turnR(x, H-45, -10, -86, true, r)...)
	nodes = append(nodes, f.foot(x+r, H-joinRun)...)
	return []stroke.Stroke{f.st(scRound, scRound, nodes...)}
}

// scriptJ draws 𝒥: the top of 𝒯, shorter, and the stem, which starts
// inside it, falls below the baseline and turns to the left into a
// teardrop.
func scriptJ(f scriptPen) []stroke.Stroke {
	H := f.H
	return []stroke.Stroke{
		scriptTop(f, 560),
		f.st(scRound, scRound,
			f.n(380, H-80, 266),
			f.n(340, H*0.3, 255),
			f.n(260, -f.D+60, 220),
			f.n(150, -f.D+30, 170),
			f.dropEnd(60, -f.D+120, 100, 0.8*f.drop),
		),
	}
}

// scriptK draws 𝒦: the stem of ℋ, and the arm from a teardrop at the
// upper right down to the stem, from where the leg falls to its exit.
func scriptK(f scriptPen) []stroke.Stroke {
	H := f.H
	return []stroke.Stroke{
		f.leftStem(230),
		f.st(scRound, scRound,
			f.dropStart(570, H-70, 190, f.drop),
			f.n(330, H*0.5, 225),
			f.h(220, H*0.42, 210),
		),
		f.st(scHidden, scCut,
			append([]stroke.Node{f.h(250, H*0.47, -62)}, f.stemExit(400)[1:]...)...,
		),
	}
}

// scriptL draws ℒ: a teardrop inside the curl at the top right, as that of
// 𝒞, from which the stroke rises and curls over the top to the left into
// the stem, which falls in a curve to the lower left, makes a loop there
// and runs along the baseline to the right into an end which rises.
func scriptL(f scriptPen) []stroke.Stroke {
	H, t := f.H, f.thin
	// the loop grows with the pen about its middle, and wider than high,
	// so that its counter stays open
	g := f.thick / 70
	lx, ly := 100.0, 100+50*(g-1)
	gx := 1 + 1.3*(g-1)
	q := func(dx, dy float64) (float64, float64) { return lx + gx*dx, ly + g*dy }
	x1, y1 := q(45, -50)
	x2, y2 := q(-75, 5)
	x3, y3 := q(20, 50)
	x4, y4 := q(110, -45)
	return []stroke.Stroke{f.st(scRound, scCut,
		f.dropStart(470, H-200, 30, 0.9*f.drop),
		f.nw(565, H-110, 85, 0.55*f.thick),
		f.n(440, H-t/2, 180),
		f.n(320, H-110, 240),
		f.n(265, H*0.5, 258),
		f.n(200, 150+100*(g-1), 250),
		f.nw(x1, y1, 220, 0.8*f.thick),
		f.nw(x2, y2, 92, 0.7*f.thick),
		f.n(x3, y3, -15),
		f.nw(x4, y4, -45, 0.75*f.thick),
		f.n(320+100*(g-1), t/2-8, -5),
		f.n(470, 20, 10),
		f.hairEnd(580, 90, 45),
	)}
}

// scriptM draws ℳ in one stroke: the hairline of 𝒜 to the first apex, a
// thick stroke down to the vertex, a hairline up to the second apex and the
// thick right leg down to its exit, turning at each point.
func scriptM(f scriptPen) []stroke.Stroke {
	H, hr := f.H, f.hair/2
	a1, a2 := 340.0, 660.0
	v := a1 + 60
	r := turnRadius * f.hair
	dd := math.Atan2(-(H-2*hr-2*r), v-a1) * 180 / math.Pi
	up := math.Atan2(H-2*hr, a2-v) * 180 / math.Pi
	nodes := f.rising(a1, dd+downBend)
	t1 := nodes[len(nodes)-3:]
	b := f.turn(v, hr, dd+downBend, up-joinBend, false)
	nodes = append(nodes, f.down(t1[2], b[0], stroke.Auto)...)
	nodes = append(nodes, b...)
	ap := f.fromApex(a2, up)
	nodes = append(nodes, f.link(b[2], ap[2], f.hair)...)
	nodes = append(nodes, ap[2:]...)
	return []stroke.Stroke{f.st(scRound, scCut, nodes...)}
}

// scriptN draws 𝒩 in one stroke: the hairline of ℳ to the apex, the thick
// diagonal down to the lower right and a hairline up the right side into a
// teardrop.
func scriptN(f scriptPen) []stroke.Stroke {
	H, hr := f.H, f.hair/2
	a := 330.0
	v := a + 0.5*H
	r := turnRadius * f.hair
	dd := math.Atan2(-(H-2*hr-2*r), v-a) * 180 / math.Pi
	nodes := f.rising(a, dd+downBend)
	t1 := nodes[len(nodes)-3:]
	b := f.turn(v, hr, dd+downBend, 72, false)
	nodes = append(nodes, f.down(t1[2], b[0], stroke.Auto)...)
	nodes = append(nodes, b...)
	nodes = append(nodes,
		f.h(v+80, H*0.55, 82),
		f.dropEnd(v+100, H-50, 85, f.drop),
	)
	return []stroke.Stroke{f.st(scRound, scRound, nodes...)}
}

// scriptO draws 𝒪: one stroke from inside the top round the left, the
// bottom and the right, over the top again and out past the left side into
// a teardrop.
func scriptO(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 560.0
	return []stroke.Stroke{f.st(scRound, scRound,
		f.h(w*0.5, H-50, 195),
		f.nw(f.thick/2, H*0.5, 270, 0.7*f.thick),
		f.n(w*0.48, -O+t/2, 0),
		f.n(w-f.thick/2, H*0.52, 90),
		f.n(w*0.5, H+O-t/2, 180),
		f.n(w*0.1, H-40, 210),
		f.dropEnd(-40, H-150, 250, 0.8*f.drop),
	)}
}

// scriptP draws 𝒫: the bowl, which comes in from a teardrop at the left
// over the top and round the right back into the stem, and the stem, which
// starts inside the bowl, with its foot.
func scriptP(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(50, H-180, 70, f.drop),
			f.n(130, H-50, 30),
			f.n(320, H+O-t/2, 0),
			f.n(510, H*0.68, 270),
			f.n(340, H*0.36+t/2, 180),
			f.h(230, H*0.40, 160),
		),
		f.st(tipEnd, scRound, f.hanging(260, H-20)...),
	}
}

// scriptQ draws 𝒬: the round of 𝒪 and a tail from a hairline inside the
// lower left out through the bottom to the right.
func scriptQ(f scriptPen) []stroke.Stroke {
	return append(scriptO(f),
		f.st(scRound, scCut,
			f.h(170, 130, 250),
			f.n(240, 15, -40),
			f.h(450, -45, -5),
			f.hairEnd(640, -20, 25),
		),
	)
}

// scriptR draws ℛ: the bowl and the stem of 𝒫 and the leg, which leaves
// the bowl where it meets the stem and falls to its exit.
func scriptR(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(scRound, scRound,
			f.dropStart(50, H-180, 70, f.drop),
			f.n(130, H-50, 30),
			f.n(320, H+O-t/2, 0),
			f.n(510, H*0.72, 270),
			f.n(340, H*0.44+t/2, 180),
			f.h(230, H*0.46, 170),
		),
		f.st(tipEnd, scRound, f.hanging(260, H-20)...),
		f.st(scHidden, scCut,
			append([]stroke.Node{f.h(270, H*0.46, -45)}, f.stemExit(400)[1:]...)...,
		),
	}
}

// scriptS draws 𝒮: one stroke from a teardrop at the upper right over the
// top, through the spine, round the bottom and out to the left into a
// teardrop.  The bowls are ellipses which the spine joins along their
// common tangent.
func scriptS(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 500.0
	const spine = -37
	top, bot := H+O-t/2, -O+t/2
	up := func(dir float64) stroke.Node { return stroke.EllipseNode(290, 545, 150, top-545, dir, true) }
	lo := func(dir float64) stroke.Node { return stroke.EllipseNode(300, 150, 170, 150-bot, dir, false) }
	return []stroke.Stroke{f.st(scRound, scRound,
		f.dropStart(w-f.drop/2, H-160, 85, f.drop),
		up(180), up(270), up(spine),
		lo(spine), lo(-90), lo(180),
		f.n(90, 50, 160),
		f.dropEnd(-20, 170, 80, f.drop),
	)}
}

// scriptT draws 𝒯: the waved top and the stem, which starts inside it,
// with its foot.
func scriptT(f scriptPen) []stroke.Stroke {
	return []stroke.Stroke{scriptTop(f, 640), f.st(tipEnd, scRound, f.hanging(360, f.H-50)...)}
}

// scriptU draws 𝒰 in one stroke: the left side from the entry down, round
// the bottom and in a hairline up to the apex at the top right, which turns
// into the right stem down to its exit.
func scriptU(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	return []stroke.Stroke{
		f.st(scRound, scCut, append(append(f.stemEntry(205),
			f.stemNode(205, H*0.35),
			f.n(330, -O+t/2, 0),
		), f.fromApex(600, 66)...)...),
	}
}

// scriptV draws 𝒱: the entry of 𝒰 into a stem which falls to a point at
// the baseline, turns there and rises in a hairline at the right into a
// teardrop.
func scriptV(f scriptPen) []stroke.Stroke {
	H := f.H
	nodes := append(f.stemEntry(205), f.n(250, H*0.35, -78))
	nodes = append(nodes, f.turn(320, f.hair/2, -72, 60, false)...)
	nodes = append(nodes,
		f.h(520, H*0.45, 62),
		f.dropEnd(620, H-50, 75, f.drop),
	)
	return []stroke.Stroke{f.st(scRound, scRound, nodes...)}
}

// scriptW draws 𝒲 in one stroke: the left side of 𝒰 to the middle apex,
// which turns into a stem down, round the bottom and in a hairline up into
// a teardrop.
func scriptW(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	d, c := f.stemOut(530)
	tn := f.turn(530, H-f.hair/2, 66-joinBend, d, true)
	return []stroke.Stroke{
		f.st(scRound, scRound, append(append(f.stemEntry(205),
			f.stemNode(205, H*0.35),
			f.n(310, -O+t/2, 0),
		), append(append(f.lead(tn[0], 66, f.hair), tn...),
			f.stemNode(c, H-joinRun),
			f.n(c-15, H*0.3, 264),
			f.n(c+100, -O+t/2, 0),
			f.h(c+290, H*0.45, 65),
			f.dropEnd(c+360, H-50, 78, f.drop),
		)...)...),
	}
}

// scriptX draws 𝒳: a thick stroke from a teardrop at the upper left over a
// straight diagonal down to the exit at the lower right, and a hairline
// from a teardrop at the upper right down to a teardrop at the lower left.
func scriptX(f scriptPen) []stroke.Stroke {
	H, t := f.H, f.thin
	return []stroke.Stroke{
		f.st(scRound, scCut, append([]stroke.Node{
			f.dropStart(40, H-130, 70, f.drop),
			f.n(150, H-t/2-10, 0),
			f.ns(250, H*0.72, -64),
			f.ns(370, H*0.32, -64),
			f.n(440, 80, -50),
		}, f.stemExit(520 - exitScale*f.geo.ExitLowShift*f.gs)[2:]...)...),
		f.st(scRound, scRound,
			f.dropStart(600, H-90, 110, 0.8*f.drop),
			f.h(520, H-20, 190),
			f.h(310, H*0.5, 236),
			f.h(130, 40, 205),
			f.dropEnd(30, 80, 130, 0.8*f.drop),
		),
	}
}

// scriptY draws 𝒴 in one stroke: the left side of 𝒰 up to the apex, which
// turns into the right stem, falling below the baseline and turning to the
// left into a teardrop.
func scriptY(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	d, c := f.stemOut(600)
	return []stroke.Stroke{
		f.st(scRound, scRound, append(append(f.stemEntry(205),
			f.stemNode(205, H*0.4),
			f.n(320, H*0.08-O+t/2, 0),
			f.h(480, H*0.4, 64),
		), append(f.turn(600, H-f.hair/2, 70, d-2, true),
			f.n(c-8, H-joinRun, 265),
			f.n(c-60, 0, 255),
			f.n(c-160, -f.D+60, 210),
			f.n(c-280, -f.D+50, 160),
			f.dropEnd(c-350, -f.D+140, 90, 0.8*f.drop),
		)...)...),
	}
}

// scriptZ draws 𝒵 in one stroke: the top from a teardrop at the left to
// the upper right corner, the thick diagonal down to the lower left corner
// and the bottom from there in a wave to the right into a hairline end,
// turning at the corners.
func scriptZ(f scriptPen) []stroke.Stroke {
	H, hr := f.H, f.hair/2
	const d = 233
	t := f.turn(530, H-hr, 15, d-360+downBend, true)
	b := f.turn(75, hr, d-360+downBend, 15, false)
	nodes := []stroke.Node{
		f.dropStart(60, H-110, 70, f.drop),
		f.n(170, H-30, 5),
		f.h(380, H-50, 3),
	}
	nodes = append(nodes, t...)
	nodes = append(nodes, f.down(t[2], b[0], 0.8*f.thick)...)
	nodes = append(nodes, b...)
	nodes = append(nodes,
		f.n(200, 45, 5),
		f.ns(330, 20, -10),
		f.hairEnd(580, 70, 35),
	)
	return []stroke.Stroke{f.st(scRound, scCut, nodes...)}
}
