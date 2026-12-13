// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

func init() { draw['κ'] = kappa }

// κ: a stem leaning a little to the right; an
// arm in one long diagonal from the top right down into the foot of the
// stem, flattening a little as it goes; and a leg which leaves the arm near
// its middle, runs down to the baseline and turns into the exit, as that of
// ι.
func kappa(c *ctx) letter {
	return kappaNarrow(c, 1)
}

// kappaNarrow is κ with the arm and the leg narrowed by the factor f
// towards the stem.
func kappaNarrow(c *ctx, f float64) letter {
	pen := c.pen
	k := kappaShape
	stemDir := math.Atan2(-c.x, k.stemFoot-k.stemTop) * 180 / math.Pi
	stem := stroke.Stroke{Nodes: []stroke.Node{
		e(k.stemTop, c.x, stemDir, auto), e(k.stemFoot, 0, stemDir, auto),
	}, Start: cut, End: cut}
	// narrow returns the abscissa x at the height y and the direction d,
	// narrowed towards the stem
	narrow := func(x, y, d float64) (float64, float64) {
		sx := stroke.CentreX(stem.Nodes, y)
		r := d * math.Pi / 180
		return sx + f*(x-sx), math.Atan2(math.Sin(r), f*math.Cos(r)) * 180 / math.Pi
	}
	armTop, d0 := narrow(k.armTop, c.x, -130)
	joinX, d1 := narrow(k.join.X, k.join.Y, -135)
	_, d2 := narrow(0, k.armFoot, -140)
	// The arm starts cut level at the x-height and ends tapered on the
	// centre line of the stem, so that no corner of it shows; it meets the
	// stem at an angle, in one notch.
	foot := stroke.CentreX(stem.Nodes, k.armFoot)
	arm := stroke.Stroke{Nodes: []stroke.Node{
		n(armTop, c.x, d0, auto),
		n(joinX, k.join.Y, d1, auto),
		n(foot, k.armFoot, d2, c.width(30)),
	}, Start: stroke.End{Kind: stroke.Cut, Line: true, Angle: 0}, End: hidden}

	// The leg runs straight from the join at legDir into a turn whose
	// bottom lies on the baseline, less the overshoot.
	_, legDir := narrow(0, 0, -60)
	yb := -c.o + penWidth(pen, 0)/2
	a, ey := f*100, 130.0
	b := ey - yb
	p := stroke.EllipseNode(0, ey, a, b, legDir, true).P
	r := legDir * math.Pi / 180
	t := (k.join.Y - p.Y) / -math.Sin(r)
	ex := joinX + t*math.Cos(r) - p.X
	leg := stroke.Stroke{Nodes: []stroke.Node{
		s(joinX, k.join.Y, legDir, auto),
		stroke.EllipseNode(ex, ey, a, b, legDir, true),
		stroke.EllipseNode(ex, ey, a, b, exitDir, true),
	}, Start: hidden, End: exitEnd}
	exitNode(c, &leg.Nodes[2])
	return letter{adv: advA(c, leg.Nodes[len(leg.Nodes)-1]), strokes: []stroke.Stroke{stem, arm, leg}}
}

// kappaShape holds the points of the centre lines of κ.
var kappaShape = struct {
	stemTop, stemFoot float64 // the stem's centre at the x-height and the baseline
	armTop            float64 // the arm's centre at the x-height
	join              Point   // where the leg leaves the arm
	armFoot           float64 // the height at which the arm ends in the stem
}{
	stemTop: 80, stemFoot: 74,
	armTop: 418, join: pt(238, 250), armFoot: 110,
}
