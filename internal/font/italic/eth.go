// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// ð, ə and µ: the letters of the roman's special list which the italic takes
// from the letters it has.  ð is the bowl of o whose right side runs on up
// into an arm which leans over to the left, as the roman's, with a bar across
// the arm; ə is e turned through half a turn; µ is the μ of the Greek
// lowercase.

// The shape of ð.
const (
	// ethTopX is the end of the arm, in widths of the bowl from its left
	// extreme, ethTopDir the direction in which the stroke leaves it,
	// upright, in degrees, down to the right, and ethTopW its thickness
	// there, in thins: the arm ends thin, still rising.
	ethTopX, ethTopDir, ethTopW = 0.30, -32.0, 1.2
	// ethMidIn is the centre line of the arm at the top of the bowl, in
	// widths of the bowl left of the centre line of the right side of the
	// bowl, and ethMidDir the direction of the stroke there, upright, in
	// degrees: the arm leans over to the left soon enough that, slanted, it
	// stands no further right at the x-height than the bowl at its right
	// extreme.
	ethMidIn, ethMidDir = 0.15, 300.0
	// ethBarY is the height at which the middle line of the bar crosses the
	// centre line of the arm, in the space between the top of the bowl and
	// the top of the arm; ethBarLeft and ethBarRight are the reach of the bar
	// left and right of the centre line of the arm, in widths of the bowl,
	// and ethBarAngle its angle above the horizontal, upright, in degrees.
	ethBarY                              = 0.63
	ethBarLeft, ethBarRight, ethBarAngle = 0.37, 0.24, 27.0
	// ethEndDepth and ethEndDir place the end of the stroke, which closes the
	// bowl inside the arm, on the centre line of the arm: its depth below
	// the top of the bowl and its direction, upright, in degrees.
	ethEndDepth, ethEndDir = 70.0, -45.0
	// ethTopOver is the height of the top of the end of the arm over the top
	// of the letters of l and d.
	ethTopOver = 3.0
)

// eth draws ð: one stroke of the pen from the end of the arm, cut across,
// down the arm, which leans over to the left, into the right side of the
// bowl, round the bottom, up the left side and over the top, where it ends
// inside the arm; and the bar, a hairline rising to the right across the
// arm, reaching further to the left than to the right.
func eth(p Params) letter {
	asc := p.XHeight + p.AscenderEntryRise
	l := p.SideRoundLeft
	w := p.OBowlWidth
	r := l + w
	cx := (l + r) / 2
	top, bottom := p.XHeight+p.Overshoot, -p.Overshoot
	cy := (top + bottom) / 2
	wv, wh := p.nibWidth(90), p.nibWidth(0)
	node := func(x, y, dir float64) stroke.Node {
		return stroke.Node{P: pt(x, y), Dir: dir, K: auto, W: auto, DW: auto}
	}
	crest := asc + ethTopOver
	// The top of the end of the arm is the corner of the cut on its outer
	// edge.
	tw := ethTopW * p.Thin
	ta := ethTopDir * math.Pi / 180
	start := stroke.Node{P: pt(l+ethTopX*w, crest-tw/2*math.Abs(math.Cos(ta))), Dir: ethTopDir, K: auto, W: tw, DW: auto}
	sideX := r - wv/2 - oSide[1]
	side := node(sideX, cy, 270)
	mid := node(sideX-ethMidIn*w, top, ethMidDir)
	// armX is the centre line of the arm at the height y, the centre line of
	// the stroke from the end of the arm to the right extreme of the bowl.
	armX := func(y float64) float64 {
		c := stroke.CentreLine(start, mid)
		if y < mid.P.Y {
			c = stroke.CentreLine(mid, side)
		}
		if y > c.At(0).Y+1 || y < c.At(1).Y-1 {
			panic("italic: ð: the height is not on the arm")
		}
		lo, hi := 0.0, 1.0
		for range 60 {
			if m := (lo + hi) / 2; c.At(m).Y > y {
				lo = m
			} else {
				hi = m
			}
		}
		return c.At((lo + hi) / 2).X
	}
	// The bowl is that of o, walked the other way: its nodes have the
	// curvatures and the rates of thickening which o has at its nodes, with
	// the sign of the other direction.
	ro, err := o(p).strokes[0].Resolved()
	if err != nil {
		panic(err)
	}
	same := func(n stroke.Node, k stroke.Node) stroke.Node {
		n.K, n.DW = -k.K, -k.DW
		return n
	}
	arm := stroke.Stroke{
		Nib: p.nib(),
		Nodes: []stroke.Node{
			start,
			mid,
			same(side, ro[0]),
			same(node(cx-oTurn, bottom+wh/2, 180), ro[3]),
			same(node(l+wv/2+oSide[0], cy, 90), ro[2]),
			same(node(cx+oTurn, top-wh/2, 0), ro[1]),
			node(armX(top-ethEndDepth), top-ethEndDepth, ethEndDir),
		},
		Start: round,
		End:   hidden,
	}
	tan := math.Tan(ethBarAngle * math.Pi / 180)
	l0, r0 := ethBarLeft*w, ethBarRight*w
	by := top + ethBarY*(crest-top)
	bx := armX(by)
	bar := stroke.Stroke{
		Nodes: []stroke.Node{
			{P: pt(bx-l0, by-l0*tan), Dir: ethBarAngle, W: p.Hair},
			{P: pt(bx+r0, by+r0*tan), Dir: ethBarAngle, W: p.Hair},
		},
	}
	return letter{strokes: []stroke.Stroke{arm, bar}, advance: r + p.SideRoundRight}
}

// turned returns the letter turned through half a turn about (cx, cy), in the
// upright description.  The pen is the same ellipse turned, the strokes keep
// their thickness and their curvature, and the shear of the italic commutes
// with the turn up to a move, so that the turned letter is drawn with the
// pen as the letter is.
func (l letter) turned(cx, cy float64) letter {
	out := letter{advance: l.advance}
	for _, s := range l.strokes {
		t := s
		t.Nodes = make([]stroke.Node, len(s.Nodes))
		for i, nd := range s.Nodes {
			nd.P = pt(2*cx-nd.P.X, 2*cy-nd.P.Y)
			nd.Dir = math.Mod(nd.Dir+180, 360)
			t.Nodes[i] = nd
		}
		turn := func(e stroke.End) stroke.End {
			if e.Kind == stroke.Cut && e.Line {
				e.Angle = math.Mod(e.Angle+180, 360)
			}
			return e
		}
		t.Start, t.End = turn(s.Start), turn(s.End)
		out.strokes = append(out.strokes, t)
	}
	for _, d := range l.dots {
		out.dots = append(out.dots, dot{C: pt(2*cx-d.C.X, 2*cy-d.C.Y), D: d.D})
	}
	return out
}

// schwa draws ə: the e turned through half a turn about the middle of its
// advance and of its height, so that the bar and the eye stand below the
// middle and the exit ends at the upper left; its sides are those of e
// exchanged.
func schwa(p Params) letter {
	l := e(p)
	return l.turned(l.advance/2, (p.XHeight+p.Overshoot-p.Overshoot)/2)
}

// micro draws µ: the μ of the Greek lowercase.
func micro(p Params) letter { return mu(p) }
