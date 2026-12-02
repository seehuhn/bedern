// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// f draws the descending f: one stroke from the ball of the hook at the top
// down the stem through the x-height and the baseline into the tail with
// its ball (tail), and the crossbar, a hairline whose top lies on the
// x-height, reaching FBarLeft and FBarRight beyond the edges of the stem.
// The hook is the tail turned through half a turn about the centre line of
// the stem at the height FHookAxis.
func f(p Params) letter { return fDotted(p, nil) }

// fDotted draws f, and with dot set the f of fi, ffi and f_j, whose ball
// stands on the dot of the letter which follows, its centre at dot
// (upright), with the hook stretched to it (dotHook).
func fDotted(p Params, dot *Point) letter {
	bar := p
	if p.FStem != 0 {
		// The thinner stem stands on the centre line of the full one.
		w := p.Stem * p.FStem
		p.FSideLeft += (p.Stem - w) / 2
		p = p.WithStem(w)
	}
	e := p.FSideLeft
	c := e + p.Stem/2
	tail, end := p.tail(e)
	// The hook: the nodes of the tail turned about (c, FHookAxis), walked
	// from the ball towards the stem.
	var hook []stroke.Node
	for k := len(tail) - 1; k >= 0; k-- {
		nd := tail[k]
		nd.P = pt(2*c-nd.P.X, 2*p.FHookAxis-nd.P.Y)
		// Turned through half a turn and walked the other way: the
		// direction is the same, the curvature too.
		hook = append(hook, nd)
	}
	s := stroke.Stroke{Nodes: append(hook, tail...), Start: end, End: end}
	y := p.XHeight - bar.Hair/2
	if d := p.FLean; d != 0 {
		// The stem stays straight between the moved hook and tail, and the
		// crossbar goes with it.
		k := len(hook)
		for j := range s.Nodes {
			if j < k {
				s.Nodes[j].P.X += d
			} else {
				s.Nodes[j].P.X -= d
			}
		}
		top, foot := &s.Nodes[k-1], &s.Nodes[k]
		dir := math.Atan2(foot.P.Y-top.P.Y, foot.P.X-top.P.X) * 180 / math.Pi
		top.Dir, foot.Dir = dir, dir
		top.W, foot.W = p.acrossAt(p.Stem, dir), p.acrossAt(p.Stem, dir)
		bar.FSideLeft += d * (y - p.FHookAxis) / (top.P.Y - p.FHookAxis)
	}
	if dot != nil {
		s = p.dotHook(s, e+p.FLean, *dot)
	}
	cross := stroke.Stroke{
		Nodes: []stroke.Node{
			{P: pt(bar.FSideLeft-p.FBarLeft, y), Dir: 0, W: bar.Hair},
			{P: pt(bar.FSideLeft+bar.Stem+p.FBarRight, y), Dir: 0, W: bar.Hair},
		},
	}
	return letter{strokes: []stroke.Stroke{s, cross}, advance: p.FWidth}
}

// dotHookGap is the least height of the underside of the crest of a hook
// into a dot (dotHook) above the top of its ball.
const dotHookGap = 8.0

// dotHook returns the stroke of f, which starts in the ball of the hook, with
// the ball moved onto the dot: about dot, and as wide as halfway between the
// ball of f and the dot.  The crest of the hook is stretched about the
// abscissa left by the factor by which dot lies further right of it than the
// ball of f, and raised where the underside of the crest would lie less than
// dotHookGap above the top of the ball.
func (p Params) dotHook(s stroke.Stroke, left float64, dot Point) stroke.Stroke {
	k, dx := p.slant(), -p.shift()
	placed, err := moved(s, dx).ShearedRatio(p.SlantNum, p.SlantDen).Placed()
	if err != nil {
		panic("italic: the hook of f: " + err.Error())
	}
	c := placed.Start.Ball.Centre
	b := c.X - dx - k*c.Y // the centre of the ball of f, upright
	s.Nodes = append([]stroke.Node(nil), s.Nodes...)
	crest := &s.Nodes[0]
	crest.P.X = left + (dot.X-left)/(b-left)*(crest.P.X-left)
	s.Start = p.ballEnd(dot, 0, 0)
	s.Start.Ball.R = (p.Dot + p.Ball) / 4
	if lift := dot.Y + s.Start.Ball.R + dotHookGap - (crest.P.Y - p.BallStalk/2); lift > 0 {
		crest.P.Y += lift
	}
	return s
}
