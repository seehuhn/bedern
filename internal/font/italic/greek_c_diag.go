// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The Greek letters γ, λ, χ, ν, τ, π and κ, drawn as those of greek_c.go:
// the centre lines of the upright Greek lowercase in the upright Greek frame,
// narrowed, sheared and stroked with the pen of the italic.

// greekCWhite returns the drawing of the letter from its strokes in the
// upright Greek frame, as greekC does, with the side spaces given as the
// white at half the x-height between the origin and the ink and between the
// ink and the advance.
func greekCWhite(strokes func(f greekFrame) []stroke.Stroke, left, right float64) func(Params) letter {
	return func(p Params) letter {
		l := letter{strokes: strokes(newGreekFrame(p))}
		g, err := buildLetter(p, "measure", 0, l)
		if err != nil {
			// The build of the same strokes in Build reports the error.
			l.advance = p.XHeight
			return l
		}
		xs := g.Path.CrossingsX(p.XHeight / 2)
		if len(xs) < 2 {
			panic("italic: the letter has no ink at half the x-height")
		}
		dx := math.Round(left - xs[0])
		for i := range l.strokes {
			l.strokes[i] = moved(l.strokes[i], dx)
		}
		l.advance = xs[len(xs)-1] + dx + right
		return l
	}
}

// loopDown returns the nodes of a narrow loop which hangs from the crossing
// of its centre lines at (x, y), in the upright Greek frame: the stroke
// arrives from the upper left, crosses, falls on the right, turns clockwise
// length below the crossing and rises on the left, to leave to the upper
// right through the crossing.  The strands are 2r apart at the turn and meet
// the crossing at the angle cross on either side of the axis of the loop,
// which is turned by tilt degrees anticlockwise from straight down; the
// first and the last node lie in and out along them from the crossing.  The
// turn is round, of the radius r.
func loopDown(x, y, length, r, cross, tilt, in, out float64) []stroke.Node {
	t := math.Tan(cross * math.Pi / 180)
	sn, cs := math.Sincos(tilt * math.Pi / 180)
	node := func(u, v, dir float64, hairpin bool) stroke.Node {
		dx, dy := -v, -u
		nd := stroke.Node{P: pt(x+cs*dx-sn*dy, y+sn*dx+cs*dy), Dir: -(dir + 90) + tilt, K: auto, W: auto, DW: auto, Hairpin: hairpin}
		if hairpin {
			nd.K = -1 / r
		}
		return nd
	}
	return []stroke.Node{
		node(in, -in*t, -cross, false),
		node(length-r, -r, 0, true),
		node(length, 0, 90, true),
		node(length-r, r, 180, true),
		node(-out, -out*t, 180+cross, false),
	}
}

// gammaShape holds the proportions of γ in the upright Greek frame.
var gammaShape = struct {
	startY, startDir  float64 // the height and the direction of the start of the entry
	hookY, hookDir    float64 // the node below the crest of the entry, from which the heavy stroke runs down, its height and direction
	cross             Point   // the crossing of the loop
	loopR, loopCross  float64 // half the distance of the strands, in thins, and their angle to the axis of the loop
	loopTilt          float64 // the turn of the axis of the loop anticlockwise from straight down
	loopIn, loopOut   float64 // the first and the last node of the loop from the crossing
	crestW, stemW     float64 // the thickness of the entry to its crest and of the heavy stroke below it, in thins
	stemAt            float64 // where the heavy stroke thins fastest, from the node below the crest (0) to the turn (1)
	turnW, endW       float64 // the thickness at the turn of the loop and at the end, in thins
	fillW             float64 // the stroke which fills the eye, in thins
	white, whiteRight float64 // the white left and right at half the x-height
}{
	startY: 420, startDir: 40,
	hookY: 375, hookDir: -64,
	cross: pt(270, 22),
	loopR: 1.12, loopCross: 18, loopTilt: -10,
	loopIn: 60, loopOut: 40,
	crestW: 1.05, stemW: 2.5,
	stemAt: 0.5,
	turnW:  1.1, endW: 1.75,
	fillW: 0.9,
	white: 86, whiteRight: 48,
}

// gammaC draws γ: one stroke from the instroke at the top left, which turns
// over into the heavy stroke and runs down to the crossing near the baseline,
// round a narrow loop which hangs from it to the depth of η, and up the arm,
// of middle weight, to a cut at the top right.  The stroke turns clockwise
// all the way.  A short stroke fills the eye of the loop.
func gammaC(f greekFrame) []stroke.Stroke {
	return toDepth(f, gammaStrokes)
}

// toDepth returns the strokes of a letter whose lowest ink reaches the
// depth of the leg of η: the strokes drawn down to the depth asked, moved
// once by what the ink misses it by.
func toDepth(f greekFrame, strokes func(f greekFrame, bottom float64) []stroke.Stroke) []stroke.Stroke {
	want := etaDepth(f.p)
	ss := strokes(f, want)
	g, err := buildLetter(f.p, "measure", 0, letter{strokes: ss})
	if err != nil {
		return ss // the build of the same strokes in Build reports the error
	}
	_, y0, _, _ := g.Path.BBox()
	return strokes(f, 2*want-y0)
}

// etaDepth returns the lowest ink of η.
func etaDepth(p Params) float64 {
	g, err := buildLetter(p, "measure", 0, letter{strokes: etaC(newGreekFrame(p))})
	if err != nil {
		return -p.TailDepth - p.Gk.EtaFoot // the build of η in Build reports the error
	}
	_, y0, _, _ := g.Path.BBox()
	return y0
}

// gammaStrokes returns the strokes of γ with the loop drawn down to bottom.
func gammaStrokes(f greekFrame, bottom float64) []stroke.Stroke {
	p, s := f.p, gammaShape
	x, o := f.x, f.o
	top := x + o - f.wh/2
	wt := f.thin(s.turnW)
	length := s.cross.Y - bottom - wt/2
	lr := f.thin(s.loopR)
	loop := loopDown(s.cross.X, s.cross.Y, length, lr, s.loopCross, s.loopTilt, s.loopIn, s.loopOut)
	// The chord of each span of the heavy stroke and of the entry runs
	// midway between the directions at its ends.
	in := loop[0]
	back := func(q Point, d0, d1, y float64) Point {
		c := (d0 + d1) / 2 * math.Pi / 180
		return pt(q.X+(y-q.Y)/math.Tan(c), y)
	}
	h := back(in.P, s.hookDir, in.Dir, s.hookY)
	c := back(h, 0, s.hookDir, top)
	st := back(c, s.startDir, 0, s.startY)
	start := gn(st.X, st.Y, s.startDir, auto)
	crest := gn(c.X, c.Y, 0, auto)
	hook := gn(h.X, h.Y, s.hookDir, auto)
	// The arm runs straight on from the loop to a cut whose upper corner
	// stands at the top of the ink.
	lo := &loop[len(loop)-1]
	lo.K = 0
	we := f.thin(s.endW)
	ad := lo.Dir * math.Pi / 180
	ai := math.Atan2(math.Sin(ad), f.sx*math.Cos(ad)+f.k*math.Sin(ad))
	ey := x + o - we/2*math.Cos(ai)
	end := gs(lo.P.X+(ey-lo.P.Y)/math.Tan(ad), ey, lo.Dir, auto)
	nodes := []stroke.Node{start, crest, hook}
	nodes = append(nodes, loop...)
	nodes = append(nodes, end)
	out := make([]stroke.Node, len(nodes))
	for i, nd := range nodes {
		out[i] = f.node(nd)
	}
	// The entry thins from the start to the crest and grows from there to
	// the weight of the heavy stroke, which thins from there down to the
	// turn of the loop, the thinnest place; the arm grows from there to its
	// end.
	ws, wc := f.thin(s.stemW), f.thin(s.crestW)
	out[0].W, out[0].DW = wc, 0
	widthAlong(out[1:3], easeWidth(wc, ws, 0, 1, 0.5))
	widthAlong(out[2:6], easeWidth(ws, wt, 0, 1, s.stemAt))
	up := out[5:]
	ul := centreLengths(up)
	slope := (we - wt) / ul[len(ul)-1]
	for i := range up {
		up[i].W, up[i].DW = wt+slope*ul[i], slope
	}
	out[5].DW = 0
	out[len(out)-1].DW = 0
	// The fill runs down the axis of the loop.
	fw := f.thin(s.fillW)
	axis := (s.loopTilt - 90) * math.Pi / 180
	along := func(d float64) stroke.Node {
		return gs(s.cross.X+d*math.Cos(axis), s.cross.Y+d*math.Sin(axis), s.loopTilt-90, auto)
	}
	fill := []stroke.Node{f.node(along(s.loopIn / 2)), f.node(along(length - 0.6*lr))}
	fill[0].W, fill[0].DW = fw, 0
	fill[1].W, fill[1].DW = fw, 0
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: out, Start: f.end(gcut), End: f.end(gcut)},
		{Nodes: fill, Start: ghidden, End: stroke.End{Kind: stroke.Round}},
	}
}

// lambdaShape holds the proportions of λ in the upright Greek frame.
var lambdaShape = struct {
	startY, startDir float64 // the start of the entry below the ascender, its direction
	hookY            float64 // the depth below the ascender from which the long stroke runs straight
	turnY            float64 // the height down to which it runs straight
	foot             Point   // the bottom of the exit
	exitLen, endDir  float64 // the chord of the exit from the bottom to the end, the direction at the end
	legFoot          float64 // the foot of the leg on the baseline
	legY             float64 // the height at which the leg joins the long stroke
	startW, crestW   float64 // the thickness of the start and the crest of the entry, in thins
	stemW            float64 // the thickness of the long stroke, in thins
	footW, endW      float64 // the thickness at the bottom of the exit and at its end, in thins
	legW, joinW      float64 // the thickness of the leg at its foot and where it joins, in thins
}{
	startY: 50, startDir: 45,
	hookY:   105,
	turnY:   130,
	foot:    pt(420, 0),
	exitLen: 95, endDir: 55,
	legFoot: 60,
	legY:    395,
	startW:  1.2, crestW: 1.05,
	stemW: 2.65,
	footW: 1.15, endW: 0.75,
	legW: 1.7, joinW: 1.2,
}

// lambdaC draws λ: the long stroke from the instroke at the top left at the
// ascender, which turns over into a straight stroke down to the right and
// into the exit at the baseline, and the leg, a straight stroke which
// tapers from its flat foot on the baseline at the left up into the long
// stroke.
func lambdaC(f greekFrame) []stroke.Stroke {
	p, s := f.p, lambdaShape
	o := f.o
	asc := p.Ascender
	top := asc + o - f.wh/2
	// back returns the point at the height y from which a span ending at q
	// runs, turning from d0 to d1, with its chord midway between them.
	back := func(q Point, d0, d1, y float64) Point {
		c := (d0 + d1) / 2 * math.Pi / 180
		return pt(q.X+(y-q.Y)/math.Tan(c), y)
	}
	// The exit: its bottom on the baseline less the overshoot, the turn
	// from the long stroke into it, the end.
	yb := -o + f.wh/2
	b := pt(s.foot.X, yb)
	// The long stroke stands upright in the italic.
	dir := -math.Atan2(f.sx, f.k) * 180 / math.Pi
	q := back(b, dir, 0, s.turnY)
	h := back(q, dir, dir, asc-s.hookY)
	c := back(h, 0, dir, top)
	st := back(c, s.startDir, 0, asc-s.startY)
	ec0 := s.endDir / 2 * math.Pi / 180
	e := pt(b.X+s.exitLen*math.Cos(ec0), b.Y+s.exitLen*math.Sin(ec0))
	nodes := []stroke.Node{
		gn(st.X, st.Y, s.startDir, auto),
		gn(c.X, c.Y, 0, auto),
		gs(h.X, h.Y, dir, auto),
		gs(q.X, q.Y, dir, auto),
		gn(b.X, b.Y, 0, auto),
		gne(e.X, e.Y, s.endDir, auto),
	}
	out := make([]stroke.Node, len(nodes))
	for i, nd := range nodes {
		out[i] = f.node(nd)
	}
	ws := f.thin(s.stemW)
	ec := centreLengths(out[:3])
	tc := ec[1] / ec[2]
	widthAlong(out[:3], func(t float64) (float64, float64) {
		if t < tc {
			return easeWidth(f.thin(s.startW), f.thin(s.crestW), 0, tc, tc/2)(t)
		}
		return easeWidth(f.thin(s.crestW), ws, tc, 1, (tc+1)/2)(t)
	})
	out[3].W, out[3].DW = ws, 0
	widthAlong(out[3:5], easeWidth(ws, f.thin(s.footW), 0, 1, 0.5))
	out[5].W = f.thin(s.endW)
	// The leg.
	jx := q.X + (s.legY-q.Y)/math.Tan(dir*math.Pi/180)
	ld := math.Atan2(s.legY, jx-s.legFoot) * 180 / math.Pi
	leg := []stroke.Node{f.node(gs(s.legFoot, 0, ld, auto)), f.node(gs(jx, s.legY, ld, auto))}
	wf, wj := f.thin(s.legW), f.thin(s.joinW)
	ll := math.Hypot(leg[1].P.X-leg[0].P.X, leg[1].P.Y-leg[0].P.Y)
	leg[0].W, leg[0].DW = wf, (wj-wf)/ll
	leg[1].W, leg[1].DW = wj, (wj-wf)/ll
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: out, Start: f.end(gcut), End: f.end(gcut)},
		{Nib: p.nib(), Nodes: leg, Start: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}, End: ghidden},
	}
}

// greekCBand returns the drawing of the letter from its strokes in the
// upright Greek frame, as greekC does, with the side spaces given as the
// white between the origin and the ink and between the ink and the advance
// within the x-height, where the ink of the letter meets that of its
// neighbours.
func greekCBand(strokes func(f greekFrame) []stroke.Stroke, left, right float64) func(Params) letter {
	return func(p Params) letter {
		l := letter{strokes: strokes(newGreekFrame(p))}
		g, err := buildLetter(p, "measure", 0, l)
		if err != nil {
			// The build of the same strokes in Build reports the error.
			l.advance = p.XHeight
			return l
		}
		x0, x1 := math.Inf(1), math.Inf(-1)
		for y := 0.0; y <= p.XHeight; y += 4 {
			xs := g.Path.CrossingsX(y)
			if len(xs) > 0 {
				x0, x1 = math.Min(x0, xs[0]), math.Max(x1, xs[len(xs)-1])
			}
		}
		dx := math.Round(left - x0)
		for i := range l.strokes {
			l.strokes[i] = moved(l.strokes[i], dx)
		}
		l.advance = math.Round(x1 + dx + right)
		return l
	}
}

// chiShape holds the proportions of χ in the upright Greek frame.
var chiShape = struct {
	cross            Point   // the crossing of the centre lines
	dir              float64 // the direction of the heavy stroke
	startY, startDir float64 // the start of the entry, its direction
	hookY            float64 // the height from which the heavy stroke runs straight
	turnY            float64 // the height down to which it runs straight
	exitLen, endDir  float64 // the chord of the tail from its bottom to the end, the direction at the end
	lightDir         float64 // the direction of the chord of the light stroke, down to the left
	lightBow         float64 // the turn of the light stroke from end to end, anticlockwise
	lightBottom      float64 // the height of the lower end of the light stroke
	startW, crestW   float64 // the thickness of the start and the crest of the entry, in thins
	stemW            float64 // the thickness of the heavy stroke, in thins
	footW, endW      float64 // the thickness at the bottom of the tail and at its end, in thins
	lightW           float64 // the thickness of the light stroke, in thins
	left, right      float64 // the white before and after the ink within the x-height
}{
	cross: pt(250, 150), dir: -60,
	startY: 420, startDir: 40,
	hookY:   370,
	turnY:   -90,
	exitLen: 95, endDir: 50,
	lightDir: -122, lightBow: 6,
	lightBottom: -150,
	startW:      1.2, crestW: 1.05,
	stemW: 2.6,
	footW: 1.15, endW: 0.8,
	lightW: 1.45,
	left:   12, right: 6,
}

// chiC draws χ: the heavy stroke from the instroke at the top left, which
// turns over and runs straight down to the right, below the baseline into a
// tail which turns up to the right at the depth of η; and the light stroke,
// slightly curved, from the top right down to the left, with flat ends.
func chiC(f greekFrame) []stroke.Stroke {
	return toDepth(f, chiStrokes)
}

// chiStrokes returns the strokes of χ with the tail drawn down to bottom.
func chiStrokes(f greekFrame, bottom float64) []stroke.Stroke {
	p, s := f.p, chiShape
	x, o := f.x, f.o
	top := x + o - f.wh/2
	back := func(q Point, d0, d1, y float64) Point {
		c := (d0 + d1) / 2 * math.Pi / 180
		return pt(q.X+(y-q.Y)/math.Tan(c), y)
	}
	on := func(y float64) Point { return back(s.cross, s.dir, s.dir, y) }
	h := on(s.hookY)
	q := on(s.turnY)
	c := back(h, 0, s.dir, top)
	st := back(c, s.startDir, 0, s.startY)
	wb := f.thin(s.footW)
	b := back(q, s.dir, 0, bottom+wb/2)
	ec := s.endDir / 2 * math.Pi / 180
	e := pt(b.X+s.exitLen*math.Cos(ec), b.Y+s.exitLen*math.Sin(ec))
	nodes := []stroke.Node{
		gn(st.X, st.Y, s.startDir, auto),
		gn(c.X, c.Y, 0, auto),
		gs(h.X, h.Y, s.dir, auto),
		gs(q.X, q.Y, s.dir, auto),
		gn(b.X, b.Y, 0, auto),
		gne(e.X, e.Y, s.endDir, auto),
	}
	out := make([]stroke.Node, len(nodes))
	for i, nd := range nodes {
		out[i] = f.node(nd)
	}
	ws := f.thin(s.stemW)
	lc := centreLengths(out[:3])
	tc := lc[1] / lc[2]
	widthAlong(out[:3], func(t float64) (float64, float64) {
		if t < tc {
			return easeWidth(f.thin(s.startW), f.thin(s.crestW), 0, tc, tc/2)(t)
		}
		return easeWidth(f.thin(s.crestW), ws, tc, 1, (tc+1)/2)(t)
	})
	out[3].W, out[3].DW = ws, 0
	widthAlong(out[3:5], easeWidth(ws, wb, 0, 1, 0.5))
	out[5].W = f.thin(s.endW)
	// The light stroke, between flat cuts at the top of the ink and at
	// lightBottom, through the crossing.
	ld := s.lightDir * math.Pi / 180
	lt := pt(s.cross.X+(x+o-s.cross.Y)/math.Tan(ld), x+o)
	lb := pt(s.cross.X+(s.lightBottom-s.cross.Y)/math.Tan(ld), s.lightBottom)
	light := []stroke.Node{
		f.node(gn(lt.X, lt.Y, s.lightDir-s.lightBow/2, auto)),
		f.node(gn(lb.X, lb.Y, s.lightDir+s.lightBow/2, auto)),
	}
	wl := f.thin(s.lightW)
	light[0].W, light[0].DW = wl, 0
	light[1].W, light[1].DW = wl, 0
	flat := stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: out, Start: f.end(gcut), End: f.end(gcut)},
		{Nib: p.nib(), Nodes: light, Start: flat, End: flat},
	}
}

// pointJoin returns the end of a stroke a and the start of a stroke b, both
// straight there, which meet in a point at v: a arrives in the direction
// da, wa thick, b leaves in the direction db, wb thick, and their outer
// edges, on the right of each, run through v.  Each stroke ends straight,
// lead long, on a line through v which leaves the outer edge of the other at
// a small angle into it, so that the outlines meet in v and do not run along
// each other.
func pointJoin(v Point, da, wa, db, wb, lead float64) (a []stroke.Node, ae stroke.End, b []stroke.Node, bs stroke.End) {
	dir := func(d float64) Point { s, c := math.Sincos(d * math.Pi / 180); return pt(c, s) }
	// meet returns the parameter t at which p + t u meets the line through q
	// in the direction w.
	meet := func(p, u, q, w Point) float64 {
		return ((q.X-p.X)*w.Y - (q.Y-p.Y)*w.X) / (u.X*w.Y - u.Y*w.X)
	}
	ua, ub := dir(da), dir(db)
	na, nb := dir(da+90), dir(db+90)
	qa := pt(v.X+wa/2*na.X, v.Y+wa/2*na.Y)
	qb := pt(v.X+wb/2*nb.X, v.Y+wb/2*nb.Y)
	const turn = 3.0
	ta := meet(qa, ua, v, ub)
	tb := meet(qb, ub, v, ua)
	at := func(q, u Point, t, d, w float64) stroke.Node {
		return stroke.Node{P: pt(q.X+t*u.X, q.Y+t*u.Y), Dir: d, K: 0, W: w, DW: 0}
	}
	a = []stroke.Node{at(qa, ua, ta-lead, da, wa), at(qa, ua, ta, da, wa)}
	b = []stroke.Node{at(qb, ub, tb, db, wb), at(qb, ub, tb+lead, db, wb)}
	ae = stroke.End{Kind: stroke.Clip, Q: v, Angle: db + turn}
	bs = stroke.End{Kind: stroke.Clip, Q: v, Angle: da - turn}
	return a, ae, b, bs
}

// pointJoin is pointJoin for the italic of the upright Greek frame: the
// vertex v and the directions da and db are given in the Greek frame, the
// thicknesses are those of the ink, and the nodes and the ends returned are
// those of the upright description.
func (f greekFrame) pointJoin(v Point, da, wa, db, wb, lead float64) (a []stroke.Node, ae stroke.End, b []stroke.Node, bs stroke.End) {
	// The italic of a direction of the Greek frame, and the upright
	// description of a direction and a point of the italic.
	italic := func(d float64) float64 {
		s, c := math.Sincos(d * math.Pi / 180)
		return math.Atan2(s, f.sx*c+f.k*s) * 180 / math.Pi
	}
	uDir := func(d float64) float64 {
		s, c := math.Sincos(d * math.Pi / 180)
		return math.Atan2(s, c-f.k*s) * 180 / math.Pi
	}
	uPt := func(q Point) Point { return pt(q.X-f.k*q.Y, q.Y) }
	vi := pt(f.sx*v.X+f.k*v.Y, v.Y)
	a, ae, b, bs = pointJoin(vi, italic(da), wa, italic(db), wb, lead)
	for _, ns := range [][]stroke.Node{a, b} {
		for i := range ns {
			ns[i].P, ns[i].Dir = uPt(ns[i].P), uDir(ns[i].Dir)
		}
	}
	ae.Q, ae.Angle = uPt(ae.Q), uDir(ae.Angle)
	bs.Q, bs.Angle = uPt(bs.Q), uDir(bs.Angle)
	return a, ae, b, bs
}

// nuShape holds the proportions of ν in the upright Greek frame.
var nuShape = struct {
	vertex           float64 // the vertex, on the bottom of the ink
	dir              float64 // the direction of the heavy stroke
	startY, startDir float64 // the start of the entry, its direction
	hookDrop         float64 // the depth below the crest from which the heavy stroke runs straight, in thins
	armDir, endDir   float64 // the direction of the arm at the vertex and at its end
	lead             float64 // the straight start of the arm
	startW, crestW   float64 // the thickness of the start and the crest of the entry, in thins
	stemW            float64 // the thickness of the heavy stroke, in thins
	armW, endW       float64 // the thickness of the arm at the vertex and at its end, in thins
	left, right      float64 // the white before and after the ink within the x-height
}{
	vertex: 220, dir: -65,
	startY: 428, startDir: 35,
	hookDrop: 1.75,
	armDir:   55, endDir: 88,
	lead:   40,
	startW: 1.2, crestW: 1.05,
	stemW: 2.6,
	armW:  1.2, endW: 2.2,
	left: 33, right: 10,
}

// nuC draws ν: the heavy stroke from the instroke at the top left, which
// turns over and runs straight down to the vertex on the baseline, and the
// arm, which leaves it there in a point and curves up to a cut at the top
// right, growing to the weight of the pen.
func nuC(f greekFrame) []stroke.Stroke {
	p, s := f.p, nuShape
	x, o := f.x, f.o
	top := x + o - f.wh/2
	back := func(q Point, d0, d1, y float64) Point {
		c := (d0 + d1) / 2 * math.Pi / 180
		return pt(q.X+(y-q.Y)/math.Tan(c), y)
	}
	// The join at the vertex, in the upright description.
	// The thickness of a node set after f.node is that of the ink.
	ws, wa := f.thin(s.stemW), f.thin(s.armW)
	a, ae, b, bs := f.pointJoin(pt(s.vertex, -o), s.dir, ws, s.armDir, wa, s.lead)
	// The heavy stroke, back in the Greek frame from its last node.
	e := pt(a[1].P.X/f.sx, a[1].P.Y)
	h := back(e, s.dir, s.dir, top-f.thin(s.hookDrop))
	c := back(h, 0, s.dir, top)
	st := back(c, s.startDir, 0, s.startY)
	heavy := []stroke.Node{
		f.node(gn(st.X, st.Y, s.startDir, auto)),
		f.node(gn(c.X, c.Y, 0, auto)),
		f.node(gs(h.X, h.Y, s.dir, auto)),
		a[1],
	}
	lc := centreLengths(heavy[:3])
	tc := lc[1] / lc[2]
	widthAlong(heavy[:3], func(t float64) (float64, float64) {
		if t < tc {
			return easeWidth(f.thin(s.startW), f.thin(s.crestW), 0, tc, tc/2)(t)
		}
		return easeWidth(f.thin(s.crestW), ws, tc, 1, (tc+1)/2)(t)
	})
	// The arm: from the end of its straight start, with the chord to its end
	// midway between the directions there, to a cut whose upper corner
	// stands at the top of the ink.
	we := f.thin(s.endW)
	ed := s.endDir * math.Pi / 180
	ai := math.Atan2(math.Sin(ed), f.sx*math.Cos(ed)+f.k*math.Sin(ed))
	ey := x + o - we/2*math.Cos(ai)
	b1 := pt(b[1].P.X/f.sx, b[1].P.Y)
	t := back(b1, s.armDir, s.endDir, ey)
	end := f.node(gne(t.X, t.Y, s.endDir, auto))
	arm := []stroke.Node{b[0], b[1], end}
	arm[2].W, arm[2].DW = we, 0
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: heavy, Start: f.end(gcut), End: ae},
		{Nib: p.nib(), Nodes: arm, Start: bs, End: f.end(gcut)},
	}
}

// greekBar returns the nodes of a flat bar whose top runs along the top of
// the ink at the x-height, as the crest of z does, in the upright Greek
// frame: from its left end, which curls down from the start at (x0, the
// bar's centre less drop) travelling in the direction dir, through the place
// at flat where it turns flat, to the cut at x1.  The thickness, that of
// the bars of z, is set after narrowing; the start is w0 thick.
func (f greekFrame) greekBar(x0, drop, dir, flat, x1, w0 float64) []stroke.Node {
	p := f.p
	wb := p.ZBarW * p.Hair
	yc := p.XHeight + p.ZCrestOver - wb/2
	// The chord of the curl runs midway between its directions.
	sx := flat - drop/math.Tan(dir/2*math.Pi/180)
	if !math.IsNaN(x0) {
		sx = x0
	}
	nodes := []stroke.Node{
		f.node(gn(sx, yc-drop, dir, auto)),
		f.node(gs(flat, yc, 0, auto)),
		f.node(gs(x1, yc, 0, auto)),
	}
	widthAlong(nodes[:2], easeWidth(w0, wb, 0, 1, 0.5))
	nodes[1].DW = 0
	nodes[2].W, nodes[2].DW = wb, 0
	return nodes
}

// tauShape holds the proportions of τ in the upright Greek frame.
var tauShape = struct {
	stem        float64 // the centre of the stem
	barLeft     float64 // the reach of the bar left of the stem
	barRight    float64 // its reach right of the stem
	curlDrop    float64 // the drop of the curl at its left end
	curlDir     float64 // the direction at the start of the curl
	flat        float64 // where the bar turns flat, left of the stem
	curlW       float64 // the thickness at the start of the curl, in thins
	left, right string  // the kinds of the side bearings
}{
	stem:     190,
	barLeft:  170,
	barRight: 125,
	curlDrop: 46, curlDir: 32,
	flat:  15,
	curlW: 1.3,
	left:  "open", right: "openRight",
}

// tauC draws τ: the bar, flat on the x-height, whose left end curls down,
// and the stem, from inside the bar straight down into the exit of the
// Latin italic.
func tauC(f greekFrame) []stroke.Stroke {
	p, s := f.p, tauShape
	bar := f.greekBar(s.stem-s.barLeft, s.curlDrop, s.curlDir, s.stem-s.flat, s.stem+s.barRight, f.thin(s.curlW))
	// The stem and the exit are those of the Latin italic.
	edge := f.sx*s.stem - p.Stem/2
	stem := append([]stroke.Node{p.stemNode(edge+p.Stem/2, bar[1].P.Y)}, p.exit(edge)...)
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: bar, Start: f.end(gcut), End: f.end(gcut)},
		{Nib: p.nib(), Nodes: stem, Start: ghidden, End: round},
	}
}

// piShape holds the proportions of π in the upright Greek frame.
var piShape = struct {
	leftLeg, rightLeg float64 // the centres of the legs at the bar
	barRight          float64 // the right end of the bar
	curlDrop          float64 // the drop of the curl at the left end of the bar
	curlDir           float64 // the direction at the start of the curl
	flat              float64 // where the bar turns flat, left of the left leg
	curlW             float64 // the thickness at the start of the curl, in thins
	legDir, footDir   float64 // the direction of the left leg at the bar and at its foot
	footRun           float64 // the height of the straight piece of the left leg above its foot
	legW, footW       float64 // the thickness of the left leg at the bar and at its foot, in thins
	left, right       string  // the kinds of the side bearings
}{
	leftLeg: 190, rightLeg: 390,
	barRight: 470,
	curlDrop: 46, curlDir: 34,
	flat:   10,
	curlW:  1.3,
	legDir: -94, footDir: -116,
	footRun: 60,
	legW:    2.5, footW: 1.7,
	left: "open", right: "openRight",
}

// piC draws π: the bar, flat on the x-height, whose left end curls down; the
// left leg, from inside the bar down to the left in a curve to a flat foot on
// the baseline; and the right leg, the stem of τ with its exit.
func piC(f greekFrame) []stroke.Stroke {
	p, s := f.p, piShape
	bar := f.greekBar(math.NaN(), s.curlDrop, s.curlDir, s.leftLeg-s.flat, s.barRight, f.thin(s.curlW))
	yc := bar[1].P.Y
	// The left leg: the chord from the bar to the place where it runs
	// straight on to the foot runs midway between the directions at its
	// ends.
	c := (s.legDir + s.footDir) / 2 * math.Pi / 180
	fd := s.footDir * math.Pi / 180
	m := pt(s.leftLeg-(yc-s.footRun)/math.Tan(c), s.footRun)
	ft := pt(m.X-s.footRun/math.Tan(fd), 0)
	leg := []stroke.Node{
		f.node(gn(s.leftLeg, yc, s.legDir, auto)),
		f.node(gs(m.X, m.Y, s.footDir, auto)),
		f.node(gs(ft.X, ft.Y, s.footDir, auto)),
	}
	w0, w1 := f.thin(s.legW), f.thin(s.footW)
	ll := centreLengths(leg)
	for i := range leg {
		leg[i].W, leg[i].DW = w0+(w1-w0)*ll[i]/ll[2], (w1-w0)/ll[2]
	}
	edge := f.sx*s.rightLeg - p.Stem/2
	stem := append([]stroke.Node{p.stemNode(edge+p.Stem/2, yc)}, p.exit(edge)...)
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: bar, Start: f.end(gcut), End: f.end(gcut)},
		{Nib: p.nib(), Nodes: leg, Start: ghidden, End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}},
		{Nib: p.nib(), Nodes: stem, Start: ghidden, End: round},
	}
}

// kappaShape holds the proportions of κ in the upright Greek frame.
var kappaShape = struct {
	stem            float64 // the centre of the stem
	armTop          float64 // the right end of the arm
	armFoot         float64 // the height at which the arm ends inside the stem
	armTurn         float64 // the turn of the arm from its end to the stem, anticlockwise
	legAt           float64 // where the leg leaves the arm, from its end (0) to the stem (1)
	legDir          float64 // the direction of the straight leg
	turnY           float64 // the height down to which the leg runs straight
	exitLen, endDir float64 // the chord of the exit from the bottom to the end, the direction at the end
	armW, joinW     float64 // the thickness of the arm at its end and where the leg leaves it, in thins
	armFootW        float64 // the thickness of the arm inside the stem, in thins
	legW, footW     float64 // the thickness of the leg and at the bottom of the exit, in thins
	endW            float64 // the thickness at the end of the exit, in thins
	left, right     string  // the kinds of the side bearings
}{
	stem:    75,
	armTop:  345,
	armFoot: 150,
	armTurn: 12,
	legAt:   0.58,
	legDir:  -60,
	turnY:   80,
	exitLen: 95, endDir: 55,
	armW: 1.9, joinW: 1.4,
	armFootW: 1,
	legW:     2.5, footW: 1.15,
	endW: 0.8,
	left: "stem", right: "openRight",
}

// kappaC draws κ: the stem, cut at the x-height and flat on the baseline;
// the arm, an arc from its cut at the top right down to the left into the
// stem; and the leg, which leaves the arm straight down to the right and
// turns at the baseline into the exit.
func kappaC(f greekFrame) []stroke.Stroke {
	p, s := f.p, kappaShape
	x, o := f.x, f.o
	ws := p.across(p.Stem)
	stem := []stroke.Node{f.node(ge(s.stem, x, -90, auto)), f.node(ge(s.stem, 0, -90, auto))}
	stem[0].W, stem[1].W = ws, ws
	// The arm: an arc whose chord runs from its end, cut with the upper
	// corner at the top of the ink, to the stem, its directions at either
	// end half the turn off the chord.
	wa := f.thin(s.armW)
	ay := x + o - wa/2
	for range 4 {
		ch := math.Atan2(s.armFoot-ay, s.stem-s.armTop) * 180 / math.Pi
		ad := (ch - s.armTurn/2) * math.Pi / 180
		ai := math.Atan2(math.Sin(ad), f.sx*math.Cos(ad)+f.k*math.Sin(ad))
		ay = x + o - wa/2*math.Abs(math.Cos(ai))
	}
	ch := math.Atan2(s.armFoot-ay, s.stem-s.armTop) * 180 / math.Pi
	arm := []stroke.Node{
		f.node(gn(s.armTop, ay, ch-s.armTurn/2, auto)),
		f.node(gn(s.stem, s.armFoot, ch+s.armTurn/2, auto)),
	}
	wj := f.thin(s.joinW)
	widthAlong(arm, func(t float64) (float64, float64) {
		if t < s.legAt {
			return easeWidth(wa, wj, 0, s.legAt, s.legAt/2)(t)
		}
		return easeWidth(wj, f.thin(s.armFootW), s.legAt, 1, (s.legAt+1)/2)(t)
	})
	// The leg leaves the arm on its centre line, which stands off the chord
	// as a parabola through the ends with the sagitta of the arc, and runs
	// straight; the chords of its turn run midway between the directions at
	// their ends.
	cl := math.Hypot(s.stem-s.armTop, s.armFoot-ay)
	sag := 4 * s.legAt * (1 - s.legAt) * cl / 2 * math.Tan(s.armTurn/4*math.Pi/180)
	cr := (ch - 90) * math.Pi / 180
	j := pt(s.armTop+s.legAt*(s.stem-s.armTop)+sag*math.Cos(cr), ay+s.legAt*(s.armFoot-ay)+sag*math.Sin(cr))
	back := func(q Point, d0, d1, y float64) Point {
		c := (d0 + d1) / 2 * math.Pi / 180
		return pt(q.X+(y-q.Y)/math.Tan(c), y)
	}
	ld := s.legDir * math.Pi / 180
	q := pt(j.X+(s.turnY-j.Y)/math.Tan(ld), s.turnY)
	wb := f.thin(s.footW)
	b := back(q, s.legDir, 0, -o+wb/2)
	ec := s.endDir / 2 * math.Pi / 180
	e := pt(b.X+s.exitLen*math.Cos(ec), b.Y+s.exitLen*math.Sin(ec))
	wl := f.thin(s.legW)
	leg := []stroke.Node{
		f.node(gs(j.X, j.Y, s.legDir, auto)),
		f.node(gs(q.X, q.Y, s.legDir, auto)),
		f.node(gn(b.X, b.Y, 0, auto)),
		f.node(gne(e.X, e.Y, s.endDir, auto)),
	}
	leg[0].W, leg[0].DW = wl, 0
	leg[1].W, leg[1].DW = wl, 0
	widthAlong(leg[1:3], easeWidth(wl, wb, 0, 1, 0.5))
	leg[3].W = f.thin(s.endW)
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: stem, Start: f.end(gcut), End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}},
		{Nib: p.nib(), Nodes: arm, Start: f.end(gcut), End: ghidden},
		{Nib: p.nib(), Nodes: leg, Start: ghidden, End: f.end(gcut)},
	}
}
