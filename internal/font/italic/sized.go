// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "math"

// SizeFactors holds the factors from which the parameters of the lowercase at
// another design size are derived from those at 10 pt.  Every factor is 1 at
// 10 pt.
type SizeFactors struct {
	Stem  float64 // the stem
	Round float64 // the major axis of the pen
	Thin  float64 // the minor axis of the pen, the hairline and the ends
	Join  float64 // the thickness of the arch and of the rise of u where they leave a stem
	Ball  float64 // the balls of the terminals
	Dot   float64 // the dot of i and j
	// Counter is the factor of the white between straight strokes and
	// RoundWidth that of the white inside the rounds and the bowls.  The
	// weight which the strokes gain is added to the width of a letter in
	// full.
	Counter, RoundWidth float64
}

// Sized returns the parameters derived from p, those of the lowercase at
// 10 pt, by the factors k.  The heights are those of p, and the side spaces
// are those of p: the fit table of the font sets them.
func (p Params) Sized(k SizeFactors) Params {
	old := p
	stem := math.Round(p.Stem * k.Stem)
	p = p.WithStem(stem)
	f := stem / old.Stem
	for _, v := range []*float64{&p.Thin, &p.Hair, &p.EntryTopW, &p.EndW, &p.ExitEndW} {
		*v *= k.Thin / f
	}
	for _, v := range []*float64{&p.ArchStartW, &p.URiseW} {
		*v *= k.Join / f
	}
	p.Curve *= k.Round / f
	p = p.withTurns(stem / old.Stem)
	p.SideStemLeft, p.SideStemRight = old.SideStemLeft, old.SideStemRight

	ds := stem - old.Stem
	dc := p.Curve - old.Curve
	rw := k.RoundWidth
	// The white between the stems.
	for _, v := range []*float64{&p.NCounter, &p.MCounter, &p.RCounter, &p.YCounter, &p.WCounter, &p.KLegCounter} {
		*v = math.Round(*v * k.Counter)
	}
	p.NCounter = math.Round(old.NCounter * k.Counter)
	p.MCounter = math.Round(old.MCounter * k.Counter)
	pitch := ds + (k.Counter-1)*old.NCounter
	p.LigPitch = math.Round(p.LigPitch + pitch)
	p.LigBowlPitch = math.Round(p.LigBowlPitch + pitch)

	// The rounds: the white inside them follows RoundWidth, and they gain
	// the weight of both sides.
	round := func(w, strokes float64) float64 { return math.Round(2*dc + (rw-1)*(w-strokes)) }
	dO := round(old.OBowlWidth, 2*old.Curve)
	dC := round(old.CBowlWidth, 2*old.Curve)
	dE := round(old.EBowlWidth, 2*old.Curve)
	p.OBowlWidth += dO
	p.CBowlWidth += dC
	p.CWidth += dC
	p.EBowlWidth += dE
	p.EWidth += dE
	// The bowls of a, b, d, g, p and q gain the weight of one round side.
	dB := math.Round(dc + (rw-1)*(old.BowlReach-old.Curve))
	p.BowlReach += dB
	for _, v := range []*float64{&p.BWidth, &p.PWidth, &p.QWidth} {
		*v += dB + ds
	}

	// The letters with one stem gain its weight; the white of the arm of r,
	// the crossbar of t and the hooks of f and j follows Counter.
	for _, v := range []*float64{&p.TWidth, &p.JWidth, &p.FWidth} {
		*v += ds
	}
	p.RWidth = math.Round(p.RWidth + ds + (k.Counter-1)*old.RCounter)
	p.CrossbarRight = math.Round(p.CrossbarRight * k.Counter)
	// s and z: one stroke, whose white follows RoundWidth and Counter.
	p.SWidth = math.Round(p.SWidth + dc + (rw-1)*(old.SWidth-old.SideStemLeft-old.SideStemRight-old.Curve))
	p.ZWidth = math.Round(p.ZWidth + ds + (k.Counter-1)*(old.ZWidth-old.SideStemLeft-old.SideStemRight-old.Stem))
	// v and x: two strokes.
	p.VWidth = math.Round(p.VWidth + 2*ds + (k.Counter-1)*(old.VWidth-old.SideStemLeft-old.SideStemRight-2*old.Stem))
	dx := math.Round(ds + (k.Counter-1)*(old.XWidth-old.SideStemLeft-old.SideStemRight-2*old.Stem)/2)
	p.XWidth += 2 * dx
	p.XTopIn += dx
	p.XBotIn += dx
	p.XMeetW *= f
	p.XOverlap *= f

	// The bar of e stands lower by what the top of the round and the bar
	// gain and half as much again, so that the eye opens as the pen grows,
	// and the right extreme of the eye half as far.  A lighter pen leaves
	// them where they are.
	p.EBarW = math.Round(old.EBarW * k.Thin)
	gain := math.Max(0, p.nibWidth(0)-old.nibWidth(0)+(p.EBarW-old.EBarW)/2)
	p.EBar = math.Round(old.EBar - 1.5*gain)
	p.EEye = math.Round(old.EEye - 0.75*gain)

	// The balls and the dot.
	dBall := old.Ball * (k.Ball - 1)
	p.Ball = math.Round(old.Ball * k.Ball)
	p.BallStalk = math.Round(old.BallStalk * (k.Ball + k.Thin) / 2)
	p.RBallReach = math.Round(old.RBallReach + dBall)
	p.Dot = 2 * math.Round(old.Dot*k.Dot/2)
	return p
}

// withTurns returns the parameters with the turns of the pen grown by the
// factor g, as the pen grows: the distances which place the turns into and
// out of the stems, from the baseline, from the x-height or from the stem,
// keeping a height on the lattice where the parameters at 10 pt keep it.
func (p Params) withTurns(g float64) Params {
	xh := p.XHeight
	lat := func(v, step float64) float64 { return math.Round(v/step) * step }
	for _, v := range []*float64{&p.ExitTurn, &p.ExitVert, &p.ExitTipHeight, &p.URise, &p.YRise} {
		*v = math.Round(*v * g)
	}
	p.BowlLowJoin = lat(p.BowlLowJoin*g, 4)
	p.VTurn = lat(p.VTurn*g, float64(p.SlantDen))
	p.AeStemEnd = lat(p.AeStemEnd*g, float64(p.SlantDen))
	p.VVert = math.Round(p.VVert * g)
	p.MShoulder = math.Round(p.MShoulder * g)
	p.RBallTop = math.Round(p.RBallTop * g)
	// The bridge of a ligature of f joins the ascender deeper, the entries
	// of the other letters where they join at 10 pt.
	join := p.EntryJoin
	if p.LigJoin != 0 {
		join = p.LigJoin
	}
	p.LigJoin = math.Round(join * g)
	// The shoulders keep at least the room which the factor gives.
	for _, v := range []*float64{&p.Shoulder, &p.ShoulderTop, &p.YShoulder} {
		if *v != 0 {
			*v = xh - math.Ceil((xh-*v)*g/8-1e-9)*8
		}
	}
	p.Branch = math.Round(xh - (xh-p.Branch)*g)
	// The turns of u and y into their bottoms are measured down from the
	// x-height and have their room above the baseline.
	for _, v := range []*float64{&p.UShoulder, &p.UShoulderTop, &p.YShoulderTop} {
		if *v != 0 {
			*v = xh - math.Round((xh-*v)*g)
		}
	}
	for _, v := range []*float64{&p.EntryVert,
		&p.ExitLowShift, &p.ExitReach, &p.EntryReach, &p.EntryTopShift, &p.LigVert, &p.AeTopIn} {
		*v = math.Round(*v * g)
	}
	return p
}
