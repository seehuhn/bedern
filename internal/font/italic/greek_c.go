// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The Greek letters α, ε, η, ι, μ and ρ: the centre lines of the upright
// Greek lowercase (internal/font/greek), narrowed by p.Gk.Narrow, sheared by
// the slant and stroked with the pen of the italic.  Each letter is
// described in the upright Greek frame (the measures of p.Gk are the
// lengths of that frame before the narrowing, the heights are in x-heights,
// the thicknesses in thins of the pen) and turned into the upright
// description of the italic by greekC.

func init() {
	addGreek("alpha", 'α', greekC(alphaC, "round", "openRight"))
	addGreek("epsilon", 'ε', greekC(epsilonC, "round", "terminal"))
	addGreek("eta", 'η', greekC(etaC, "open", "stemRight"))
	addGreek("iota", 'ι', greekC(iotaC, "stem", "openRight"))
	addGreek("mu", 'μ', mu)
	addGreek("rho", 'ρ', greekC(rhoC, "stem", "round"))
}

// mu is the drawing of μ, which µ shares.
var mu = greekC(muC, "stem", "openRight")

// A greekFrame narrows the nodes of the upright Greek frame into the
// upright description of the italic.
type greekFrame struct {
	p      Params
	sx, k  float64
	x, o   float64 // the x-height and the overshoot
	wh, wv float64 // the thickness of the pen across a horizontal and a vertical stroke
}

func newGreekFrame(p Params) greekFrame {
	return greekFrame{p: p, sx: p.Gk.Narrow, k: p.slant(), x: p.XHeight, o: p.Overshoot, wh: p.nibWidth(0), wv: p.Gk.StemW * p.Thin}
}

// thin returns the thickness of w thins of the pen.
func (f greekFrame) thin(w float64) float64 { return w * f.p.Thin }

// node returns the node narrowed: the thickness of a node (an explicit one,
// measured at right angles to the stroke in the upright Greek frame) is
// what the narrowing and the shear leave of it.
func (f greekFrame) node(nd stroke.Node) stroke.Node {
	s, c := math.Sincos(nd.Dir * math.Pi / 180)
	ln := math.Hypot(f.sx*c, s)
	lf := math.Hypot(f.sx*c+f.k*s, s)
	fw := f.sx / lf
	m := nd
	m.P.X *= f.sx
	m.Dir = math.Atan2(s, f.sx*c) * 180 / math.Pi
	if !math.IsNaN(nd.K) {
		m.K = nd.K * f.sx / (ln * ln * ln)
	}
	if !math.IsNaN(nd.W) {
		m.W = nd.W * fw
	}
	if !math.IsNaN(nd.DW) {
		m.DW = nd.DW * fw / ln
	}
	return m
}

// inkW returns the thickness and its rate of change which node turns into
// those of nd.
func (f greekFrame) inkW(nd stroke.Node) (float64, float64) {
	s, c := math.Sincos(nd.Dir * math.Pi / 180)
	ln := math.Hypot(f.sx*c, s)
	fw := f.sx / math.Hypot(f.sx*c+f.k*s, s)
	return nd.W / fw, nd.DW / fw * ln
}

// end returns the end narrowed.
func (f greekFrame) end(e stroke.End) stroke.End {
	if e.Line {
		s, c := math.Sincos(e.Angle * math.Pi / 180)
		e.Angle = math.Atan2(s, f.sx*c) * 180 / math.Pi
	}
	e.Q.X *= f.sx
	return e
}

// stroke returns the stroke of the pen along the nodes.
func (f greekFrame) stroke(nodes []stroke.Node, start, end stroke.End) stroke.Stroke {
	out := make([]stroke.Node, len(nodes))
	for i, nd := range nodes {
		out[i] = f.node(nd)
	}
	return stroke.Stroke{Nib: f.p.nib(), Nodes: out, Start: f.end(start), End: f.end(end)}
}

// gn returns a node at (x, y) travelling in the direction dir, w thick
// (auto for the pen).
func gn(x, y, dir, w float64) stroke.Node {
	return stroke.Node{P: pt(x, y), Dir: dir, W: w, K: auto, DW: auto}
}

// gs is a node of a straight stroke, ge one whose thickness does not change.
func gs(x, y, dir, w float64) stroke.Node { nd := gn(x, y, dir, w); nd.K = 0; return nd }
func ge(x, y, dir, w float64) stroke.Node { nd := gs(x, y, dir, w); nd.DW = 0; return nd }

// gne is a node whose thickness does not change.
func gne(x, y, dir, w float64) stroke.Node { nd := gn(x, y, dir, w); nd.DW = 0; return nd }

// gcut is the end of a stroke cut across, ghidden one cut inside another.
var (
	gcut    = stroke.End{Kind: stroke.Cut}
	ghidden = stroke.End{Kind: stroke.Cut, Hidden: true}
)

// greekC returns the drawing of the letter from its strokes in the upright
// Greek frame: the letter is built, moved so that its ink begins at the
// left side bearing, and set with the right side bearing beyond its ink.
// The kinds of the sides are those of Gk.Bear.
func greekC(strokes func(f greekFrame) []stroke.Stroke, left, right string) func(Params) letter {
	return func(p Params) letter {
		l := letter{strokes: strokes(newGreekFrame(p))}
		g, err := buildLetter(p, "measure", 0, l)
		if err != nil {
			l.advance = p.XHeight
			return l
		}
		x0, _, x1, _ := g.Path.BBox()
		dx := math.Round(p.Gk.bearing(left) - x0)
		for i := range l.strokes {
			l.strokes[i] = moved(l.strokes[i], dx)
		}
		l.advance = x1 + dx + p.Gk.bearing(right)
		return l
	}
}

// bearing returns the side bearing of the named kind.
func (g GreekParams) bearing(kind string) float64 {
	switch kind {
	case "round":
		return g.BearRound
	case "stem":
		return g.BearStem
	case "stemRight":
		return g.BearStemRight
	case "open":
		return g.BearOpen
	case "openRight":
		return g.BearOpenRight
	}
	return g.BearTerminal
}

// alphaC draws α: one stroke which crosses itself on the right, from the
// top right down to the left through the crossing, round the bowl, over the
// top and down to the right through the crossing again, and at the
// baseline into a short exit.
func alphaC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	x, o := f.x, f.o
	h := x + 2*o
	cx := g.AlphaCrossX * h
	cy := -o + g.AlphaCrossY*h
	yt := x + o - f.wh/2 - g.AlphaDrop
	yb := -o + f.wh/2
	lx := f.wv / 2
	a := (cx - lx) * g.AlphaBowl
	bx, by := lx+a, (yt+yb)/2
	b := (yt - yb) / 2
	dirF, dirR := -90-g.AlphaLeanF, -90-g.AlphaLeanR
	cross1 := stroke.Node{P: pt(cx, cy), Dir: dirR, W: f.thin(g.AlphaTipW), DW: 0}
	cross2 := stroke.Node{P: pt(cx-g.AlphaStemIn, cy), Dir: dirF, W: auto, DW: auto}
	// The edges of the hairline at the crossing bend as it does further on,
	// towards the bottom of the bowl.
	cross1.Edge = &stroke.EdgeK{Right: g.AlphaCrossEdge, Left: g.AlphaCrossEdge}
	left := stroke.EllipseNode(bx, by, a, b, 180, false)
	left.W, left.DW = f.inkW(stroke.Node{Dir: left.Dir, W: f.thin(g.AlphaBottomW), DW: 0})
	d := g.AlphaExit
	ex0, ey0, eb := cx+d, cy, cy-yb
	top := gn(cx+(x+g.AlphaTop-cy)*math.Tan(g.AlphaLeanR*math.Pi/180)-g.AlphaTipIn, x+g.AlphaTop, -90-g.AlphaTipTurn, f.thin(g.AlphaTipW))
	topN := stroke.EllipseNode(bx, by, a, b, 0, false)
	topN.K = auto
	shoulder := stroke.EllipseNode(bx, by, a, b, g.AlphaShoulder, false)
	// The falling line, from the top of the bowl to the end of the exit,
	// swells from the thin of the top to its full weight between the
	// shoulder and the crossing, runs straight at that weight for
	// AlphaStemLen, where it turns from the bend of the shoulder into that of
	// the exit, and tapers evenly to the end.
	sd := dirF * math.Pi / 180
	stemEnd := stroke.Node{P: pt(cross2.P.X+g.AlphaStemLen*math.Cos(sd), cross2.P.Y+g.AlphaStemLen*math.Sin(sd)), Dir: dirF}
	fall := []stroke.Node{
		topN,
		shoulder,
		cross2,
		stemEnd,
		stroke.EllipseNode(ex0, ey0, d, eb, g.AlphaExitMid, true),
		stroke.EllipseNode(ex0, ey0, d, eb, g.AlphaExitEnd, true),
	}
	w0, wm, we := f.thin(g.AlphaTopW), f.thin(g.AlphaStemW), f.thin(g.AlphaExitW)
	sl := centreLengths(fall)
	L := sl[len(sl)-1]
	tp := (sl[1] + g.AlphaStemAt*(sl[2]-sl[1])) / L
	tq := sl[3] / L
	widthAlong(fall, func(t float64) (float64, float64) {
		switch {
		case t < tp:
			return easeWidth(w0, wm, 0, tp, tp/2)(t)
		case t < tq:
			return wm, 0
		}
		return easeWidth(wm, we, tq, 1, (tq+1)/2)(t)
	})
	for i := range fall {
		fall[i].W, fall[i].DW = f.inkW(fall[i])
	}
	// The edges of the left side of the bowl, the inside and the outside.
	side := stroke.EllipseNode(bx, by, a, b, 90, false)
	side.Edge = &stroke.EdgeK{Right: g.AlphaSideIn, Left: g.AlphaSideOut}
	nodes := append([]stroke.Node{top, cross1, left, side}, fall...)
	return []stroke.Stroke{f.stroke(nodes, gcut, gcut)}
}

// epsilonC draws ε: two strokes.  The upper runs from the top right over the
// top and down the left into the waist, along which it passes to the right
// and ends in a small upturn.  The lower begins inside that bar, falls to
// the left, rounds the bottom and ends at the lower right.
func epsilonC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	x, o := f.x, f.o
	yt := x + o - f.wh/2
	yb := -o + f.wh/2
	lx := f.wv / 2
	ua := g.EpsUpperA
	ucy := g.EpsUpperY * x
	ub := yt - ucy
	ucx := lx + ua
	la := g.EpsLowerA
	lcx := lx + la
	lb := g.EpsLowerB
	lcy := yb + lb
	tip := gn(lx+g.EpsTipX, ucy-g.EpsTipDown, g.EpsTipDir, auto)
	tip.W = f.thin(g.EpsTipW)
	up := []stroke.Node{
		stroke.EllipseAt(ucx, ucy, ua, ub, g.EpsUp0, true),
		stroke.EllipseNode(ucx, ucy, ua, ub, 180, true),
		stroke.EllipseNode(ucx, ucy, ua, ub, -90, true),
		stroke.EllipseNode(ucx, ucy, ua, ub, g.EpsUp3, true),
		stroke.EllipseNode(ucx, ucy, ua, ub, g.EpsUp4, true),
		tip,
	}
	low := []stroke.Node{
		stroke.EllipseAt(lcx, lcy, la, lb, g.EpsLo0, true),
		stroke.EllipseNode(lcx, lcy, la, lb, -90, true),
		stroke.EllipseNode(lcx, lcy, la, lb, g.EpsLo2, true),
		stroke.EllipseNode(lcx, lcy, la, lb, 0, true),
		stroke.EllipseAt(lcx, lcy, la, lb, g.EpsLo4, true),
	}
	return []stroke.Stroke{
		f.stroke(up, gcut, gcut),
		f.stroke(low, ghidden, gcut),
	}
}

// etaC draws η: a stem with a beak at the top left, an arch from the stem to
// the right leg, which descends below the baseline in a slight S into a soft
// taper whose end points a little to the right.
func etaC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	x, o := f.x, f.o
	sx := g.EtaStem
	yt := x + o - f.wh/2
	a, b := g.EtaBowlA, g.EtaBowlB
	cx1, cy1 := sx-a, yt-g.EtaDrop-b
	ent := []stroke.Node{
		stroke.EllipseNode(cx1, cy1, a, b, g.EtaBeak, false),
		stroke.EllipseNode(cx1, cy1, a, b, 0, false),
		stroke.EllipseNode(cx1, cy1, a, b, -90, false),
		ge(sx+g.EtaStemX, 0, g.EtaStemDir, auto),
	}
	stem := f.stroke(ent, gcut, gcut)
	rx := g.EtaRight
	x0 := stroke.CentreX(ent, 200/448.0*x)
	cy := g.EtaArchY * x
	aa, bb := (rx-x0)/2, yt-g.EtaArchDrop-cy
	join := g.EtaJoinY * x
	arch := f.stroke([]stroke.Node{
		gn(stroke.CentreX(ent, join), join, g.EtaStartDir, f.thin(g.EtaStartW)),
		stroke.EllipseNode(x0+aa, cy, aa, bb, 0, false),
		stroke.EllipseNode(x0+aa, cy, aa, bb, -90, false),
		gs(rx-g.EtaLowIn, g.EtaLowY*x, g.EtaLowDir, auto),
		gn(rx-g.EtaEndIn, -f.p.TailDepth-g.EtaFoot, g.EtaEndDir, f.thin(g.EtaEndW)),
	}, ghidden, stroke.End{Kind: stroke.Cut, Line: true, Angle: g.EtaEndAngle})
	return []stroke.Stroke{stem, arch}
}

// iotaC draws ι: a stem which grows heavier towards the top and bends at the
// foot into an exit.
func iotaC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	sx := f.wv / 2
	w := f.wv
	left := sx - w/2
	top := ge(sx, f.x, -90, auto)
	top.W = f.thin(g.IotaTopW)
	top.P.X = left + top.W/2
	low := gs(left+f.thin(g.IotaLowW)/2, g.IotaLowY*f.x, -90, f.thin(g.IotaLowW))
	slope := (low.W - top.W) / (top.P.Y - low.P.Y)
	top.DW = slope
	low.DW = slope
	foot := f.foot(sx, g.IotaFootY*f.x, g.IotaFootA)
	if foot[0].W > 0 {
		// the stem tapers evenly into the foot
		taper := (foot[0].W - low.W) / math.Hypot(foot[0].P.X-low.P.X, foot[0].P.Y-low.P.Y)
		low.DW, foot[0].DW = taper, taper
	}
	nodes := append([]stroke.Node{top, low}, foot...)
	return []stroke.Stroke{f.stroke(nodes, gcut, gcut)}
}

// foot returns the nodes of the foot of a stem on the line x = sx which
// bends at the height ey0 into the exit: a quarter ellipse reaching the
// baseline d to the right, ending in a turn which tapers.
func (f greekFrame) foot(sx, ey0, d float64) []stroke.Node {
	g := f.p.Gk
	yb := -f.o + f.wh/2
	eb := ey0 - yb
	ex0 := sx + d
	nodes := []stroke.Node{
		stroke.EllipseAt(ex0, ey0, d, eb, g.IotaFootStart, true),
		stroke.EllipseNode(ex0, ey0, d, eb, g.IotaFootMid, true),
		stroke.EllipseNode(ex0, ey0, d, eb, g.IotaFootEnd, true),
	}
	if g.IotaJoinW > 0 {
		nodes[0].W = f.thin(g.IotaJoinW)
	}
	nodes[len(nodes)-1].DW = 0
	nodes[len(nodes)-1].K = g.IotaFootK
	return nodes
}

// muC draws μ: a stem which descends in a gentle sway, tapering a little, a
// bowl from it to the right stem, which leans in and bends into the exit.
func muC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	x := f.x
	sx := f.wv / 2
	rx := g.MuRight
	yb := -f.o + f.wh/2
	lean := g.MuLean
	leftNodes := []stroke.Node{
		ge(sx+lean*g.MuTopX, x, -90-lean, auto),
		gn(sx+g.MuSwayX, g.MuSwayY*x, g.MuSwayDir, auto),
		ge(sx-g.MuEndX, -f.p.TailDepth-g.MuTailDrop, g.MuEndDir, f.thin(g.MuEndW)),
	}
	left := f.stroke(leftNodes, gcut, gcut)
	cy := g.MuBowlY * x
	a := (rx + 6 - sx) / g.MuBowlA
	b := cy - yb
	bx := stroke.CentreX(leftNodes, cy)
	p := stroke.EllipseAt(bx+a, cy, a, b, g.MuBowl0, true)
	p.W = f.thin(g.MuStartW)
	bot := stroke.EllipseNode(bx+a, cy, a, b, 0, true)
	bot.DW = 0
	bowl := f.stroke([]stroke.Node{
		p,
		bot,
		stroke.EllipseAt(bx+a, cy, a, b, g.MuBowl2, true),
	}, ghidden, ghidden)
	ey0, d := g.MuExitY*x, f.thin(g.MuExitA)
	eb := ey0 - yb
	ex0 := stroke.EllipseAt(rx+d, ey0, d, eb, g.MuExit0, true)
	ex0.K = 0
	exit1 := stroke.EllipseNode(rx+d, ey0, d, eb, g.MuExit1, true)
	exit1.DW = 0
	nodes := []stroke.Node{
		ge(rx+g.MuRightX, x, g.MuRightDir, auto),
		ex0,
		exit1,
		stroke.EllipseNode(rx+d, ey0, d, eb, g.MuExit2, true),
	}
	nodes[len(nodes)-1].DW = 0
	return []stroke.Stroke{left, bowl, f.stroke(nodes, gcut, gcut)}
}

// rhoC draws ρ: one stroke, from the soft end of the descender up the stem,
// over the bowl and round it back into the stem.
func rhoC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	x, o := f.x, f.o
	yt := x + o - f.wh/2
	yb := -o + f.wh/2
	lx := f.wv / 2
	a := g.RhoBowl
	b := (yt - yb) / 2
	bx, by := lx+a, (yt+yb)/2
	tail := gs(lx+g.RhoTail, -f.p.TailDepth+g.RhoTailUp, g.RhoTailDir, f.thin(g.RhoTailW))
	tail.K = g.RhoTailK
	join := stroke.EllipseNode(bx, by, a, b, g.RhoJoinDir, false)
	mid := gn(tail.P.X+g.RhoMidT*(join.P.X-tail.P.X), tail.P.Y+g.RhoMidT*(join.P.Y-tail.P.Y), g.RhoMidDir, auto)
	mid.K = g.RhoMidK
	mid.W = f.thin(g.RhoMidW)
	slope := (mid.W - tail.W) / math.Hypot(mid.P.X-tail.P.X, mid.P.Y-tail.P.Y)
	tail.DW, mid.DW = slope, slope
	nodes := []stroke.Node{
		tail, mid, join,
		stroke.EllipseNode(bx, by, a, b, 0, false),
		stroke.EllipseNode(bx, by, a, b, -90, false),
		stroke.EllipseNode(bx, by, a, b, 180, false),
		stroke.EllipseAt(bx, by, a, b, g.RhoEndAngle, false),
	}
	nodes[len(nodes)-1].W = f.thin(g.RhoEndW)
	return []stroke.Stroke{f.stroke(nodes, gcut, ghidden)}
}
