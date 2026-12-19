// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// varkappaProps are the proportions of ϰ in the upright description of
// the italic, beside those of κ (kappaShape): lengths in units, directions
// in degrees, thicknesses in thins.
type varkappaProps struct {
	foot       float64 // the centre of the foot of the diagonal on the baseline
	diagDir    float64 // the direction of the diagonal
	diagW      float64 // the weight of the diagonal at its ends, as a share of that of the stem
	diagMid    float64 // the weight of the diagonal in its middle, as a share of that of the stem
	footBelow  float64 // how far below the baseline the diagonal starts, clipped along the baseline
	footY      float64 // the height at which the end of the arm is cut along the baseline
	armFootDir float64 // the direction of the arm, upwards, at its end
	armFootW   float64 // the weight of the arm at its end
	armWPow    float64 // the weight falls from there to that of the end of the curl as one less the power armWPow of the share of the length of the arm from its end
	footRun    float64 // the length over which the arm runs straight from its end; its outer edge leaves the upper left edge of the diagonal halfway along it
	footEase   float64 // the length after footRun over which the curvature rises to that which turns the arm upright by twice footLen
	footLen    float64 // the length after footRun over which the arm keeps it
	riseLen    float64 // the length over which the curvature rises from the top of the stem to that of the curl
	curlR      float64 // the radius of the curl
	curlEnd    float64 // the direction upwards at the end of the curl
	legIn      float64 // the share of the weight of the diagonal which the leg has where it starts inside it
	legDrop    float64 // how far below the top of the diagonal the leg starts on its centre line
	legShift   float64 // how far right of the chord from its start which halves its turn there the leg lies at the height turnY
	legMid     float64 // the direction of the leg at the height turnY of κ
	exitLen    float64 // the chord of the exit from the bottom to the end
	legW       float64 // the thickness of the leg
	right      string  // the kind of the right side bearing
}

// varkappaShape are the proportions of ϰ.
var varkappaShape = varkappaProps{
	foot:       20,
	diagDir:    60,
	diagW:      0.95,
	diagMid:    0.89,
	footBelow:  30,
	footY:      1.5,
	armFootDir: 63,
	armFootW:   56,
	armWPow:    2.5,
	footRun:    32,
	footEase:   30,
	footLen:    32,
	riseLen:    310,
	curlR:      51,
	curlEnd:    265,
	legIn:      0.985,
	legDrop:    15,
	legShift:   15,
	legMid:     -76,
	exitLen:    95,
	legW:       2.1,
	right:      kappaShape.right,
}

// kappaVarC draws ϰ in three strokes, as a pen which runs along the
// diagonal and turns back on itself at either end.  The diagonal is a
// straight stroke in the direction diagDir, from below the baseline, where
// it is clipped along the baseline, to a tip cut across with its upper
// corner at the top of the ink; its weight falls as a parabola from diagW
// at the ends to diagMid in the middle, and linearly near the foot, where
// its edges are straight.  The arm runs straight from its end inside the
// foot, a little steeper than the diagonal, and its outer edge leaves the
// straight upper left edge of the diagonal halfway along that piece, at a
// small angle; it bends into a short upright stem and turns anticlockwise
// over a top whose ink stands level with the tip of the diagonal into the
// direction of the start of the entry of η.  Its weight falls from
// armFootW at the end in the foot to that of the end of the curl.  The leg
// starts legDrop below the top of the diagonal on its centre line, with its direction back down and no curvature, and bends
// away in one sweep, through the direction legMid at the height turnY of
// κ, into the exit of the leg of κ at the baseline.
func kappaVarC(f greekFrame) []stroke.Stroke { return kappaVarWith(f, varkappaShape) }

// kappaVarWith is kappaVarC with the proportions v.
func kappaVarWith(f greekFrame, v varkappaProps) []stroke.Stroke {
	p, s := f.p, kappaShape
	x, o := f.x, f.o
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	ws := p.across(p.Stem)
	we, wm := v.diagW*ws, v.diagMid*ws
	dd := rad(v.diagDir)
	along := func(y float64) Point { return pt(v.foot+y/math.Tan(dd), y) }
	back := v.diagDir - 180
	// chord returns the point at the height y on the chord from q which
	// halves the turn between the directions a and b, both downwards.
	chord := func(q Point, y, a, b float64) Point {
		return pt(q.X+(q.Y-y)/math.Tan(-rad(a+b)/2), y)
	}

	// The diagonal.
	ay := x + o - we/2*math.Abs(math.Cos(math.Atan2(math.Sin(dd), math.Cos(dd)+f.k*math.Sin(dd))))
	// the weight along the diagonal, at the share t of its length, and its
	// rate of change along it
	wAt := func(t float64) (float64, float64) {
		return we - 4*(we-wm)*t*(1-t), -4 * (we - wm) * (1 - 2*t) / (ay / math.Sin(dd))
	}
	// The diagonal runs with straight edges from its foot to twice the
	// height of the top of the straight piece of the arm: its weight changes
	// linearly there, between the values of the parabola.
	fd := rad(v.armFootDir)
	tf, tc := -v.footBelow/ay, 2*(v.footY+v.footRun*math.Sin(fd))/ay
	wF, _ := wAt(tf)
	wC, _ := wAt(tc)
	dwLin := (wC - wF) / ((tc - tf) * ay / math.Sin(dd))
	var diag []stroke.Node
	for _, t := range []float64{tf, tc, 0.5, 1} {
		w, dw := wAt(t)
		if t <= tc {
			dw = dwLin
		}
		diag = append(diag, stroke.Node{P: along(t * ay), Dir: v.diagDir, K: 0, W: w, DW: dw})
	}
	// inside returns the weight and its rate of change, in the direction
	// back down the diagonal, of a light stroke which runs inside the
	// diagonal at the height y.
	inside := func(y, share float64) (float64, float64) {
		w, dw := wAt(y / ay)
		return share * w, -share * dw
	}

	// The arm, followed up from its end inside the foot: its direction
	// turns anticlockwise by the curvature k(u) at the length u from the
	// end.  It runs straight over the length footRun; the curvature then
	// rises smoothly over the length footEase, keeps its value as far as
	// footLen and falls smoothly to nothing by twice footLen, which turns
	// the arm upright; the stem runs straight as far as the top of the curl
	// requires, and the curvature rises smoothly over the length riseLen to
	// that of the radius curlR, which it keeps through the curl, as far as
	// the direction curlEnd.  The nodes lie at the ends of the straight
	// pieces, where the curl stands upright and level in the italic and at
	// the end of the curl, with their curvatures and the derivatives of
	// their weights from the course; along the straight pieces the weight
	// changes linearly.
	wf := v.armFootW
	// The arm ends inside the foot, cut along the baseline at the height
	// footY, in the direction armFootDir; it is followed up from x = 0 and
	// moved across afterwards.
	end := pt(0, v.footY)
	kc := 1 / v.curlR
	// the curvature which turns the arm from armFootDir to upright by
	// twice footLen
	kf := rad(90-v.armFootDir) / (1.5*v.footLen - v.footEase/2)
	ease := func(t float64) float64 { return t * t * (3 - 2*t) }
	curv := func(lr, u float64) float64 {
		if u < v.footRun {
			return 0
		}
		u -= v.footRun
		switch {
		case u < v.footEase:
			return kf * ease(u/v.footEase)
		case u < v.footLen:
			return kf
		case u < 2*v.footLen:
			return kf * (1 - ease(u/v.footLen-1))
		case u < 2*v.footLen+lr:
			return 0
		case u < 2*v.footLen+lr+v.riseLen:
			return kc * ease((u-2*v.footLen-lr)/v.riseLen)
		}
		return kc
	}
	type armPoint struct {
		p        Point
		th, k, u float64 // the direction, the curvature and the length from the end
		pair     int     // the offset of the other end of the straight piece of which the node is an end, or 0
	}
	// walk follows the arm up from its end, with a stem of the length lr,
	// until stop is true; trace returns the points at which its direction
	// passes each of the angles ths (increasing, radians).
	walk := func(lr float64, stop func(a armPoint) bool) armPoint {
		const du = 0.05
		a := armPoint{p: end, th: rad(v.armFootDir)}
		for {
			a.k = curv(lr, a.u)
			if stop(a) {
				return a
			}
			a.p = pt(a.p.X+du*math.Cos(a.th+a.k*du/2), a.p.Y+du*math.Sin(a.th+a.k*du/2))
			a.th += a.k * du
			a.u += du
		}
	}
	trace := func(lr float64, ths []float64) []armPoint {
		var out []armPoint
		for _, th := range ths {
			out = append(out, walk(lr, func(a armPoint) bool { return a.th >= th }))
		}
		return out
	}
	// the directions of the nodes of the curl: upright in the italic, level
	// and at its end
	ths := []float64{math.Pi/2 + math.Atan(f.k), math.Pi, rad(v.curlEnd)}
	// solve returns the length lr which brings the ink of the top of the
	// curl to the height of the tip of the diagonal: the centre line stands
	// half the weight of the arm there below it.
	inkTop := func(lr float64) float64 {
		a := trace(lr, ths[1:])
		t := a[0].u / a[1].u
		return a[0].p.Y + (p.EndW+(wf-p.EndW)*(1-math.Pow(t, v.armWPow)))/2
	}
	solve := func() float64 {
		lo, hi := 0.0, 1000.0
		for range 50 {
			lr := (lo + hi) / 2
			if inkTop(lr) < x+o {
				lo = lr
			} else {
				hi = lr
			}
		}
		return (lo + hi) / 2
	}
	lr := solve()
	// the nodes: the ends of the straight piece from the end, the ends of
	// the stem and those of the curl
	at := func(u float64) armPoint { return walk(lr, func(a armPoint) bool { return a.u >= u }) }
	r0, r1 := at(0), at(v.footRun)
	s0, s1 := at(v.footRun+2*v.footLen), at(v.footRun+2*v.footLen+lr)
	r1.th = r0.th
	s0.th = math.Atan2(s1.p.Y-s0.p.Y, s1.p.X-s0.p.X)
	s1.th = s0.th
	r0.pair, r1.pair, s0.pair, s1.pair = 1, -1, 1, -1
	pts := append([]armPoint{r0, r1, s0, s1}, trace(lr, ths)...)
	total := pts[len(pts)-1].u
	wArm := func(u float64) float64 { return p.EndW + (wf-p.EndW)*(1-math.Pow(u/total, v.armWPow)) }

	// The outer edge of the arm leaves the upper left edge of the diagonal
	// halfway along the straight piece from the end, in the italic.
	ital := func(q Point) Point { return pt(q.X+f.k*q.Y, q.Y) }
	// left returns the point of the left edge, in the italic, of a straight
	// stroke through q in the direction th (upright, radians) of the weight w.
	left := func(q Point, th, w float64) Point {
		c := ital(q)
		dx, dy := math.Cos(th)+f.k*math.Sin(th), math.Sin(th)
		l := math.Hypot(dx, dy)
		return pt(c.X-dy/l*w/2, c.Y+dx/l*w/2)
	}
	e0, e1 := left(along(tf*ay), dd, wF), left(along(tc*ay), dd, wC)
	um := v.footRun / 2
	m := left(pt(end.X+um*math.Cos(fd), end.Y+um*math.Sin(fd)), fd, (wf+wArm(v.footRun))/2)
	shift := e0.X + (m.Y-e0.Y)*(e1.X-e0.X)/(e1.Y-e0.Y) - m.X
	for i := range pts {
		pts[i].p.X += shift
	}

	arm := make([]stroke.Node, len(pts))
	for i, a := range pts {
		t := a.u / total
		w := wArm(a.u)
		dw := (wf - p.EndW) * v.armWPow * math.Pow(t, v.armWPow-1) / total
		ddw := -(wf - p.EndW) * v.armWPow * (v.armWPow - 1) * math.Pow(t, v.armWPow-2) / (total * total)
		k := -a.k
		if a.pair != 0 {
			lo, hi := pts[min(i, i+a.pair)].u, pts[max(i, i+a.pair)].u
			k, ddw = 0, 0
			dw = (wArm(lo) - wArm(hi)) / (hi - lo)
		}
		arm[len(pts)-1-i] = stroke.Node{P: a.p, Dir: a.th*180/math.Pi - 180, K: k, W: w, DW: dw, DDW: ddw}
	}
	arm[0].Dir = p.EntryStartDir
	arm[0].DW = auto

	// The leg.
	wl := f.thin(v.legW)
	st := along(ay - v.legDrop)
	wi, _ := inside(st.Y, v.legIn)
	wb := f.thin(s.footW)
	mid := chord(st, s.turnY, back, v.legMid)
	mid.X += v.legShift
	b := pt(mid.X+(mid.Y+o-wb/2)/math.Tan(-rad(v.legMid)/2), -o+wb/2)
	ec := rad(s.endDir / 2)
	e := pt(b.X+v.exitLen*f.sx*math.Cos(ec), b.Y+v.exitLen*math.Sin(ec))
	leg := []stroke.Node{
		{P: st, Dir: back, K: 0, W: wi, DW: 0},
		{P: mid, Dir: v.legMid, K: auto, W: wl, DW: 0},
		{P: b, Dir: 0, K: auto},
		f.node(gne(e.X/f.sx, e.Y, s.endDir, auto)),
	}
	widthAlong(leg[1:3], easeWidth(wl, wb, 0, 1, 0.5))
	widthAlong(leg[:2], easeWidth(wi, wl, 0, 1, 0.5))
	leg[3].W = f.thin(s.endW)

	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: diag, Start: stroke.End{Kind: stroke.Clip, Angle: 0}, End: gcut},
		{Nib: p.nib(), Nodes: arm, Start: round, End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0, Hidden: true}},
		{Nib: p.nib(), Nodes: leg, Start: ghidden, End: gcut},
	}
}
