// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/stroke"
)

// The spine of s carries the curve of the upper half into that of the lower,
// so that each of its edges changes from convex to concave once.
func init() {
	why := "the spine of s turns from the upper half into the lower: each edge inflects once"
	neck := "the inner edge of s turns from the stroke into the teardrop at its end"
	swell := "the inner edge of s bends more where the stroke begins to swell into the teardrop, and less again at the neck"
	intendedFindings["s"] = []intended{
		{Kind: fair.Inflection, X: 165, Y: 191, Dir: -17.5, Reason: why},
		{Kind: fair.Inflection, X: 199, Y: 264, Dir: 162.4, Reason: why},
		{Kind: fair.Inflection, X: 52, Y: 91, Dir: 72.1, Reason: neck},
		{Kind: fair.Inflection, X: 304, Y: 358, Dir: -106.4, Reason: neck},
		{Kind: fair.Wiggle, X: 49, Y: 78, Dir: 90, Reason: neck},
		{Kind: fair.Wiggle, X: 90, Y: 27, Dir: 153.1, Reason: swell},
		{Kind: fair.Wiggle, X: 252, Y: 427, Dir: -15.5, Reason: swell},
	}
}

// s draws the s: one stroke of the pen from the end at the upper right up
// over the top, down the left side of the upper half, through the spine,
// down the right side of the lower half, round the bottom and up to the end
// at the lower left.  Both ends are teardrops SDropW wide with round ends,
// their centres SEndDrop below the top and above the bottom, the stroke
// running at SEndDir there; their edges meet the cap with the curvatures
// SDropOut and SDropInner.
// The lower half is SLower wide in the ink and the upper SUpper, both
// centred on the set width at ShearHeight.
func s(p Params) letter {
	wv, wh := p.nibWidth(90), p.nibWidth(0)
	mid := p.SWidth / 2
	ll, lr := mid-p.SLower/2, mid+p.SLower/2
	ul, ur := mid-p.SUpper/2+p.SUpperShift, mid+p.SUpper/2+p.SUpperShift
	top, bot := p.XHeight+p.Overshoot, -p.Overshoot
	r0 := p.SUpper / p.SLower
	cy := bot + (top-bot)/(1+r0)
	node := func(x, y, dir, dw float64) stroke.Node {
		return stroke.Node{P: pt(x, y), Dir: dir, K: auto, W: auto, DW: dw}
	}
	r := p.SDropW / 2
	nib := p.nib()
	if p.SPlain {
		nib = nil
		node = func(x, y, dir, dw float64) stroke.Node {
			w := p.nibWidth(dir)
			if dir == 270 {
				w *= p.SSideW
			} else {
				w = wh
			}
			return stroke.Node{P: pt(x, y), Dir: dir, K: auto, W: w, DW: dw}
		}
	}
	sw := wv
	if p.SPlain {
		sw *= p.SSideW
		wh *= p.SArcW
	}
	spineW := auto
	if p.SSpineW != 0 {
		spineW = p.nibWidth(-p.SSpineAngle) * p.SSpineW
	}
	return letter{
		strokes: []stroke.Stroke{{
			Nib: nib,
			Nodes: []stroke.Node{
				{P: pt(ur-r, top-p.SEndDrop), Dir: p.SEndDir, K: auto, W: p.SDropW, DW: 0,
					Edge: &stroke.EdgeK{Right: p.SDropOut / r, Left: -p.SDropInner / r}},
				node((ul+ur)/2+p.STopShift, top-wh/2, 180, 0),
				node(ul+sw/2, cy+p.SSideAt*(top-cy), 270, auto),
				{P: pt(mid, cy), Dir: -p.SSpineAngle, K: 0, W: spineW, DW: auto},
				node(lr-sw/2, cy-p.SSideAt*(cy-bot), 270, auto),
				node((ll+lr)/2-p.STopShift, bot+wh/2, 180, 0),
				{P: pt(ll+r, bot+p.SEndDrop), Dir: p.SEndDir, K: auto, W: p.SDropW, DW: 0,
					Edge: &stroke.EdgeK{Right: p.SDropInner / r, Left: -p.SDropOut / r}},
			},
			Start: stroke.End{Kind: stroke.Round},
			End:   stroke.End{Kind: stroke.Round},
		}},
		advance: p.SWidth,
	}
}
