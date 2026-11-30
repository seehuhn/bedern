// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package upper

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
	"seehuhn.de/go/bedern/internal/stroke"
)

// Amp holds the shape of the ampersand of the italic.  The form is that of
// the upright ampersand, written in one stroke without a serif, which ends
// round at both ends: from the end of the arm down across the diagonal, round
// the bowl, up across the diagonal into the loop, over its top, and down the
// diagonal into the tail, which lifts at its end.
//
// All positions are upright, before the shear.  Abscissae are fractions of
// the ink width Ink from Left, and heights fractions of the height from the
// bottom of the bowl to Top, unless they are given in units.  Directions are
// those of the stroke in degrees, and thicknesses are fractions of the thick
// of the rounds, or of their thin where noted.
type Amp struct {
	Left    float64 // the left end of the ink (units)
	Ink     float64 // the ink width (units)
	Top     float64 // the top of the loop (units)
	Advance float64

	ArmX, ArmY float64 // the end of the arm, ArmY in units
	ArmDir     float64
	ArmK       float64 // the curvature of the arm at its end
	ArmW       float64

	LowX, LowY float64 // the place where the arm crosses the diagonal
	LowDir     float64
	LowW       float64

	BottomX float64 // the bottom of the bowl
	BowlY   float64 // the height of the left extreme of the bowl
	BowlW   float64

	UpX, UpY float64 // the place where the stroke crosses the diagonal on its way into the loop
	UpDir    float64
	UpW      float64 // of the thin

	LoopRight, LoopRightY float64 // the right extreme of the loop
	LoopRightW            float64 // of the thin
	TopX                  float64 // the top of the loop
	LoopLeft, LoopLeftY   float64 // the left extreme of the loop
	LoopLeftW             float64

	DiagX, DiagY float64 // the middle of the diagonal
	DiagDir      float64
	DiagW        float64

	EndY   float64 // the height of the end of the tail, at the right end of the ink (units)
	EndDir float64
	EndK   float64 // the curvature of the tail at its end
	EndW   float64
}

// defaultAmp returns the shape of the ampersand.
func defaultAmp() Amp {
	return Amp{
		Left: 62, Ink: 640, Top: 697, Advance: 750,
		ArmX: 0.92, ArmY: 425, ArmDir: 256, ArmK: -0.002, ArmW: 0.7,
		LowX: 0.63, LowY: 0.19, LowDir: 232, LowW: 0.42,
		BottomX: 0.36, BowlY: 0.27, BowlW: 0.95,
		UpX: 0.37, UpY: 0.53, UpDir: 38, UpW: 1.1,
		LoopRight: 0.56, LoopRightY: 0.80, LoopRightW: 1.2, TopX: 0.37,
		LoopLeft: 0.17, LoopLeftY: 0.78, LoopLeftW: 0.8,
		DiagX: 0.45, DiagY: 0.36, DiagDir: 304, DiagW: 1,
		EndY: 64, EndDir: 40, EndK: 0.004, EndW: 0.58,
	}
}

// BoldAmp returns the shape of the ampersand at the weights of the bold: the
// loop is wider, and its left side, the diagonal, the bowl and the ends of
// the stroke are lighter against the thick of the rounds.
func BoldAmp() Amp {
	a := defaultAmp()
	a.Ink, a.Advance = 670, 790
	a.LoopLeft, a.LoopRight, a.LoopLeftW = 0.12, 0.60, 0.72
	a.DiagDir, a.DiagW = 308, 0.92
	a.BowlW, a.LowW = 0.88, 0.36
	a.ArmW, a.EndW = 0.5, 0.44
	return a
}

// ampersand draws the ampersand at the weights of the capitals and shears it
// on the lattice; the path is that of the italic.
func ampersand(p Params, rp design.Params) (outline.Path, float64, error) {
	a := p.Amp
	thick := 0.92 * rp.Caps.Round * p.Width // the thick of the rounds at right angles, a little lighter
	thin := rp.Caps.RoundThin
	bottom := -rp.OvershootUpper
	h := a.Top - bottom
	x := func(u float64) float64 { return a.Left + u*a.Ink }
	y := func(u float64) float64 { return bottom + u*h }
	auto := math.NaN()
	node := func(px, py, dir, w float64) stroke.Node {
		return stroke.Node{P: pt(px, py), Dir: dir, K: auto, W: w, DW: auto}
	}
	extreme := func(px, py, dir, w float64) stroke.Node {
		return stroke.Node{P: pt(px, py), Dir: dir, K: auto, W: w, DW: 0}
	}
	round := stroke.End{Kind: stroke.Round}
	s := stroke.Stroke{
		Nodes: []stroke.Node{
			{P: pt(x(a.ArmX), a.ArmY), Dir: a.ArmDir, K: a.ArmK, W: a.ArmW * thick, DW: 0},
			node(x(a.LowX), y(a.LowY), a.LowDir, a.LowW*thick),
			extreme(x(a.BottomX), bottom+thin/2, 180, thin),
			extreme(a.Left+a.BowlW*thick/2, y(a.BowlY), 90, a.BowlW*thick),
			node(x(a.UpX), y(a.UpY), a.UpDir, a.UpW*thin),
			extreme(x(a.LoopRight)-a.LoopRightW*thin/2, y(a.LoopRightY), 90, a.LoopRightW*thin),
			extreme(x(a.TopX), a.Top-thin/2, 180, thin),
			node(x(a.LoopLeft)+a.LoopLeftW*thick/2, y(a.LoopLeftY), 270, a.LoopLeftW*thick),
			node(x(a.DiagX), y(a.DiagY), a.DiagDir, a.DiagW*thick),
			{P: pt(x(1)-a.EndW*thick/2, a.EndY), Dir: a.EndDir, K: a.EndK, W: a.EndW * thick, DW: 0},
		},
		Start: round, End: round,
	}
	sl := stroke.Letter{Strokes: []stroke.Stroke{movedStroke(s, -p.shift()).ShearedRatio(p.SlantNum, p.SlantDen)}}
	res, err := sl.Build()
	if err != nil {
		return nil, 0, fmt.Errorf("ampersand: %w", err)
	}
	return atExtremes(explicit(res.Path()), p.slant(), p.SlantDen, nil), a.Advance, nil
}

// movedStroke returns the stroke moved by dx.
func movedStroke(s stroke.Stroke, dx float64) stroke.Stroke {
	out := s
	out.Nodes = append([]stroke.Node(nil), s.Nodes...)
	for i := range out.Nodes {
		out.Nodes[i].P.X += dx
	}
	mv := func(e stroke.End) stroke.End {
		e.Q.X += dx
		e.Ball.Centre.X += dx
		e.Ball.InkX += dx
		return e
	}
	out.Start, out.End = mv(s.Start), mv(s.End)
	return out
}

func init() {
	sources["ampersand"] = source{r: '&', italic: ampersand}
}
