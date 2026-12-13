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
// point.  The free ends are balls at the starts of the strokes, at the
// turned feet and at the curls, and tapered hairlines at the exits.  A
// stroke which ends inside another ends on its centre line, hidden.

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

// he returns a node of a hairline which keeps its thickness.
func (f scriptPen) he(x, y, dir float64) stroke.Node {
	nd := f.h(x, y, dir)
	nd.DW = 0
	return nd
}

// tip returns the node of a thick stroke at a pointed join, where it
// starts or ends w0 thick, and grows to w over apexRun, the fastest at the
// tip, as under a pen which starts a stroke; out tells whether the stroke
// leaves the node.
func (f scriptPen) tip(x, y, dir, w0, w float64, out bool) stroke.Node {
	nd := f.nw(x, y, dir, w0)
	nd.DW = 2 * (w - w0) / apexRun
	if !out {
		nd.DW = -nd.DW
	}
	return nd
}

// foot returns the nodes of a straight stem whose centre stands at x down
// to its foot, which turns to the left into a ball (footBall).
func (f scriptPen) foot(x float64) []stroke.Node { return f.stemFoot(x) }

// exit returns the nodes of a straight stem whose centre stands at x from
// the height y down to its exit.
func (f scriptPen) exit(x, y float64) []stroke.Node {
	return append([]stroke.Node{f.stemNode(x, f.lat(y))}, f.stemExit(x)[1:]...)
}

// hanging returns the nodes of a stem whose centre stands at x, which
// starts hidden on the centre line of the stroke it hangs from, at the
// height y, where that stroke is w thick, and falls to the height y1.
func (f scriptPen) hanging(x, y, w, y1 float64) []stroke.Node {
	return []stroke.Node{f.tip(x, y, -90, w, f.across(f.stem), true), f.stemNode(x, f.lat(y1))}
}

// apexRun is the length over which a stem grows from the hairline at an
// apex to its thickness.
const apexRun = 90

// vertexY returns the height of the centre line of a hairline at the
// bottom of a vertex, whose ink reaches half the overshoot below the
// baseline.
func (f scriptPen) vertexY() float64 { return -f.O/2 + f.hair/2 }

// joinBend is the angle by which the centre line turns between a straight
// piece and a tight turn, so that the edges turn one way only on either
// side of the straight piece; leadRun is the length of a straight hairline
// which leads into a turn.
const (
	joinBend = 20.0
	leadRun  = 60.0
)

// straight returns a node of a straight piece in the direction d, w thick.
func straight(p stroke.Point, d, w float64) stroke.Node {
	return stroke.Node{P: p, Dir: d, K: 0, W: w, DW: 0}
}

// leftStem returns the stroke of the left stem of ℋ and 𝒦: the entry at
// its top and the foot.
func (f scriptPen) leftStem(c float64) stroke.Stroke {
	return f.st(f.entryBall(), f.footBall(), append(f.stemEntry(c), f.stemFoot(c)...)...)
}

// The hairline which rises from a ball at the lower left to the first apex
// of 𝒜, ℳ and 𝒩 passes through (risingX, risingY).
const (
	risingX = 190.0
	risingY = 110.0
)

// risingDir returns the direction, as set, of the hairline which rises
// from a ball at the lower left to the apex p, as at the start of 𝒜, ℳ
// and 𝒩: its centre line passes through (risingX, risingY) and its left
// edge through p.
func (f scriptPen) risingDir(p stroke.Point) float64 {
	return throughDir(f.final(pt(risingX, risingY)), p, 1, f.hair)
}

// rising returns the nodes of that hairline from its ball (risingBall) up
// to the foot of its straight part, which runs in the direction d.
func (f scriptPen) rising(d float64) []stroke.Node {
	return []stroke.Node{
		f.stalk(risingX-80, f.vertexY(), 0),
		f.upright(straight(f.final(pt(risingX, risingY)), d, f.hair)),
	}
}

// risingAt returns the x, upright, of the centre line of the hairline which
// rises in the direction d at the height y.
func (f scriptPen) risingAt(d, y float64) float64 {
	q := f.final(pt(risingX, risingY))
	u := unitDir(d)
	t := (y - q.Y) / u.Y
	return f.uprightPt(pt(q.X+t*u.X, y)).X
}

// risingBall is the start of a stroke which starts with rising.
func (f scriptPen) risingBall() stroke.End { return f.ball(footDepth) }

// apexJoin returns the pointed join at the apex p of a hairline which
// rises in the direction d and a stem which falls from it.
func (f scriptPen) apexJoin(p stroke.Point, d float64) pointJoin {
	return pointJoin{p: p, da: d, db: f.slantDown(), wa: f.hair, wb: f.across(f.stem), sa: 1, sb: 1}
}

// stemVertex returns the vertex at the foot of the outer edge of a stem
// which falls from the apex p.
func (f scriptPen) stemVertex(p stroke.Point) stroke.Point {
	d := f.slantDown()
	q := edgeCentre(p, d, f.across(f.stem), 1)
	q = edgeCentre(q, d, f.across(f.stem), 1)
	u := unitDir(d)
	t := (-f.O/2 - q.Y) / u.Y
	return pt(q.X+t*u.X, -f.O/2)
}

// diagonal returns the direction and the thickness of a thick straight
// stroke of the pen from the apex p, where its left edge passes, to the
// vertex v, where its right edge passes.
func (f scriptPen) diagonal(p, v stroke.Point) (float64, float64) {
	d := math.Atan2(v.Y-p.Y, v.X-p.X) * 180 / math.Pi
	w := f.penW(d)
	for range 4 {
		d = bandDir(p, v, 1, -1, w)
		w = f.penW(d)
	}
	return d, w
}

// circle returns the three nodes of a tight turn of the letter as it is
// set round the circle about c with the radius r, from the final
// direction in to out, turning left if ccw, made upright.
func (f scriptPen) circle(c stroke.Point, r, in, out float64, ccw bool) []stroke.Node {
	k, side := -1/r, 90.0
	if ccw {
		k, side = 1/r, -90
	}
	at := func(phi float64) stroke.Node {
		a := (phi + side) * math.Pi / 180
		return f.upright(stroke.Node{P: pt(c.X+r*math.Cos(a), c.Y+r*math.Sin(a)), Dir: phi, K: k, W: f.hair, DW: 0})
	}
	first, mid, last := at(in), at((in+out)/2), at(out)
	mid.Hairpin = true
	return []stroke.Node{first, mid, last}
}

// final returns the point of the letter as it is set, widened and sheared,
// of the point p of the upright drawing; finalDir the direction.
func (f scriptPen) final(p stroke.Point) stroke.Point { return pt(f.wide*p.X+f.k*p.Y, p.Y) }

func (f scriptPen) finalDir(d float64) float64 {
	r := d * math.Pi / 180
	return d + math.Remainder(math.Atan2(math.Sin(r), f.wide*math.Cos(r)+f.k*math.Sin(r))*180/math.Pi-d, 360)
}

// upright returns the node of the upright drawing which the widening and
// the shear make the node nd of the letter as it is set.
func (f scriptPen) upright(nd stroke.Node) stroke.Node {
	r := nd.Dir * math.Pi / 180
	ex, ey := (math.Cos(r)-f.k*math.Sin(r))/f.wide, math.Sin(r)
	g := math.Hypot(ex, ey)
	nd.P = pt((nd.P.X-f.k*nd.P.Y)/f.wide, nd.P.Y)
	nd.Dir += math.Remainder(math.Atan2(ey, ex)*180/math.Pi-nd.Dir, 360)
	if !math.IsNaN(nd.K) {
		nd.K /= f.wide * g * g * g
	}
	if !math.IsNaN(nd.DW) {
		nd.DW /= g
	}
	return nd
}

// turnAt returns the nodes of a tight turn, as turn, with its middle node
// at (x, y), turning right if cw and left if not.
func (f scriptPen) turnAt(x, y, in, out float64, cw bool) []stroke.Node {
	r := turnRadius * f.hair
	fi, fo := f.finalDir(in), f.finalDir(out)
	if cw {
		fo = fi - math.Mod(fi-fo+720, 360)
	} else {
		fo = fi + math.Mod(fo-fi+720, 360)
	}
	m := (fi + fo) / 2
	side := -90.0
	if cw {
		side = 90
	}
	q := f.final(pt(x, y))
	c := pt(q.X-r*math.Cos((m+side)*math.Pi/180), q.Y-r*math.Sin((m+side)*math.Pi/180))
	return f.circle(c, r, fi, fo, !cw)
}

// A pointJoin is a pointed join of the straight ends of two strokes, in the
// letter as it is set (widened and sheared): the stroke a runs into it in
// the direction da, wa thick, and the stroke b leaves it in the direction
// db, wb thick; their outer edges, on the side sa of a and sb of b (+1 the
// left, -1 the right), meet at the point p.  Each stroke ends on the line
// of the outer edge of the other, so that the join comes to a point and
// the stroke after it has its whole thickness at once.
type pointJoin struct {
	p      stroke.Point
	da, db float64
	wa, wb float64
	sa, sb float64
}

// unitDir returns the unit vector in the direction d (degrees).
func unitDir(d float64) stroke.Point {
	r := d * math.Pi / 180
	return pt(math.Cos(r), math.Sin(r))
}

// rayMeet returns the parameter t at which the line p + t u meets the line
// through q in the direction v.
func rayMeet(p, u, q, v stroke.Point) float64 {
	w := pt(q.X-p.X, q.Y-p.Y)
	return (w.X*v.Y - w.Y*v.X) / (u.X*v.Y - u.Y*v.X)
}

// edgeCentre returns a point of the centre line of a stroke in the direction d,
// w thick, whose edge on the side s passes through p.
func edgeCentre(p stroke.Point, d, w, s float64) stroke.Point {
	n := unitDir(d + 90)
	return pt(p.X-s*w/2*n.X, p.Y-s*w/2*n.Y)
}

// in returns the last two nodes of the stroke a of the pointed join c, a
// straight piece leadRun long which ends back before the outer edge of b,
// and the end of a; out the first two nodes of b, a straight piece which
// starts ahead beyond the outer edge of a, and the start of b.  The nodes
// and the ends are those of the upright drawing.
func (f scriptPen) in(c pointJoin, back float64) ([]stroke.Node, stroke.End) {
	q := edgeCentre(c.p, c.da, c.wa, c.sa)
	u := unitDir(c.da)
	t := rayMeet(q, u, c.p, unitDir(c.db)) - back
	at := func(t float64) stroke.Node {
		return f.upright(stroke.Node{P: pt(q.X+t*u.X, q.Y+t*u.Y), Dir: c.da, K: 0, W: c.wa, DW: 0})
	}
	n := unitDir(c.db + 90)
	e := pt(c.p.X-c.sb*joinInset*n.X, c.p.Y-c.sb*joinInset*n.Y)
	return []stroke.Node{at(t - leadRun), at(t)}, stroke.End{Kind: stroke.Clip, Q: f.uprightPt(e), Angle: f.uprightDir(c.db - c.sb*joinTilt)}
}

func (f scriptPen) out(c pointJoin, ahead float64) ([]stroke.Node, stroke.End) {
	q := edgeCentre(c.p, c.db, c.wb, c.sb)
	u := unitDir(c.db)
	t := rayMeet(q, u, c.p, unitDir(c.da)) + ahead
	at := func(t float64) stroke.Node {
		return f.upright(stroke.Node{P: pt(q.X+t*u.X, q.Y+t*u.Y), Dir: c.db, K: 0, W: c.wb, DW: 0})
	}
	n := unitDir(c.da + 90)
	e := pt(c.p.X-c.sa*joinInset*n.X, c.p.Y-c.sa*joinInset*n.Y)
	return []stroke.Node{at(t), at(t + leadRun)}, stroke.End{Kind: stroke.Clip, Q: f.uprightPt(e), Angle: f.uprightDir(c.da + c.sa*joinTilt)}
}

// joinInset is how far each stroke of a pointed join ends inside the
// other: its end lies on the line of the outer edge of the other moved
// that far in, so that the outlines do not run along each other.
const joinInset = 0.5

// joinTilt is the angle by which the line on which each stroke of a
// pointed join ends turns from the outer edge of the other into it, away
// from the point, so that the outlines part at once.
const joinTilt = 4.0

// bandDir returns the direction of a straight stroke w thick from the
// corner p, where its edge on the side sp passes, to the corner q, where
// its edge on the side sq passes.
func bandDir(p, q stroke.Point, sp, sq, w float64) float64 {
	phi := math.Atan2(q.Y-p.Y, q.X-p.X) * 180 / math.Pi
	l := math.Hypot(q.X-p.X, q.Y-p.Y)
	switch {
	case sp > 0 && sq < 0:
		return phi + math.Asin(w/l)*180/math.Pi
	case sp < 0 && sq > 0:
		return phi - math.Asin(w/l)*180/math.Pi
	}
	return phi
}

// throughDir returns the direction of a straight stroke w thick whose
// centre line passes through a and whose edge on the side s passes through
// the corner p ahead.
func throughDir(a, p stroke.Point, s, w float64) float64 {
	phi := math.Atan2(p.Y-a.Y, p.X-a.X) * 180 / math.Pi
	l := math.Hypot(p.X-a.X, p.Y-a.Y)
	return phi - s*math.Asin(w/2/l)*180/math.Pi
}

// penW returns the thickness which the pen gives a stroke in the final
// direction d.
func (f scriptPen) penW(d float64) float64 {
	n := unitDir(d + 90)
	u := unitDir(f.nib.Angle)
	v := unitDir(f.nib.Angle + 90)
	a := (n.X*u.X + n.Y*u.Y) * f.nib.Major / 2
	b := (n.X*v.X + n.Y*v.Y) * f.nib.Minor / 2
	return 2 * math.Hypot(a, b)
}

// uprightPt returns the point of the upright drawing which the widening
// and the shear make the point p; uprightDir the direction.
func (f scriptPen) uprightPt(p stroke.Point) stroke.Point {
	return pt((p.X-f.k*p.Y)/f.wide, p.Y)
}

func (f scriptPen) uprightDir(d float64) float64 {
	r := d * math.Pi / 180
	return d + math.Remainder(math.Atan2(math.Sin(r), (math.Cos(r)-f.k*math.Sin(r))/f.wide)*180/math.Pi-d, 360)
}

// apexAt returns the apex at x, of the letter as it is set: the point of
// the cap height, half the overshoot above it, of the upright x.
func (f scriptPen) apexAt(x float64) stroke.Point { return f.final(pt(x, f.H+f.O/2)) }

// vertexAt returns the vertex at x: the point half the overshoot below the
// baseline.
func (f scriptPen) vertexAt(x float64) stroke.Point { return f.final(pt(x, -f.O/2)) }

// slantDown is the direction, as set, of a stem which runs straight down
// in the upright drawing.
func (f scriptPen) slantDown() float64 { return f.finalDir(-90) }

// turnRadius is the radius of the centre line in the turn of a pointed
// join, in hairlines: a little over half, so that the inner edges meet in
// a point.
const turnRadius = 0.6

// topEntry returns the start of the top stroke of 𝒯, ℱ, ℐ, 𝒥, 𝒳 and 𝒵:
// the ball and the first two nodes, the second at x running to the right at
// the height y.
func (f scriptPen) topEntry(x, y float64) (stroke.End, []stroke.Node) {
	return f.stalkBall(-topEntryDepth), []stroke.Node{f.stalk(x-55, y-12, 30), f.n(x, y, 5)}
}

// topEntryDepth is the depth of the ball of topEntry in radii.
const topEntryDepth = 2.0

// bowlEntry returns the start of the stroke of ℬ, 𝒟, 𝒫 and ℛ which comes
// in from a ball at the left and runs over the top to the right: the ball
// and the nodes up to the top of the bowl at x.
func (f scriptPen) bowlEntry(x float64) (stroke.End, []stroke.Node) {
	H, O, t := f.H, f.O, f.thin
	return f.stalkBall(-topEntryDepth), []stroke.Node{
		f.stalk(50, H-135, 60),
		f.n(x, H+O-t/2, 0),
	}
}

// curlStart returns the start of the stroke of 𝒞, ℰ, 𝒢, ℒ and 𝒮 which
// curls from a ball inside the upper right out and round over the top to
// the left: the ball and the nodes up to the right side at x, from where
// the stroke rises to the top.
func (f scriptPen) curlStart(x float64) (stroke.End, []stroke.Node) {
	H, g := f.H, math.Pow(f.thick/curlPen, 0.5)
	return f.stalkBall(curlDepth), []stroke.Node{
		f.stalk(x-65*g, H-195*g, 20),
		f.nw(x, H-105*g, 85, 0.7*f.thick),
	}
}

// curlDepth is the depth of the ball of curlStart in radii; curlPen the
// major axis of the pen for which the curl is drawn, which grows slowly
// with it.
const (
	curlDepth = 1.6
	curlPen   = 88.0
)

// tail returns the nodes of a descender which leaves a stem falling
// towards the baseline at x and turns below it to the left into a ball
// (tailBall) w further left, its lowest ink tailDepth below the baseline.
func (f scriptPen) tail(x, w float64) []stroke.Node {
	return []stroke.Node{
		f.n(x-35, -70, 240),
		f.n(x-0.5*w, -tailDepth+f.thin/2, 180),
		f.stalk(x-w, -tailDepth+tailRise*f.stem, 135),
	}
}

// tailBall is the end of a stroke which ends in tail.
func (f scriptPen) tailBall() stroke.End { return f.ball(tailBallDepth) }

// tailDepth is the depth of the descenders below the baseline, tailRise
// the height above it at which the stalk of the ball ends in stem widths,
// and
// tailBallDepth the depth of the ball in radii.
const (
	tailDepth     = 135
	tailRise      = 0.1
	tailBallDepth = 1.2
)

// scriptA draws 𝒜: a hairline which rises from a ball at the lower left to
// the apex, the thick right leg, which falls from the apex to its exit,
// and a hairline bar from the rising hairline to beyond the leg.
func scriptA(f scriptPen) []stroke.Stroke {
	p := f.apexAt(410)
	d := f.risingDir(p)
	j := f.apexJoin(p, d)
	a, aEnd := f.in(j, 40)
	b, bStart := f.out(j, 30)
	c := b[0].P.X
	y0, y1 := 255.0, 280.0
	return []stroke.Stroke{
		f.st(f.risingBall(), aEnd, append(f.rising(d), a...)...),
		f.st(bStart, scCut, append(b, f.exit(c, f.H*0.5)...)...),
		f.st(scHidden, scCut, f.h(f.risingAt(d, y0), y0, 6), f.hairEnd(c+f.stem/2+35, y1, 4)),
	}
}

// scriptB draws ℬ: the entry over the top into the upper bowl, which ends
// in the stem at the waist; the stem, which hangs from the entry and ends
// in the bottom of the lower bowl; and the lower bowl from the waist round
// the bottom and along the baseline to the left into a ball.
func scriptB(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	c := 240.0
	low := f.footLow(c)
	start, entry := f.bowlEntry(300)
	return []stroke.Stroke{
		f.st(start, scHidden, append(entry,
			f.n(480, H*0.76, 270),
			f.n(360, H*0.535, 200),
			f.h(c, H*0.52, 180),
		)...),
		f.st(scHidden, scHidden, append(f.hanging(c, H-12, f.hair, f.lat(footTurn*f.lo.ExitTurn*f.sc)),
			f.nw(low+50, -O+t/2, 180, 0.8*f.hair))...),
		f.st(scHidden, f.footBall(),
			f.h(c, H*0.53, 0),
			f.n(410, H*0.44, 5),
			f.n(540, H*0.26, 270),
			f.n(340, -O+t/2, 180),
			f.stalk(low, -O+f.hair/2, 180),
		),
	}
}

// scriptC draws 𝒞: one stroke which curls from a ball inside the upper
// right out and over the top, falls down the left side, turns round the
// bottom and rises to a hairline end.
func scriptC(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 520.0
	start, curl := f.curlStart(w - 45)
	return []stroke.Stroke{f.st(start, scCut, append(curl,
		f.n(w-190, H+O-t/2, 180),
		f.n(f.thick/2, H*0.47, 270),
		f.n(w*0.47+40, -O+t/2, 0),
		f.hairEnd(w-10, 150, 55),
	)...)}
}

// scriptD draws 𝒟: the stem, which hangs from the bowl and ends in its
// bottom, and the bowl, which comes in from a ball at the left over the
// top, round the right and along the bottom to the left, where it turns up
// into a ball beyond the stem.
func scriptD(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	c := 230.0
	start, entry := f.bowlEntry(300)
	return []stroke.Stroke{
		f.st(scHidden, scHidden, append(f.hanging(c, H-15, f.hair, 150),
			f.nw(c-60, -O+t/2, 180, 0.8*f.hair))...),
		f.st(start, f.footBall(), append(entry,
			f.n(580, H*0.5, 270),
			f.n(330, -O+t/2, 180),
			f.stalk(f.footLow(c), -O+f.hair/2, 180),
		)...),
	}
}

// scriptE draws ℰ: the upper bowl, which curls from a ball inside the
// upper right over the top and down the left into a ball at the waist, and
// the lower bowl from the waist round the bottom into a hairline end.
func scriptE(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 500.0
	start, curl := f.curlStart(w - 45)
	// the waist lies lower as the pen grows, to keep the upper bowl open
	// under the ball of the curl
	y := H*0.56 - 0.9*(f.thick-curlPen)
	return []stroke.Stroke{
		f.st(start, f.ball(1.2), append(curl,
			f.n((w+170)/2-30, H+O-t/2, 180),
			f.n(170, H*0.77, 270),
			f.n(280, y-H*0.02+t/2, 0),
			f.stalk(340, y, 15),
		)...),
		f.st(scHidden, scCut,
			f.he(345, y, 190),
			f.n(f.thick/2, H*0.27, 270),
			f.n(w*0.47+40, -O+t/2, 0),
			f.hairEnd(w-10, 150, 55),
		),
	}
}

// scriptTop returns the top stroke of 𝒯, ℱ, ℐ and 𝒥: a wave from a ball
// at the left to a hairline end at x1.
func scriptTop(f scriptPen, x1 float64) stroke.Stroke {
	H := f.H
	start, entry := f.topEntry(140, H-30)
	return f.st(start, scCut, append(entry,
		f.ns(330, H-55, -3),
		f.hairEnd(x1, H-10, 25),
	)...)
}

// scriptTopY returns the height of the centre line of scriptTop at x,
// between its straight node and its end.
func scriptTopY(f scriptPen, x float64) float64 {
	return f.H - 55 + 0.6*(x-330)*math.Tan(-3*math.Pi/180)
}

// scriptF draws ℱ: the top of 𝒯, its stem, which hangs from the top, with
// its foot, and a hairline bar.
func scriptF(f scriptPen) []stroke.Stroke {
	H := f.H
	c := 350.0
	// The bar reaches as far beyond the right edge of the stem in the bold
	// as in the regular.
	reach := (f.stem - 2*math.Round(f.geo.Stem*f.gs/2)) / 2
	return []stroke.Stroke{
		scriptTop(f, 620),
		f.st(scHidden, f.footBall(), append(f.hanging(c, scriptTopY(f, c), f.hair, H-55-apexRun), f.foot(c)...)...),
		f.st(scCut, scCut,
			f.nw(225, H*0.40, 15, 0.6*f.hair),
			f.h(300, H*0.43, 0),
			f.nw(445+reach, H*0.45, 15, 0.6*f.hair),
		),
	}
}

// scriptG draws 𝒢: the curl and the bowl of 𝒞, whose stroke comes round
// the bottom and rises on the right as a hairline to a point at half the
// cap height, and the stem, which falls from there through the baseline
// into a descender turning to the left into a ball, which stays below the
// bowl.
func scriptG(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 540.0
	start, curl := f.curlStart(w - 45)
	j := f.apexJoin(f.final(pt(w-15, H*0.5)), f.finalDir(62))
	a, aEnd := f.in(j, 40)
	b, bStart := f.out(j, 30)
	c := b[0].P.X
	return []stroke.Stroke{
		f.st(start, aEnd, append(append(curl,
			f.n(w*0.55-40, H+O-t/2, 180),
			f.n(f.thick/2, H*0.47, 270),
			f.he(w*0.5, -O+f.hair/2, 0),
		), a...)...),
		f.st(bStart, f.tailBall(), append(append(b,
			f.stemNode(c, H*0.1),
		), f.tail(c, 360)...)...),
	}
}

// scriptH draws ℋ: the left stem with its entry and foot, the right stem,
// which a short hairline rises to from a ball and meets at a point at the
// top, with its exit, and a hairline bar from the left stem to beyond the
// right.
func scriptH(f scriptPen) []stroke.Stroke {
	H := f.H
	c0 := 230.0
	p := f.apexAt(520)
	j := f.apexJoin(p, f.finalDir(62))
	a, aEnd := f.in(j, 30)
	b, bStart := f.out(j, 30)
	c1 := b[0].P.X
	a[0].W = f.hair
	return []stroke.Stroke{
		f.leftStem(c0),
		f.st(f.ball(-2.4), aEnd, a...),
		f.st(bStart, scCut, append(b, f.exit(c1, H*0.5)...)...),
		f.st(scHidden, scCut, f.h(c0, H*0.48, 3), f.hairEnd(c1+f.stem/2+35, H*0.50, 0)),
	}
}

// scriptI draws ℐ: the top of 𝒯, shorter, and the stem, which hangs from
// it, with its foot.
func scriptI(f scriptPen) []stroke.Stroke {
	c := 360.0
	return []stroke.Stroke{
		scriptTop(f, 480),
		f.st(scHidden, f.footBall(), append(f.hanging(c, scriptTopY(f, c), f.hair, f.H-55-apexRun), f.foot(c)...)...),
	}
}

// scriptJ draws 𝒥: the top of 𝒯, shorter, and the stem, which hangs from
// it, falls below the baseline and turns to the left into a bowl, which
// rises into a ball.
func scriptJ(f scriptPen) []stroke.Stroke {
	c := 340.0
	return []stroke.Stroke{
		scriptTop(f, 470),
		f.st(scHidden, f.tailBall(), append(f.hanging(c, scriptTopY(f, c), f.hair, f.H*0.3),
			f.tail(c, 285)...)...),
	}
}

// scriptK draws 𝒦: the stem of ℋ, and one stroke from a ball at the upper
// right down to the stem, where it turns on the stem's centre line and
// falls as the leg to its exit.
func scriptK(f scriptPen) []stroke.Stroke {
	H := f.H
	c := 230.0
	return append([]stroke.Stroke{f.leftStem(c)},
		f.st(f.ball(1.6), scCut, append(append([]stroke.Node{
			f.stalk(545, H-55, 200),
			f.n(330, H*0.52, 225),
		}, f.turnAt(c+50-0.55*f.stem, H*0.45, 215, 305, false)...),
			f.n(330, H*0.25, -62),
			f.stemExit(420)[2],
			f.stemExit(420)[3],
		)...))
}

// scriptL draws ℒ: a ball inside the curl at the top right, as that of 𝒞,
// from which the stroke rises and curls over the top to the left into the
// stem, which falls in a curve to the lower left, makes a loop there and
// runs along the baseline to the right into an end which rises.
func scriptL(f scriptPen) []stroke.Stroke {
	H, t := f.H, f.thin
	// the loop grows with the pen about its middle, and wider than high,
	// so that its counter stays open
	g := f.thick / 70
	lx, ly := 100.0, 105+50*(g-1)
	gx := 1 + 1.3*(g-1)
	q := func(dx, dy float64) (float64, float64) { return lx + gx*dx, ly + g*dy }
	x1, y1 := q(45, -55)
	x2, y2 := q(-80, 5)
	x3, y3 := q(20, 55)
	start, curl := f.curlStart(570)
	return []stroke.Stroke{f.st(start, scCut, append(curl,
		f.n(440, H-t/2, 180),
		f.n(320, H-110, 240),
		f.n(265, H*0.5, 258),
		f.n(200, 155+100*(g-1), 250),
		f.n(x1, y1, 210),
		f.n(x2, y2, 90),
		f.n(x3, y3, -40),
		f.n(300+100*(g-1), t/2-6, -5),
		f.n(420+100*(g-1), t/2-2, 5),
		f.hairEnd(525+100*(g-1), 80, 45),
	)...)}
}

// scriptM draws ℳ: the hairline of 𝒜 to the first apex, a thick stroke
// down to the vertex, a hairline up to the second apex and the thick right
// leg down to its exit, meeting at points.
func scriptM(f scriptPen) []stroke.Stroke {
	p1, v1, p2 := f.apexAt(340), f.vertexAt(400), f.apexAt(660)
	dh := f.risingDir(p1)
	dd, wd := f.diagonal(p1, v1)
	du := bandDir(v1, p2, -1, 1, f.hair)
	j1 := pointJoin{p: p1, da: dh, db: dd, wa: f.hair, wb: wd, sa: 1, sb: 1}
	j2 := pointJoin{p: v1, da: dd, db: du, wa: wd, wb: f.hair, sa: -1, sb: -1}
	j3 := f.apexJoin(p2, du)
	a1, e1 := f.in(j1, 40)
	b1, s1 := f.out(j1, 30)
	a2, e2 := f.in(j2, 30)
	b2, s2 := f.out(j2, 30)
	a3, e3 := f.in(j3, 30)
	b3, s3 := f.out(j3, 30)
	return []stroke.Stroke{
		f.st(f.risingBall(), e1, append(f.rising(dh), a1...)...),
		f.st(s1, e2, append(b1, a2...)...),
		f.st(s2, e3, append(b2, a3...)...),
		f.st(s3, scCut, append(b3, f.exit(b3[0].P.X, f.H*0.5)...)...),
	}
}

// scriptN draws 𝒩: the hairline of ℳ to the apex, the thick diagonal down
// to the vertex at the lower right and a hairline up the right side into
// a ball, meeting at points.
func scriptN(f scriptPen) []stroke.Stroke {
	H := f.H
	a := 300.0
	v := a + 0.42*H
	p1, v1 := f.apexAt(a), f.vertexAt(v)
	dh := f.risingDir(p1)
	dd, wd := f.diagonal(p1, v1)
	top := f.final(pt(v+75, H-130))
	du := throughDir(top, v1, 1, f.hair) + 180
	j1 := pointJoin{p: p1, da: dh, db: dd, wa: f.hair, wb: wd, sa: 1, sb: 1}
	j2 := pointJoin{p: v1, da: dd, db: du, wa: wd, wb: f.hair, sa: -1, sb: -1}
	a1, e1 := f.in(j1, 40)
	b1, s1 := f.out(j1, 30)
	a2, e2 := f.in(j2, 30)
	b2, s2 := f.out(j2, 30)
	return []stroke.Stroke{
		f.st(f.risingBall(), e1, append(f.rising(dh), a1...)...),
		f.st(s1, e2, append(b1, a2...)...),
		f.st(s2, f.stalkBall(-armDepth), append(b2[:1], f.h(v+65, H*0.55, 82), f.stalk(v+75, H-130, 95))...),
	}
}

// armDepth is the depth in radii of the ball at the top of the right arm
// of 𝒩, 𝒱 and 𝒲.
const armDepth = 2.2

// scriptO draws 𝒪: one stroke from inside the top stroke round the left,
// the bottom and the right, over the top again and out past the left side
// into a ball.
func scriptO(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	w := 560.0
	return []stroke.Stroke{f.st(scHidden, f.ball(2.0),
		f.he(w*0.5, H+O-t/2-6, 192),
		f.nw(f.thick/2, H*0.5, 270, 0.8*f.thick),
		f.n(w*0.48+40, -O+t/2, 0),
		f.n(w-f.thick/2, H*0.52, 90),
		f.n(w*0.5-40, H+O-t/2, 180),
		f.n(w*0.1, H-50, 215),
		f.stalk(-10, H-140, 245),
	)}
}

// scriptP draws 𝒫: the bowl, which comes in from a ball at the left over
// the top and round the right back into the stem, and the stem, which
// hangs from the bowl, with its foot.
func scriptP(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	c := 345.0
	start, entry := f.bowlEntry(340)
	return []stroke.Stroke{
		f.st(start, scHidden, append(entry,
			f.n(540, H*0.68, 270),
			f.n(380, H*0.36+t/2, 180),
			f.h(c, H*0.37+t/2, 180),
		)...),
		f.st(scHidden, f.footBall(), append(f.hanging(c, H+O-t/2-8, f.hair, H-apexRun), f.foot(c)...)...),
	}
}

// scriptQ draws 𝒬: the round of 𝒪 and a tail, which starts on the centre
// line of the round at the lower left, crosses it as a hairline and sweeps
// out under the bottom to the right.
func scriptQ(f scriptPen) []stroke.Stroke {
	return append(scriptO(f),
		f.st(scHidden, scCut,
			f.he(110, 110, -50),
			f.h(230, -20, -25),
			f.n(400, -55, -2),
			f.hairEnd(620, -25, 25),
		),
	)
}

// scriptR draws ℛ: the bowl and the stem of 𝒫, and the leg, which the bowl
// turns into on the stem's centre line and which falls to its exit.
func scriptR(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	c := 260.0
	start, entry := f.bowlEntry(320)
	return []stroke.Stroke{
		f.st(start, scCut, append(append(entry,
			f.n(510, H*0.72, 270),
			f.n(340, H*0.44+t/2, 180),
		), append(f.turnAt(c+5, H*0.45, 180, 300, false),
			f.n(350, H*0.22, -60),
			f.stemExit(430)[2],
			f.stemExit(430)[3],
		)...)...),
		f.st(scHidden, f.footBall(), append(f.hanging(c, H+O-t/2-8, f.hair, H-apexRun), f.foot(c)...)...),
	}
}

// scriptS draws 𝒮: one stroke which curls from a ball inside the upper
// right over the top, through the spine, round the bottom and out to the
// left into a ball.  The bowls are ellipses which the spine joins along
// their common tangent.
func scriptS(f scriptPen) []stroke.Stroke {
	H, O, t := f.H, f.O, f.thin
	const spine = -55
	top, bot := H+O-t/2, -O+t/2
	up := func(dir float64) stroke.Node { return stroke.EllipseNode(250, 540, 145, top-540, dir, true) }
	lo := func(dir float64) stroke.Node { return stroke.EllipseNode(320, 155, 165, 155-bot, dir, false) }
	start, curl := f.curlStart(430)
	return []stroke.Stroke{f.st(start, f.ball(1.8), append(curl,
		up(180), up(270), up(spine),
		lo(spine), lo(-90), lo(180),
		f.stalk(110, 45, 165),
	)...)}
}

// scriptT draws 𝒯: the waved top and the stem, which hangs from it, with
// its foot.
func scriptT(f scriptPen) []stroke.Stroke {
	c := 360.0
	return []stroke.Stroke{
		scriptTop(f, 640),
		f.st(scHidden, f.footBall(), append(f.hanging(c, scriptTopY(f, c), f.hair, f.H-55-apexRun), f.foot(c)...)...),
	}
}

// scriptU draws 𝒰: the left side from the entry down, round the bottom and
// in a hairline up to the apex at the top right, and the right stem, which
// falls from the apex to its exit.
func scriptU(f scriptPen) []stroke.Stroke {
	H, O := f.H, f.O
	j := f.apexJoin(f.apexAt(625), f.finalDir(60))
	a, aEnd := f.in(j, 60)
	b, bStart := f.out(j, 30)
	return []stroke.Stroke{
		f.st(f.entryBall(), aEnd, append(append(f.stemEntry(205),
			f.stemNode(205, H*0.35),
			f.he(315, -O+f.hair/2, 0),
		), a...)...),
		f.st(bStart, scCut, append(b, f.exit(b[0].P.X, H*0.5)...)...),
	}
}

// scriptV draws 𝒱: the entry of 𝒰 into a stem which falls to a point at
// the baseline, from where a hairline rises at the right into a ball.
func scriptV(f scriptPen) []stroke.Stroke {
	H := f.H
	c := 205.0
	stem := f.final(pt(c, f.H))
	v := f.stemVertex(edgeCentre(stem, f.slantDown(), f.across(f.stem), -1))
	top := f.final(pt(540, H-130))
	du := throughDir(top, v, 1, f.hair) + 180
	j := pointJoin{p: v, da: f.slantDown(), db: du, wa: f.across(f.stem), wb: f.hair, sa: -1, sb: -1}
	a, aEnd := f.in(j, 40)
	b, bStart := f.out(j, 30)
	return []stroke.Stroke{
		f.st(f.entryBall(), aEnd, append(append(f.stemEntry(c), f.stemNode(c, H*0.35)), a...)...),
		f.st(bStart, f.stalkBall(-armDepth), append(b[:1], f.h(450, H*0.45, 62), f.stalk(540, H-130, 85))...),
	}
}

// scriptW draws 𝒲: the left side of 𝒰 up to the middle apex, the middle
// stem, which falls from it to a point at the baseline, and a hairline from
// there up into a ball.
func scriptW(f scriptPen) []stroke.Stroke {
	H, O := f.H, f.O
	p := f.apexAt(635)
	j1 := f.apexJoin(p, f.finalDir(58))
	v := f.stemVertex(p)
	top := f.final(pt(860, H-130))
	du := throughDir(top, v, 1, f.hair) + 180
	j2 := pointJoin{p: v, da: f.slantDown(), db: du, wa: f.across(f.stem), wb: f.hair, sa: -1, sb: -1}
	a1, e1 := f.in(j1, 60)
	b1, s1 := f.out(j1, 30)
	a2, e2 := f.in(j2, 40)
	b2, s2 := f.out(j2, 30)
	return []stroke.Stroke{
		f.st(f.entryBall(), e1, append(append(f.stemEntry(205),
			f.stemNode(205, H*0.35),
			f.he(280, -O+f.hair/2, 0),
		), a1...)...),
		f.st(s1, e2, append(b1, a2...)...),
		f.st(s2, f.stalkBall(-armDepth), append(b2[:1], f.h(780, H*0.45, 65), f.stalk(860, H-130, 85))...),
	}
}

// scriptX draws 𝒳: a thick stroke from a ball at the upper left over a
// straight diagonal down to the exit at the lower right, and a hairline
// from a ball at the upper right down to a ball at the lower left.
func scriptX(f scriptPen) []stroke.Stroke {
	H := f.H
	start, entry := f.topEntry(150, H-f.thin/2-10)
	entry[1].Dir = 0
	ex := f.stemExit(520 - exitScale*f.geo.ExitLowShift*f.gs)
	return []stroke.Stroke{
		f.st(start, scCut, append(entry,
			f.ns(310, H*0.52, -64),
			f.n(440, 80, -50),
			ex[2], ex[3],
		)...),
		f.st(f.ball(1.6), f.ball(1.6),
			f.stalk(565, H-50, 160),
			f.he(500, H-25, 190),
			f.he(310, H*0.5, 236),
			f.he(200, 45, 215),
			f.stalk(40, 25, 175),
		),
	}
}

// scriptY draws 𝒴: the left side of 𝒰 up to the apex, and the right stem,
// which falls from the apex below the baseline and turns to the left into
// a ball.
func scriptY(f scriptPen) []stroke.Stroke {
	H, O := f.H, f.O
	j := f.apexJoin(f.apexAt(610), f.finalDir(60))
	a, aEnd := f.in(j, 60)
	b, bStart := f.out(j, 30)
	c := b[0].P.X
	return []stroke.Stroke{
		f.st(f.entryBall(), aEnd, append(append(f.stemEntry(205),
			f.stemNode(205, H*0.35),
			f.he(315, -O+f.hair/2, 0),
		), a...)...),
		f.st(bStart, f.tailBall(), append(append(b,
			f.stemNode(c, H*0.35),
		), f.tail(c, 320)...)...),
	}
}

// scriptZ draws 𝒵: the top from a ball at the left to the upper right
// corner, the thick diagonal down to the lower left corner and the bottom
// from there in a wave to the right into a hairline end, meeting at points.
func scriptZ(f scriptPen) []stroke.Stroke {
	H := f.H
	start, entry := f.topEntry(170, H-30)
	pt1, pt2 := f.final(pt(560, H-12)), f.final(pt(60, 8))
	dt := throughDir(f.final(pt(380, H-62)), pt1, 1, f.hair)
	wz := 0.62 * f.thick
	dd := bandDir(pt1, pt2, 1, -1, wz)
	db := throughDir(f.final(pt(200, 55)), pt2, 1, f.hair) + 180
	j1 := pointJoin{p: pt1, da: dt, db: dd, wa: f.hair, wb: wz, sa: 1, sb: 1}
	j2 := pointJoin{p: pt2, da: dd, db: db, wa: wz, wb: f.hair, sa: -1, sb: -1}
	a1, e1 := f.in(j1, 30)
	b1, s1 := f.out(j1, 30)
	a2, e2 := f.in(j2, 30)
	b2, s2 := f.out(j2, 30)
	return []stroke.Stroke{
		f.st(start, e1, append(append(entry, f.h(380, H-62, 3)), a1...)...),
		f.st(s1, e2, append(b1, a2...)...),
		f.st(s2, f.stalkBall(-1.4), append(b2[:1], f.n(200, 55, 5), f.n(340, 15, -10), f.h(500, 35, 20), f.stalk(570, 120, 80))...),
	}
}
