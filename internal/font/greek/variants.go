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
// cut at the lower right; and the bar of the waist, from inside the left
// side to the right, shorter than the round.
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
		e(lx, cy+4, 0, 56),
		e(lx+a+90, cy+4, 0, 56),
	}
	return letter{adv: lx + 2*a + 40, strokes: []stroke.Stroke{
		{Nodes: round, Start: cut, End: cut},
		{Nodes: bar, Start: hidden, End: cut},
	}}
}

// ϑ: one stroke, from the hook at the top left of the left side, down and
// round the bottom, up the tall right side to the top, over it and down the
// left side of a narrow loop, and across the right side to a level end.
func thetaVar(c *ctx) letter {
	pen := c.pen
	yb := -c.o + penWidth(pen, 180)/2
	yt := c.asc + c.o - penWidth(pen, 0)/2
	lx := 20 + penWidth(pen, 90)/2
	a1 := 175.0
	b1 := 240.0
	rx := lx + 2*a1
	cx1, cy1 := lx+a1, yb+b1
	a2 := 135.0
	cx2 := rx - a2
	b2 := 190.0
	by2 := yt - b2
	nodes := []stroke.Node{
		s(lx+6, c.x-10, -92, auto),
		stroke.EllipseNode(cx1, cy1, a1, b1, -90, true),
		stroke.EllipseNode(cx1, cy1, a1, b1, 0, true),
		stroke.EllipseNode(cx1, cy1, a1, b1, 90, true),
		stroke.EllipseNode(cx2, by2, a2, b2, 90, true),
		stroke.EllipseNode(cx2, by2, a2, b2, 180, true),
		stroke.EllipseNode(cx2, by2, a2, b2, -90, true),
		stroke.EllipseNode(cx2, by2, a2, b2, -30, true),
		e(rx+50, by2-b2+30, 0, 56),
	}
	nodes[0].DW = 0
	return letter{adv: rx + 70, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: cut},
	}}
}

// ϰ: the arm and the leg of κ on a stem which leans a little to the right
// and curls at the foot to the left.
func kappaVar(c *ctx) letter {
	k := kappaShape
	yb := -c.o + penWidth(c.pen, 0)/2
	const th = -5.0 // the lean of the stem
	ey, ca := 140.0, 96.0
	cx := k.stemFoot - 8 - ca
	eb := ey - yb
	p := tiltAt(cx, ey, ca, eb, th, 0, false)
	top := e(p.P.X+(c.x-p.P.Y)*math.Tan(-th*math.Pi/180), c.x, p.Dir, auto)
	stem := []stroke.Node{
		top, p,
		tiltAt(cx, ey, ca, eb, th, 180, false),
		tiltAt(cx, ey, ca, eb, th, 140, false),
	}
	stem[len(stem)-1].DW = 0
	l := kappa(c)
	l.strokes[0] = stroke.Stroke{Nodes: stem, Start: cut, End: cut}
	// the arm ends inside the stem above its curl
	arm := l.strokes[1].Nodes
	arm[len(arm)-1].P = pt(p.P.X+4, 112)
	arm[len(arm)-1].Dir = -125
	return l
}

// ϕ: the bowl of ο, wider, and a straight stem through its middle from near
// the height of the ascender to below the baseline.
func phiStroked(c *ctx) letter {
	pen := c.pen
	ink := 470.0
	left := 20.0
	a := (ink - penWidth(pen, 90)) / 2
	b := (c.x + 2*c.o - penWidth(pen, 180)) / 2
	cx, cy := left+ink/2, c.x/2
	var bowl []stroke.Node
	for _, phi := range []float64{125, 180, 270, 360, 450, 485} {
		bowl = append(bowl, tiltAt(cx, cy, a, b, 0, phi, true))
	}
	stem := []stroke.Node{
		e(cx, c.asc-30, -90, auto),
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
		stroke.EllipseAt(bx, by, a, b, 195, true),
		stroke.EllipseNode(bx, by, a, b, 0, true),
		stroke.EllipseNode(bx, by, a, b, 90, true),
		stroke.EllipseNode(bx, by, a, b, 180, true),
		stroke.EllipseNode(bx, by, a, b, 270, true),
		n(bx-40, hb, 0, auto),
		n(bx+80, hb+55, 50, auto),
	}
	nodes[len(nodes)-1].DW = 0
	nodes[0].W = 30
	return letter{adv: bx + a + penWidth(pen, 90)/2 + 30, strokes: []stroke.Stroke{
		{Nodes: nodes, Start: hidden, End: cut},
	}}
}

// ϖ: the ω a little lower, under the bar of π, which reaches beyond it on
// both sides and curls down at its left end; the ends of the arms of ω lie
// inside the bar.
func piVar(c *ctx) letter {
	yt := c.x + c.o - penWidth(c.pen, 0)/2
	const over = 30.0
	l := omegaAt(c, 25+over, yt-20)
	right := l.adv - 20 + over
	bar := stroke.Stroke{Nodes: barA(c, 25, right, yt), Start: cut, End: cut}
	l.strokes = append(l.strokes, bar)
	l.adv = right + 30
	return l
}
