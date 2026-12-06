// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"

	"seehuhn.de/go/bedern/internal/stroke"
)

// The double-struck capital G, with a round open on the right, by the rule of
// dscaps.go (U and J are in dsround.go, S in dss.go).  Its round is that of C
// with the bar of G.

// edgeIdx returns the left (side 0) or right (side 1) edge of the run with
// the index k of the roman, widened, through its points at the heights y0 and
// y1.
func (d dsFrame) edgeIdx(y0, y1 float64, k, side int) xline {
	pick := func(r [][2]float64) [2]float64 { return r[k] }
	return d.edgeOf(y0, y1, pick, side)
}

// dsG draws G: the round of C, whose lower arm runs on up the right side and
// ends over the bar of G, a line from the middle of the round to the arm.  The
// left side of the round is doubled by the lens, the right side below the bar
// by its mirror image from the bar down.
func dsG(d dsFrame) outline.Path {
	return dsGOf(d)
}

func dsGOf(d dsFrame) outline.Path {
	cap := d.p.CapHeight
	c, a, b := d.round()
	ex := d.x(d.romanRun(0.74*cap, lastRun)[1]) + d.roundExtra() - d.t/2
	th := math.Acos(math.Max(-1, math.Min(1, (ex-c.X)/a))) * 180 / math.Pi
	th = math.Max(th, dsCOpen)
	// The arm runs up to the middle height.  The bar lies in the arm with
	// its top half a line under the end of the arm, so that the arm stands
	// over the bar as a spur and no edge of the bar meets the end of the arm.
	yb := c.Y - math.Round(d.t/2)
	var nodes []stroke.Node
	for _, deg := range []float64{th, 90, 180, 270, 360} {
		q, dir := d.ellipsePoint(c, a, b, deg)
		nodes = append(nodes, stroke.Node{P: q, Dir: dir, K: stroke.Auto, W: d.t})
	}
	st := stroke.Stroke{Nodes: nodes, Start: stroke.End{Kind: stroke.Cut}, End: stroke.End{Kind: stroke.Cut}}
	r, err := st.Build()
	if err != nil {
		panic(err)
	}
	ln, err := d.lens(c, a, b)
	if err != nil {
		panic(err)
	}
	// The bar runs from the middle of the round into the arm; the right side
	// is doubled by an inner line from the bar down to where it joins the
	// round.
	bar := outline.Path{box(c.X, yb-d.t, c.X+a, yb)}
	in, err := d.lensLowerRight(c, a, b, yb-d.t/2)
	if err != nil {
		panic(err)
	}
	return glyphs.Union(r.Path(), ln, bar, in)
}

// lensLowerRight returns the lower half of the inner line of the doubled
// right side of a round, from the height yTop down to where it joins the
// round.
func (d dsFrame) lensLowerRight(c outline.Point, a, b, yTop float64) (outline.Path, error) {
	s, _ := d.ellipsePoint(c, a, b, dsLensJoin)
	xin := c.X - a - d.t/2 + d.d - d.t/2
	dx, dy := s.X-xin, s.Y-c.Y
	rho := (dx*dx + dy*dy) / (2 * dx)
	cc := pt(xin+rho, c.Y)
	dirAt := func(q outline.Point) float64 {
		v := pt(q.X-cc.X, q.Y-cc.Y)
		return math.Atan2(v.X, -v.Y) * 180 / math.Pi
	}
	e := pt(s.X, 2*c.Y-s.Y)
	top := pt(cc.X-math.Sqrt(rho*rho-(yTop-c.Y)*(yTop-c.Y)), yTop)
	st := stroke.Stroke{
		Nodes: []stroke.Node{
			{P: top, Dir: dirAt(top), K: 1 / rho, W: d.t},
			{P: e, Dir: dirAt(e), K: 1 / rho, W: d.t},
		},
		Start: stroke.End{Kind: stroke.Cut},
		End:   stroke.End{Kind: stroke.Cut},
	}
	r, err := st.Build()
	if err != nil {
		return nil, err
	}
	return mirroredX(r.Path(), c.X), nil
}
