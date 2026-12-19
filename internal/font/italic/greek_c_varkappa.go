// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/stroke"
)

func init() {
	intendedFindings["kappaVar"] = []intended{
		{Kind: fair.Kink, X: 57, Y: 36, Dir: -126.9, Reason: "the outer edge of the arm of ϰ, which runs straight from the foot a little steeper than the diagonal, leaves the upper left edge of the diagonal at that small angle"},
	}
}

// varkappaShape holds the proportions of ϰ in the upright description of
// the italic, beside those of κ (kappaShape): lengths in units, directions
// in degrees, thicknesses in thins.
var varkappaShape = struct {
	foot       float64   // the centre of the foot of the diagonal on the baseline
	diagDir    float64   // the direction of the diagonal
	diagW      float64   // the weight of the diagonal at its ends, as a share of that of the stem
	diagMid    float64   // the weight of the diagonal in its middle, as a share of that of the stem
	footBelow  float64   // how far below the baseline the diagonal starts, clipped along the baseline
	footY      float64   // the height at which the end of the arm is cut along the baseline
	exitIn     float64   // how far right of the upper left edge of the diagonal its outer corner lies
	armFootDir float64   // the direction of the arm, upwards, at its end
	armFootW   float64   // the weight of the arm at its end
	armWPow    float64   // the weight falls from there to that of the end of the curl as one less the power armWPow of the share of the length of the arm from its end
	footRun    float64   // the length over which the arm runs straight from its end
	footEase   float64   // the length after footRun over which the curvature rises to that which turns the arm upright by twice footLen
	footLen    float64   // the length after footRun over which the arm keeps it
	riseLen    float64   // the length over which the curvature rises from the top of the stem to that of the curl
	curlR      float64   // the radius of the curl
	armDirs    []float64 // the directions upwards at the nodes of the arm below and above the stem, from its end to the end of the curl
	legIn      float64   // the share of the weight of the diagonal which the leg has where it starts inside it
	legDrop    float64   // how far below the top of the diagonal the leg starts on its centre line
	legShift   float64   // how far right of the chord from its start which halves its turn there the leg lies at the height turnY
	legMid     float64   // the direction of the leg at the height turnY of κ
	exitLen    float64   // the chord of the exit from the bottom to the end
	legW       float64   // the thickness of the leg
	right      string    // the kind of the right side bearing
}{
	foot:       20,
	diagDir:    60,
	diagW:      0.95,
	diagMid:    0.89,
	footBelow:  30,
	footY:      1.5,
	exitIn:     1.6,
	armFootDir: 63,
	armFootW:   56,
	armWPow:    2.5,
	footRun:    32,
	footEase:   30,
	footLen:    32,
	riseLen:    310,
	curlR:      51,
	armDirs:    []float64{60, 72, 82, 125, 160, 185, 225, 265},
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
// at the ends to diagMid in the middle.  The arm runs straight from its
// end inside the foot, a little steeper than the diagonal, so that its outer
// edge leaves the upper left edge of the diagonal near the foot at a small
// angle; it bends into a short upright stem and turns anticlockwise over a
// top whose ink stands level with the tip of the diagonal into the direction
// of the start of the entry of η.  Its weight falls from armFootW at the end in the foot
// to that of the end of the curl.  The leg starts legDrop below the top of the diagonal on its
// centre line, with its direction back down and no curvature, and bends
// away in one sweep, through the direction legMid at the height turnY of
// κ, into the exit of the leg of κ at the baseline.
func kappaVarC(f greekFrame) []stroke.Stroke {
	p, s, v := f.p, kappaShape, varkappaShape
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
	var diag []stroke.Node
	for _, t := range []float64{-v.footBelow / ay, 0.5, 1} {
		w, dw := wAt(t)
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
	// that of the radius curlR, which it keeps through the curl.  The nodes
	// lie at the directions armDirs and at the ends of the stem, with their
	// curvatures and the derivatives of their weights from the course.
	wf := v.armFootW
	// The arm ends inside the foot, cut along the baseline at the height
	// footY, in the direction armFootDir, with the outer corner exitIn right
	// of the upper left edge of the diagonal.
	xL := func(y float64) float64 {
		w, _ := wAt(y / ay)
		return along(y).X - w/2/math.Sin(dd)
	}
	fd := rad(v.armFootDir)
	end := pt(xL(v.footY)+v.exitIn+wf/2/math.Sin(fd), v.footY)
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
		straight bool    // whether the node is an end of the stem
	}
	// walk follows the arm up from its end, with a stem of the length lr,
	// until stop is true; trace
	// returns the points at which its direction passes each of the angles
	// ths (increasing, radians).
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
	var ths []float64
	for _, d := range v.armDirs {
		ths = append(ths, rad(d))
	}
	// solve returns the length lr which brings the ink of the top of the
	// curl to the height of the tip of the diagonal: the centre line stands
	// half the weight of the arm there below it.
	inkTop := func(lr float64) float64 {
		a := trace(lr, []float64{math.Pi, ths[len(ths)-1]})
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
	// nodes at the directions armDirs and at the ends of the stem, which
	// runs straight between them
	var pts []armPoint
	stem := false
	for _, a := range trace(lr, ths) {
		if a.th > math.Pi/2 && !stem {
			stem = true
			s0, s1 := walk(lr, func(a armPoint) bool { return a.u >= v.footRun+2*v.footLen }), walk(lr, func(a armPoint) bool { return a.u >= v.footRun+2*v.footLen+lr })
			s0.th = math.Atan2(s1.p.Y-s0.p.Y, s1.p.X-s0.p.X)
			s1.th = s0.th
			s0.straight, s1.straight = true, true
			pts = append(pts, s0, s1)
		}
		pts = append(pts, a)
	}
	total := pts[len(pts)-1].u
	arm := make([]stroke.Node, len(pts))
	for i, a := range pts {
		t := a.u / total
		w := p.EndW + (wf-p.EndW)*(1-math.Pow(t, v.armWPow))
		dw := (wf - p.EndW) * v.armWPow * math.Pow(t, v.armWPow-1) / total
		ddw := -(wf - p.EndW) * v.armWPow * (v.armWPow - 1) * math.Pow(t, v.armWPow-2) / (total * total)
		k := -a.k
		if a.straight {
			k = 0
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
