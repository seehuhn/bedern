// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"cmp"
	"math"
	"slices"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The Greek letters ζ, ξ and ς, which share the tail of the upright Greek,
// drawn as α, ε and η are (greek_c.go): the centre lines of the upright
// Greek lowercase in its frame, narrowed, sheared and stroked with the pen of
// the italic.

// A cknot is a knot of a centre line drawn by its curvature: the line runs l
// from the knot before, its curvature changing evenly, and has the curvature
// k (positive to the left) at the knot.  Lengths and curvatures are those of
// the italic, after the shear.
type cknot struct{ l, k float64 }

// spiral puts a node at least every spiralTurn degrees of turn and every
// spiralLen units of length, and none closer than spiralMin to another.
const (
	spiralTurn = 90.0
	spiralLen  = 300.0
	spiralMin  = 30.0
)

// easeTo returns the knot which ends the centre line which starts in the
// direction dir with the curvature k0 and runs through the knots: its
// curvature eases to none as it turns into the direction to.
func easeTo(dir, k0 float64, knots []cknot, to float64) cknot {
	for _, kn := range knots {
		dir += (k0 + kn.k) / 2 * kn.l * 180 / math.Pi
		k0 = kn.k
	}
	l := 2 * (to - dir) * math.Pi / 180 / k0
	if k0 == 0 || l < 0 {
		panic("italic: easeTo: the centre line does not turn into the direction asked for")
	}
	return cknot{l, 0}
}

// spiral returns the nodes of the centre line which starts at p in the
// direction dir (degrees) with the curvature k0 and runs through the knots,
// with the positions, directions and curvatures of the italic, after the
// shear: a node at the start, at the end, wherever the line turns through
// one of the directions turns (degrees) and at each knot which lies no
// closer than spiralMin to these, and more between them, at least every
// spiralTurn degrees and every spiralLen units.  It also returns the index
// of the node nearest to each knot.
func spiral(p Point, dir, k0 float64, knots []cknot, turns ...float64) ([]stroke.Node, []int) {
	return spiralBy(spiralTurn, p, dir, k0, knots, turns...)
}

// spiralBy is spiral with a node at least every maxTurn degrees of turn.
func spiralBy(maxTurn float64, p Point, dir, k0 float64, knots []cknot, turns ...float64) ([]stroke.Node, []int) {
	// the centre line, finely
	type sample struct{ s, x, y, th, k float64 }
	th := dir * math.Pi / 180
	line := []sample{{0, p.X, p.Y, th, k0}}
	var ends []float64 // the arc length at each knot
	s := 0.0
	for _, kn := range knots {
		n := int(math.Ceil(kn.l)) * 2
		ds := kn.l / float64(n)
		for i := 0; i < n; i++ {
			k := k0 + (kn.k-k0)*(float64(i)+0.5)/float64(n)
			m := th + k*ds/2
			p.X += ds * math.Cos(m)
			p.Y += ds * math.Sin(m)
			th += k * ds
			s += ds
			line = append(line, sample{s, p.X, p.Y, th, k0 + (kn.k-k0)*float64(i+1)/float64(n)})
		}
		k0 = kn.k
		ends = append(ends, s)
	}
	// the fixed places: the start, the end, the turns and those knots which
	// lie no closer than spiralMin to these
	fixed := []float64{0, s}
	for i := 1; i < len(line); i++ {
		a, b := line[i-1].th*180/math.Pi, line[i].th*180/math.Pi
		for _, t := range turns {
			// the multiples of 360 degrees of t which lie between a and b
			c := t + 360*math.Round((a-t)/360)
			for _, d := range []float64{c - 360, c, c + 360} {
				if (d-a)*(d-b) < 0 {
					q := line[i-1].s + (d-a)/(b-a)*(line[i].s-line[i-1].s)
					if q >= spiralMin && q <= s-spiralMin {
						fixed = append(fixed, q)
					}
				}
			}
		}
	}
	for _, e := range ends {
		if !slices.ContainsFunc(fixed, func(q float64) bool { return math.Abs(e-q) < spiralMin }) {
			fixed = append(fixed, e)
		}
	}
	slices.Sort(fixed)
	at := func(s float64) sample {
		i, _ := slices.BinarySearchFunc(line, s, func(e sample, s float64) int {
			return cmp.Compare(e.s, s)
		})
		i = min(max(i, 1), len(line)-1)
		a, b := line[i-1], line[i]
		u := (s - a.s) / (b.s - a.s)
		return sample{s, a.x + u*(b.x-a.x), a.y + u*(b.y-a.y), a.th + u*(b.th-a.th), a.k + u*(b.k-a.k)}
	}
	node := func(e sample) stroke.Node {
		return stroke.Node{P: pt(e.x, e.y), Dir: e.th * 180 / math.Pi, K: e.k, W: auto, DW: auto}
	}
	nodes := []stroke.Node{node(line[0])}
	var idx []int
	for i := 1; i < len(fixed); i++ {
		a, b := fixed[i-1], fixed[i]
		ea, eb := at(a), at(b)
		turn := math.Abs(eb.th-ea.th) * 180 / math.Pi
		n := int(math.Ceil(max(turn/maxTurn, (b-a)/spiralLen, 1) - 1e-6))
		for j := 1; j <= n; j++ {
			nodes = append(nodes, node(at(a+(b-a)*float64(j)/float64(n))))
		}
	}
	// the node nearest to each knot
	sn := centreLengths(nodes)
	for _, e := range ends {
		j, _ := slices.BinarySearch(sn, e)
		if j == len(sn) || j > 0 && e-sn[j-1] < sn[j]-e {
			j--
		}
		idx = append(idx, j)
	}
	return nodes, idx
}

// penTurns returns the directions of the italic, after the shear, in which
// the pen draws its thickest and its thinnest lines.
func (f greekFrame) penTurns() []float64 {
	var out []float64
	for n := range 4 {
		out = append(out, 90*float64(n))
	}
	return out
}

// fin returns the node of the upright description of the italic which the
// shear turns into nd, a node of the italic: its position, direction,
// curvature, thickness and the change of the thickness are those after the
// shear.  The shear keeps the thickness, and the pen draws the sheared
// stroke.
func (f greekFrame) fin(nd stroke.Node) stroke.Node {
	s, c := math.Sincos(nd.Dir * math.Pi / 180)
	ux, uy := c-f.k*s, s
	l := math.Hypot(ux, uy)
	m := nd
	m.P.X -= f.k * nd.P.Y
	m.Dir = math.Atan2(uy, ux) * 180 / math.Pi
	if !math.IsNaN(nd.K) {
		m.K = nd.K / (l * l * l)
	}
	if !math.IsNaN(nd.DW) {
		m.DW = nd.DW / l
	}
	m.DDW = nd.DDW / (l * l)
	return m
}

// A soft pen has less contrast than the pen of the italic: from the node
// from on (none if from is negative) it draws the thickness m plus the share
// a of the difference of the pen's thickness from m.
type soft struct {
	from int
	m, a float64
}

// finStroke returns the stroke of the pen along the nodes of the italic,
// whose thickness from the node sp.from on is that of the soft pen sp.
// Then, if keys are given, they set the thickness at the nodes of their
// indices (auto: the thickness the node has), and widthKeys the thickness
// of the nodes between them.
func (f greekFrame) finStroke(nodes []stroke.Node, keys map[int]float64, sp soft, start, end stroke.End) stroke.Stroke {
	nib := f.p.nib()
	nodes = f.softNodes(nodes, sp)
	out := make([]stroke.Node, len(nodes))
	for i, nd := range nodes {
		out[i] = f.fin(nd)
	}
	if keys != nil {
		up := map[int]float64{}
		for i, w := range keys {
			if math.IsNaN(w) {
				w = nodes[i].W
			}
			up[i] = w
		}
		widthKeys(out, up)
	}
	return stroke.Stroke{Nib: nib, Nodes: out, Start: start, End: end}
}

// tailPen returns the soft pen of the tails of ζ, ξ and ς, from the node
// from on, which has the thickness of the pen of the italic on the run of
// the tail and keeps the share tailSoft of its contrast.
func (f greekFrame) tailPen(from int) soft {
	return soft{from, penWidth(f.p.nib(), tailDir), tailSoft}
}

// tailSoft is the share of the contrast of the pen which the tails keep.
const tailSoft = 0.4

// softNodes returns the nodes of the italic with the thickness of the soft
// pen sp from the node sp.from on.
func (f greekFrame) softNodes(nodes []stroke.Node, sp soft) []stroke.Node {
	nib := f.p.nib()
	nodes = slices.Clone(nodes)
	if sp.from >= 0 {
		m, a := sp.m, sp.a
		s := centreLengths(nodes)
		// the change of the curvature along the centre line
		dk := func(i int) float64 {
			a, b := max(i-1, 0), min(i+1, len(nodes)-1)
			return (nodes[b].K - nodes[a].K) / (s[b] - s[a])
		}
		for i := sp.from; i < len(nodes); i++ {
			nd := &nodes[i]
			const h = 0.01
			w0 := penWidth(nib, nd.Dir)
			wp, wm := penWidth(nib, nd.Dir+h), penWidth(nib, nd.Dir-h)
			r := h * math.Pi / 180
			d1, d2 := (wp-wm)/(2*r), (wp-2*w0+wm)/(r*r)
			nd.W = m + a*(w0-m)
			nd.DW = a * d1 * nd.K
			nd.DDW = a * (d2*nd.K*nd.K + d1*dk(i))
			if nd.K == 0 {
				// a straight piece keeps straight edges
				nd.DDW = 0
			}
		}
	}
	return nodes
}

// penWidth returns the thickness which the pen gives to a stroke of the
// italic in the direction dir (degrees).
func penWidth(b *stroke.Nib, dir float64) float64 {
	s, c := math.Sincos((dir - b.Angle) * math.Pi / 180)
	return 2 * math.Hypot(s*b.Major/2, c*b.Minor/2)
}

// widthKeys sets the thickness of the nodes and its rate of change: at the
// nodes whose indices are keys the thickness is given, and between two such
// nodes it changes from the one to the other along the centre line in a
// smooth step, with no change at either.  The nodes before the first key and
// after the last keep theirs.
func widthKeys(nodes []stroke.Node, keys map[int]float64) {
	s := centreLengths(nodes)
	prev := -1
	for i := range nodes {
		w1, ok := keys[i]
		if !ok {
			continue
		}
		if prev >= 0 {
			w0 := keys[prev]
			l := s[i] - s[prev]
			for j := prev + 1; j < i; j++ {
				u := (s[j] - s[prev]) / l
				d := w1 - w0
				nodes[j].W = w0 + d*u*u*u*(10-15*u+6*u*u)
				nodes[j].DW = d * 30 * u * u * (1 - u) * (1 - u) / l
				nodes[j].DDW = d * 60 * u * (1 - u) * (1 - 2*u) / (l * l)
			}
		}
		nodes[i].W, nodes[i].DW, nodes[i].DDW = w1, 0, 0
		prev = i
	}
}

// depth returns the depth of the descender of η, which the tails reach.
func (f greekFrame) depth() float64 { return f.p.TailDepth + f.p.Gk.EtaFoot + 6 }

// The tail of ζ, ξ and ς, in the italic: from the end of the round, which
// has turned into the direction tailDir of the run, a straight run, and the
// hook, which turns down tightly, runs flatter round the bottom at the depth
// of η and turns up to the left into a cut.  The length of the run brings
// the bottom of the hook to that depth.
const tailDir = -45.0

// tailHook holds the knots of the hook.
var tailHook = []cknot{{120, -0.0100}, {260, -0.0100}}

// tail returns the nodes of the tail after nd, the end of the round, which
// travels in the direction of the run with no curvature.
func (f greekFrame) tail(nd stroke.Node) []stroke.Node {
	hook, _ := spiral(nd.P, nd.Dir, 0, tailHook, f.penTurns()...)
	// the lowest point of the centre line of the hook
	low := math.Inf(1)
	for _, q := range sampleCentre(hook) {
		low = min(low, q.Y)
	}
	sp := f.tailPen(0)
	want := -f.depth() + (sp.m+sp.a*(penWidth(f.p.nib(), 180)-sp.m))/2
	s := math.Sin(nd.Dir * math.Pi / 180)
	run := (want - low) / s
	dx, dy := run*math.Cos(nd.Dir*math.Pi/180), run*s
	start := nd
	start.K, start.DW = 0, 0
	end := start
	end.P = pt(nd.P.X+dx, nd.P.Y+dy)
	out := []stroke.Node{end}
	for _, h := range hook[1:] {
		h.P = pt(h.P.X+dx, h.P.Y+dy)
		out = append(out, h)
	}
	return out
}

// sampleCentre returns points along the centre line through the nodes.
func sampleCentre(nodes []stroke.Node) []Point {
	var out []Point
	for i := 1; i < len(nodes); i++ {
		c := stroke.CentreLine(nodes[i-1], nodes[i])
		for j := 0; j <= 50; j++ {
			out = append(out, c.At(float64(j)/50))
		}
	}
	return out
}

// hookNodes returns the nodes of the hook below the baseline in which ς, ζ
// and ξ end, after the left side of their round about cx: the round turns
// into a straight run down to the right across the baseline, where the
// stroke turns the other way, and the hook turns down at p.Gk.HookSide right
// of cx and curls back to the left at the depth of the tails, where it ends
// in a cut.
func (p Params) hookNodes(cx float64) []stroke.Node {
	wh := p.nibWidth(0)
	a := pt(cx+p.Gk.HookRunX, p.Gk.HookRunY)
	b := pt(a.X+p.Gk.HookRun*cosd(p.Gk.HookRunDir), a.Y+p.Gk.HookRun*sind(p.Gk.HookRunDir))
	return []stroke.Node{
		{P: a, Dir: p.Gk.HookRunDir, K: 0, W: auto, DW: 0},
		{P: b, Dir: p.Gk.HookRunDir, K: 0, W: auto, DW: 0},
		{P: pt(cx+p.Gk.HookSide, p.Gk.HookSideY), Dir: -90, K: auto, W: auto, DW: 0},
		{P: pt(cx+p.Gk.HookLow, -p.TailDepth+wh/2), Dir: 180, K: auto, W: auto, DW: 0},
		{P: pt(cx+p.Gk.HookEnd, -p.TailDepth+p.Gk.HookEndUp), Dir: 180 - p.Gk.HookEndDir, K: auto, W: p.ExitEndW, DW: 0},
	}
}

// zeta draws ζ: one stroke of the pen which starts in a round end at the
// top, runs down into a long, low loop which it crosses at its left end,
// turns back at the right end of the loop, leaves it at the crossing down to
// the left in the back and runs round the bottom into the hook.  The centre
// line turns to the left from the start to the hook.
func zeta(p Params) letter { return p.zetaXi(false) }

// xi draws ξ: the start and the loop of ζ, then a bow down to the left and
// back to the right into a second loop at the waist, made as the first, and
// from it the back of ζ round the bottom into the hook.
func xi(p Params) letter { return p.zetaXi(true) }

// zetaXi draws ζ, or ξ if xi is set.
func (p Params) zetaXi(xi bool) letter {
	g := p.Gk
	l := p.SideRoundLeft
	cx := l + g.ZetaWidth/2
	k := p.slant()
	// node returns a node whose abscissa and direction are given after the
	// shear.
	node := func(x, y, dir, w float64, hairpin bool) stroke.Node {
		d := math.Atan2(sind(dir), cosd(dir)-k*sind(dir)) * 180 / math.Pi
		return stroke.Node{P: pt(x-k*y, y), Dir: d, K: auto, W: w, DW: auto, Hairpin: hairpin}
	}
	wh, wv := p.nibWidth(0), p.nibWidth(90)
	d := wh + g.ZetaEye // the distance of the strands of a loop
	loop := func(xc, yc, length, in, out float64) []stroke.Node {
		return p.loopNodes(pt(xc, yc), 0, length, g.ZetaEye, g.ZetaTurnIn, wh, g.ZetaLoopW, g.ZetaLoopTaper,
			g.ZetaTurnDir, g.ZetaCrossIn, g.ZetaCrossOut, in, out)
	}
	sx := l + wv/2 + oSide[0]
	xc := sx + k*g.ZetaSide*p.XHeight + g.ZetaCross
	side := g.ZetaSide
	if xi {
		xc += g.XiHead
		side = g.XiSide
	}
	start := node(xc+g.ZetaStart, p.Ascender-p.ExitEndW/2+g.ZetaStartRise, g.ZetaStartDir, wh*g.ZetaStartW, false)
	start.DW = 0
	nodes := append([]stroke.Node{start}, loop(xc, g.ZetaLoopY+d/2, g.ZetaLoop, g.ZetaCrossShift, 0)...)
	if xi {
		nodes = append(nodes, stroke.Node{P: pt(sx+g.XiBowX, g.XiBowY), Dir: g.XiBowDir, K: auto, W: wv * g.XiBowW, DW: auto})
		nodes = append(nodes, loop(xc+g.XiCross, g.XiWaist, g.XiLoop, g.XiCrossShift, g.XiCrossShift)...)
	}
	nodes = append(nodes, stroke.Node{P: pt(sx+g.ZetaSideX, side*p.XHeight), Dir: g.ZetaSideDir, K: auto, W: wv * g.ZetaSideW, DW: auto})
	hook := p.hookNodes(cx)
	hook[0].W, hook[1].W = wv*g.ZetaRunW, wv*g.ZetaRunW
	hook[1].DW, hook[2].DW = auto, auto
	s := stroke.Stroke{
		Nib:   p.nib(),
		Nodes: append(nodes, hook...),
		Start: stroke.End{Kind: stroke.Round},
		End:   stroke.End{Kind: stroke.Cut},
	}
	return letter{strokes: []stroke.Stroke{s}, advance: l + g.ZetaWidth + p.SideRoundRight + g.ZetaOver}
}

// finalsigmaC draws ς: the round, which starts at the upper right in a cut
// as ε does, runs over the top and down the left side and on into the tail.
func finalsigmaC(f greekFrame) []stroke.Stroke {
	nodes, _ := spiral(sigmaStart, sigmaDir, sigmaK, append(sigmaKnots, easeTo(sigmaDir, sigmaK, sigmaKnots, tailDir+360)), f.penTurns()...)
	run := len(nodes) - 1
	nodes = append(nodes, f.tail(nodes[run])...)
	return []stroke.Stroke{f.finStroke(nodes, nil, f.tailPen(0), gcut, gcut)}
}

// The start of ς, its direction and curvature, and the knots of its round.
const (
	sigmaDir = 110.0
	sigmaK   = 0.005
)

var (
	sigmaStart = pt(330, 350)
	sigmaKnots = []cknot{{60, 0.009}, {140, 0.0085}, {180, 0.004}, {120, 0.006}}
)

// epsilonLunateC draws ϵ: the round, which starts in a cut at the upper right
// as ς does, runs over the top, down the gently bent left side and round the
// bottom, and ends in a cut at the lower right; and the bar, a stroke of the
// pen across from inside the left side, short of the ends.
func epsilonLunateC(f greekFrame) []stroke.Stroke {
	nodes, _ := spiral(lunateStart, sigmaDir, sigmaK, lunateKnots, f.penTurns()...)
	round := f.finStroke(nodes, nil, f.tailPen(0), gcut, gcut)
	// the bar starts on the centre line of the left side
	by := lunateBarY
	var lx float64
	for _, p := range sampleCentre(nodes) {
		if p.Y <= by {
			lx = p.X
			break
		}
	}
	bar := []stroke.Node{ge(lx, by, 0, 0), ge(lx+lunateBar, by, 0, 0)}
	return []stroke.Stroke{round, f.finStroke(bar, nil, soft{0, 0, 1}, ghidden, gcut)}
}

// The construction of ϵ: the start of its round, which has the direction
// and curvature of the start of ς, the knots of its round, and the height
// and length of its bar.
var (
	lunateStart = pt(330, 350)
	lunateKnots = []cknot{{60, 0.009}, {140, 0.0085}, {143, 0.0025}, {143, 0.0025}, {150, 0.009}, {110, 0.009}, {60, 0.007}}
)

const (
	lunateBarY = 225.0
	lunateBar  = 200.0
)

// betaC draws β in one movement, in the upright Greek frame: from the foot
// of the descender up the stem, which bends over into the upper bowl, round
// the upper bowl and back to the left into the waist, where the stroke
// turns back short of the stem, and out to the right round the lower bowl,
// which is wider, and back into the stem near the baseline.
func betaC(f greekFrame) []stroke.Stroke {
	// the waist: the stroke comes in falling to the left, runs straight,
	// turns back round a circle of the radius r of the italic, after the
	// shear, which it enters and leaves on easements, and leaves straight,
	// falling to the right; the turn reaches to the left as far as the
	// point betaWaistX, betaWaist of the upright Greek frame
	r := betaPinch
	arcLen := (180-2*betaV)*math.Pi/180*r - betaEase
	knots := []cknot{{betaEase, 1 / r}, {arcLen, 1 / r}, {betaEase, 0}}
	waist, _ := spiral(pt(0, 0), 180+betaV, 0, knots, f.penTurns()...)
	i := slices.IndexFunc(waist, func(nd stroke.Node) bool { return math.Abs(nd.Dir-270) < 1e-6 })
	if i < 0 {
		panic("italic: β: the waist has no node which runs straight down")
	}
	ux := betaWaistX + f.p.Stem/2
	dx := f.sx*ux + f.k*betaWaist - waist[i].P.X
	dy := betaWaist - waist[i].P.Y
	for j := range waist {
		waist[j].P = pt(waist[j].P.X+dx, waist[j].P.Y+dy)
	}
	waist = f.softNodes(waist, soft{0, f.thin(betaWaistW), betaWaistSoft})
	for j := range waist {
		waist[j] = f.fin(waist[j])
	}
	// the upper bowl, from the top down to the start of the waist, and the
	// lower bowl, from the end of the waist down to the baseline
	yt := betaTop - f.wh/2
	ua, uy := betaUpperA+f.p.Curve/2, waist[0].P.Y
	ucx, ucy, ub := ua, (yt+uy)/2, (yt-uy)/2
	yb := -f.o + f.wh/2
	la, ly := betaLowerA+f.p.Curve/2, waist[len(waist)-1].P.Y
	lcx, lcy, lb := ua+betaLowerOut+ua-la, (ly+yb)/2, (ly-yb)/2
	// the foot, cut across, as deep as the descenders, and the stem, which
	// rises from the foot and leans over to the right into the top of the
	// upper bowl
	footW := f.thin(betaFootW)
	fd := betaFootDir
	fy := -f.depth() + footW/2*math.Abs(math.Cos(f.finalDir(fd)*math.Pi/180))
	foot := ge(betaFootX, fy, fd, footW)
	stem := gn(betaStemX, betaStemY, betaStemDir, auto)
	// the lower bowl ends on the line from the foot to the node of the stem
	ey := betaEndY
	ex := betaFootX + (ey-fy)*(betaStemX-betaFootX)/(betaStemY-fy)
	end := gn(ex, ey, betaEndDir, f.thin(betaEndW))
	// the thickness does not change at the top, at the bottom and on the
	// right of the lower bowl, so that the edges are level or upright where
	// the centre line is
	top := stroke.EllipseNode(ucx, ucy, ua, ub, 0, false)
	bottom := stroke.EllipseNode(lcx, lcy, la, lb, 180, false)
	right := stroke.EllipseNode(lcx, lcy, la, lb, -90, false)
	top.DW, bottom.DW, right.DW = 0, 0, 0
	var nodes []stroke.Node
	for _, nd := range []stroke.Node{foot, stem, top,
		stroke.EllipseNode(ucx, ucy, ua, ub, -90, false)} {
		nodes = append(nodes, f.node(nd))
	}
	nodes = append(nodes, waist...)
	for _, nd := range []stroke.Node{right, bottom, end} {
		nodes = append(nodes, f.node(nd))
	}
	return []stroke.Stroke{{Nib: f.p.nib(), Nodes: nodes, Start: f.end(gcut), End: f.end(ghidden)}}
}

// finalDir returns the direction which the narrowing and the shear give to
// the direction dir of the upright Greek frame.
func (f greekFrame) finalDir(dir float64) float64 {
	s, c := math.Sincos(dir * math.Pi / 180)
	return math.Atan2(s, f.sx*c+f.k*s) * 180 / math.Pi
}

// The construction of β, in the upright Greek frame: the top of the ink,
// the half width of the upper bowl, the height of the waist and half the
// distance of the strands which meet there, how far the turn of the waist
// lies right of the stem and how far it reaches, the half width of the
// lower bowl and how far it reaches beyond the upper one, the foot, its
// thickness in thins and its direction, a node of the stem and its
// direction, the height, direction and thickness in thins of the end of
// the lower bowl, and the thickness of the turn of
// the waist, in thins.
const (
	betaTop       = 705.0
	betaUpperA    = 94.0
	betaWaist     = 405.0
	betaPinch     = 55.0
	betaWaistX    = 73.0
	betaV         = 20.0
	betaEase      = 45.0
	betaLowerA    = 149.0
	betaLowerOut  = 100.0
	betaFootX     = 60.0
	betaStemX     = 0.0
	betaStemY     = 420.0
	betaStemDir   = 88.0
	betaFootW     = 2.192
	betaFootDir   = 98.5
	betaEndY      = 70.0
	betaEndDir    = 145.0
	betaEndW      = 1.2
	betaWaistW    = 1.1
	betaWaistSoft = 0.25
)

// rhoVarC draws ϱ in one stroke: it starts hidden in the lower left of the
// bowl of ρ, runs round the bottom, up the right side, over the top and
// down the left side, and on below the baseline, straightening and then
// turning to the right into a hook whose underside lies as deep as the foot
// of η; it ends in a cut.
func rhoVarC(f greekFrame) []stroke.Stroke {
	g := f.p.Gk
	yt := f.x + f.o - f.wh/2
	yb := -f.o + f.wh/2
	lx := f.wv / 2
	a, b := g.RhoBowl, (yt-yb)/2
	bx, by := lx+a, (yt+yb)/2
	// the stroke starts where that of ρ ends
	start := stroke.EllipseAt(bx, by, a, b, g.RhoEndAngle, true)
	start.W = f.thin(g.RhoEndW)
	bowl := []stroke.Node{
		start,
		stroke.EllipseNode(bx, by, a, b, 0, true),
		stroke.EllipseNode(bx, by, a, b, 90, true),
		stroke.EllipseNode(bx, by, a, b, 180, true),
		stroke.EllipseNode(bx, by, a, b, 270, true),
	}
	var out []stroke.Node
	for i, nd := range bowl {
		if i > 0 {
			// the edges are level, or upright, where the centre line is
			nd.DW = 0
		}
		out = append(out, f.node(nd))
	}
	// the left side as drawn, after the shear
	left := out[len(out)-1]
	s, c := math.Sincos(left.Dir * math.Pi / 180)
	ux, uy := c+f.k*s, s
	l := math.Hypot(ux, uy)
	ease, _ := spiral(pt(left.P.X+f.k*left.P.Y, left.P.Y), math.Atan2(uy, ux)*180/math.Pi, left.K/(l*l*l), []cknot{{rhoVarEase, 0}}, f.penTurns()...)
	e := ease[len(ease)-1]
	hook, _ := spiral(e.P, e.Dir, 0, rhoVarHook, f.penTurns()...)
	low := math.Inf(1)
	for _, q := range sampleCentre(hook) {
		low = min(low, q.Y)
	}
	run := (-f.depth() + penWidth(f.p.nib(), 0)/2 - low) / math.Sin(e.Dir*math.Pi/180)
	dx, dy := run*math.Cos(e.Dir*math.Pi/180), run*math.Sin(e.Dir*math.Pi/180)
	for _, nd := range ease[1:] {
		out = append(out, f.fin(nd))
	}
	for _, nd := range hook {
		nd.P = pt(nd.P.X+dx, nd.P.Y+dy)
		if r := math.Mod(nd.Dir+360, 90); r < 1e-6 || r > 90-1e-6 {
			nd.DW = 0
		}
		out = append(out, f.fin(nd))
	}
	return []stroke.Stroke{{Nib: f.p.nib(), Nodes: out, Start: f.end(ghidden), End: f.end(gcut)}}
}

// The construction of ϱ: the length over which its left side straightens
// below the bowl, and the knots of its hook, after the shear.
const rhoVarEase = 200.0

var rhoVarHook = []cknot{{80, 0.008}, {150, 0.0095}, {70, 0.005}}

// deltaC draws δ in two strokes: the bowl of ο, and the neck, which starts
// hidden on the centre line of the bowl at its upper left, rises with the
// slant and turns over to the right at the height of β into the hook, which
// comes down to a cut.  The neck is drawn with the soft pen of the heads of
// ζ and ξ.
func deltaC(f greekFrame) []stroke.Stroke {
	p := f.p
	bowl := p.roundBowl(0, p.OBowlWidth, -p.Overshoot, p.XHeight+p.Overshoot, oTurn)
	rn := bowl.Nodes
	// the bowl is close to an ellipse between the centre lines of its sides
	ex, ea := (rn[0].P.X+rn[2].P.X)/2, (rn[0].P.X-rn[2].P.X)/2
	ey, eb := rn[2].P.Y, rn[2].P.Y-rn[3].P.Y
	s, c := math.Sincos(deltaJoin * math.Pi / 180)
	q := pt(ex+ea*c, ey+eb*s)
	neck, at := spiral(pt(q.X+f.k*q.Y, q.Y), deltaNeckDir, 0, deltaNeck, f.penTurns()...)
	// the neck starts thin and has the thickness of the pen where it
	// begins to turn
	keys := map[int]float64{0: f.thin(deltaStartW), at[0]: math.NaN()}
	return []stroke.Stroke{bowl, f.finStroke(neck, keys, f.tailPen(0), ghidden, gcut)}
}

// The construction of δ: the angle of the parameter of the bowl at which
// the neck starts, and its direction, after the shear, and thickness in
// thins there; the knots of the neck and the hook.
const (
	deltaJoin    = 120.0
	deltaNeckDir = 78.0
	deltaStartW  = 1.2
)

var deltaNeck = []cknot{{139, 0}, {60, -0.006}, {120, -0.012}, {80, -0.008}, {90, -0.003}}
