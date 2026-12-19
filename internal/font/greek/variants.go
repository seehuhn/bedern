// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The variant letters ϵ ϑ ϰ ϕ ϱ ϖ, drawn with the pen and the measures of
// the letters of the alphabet.

func init() {
	draw['ϵ'] = epsilonLunate
	draw['ϑ'] = thetaVar
	draw['ϰ'] = kappaVar
	draw['ϕ'] = phiStroked
	draw['ϱ'] = rhoVar
	draw['ϖ'] = piVar
}

// ϵ: the round of a c, open at the right, in one stroke from the cut at the
// upper right over the top, down the left side and round the bottom to the
// cut at the lower right, both cuts nearly upright; and the bar of the waist,
// from inside the left side to a little beyond the middle.
func epsilonLunate(c *ctx) letter {
	pen := c.pen
	yt := c.x + c.o - penWidth(pen, 0)/2
	yb := -c.o + penWidth(pen, 180)/2
	lx := 20 + penWidth(pen, 90)/2
	a := 170.0
	b := (yt - yb) / 2
	cx, cy := lx+a, (yt+yb)/2
	round := []stroke.Node{
		stroke.EllipseAt(cx, cy, a, b, 38, true),
		stroke.EllipseNode(cx, cy, a, b, 180, true),
		stroke.EllipseNode(cx, cy, a, b, -90, true),
		stroke.EllipseNode(cx, cy, a, b, -45, true),
		stroke.EllipseAt(cx, cy, a, b, 322, true),
	}
	bar := []stroke.Node{
		e(lx, cy+4, 0, c.width(44)),
		e(cx+40, cy+4, 0, c.width(44)),
	}
	return letter{adv: lx + 2*a + 40, strokes: []stroke.Stroke{
		{Nodes: round, Start: stroke.End{Kind: stroke.Cut, Line: true, Angle: 80},
			End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 100}},
		{Nodes: bar, Start: hidden, End: cut},
	}}
}

// ϑ: θ in one stroke.  A curl at the left below the x-height turns down
// into the arm, which joins the oval of θ on its left side a little below
// the middle; the stroke runs round the oval of θ down, round the bottom and
// up the right side to its top, and over the top into the loop, an oval
// narrower than θ whose top is that of θ, down its left side to its lowest
// point at the height of the bar of θ; from there the tail rises a little to
// the right across the right side into the end.  The thickness grows evenly
// from the start of the curl to the join, and on round the oval from the pen.
func thetaVar(c *ctx) letter {
	pen := c.pen
	ink := c.ink(360)
	left := 20 + thetaVarHook
	a := (ink - penWidth(pen, 90)) / 2
	b := (c.asc + 2*c.o - penWidth(pen, 180)) / 2
	cx, cy := left+ink/2, c.asc/2
	const th = -3.0
	ov := func(dir float64) stroke.Node { return tiltDir(cx, cy, a, b, th, dir) }
	// the loop: an ellipse turned as the oval, whose top is that of the
	// oval and whose lowest point lies on the centre line of the bar
	tp := ov(180)
	yb := cy - 2
	la := (c.ink(thetaVarLoop) - penWidth(pen, 90)) / 2
	lb := (tp.P.Y - yb) / 2
	var lcx, lcy float64
	for range 20 {
		t, u := tiltDir(0, 0, la, lb, th, 180).P, tiltDir(0, 0, la, lb, th, 0).P
		lb *= (tp.P.Y - yb) / (t.Y - u.Y)
		t = tiltDir(0, 0, la, lb, th, 180).P
		lcx, lcy = tp.P.X-t.X, tp.P.Y-t.Y
	}
	loop := func(dir float64) stroke.Node { return tiltDir(lcx, lcy, la, lb, th, dir) }
	tp.K = (tp.K + loop(180).K) / 2
	// the curl and the arm: the thickness grows linearly along the chords
	// from the start of the curl to the join, where it is that of the pen
	join := tiltAt(cx, cy, a, b, th, thetaVarJoin, true)
	join.W = penWidth(pen, join.Dir)
	// the curl: a clockwise turn of an upright ellipse from its left side
	// over its top into its right side, which lies left of the join
	ra, rb := c.inner(thetaVarCurlA), c.inner(thetaVarCurlB)
	kx := join.P.X - thetaVarHookIn - ra
	ky := c.x - thetaVarHookDown - rb
	arm := []stroke.Node{
		stroke.EllipseNode(kx, ky, ra, rb, 88, false),
		stroke.EllipseNode(kx, ky, ra, rb, 0, false),
		stroke.EllipseNode(kx, ky, ra, rb, -75, false),
		join,
	}
	arm[2].K = auto
	var ls []float64
	var l float64
	for i := range arm {
		if i > 0 {
			l += math.Hypot(arm[i].P.X-arm[i-1].P.X, arm[i].P.Y-arm[i-1].P.Y)
		}
		ls = append(ls, l)
	}
	w0 := c.width(thetaVarHookW)
	slope := (join.W - w0) / l
	for i := range arm {
		arm[i].W = w0 + slope*ls[i]
		arm[i].DW = slope
	}
	r := cx + ink/2 // the outer right of the oval
	// the stroke thins from the lowest point of the loop to the tail
	bottom := loop(0)
	bottom.DW = 0
	nodes := []stroke.Node{
		arm[0], arm[1], arm[2], arm[3],
		ov(-60), ov(0), ov(45), ov(90), ov(120), tp,
		loop(225), loop(270), loop(315), bottom,
		n(lcx+thetaVarTail, yb+26, 10, c.width(thetaVarTailW)),
		ne(r+30, yb+38, 8, c.width(thetaVarEndW)),
	}
	return letter{adv: r + 50, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
	}}
}

// The measures of ϑ: the room for the curl left of the oval; the top of the
// curl below the x-height, and its right side left of the join; the half
// axes of the ellipse of the curl; the angle of the parameter of the oval at
// the join; the thickness at the start of the curl; the width of the ink of
// the loop; the node of the tail right of the lowest point of the loop, where
// the stroke has thinned from that point to the thickness of the bar of θ;
// the thickness at the end.
const (
	thetaVarHook     = 80.0
	thetaVarHookDown = 40.0
	thetaVarHookIn   = 10.0
	thetaVarCurlA    = 44.0
	thetaVarCurlB    = 55.0
	thetaVarJoin     = 205.0
	thetaVarHookW    = 34.0
	thetaVarLoop     = 310.0
	thetaVarTail     = 110.0
	thetaVarTailW    = 46.0
	thetaVarEndW     = 42.0
)

// tiltDir returns the node of the centre line on the ellipse about (cx, cy)
// with the half axes a and b, turned by th degrees, at which the stroke
// travels anticlockwise in the direction dir.
func tiltDir(cx, cy, a, b, th, dir float64) stroke.Node {
	nd := stroke.EllipseNode(0, 0, a, b, dir-th, true)
	s, co := math.Sin(th*math.Pi/180), math.Cos(th*math.Pi/180)
	nd.P = pt(cx+nd.P.X*co-nd.P.Y*s, cy+nd.P.X*s+nd.P.Y*co)
	nd.Dir = dir
	return nd
}

// ϰ: the arm and the leg of κ, narrowed, on a stem which leans a little to
// the right and curls at the foot to the left in a small turn, which ends
// rising.
func kappaVar(c *ctx) letter {
	k := kappaShape
	yb := -c.o + penWidth(c.pen, 0)/2
	const th = -5.0 // the lean of the stem
	ca, eb := c.inner(58), c.inner(66)
	ey := yb + eb
	cx := k.stemFoot - 8 - ca
	p := tiltAt(cx, ey, ca, eb, th, 0, false)
	top := e(p.P.X+(c.x-p.P.Y)*math.Tan(-th*math.Pi/180), c.x, p.Dir, auto)
	stem := []stroke.Node{
		top, p,
		tiltAt(cx, ey, ca, eb, th, 270, false),
		tiltAt(cx, ey, ca, eb, th, 200, false),
		tiltAt(cx, ey, ca, eb, th, 155, false),
	}
	stem[len(stem)-1].DW = 0
	l := kappaNarrow(c, 0.85)
	l.strokes[0] = stroke.Stroke{Nodes: stem, Start: cut, End: cut}
	// the arm ends on the centre line of the stem above its curl
	arm := l.strokes[1].Nodes
	arm[len(arm)-1].P = pt(stroke.CentreX(stem[:2], k.armFoot+20), k.armFoot+20)
	return l
}

// ϕ: the bowl of ο, wider, and a straight stem through its middle from
// the height of the ascender to below the baseline.
func phiStroked(c *ctx) letter {
	pen := c.pen
	ink := c.ink(470)
	left := 20.0
	a := (ink - penWidth(pen, 90)) / 2
	b := (c.x + 2*c.o - penWidth(pen, 180)) / 2
	cx, cy := left+ink/2, c.x/2
	var bowl []stroke.Node
	for _, phi := range []float64{125, 180, 270, 360, 450, 485} {
		bowl = append(bowl, tiltAt(cx, cy, a, b, 0, phi, true))
	}
	stem := []stroke.Node{
		e(cx, c.asc, -90, auto),
		e(cx, c.desc, -90, auto),
	}
	return letter{adv: left + ink + 20, strokes: []stroke.Stroke{
		{Nodes: bowl, Start: cut, End: cut},
		{Nodes: stem, Start: cut, End: cut},
	}}
}

// ϱ: the bowl of ρ, round which the stroke runs to the left side, which
// descends below the baseline and curls to the right into a hook.
func rhoVar(c *ctx) letter {
	pen := c.pen
	x, o := c.x, c.o
	left := 25.0
	yt := x + o - penWidth(pen, 0)/2
	yb := -o + penWidth(pen, 180)/2
	lx := left + penWidth(pen, 90)/2
	a := 165.0
	b := (yt - yb) / 2
	bx, by := lx+a, (yt+yb)/2
	hb := c.desc + penWidth(pen, 180)/2
	nodes := []stroke.Node{
		stroke.EllipseAt(bx, by, a, b, 205, true),
		stroke.EllipseNode(bx, by, a, b, 0, true),
		stroke.EllipseNode(bx, by, a, b, 90, true),
		stroke.EllipseNode(bx, by, a, b, 180, true),
		stroke.EllipseNode(bx, by, a, b, 270, true),
		n(bx-40+c.inner(0), hb, 0, auto), // the turn grows with the pen
		n(bx+100+c.inner(0), hb+55, 48, auto),
	}
	nodes[len(nodes)-1].DW = 0
	nodes[0].W = c.width(30)
	return letter{adv: bx + a + penWidth(pen, 90)/2 + 30, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: hidden, End: cut},
	}}
}

// ϖ: the ω a little lower, under the bar of π, which reaches beyond it on
// both sides and curls down at its left end; the ends of the arms of ω lie
// inside the bar.
func piVar(c *ctx) letter {
	yt := c.x - penWidth(c.pen, 0)/2 // the bar is flat on the x-height
	const over = 30.0
	l := omegaAt(c, 25+over, yt-20)
	right := l.adv - 20 + over
	bar := stroke.Stroke{Nodes: barA(c, 25, right, yt), Start: cut, End: cut}
	l.strokes = append(l.strokes, bar)
	l.adv = right + 30
	return l
}
