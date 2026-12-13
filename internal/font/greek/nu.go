// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['ν'] = nu }

// dgArc returns the nodes of an arc of an ellipse which leaves the point
// (vx, vy) travelling in the direction d0 and ends travelling in the direction
// d1 at the point (vx+dx, vy+dy) (the ellipse is chosen to fit the offset as
// well as it can, and then moved so that the end is exact).
func dgArc(vx, vy, dx, dy, d0, d1 float64, ccw bool) []stroke.Node {
	best, ba, bb := math.Inf(1), 0.0, 0.0
	for a := 50.0; a < 2500; a *= 1.02 {
		for b := 50.0; b < 2500; b *= 1.02 {
			o0 := stroke.EllipseNode(0, 0, a, b, d0, ccw).P
			o1 := stroke.EllipseNode(0, 0, a, b, d1, ccw).P
			err := math.Hypot(o1.X-o0.X-dx, o1.Y-o0.Y-dy)
			if err < best {
				best, ba, bb = err, a, b
			}
		}
	}
	cx, cy := dgCentre(ba, bb, d0, ccw, vx, vy)
	e1 := stroke.EllipseNode(cx, cy, ba, bb, d1, ccw).P
	cx += vx + dx - e1.X
	cy += vy + dy - e1.Y
	return []stroke.Node{
		stroke.EllipseNode(cx, cy, ba, bb, d0, ccw),
		stroke.EllipseNode(cx, cy, ba, bb, (d0+d1)/2, ccw),
		stroke.EllipseNode(cx, cy, ba, bb, d1, ccw),
	}
}

// dgBranch is dgArc anticlockwise.
func dgBranch(vx, vy, dx, dy, d0, d1 float64) []stroke.Node {
	return dgArc(vx, vy, dx, dy, d0, d1, true)
}

// dgStem returns the nodes of a stem with its entry hook: the small
// hook at the left, then a clockwise arc from the hook to the point (ex, ey),
// where the stem travels in the direction d1.
func dgStem(c *ctx, ex, ey, bend float64) []stroke.Node {
	return dgStemTo(c, c.x+c.o-penWidth(c.pen, 0)/2, ex, ey, math.NaN(), bend)
}

// dgStemTo is dgStem with the final direction d1 given (unless NaN).
func dgStemTo(c *ctx, top, ex, ey, d1, bend float64) []stroke.Node {
	pen := c.pen
	// The hook is the arc of the upright ellipse below its top through
	// which the stroke turns by dgTurn degrees; it starts at the left of
	// the ink and ends where the stem leaves it, travelling bend degrees
	// clockwise of the direction of the chord to the end of the stem.
	ink := 19 + penWidth(pen, 90)/2
	left, th := ink, -60.0
	hookOf := func() []stroke.Node {
		return dgHook(left, top, 110, 100, th+dgTurn, th)
	}
	// The hook and the direction depend on each other: the steps are
	// damped, so that the search settles where the stem is short.
	for range 200 {
		hk := hookOf()
		d0 := hk[0].Dir * math.Pi / 180
		left += (ink - (hk[0].P.X - penWidth(pen, hk[0].Dir)/2*math.Abs(math.Sin(d0)))) / 2
		h := hk[len(hk)-1].P
		ch := math.Atan2(ey-h.Y, ex-h.X) * 180 / math.Pi
		if math.IsNaN(d1) {
			th += (ch + bend - th) / 2
		} else {
			th += (2*ch - d1 - th) / 4
		}
	}
	hook := hookOf()
	last := hook[len(hook)-1]
	h := last.P
	// a circular arc from the hook to the end; where the end direction is
	// given, the arc leaves the hook with the curvature of the hook
	k0 := last.K
	if math.IsNaN(d1) {
		d1 = th - 2*bend
		k0 = 0.5 * last.K
	}
	kap := -(th - d1) * math.Pi / 180 / math.Hypot(ex-h.X, ey-h.Y)
	a0 := n(h.X, h.Y, th, auto)
	a0.K = k0
	a1 := n(ex, ey, d1, auto)
	a1.K = kap
	arc := []stroke.Node{a0, a1}
	return append(hook[:len(hook)-1:len(hook)-1], arc...)
}

// dgTurn is the angle in degrees through which the entry hook turns.
const dgTurn = 90.0

// ν: a stem from the entry hook at the top left to the baseline, where it is
// cut flat, and a curved branch from its foot to the top right, which ends
// cut level at the height of the hook.
func nu(c *ctx) letter {
	stem := dgStem(c, 222, 0, 8)
	// the branch leaves the foot so low that the corner of its start lies
	// just above the baseline, inside the stem
	vy := 6 + penWidth(c.pen, 45)/2*math.Sqrt2/2
	vx := stroke.CentreX(stem, vy)
	br := dgBranch(vx, vy, 425-vx, c.x+c.o-vy, 45, 78)
	br[len(br)-1].DW = 0
	end := br[len(br)-1].P
	return letter{adv: end.X + 25, strokes: []stroke.Stroke{
		{Nodes: stem, Start: cut, End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}},
		{Nodes: br, Start: hidden, End: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}},
	}}
}
