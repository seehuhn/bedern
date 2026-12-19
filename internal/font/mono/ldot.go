// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// ŀ and Ŀ of the monospace are the l and the L of the cell with the dot of
// the middle dot, round and at its height, centred between the stem and the
// stem of the l or L in the next cell, as far as the cell and the serif of
// the arm of L allow; the l of ŀ moves to the left as far as the centred dot
// needs and the cell allows, and its foot ends where the dot begins.

// LdotStemEdge is the distance right of the stem from which the dot keeps
// its white to the ink.
const LdotStemEdge = 1.0

func init() {
	drawings["ldot"] = func(b design.Params, r Rules) Glyph {
		return withDot("ldot", lFoot(b, r), true, b, r)
	}
	drawings["Ldot"] = func(b design.Params, r Rules) Glyph {
		return withDot("Ldot", Fit("L", b, r), false, b, r)
	}
}

// withDot returns the glyph base with the dot of the middle dot of the
// monospace added after its stem; narrow moves the base to the left, as far
// as the dot needs and the cell allows, and shortens the foot on the right
// of the stem to end where the dot begins.
func withDot(name string, base Glyph, narrow bool, b design.Params, r Rules) Glyph {
	out := base
	out.Name, out.Rune = name, runeOf(name)
	dot := Fit("periodcentered", b, r)
	if base.Err != nil || dot.Err != nil || len(base.Path) == 0 || len(dot.Path) == 0 {
		if out.Err == nil {
			out.Err = dot.Err
		}
		return out
	}
	dx0, dy0, dx1, dy1 := dot.Path.BBox()
	xs := base.Path.CrossingsX((dy0 + dy1) / 2)
	if len(xs) != 2 {
		out.Err = fmt.Errorf("mono: %s: the stem is not alone at the height of the dot", name)
		return out
	}
	left, right := xs[0], xs[1]
	// The stem of the base in the next cell.
	next := r.Advance + left
	path := base.Path
	rad, cy := (dx1-dx0)/2, (dy0+dy1)/2
	most := r.Advance - r.MinSide - rad
	if narrow {
		x0, _, _, _ := path.BBox()
		dx := math.Max(r.MinSide-x0, math.Min(0, most-(right+next)/2))
		path = shift(path, dx)
		right += dx
		next += dx
		p := base.Params
		top := p.SerifThick + p.BracketReach + 10
		end := math.Min((right+next)/2, most) - rad
		foot := 0.0
		for y := 0.0; y <= top; y++ {
			for _, x := range path.CrossingsX(y) {
				foot = math.Max(foot, x)
			}
		}
		if foot > end {
			k := (end - right) / (foot - right)
			path = mapPath(path, func(q outline.Point) outline.Point {
				if q.Y <= top && q.X > right {
					q.X = right + (q.X-right)*k
				}
				return q
			})
		}
	}
	// The dot of Ŀ keeps at least as much white to the rest of the L, the
	// serif of its arm, as to the stem: where it would come closer, it moves
	// towards the stem until the two whites are equal.
	var ink []outline.Point
	for y := 0.0; y <= dy1+rad; y++ {
		for _, x := range path.CrossingsX(y) {
			if x > right+LdotStemEdge {
				ink = append(ink, outline.Point{X: x, Y: y})
			}
		}
	}
	centre := func(rad float64) float64 {
		cx := math.Min((right+next)/2, r.Advance-r.MinSide-rad)
		if narrow {
			return cx
		}
		excess := func(cx float64) float64 {
			clear := math.Inf(1)
			for _, q := range ink {
				clear = math.Min(clear, math.Hypot(q.X-cx, q.Y-cy)-rad)
			}
			return clear - (cx - rad - right)
		}
		if excess(cx) < 0 {
			lo, hi := right+rad, cx
			for range 40 {
				if m := (lo + hi) / 2; excess(m) < 0 {
					hi = m
				} else {
					lo = m
				}
			}
			cx = lo
		}
		return cx
	}
	cx := centre(rad)
	// The dot of Ŀ keeps the clearance floor from the L, and RoundSlack
	// beyond it: where it would come closer, it is smaller.
	if floor := design.ClearanceFloor(base.Params) + RoundSlack; !narrow && cx-rad-right < floor {
		lo, hi := 0.0, rad
		for range 40 {
			if m := (lo + hi) / 2; centre(m)-m-right >= floor {
				lo = m
			} else {
				hi = m
			}
		}
		k := lo / rad
		dc := pt{X: (dx0 + dx1) / 2, Y: cy}
		dot.Path = mapPath(dot.Path, func(q pt) pt { return pt{X: dc.X + (q.X-dc.X)*k, Y: dc.Y + (q.Y-dc.Y)*k} })
		rad = lo
		cx = centre(rad)
	}
	path = append(path, shift(dot.Path, cx-(dx0+dx1)/2)...)
	out.Path = path.Round()
	out.Ink = inkWidth(out.Path)
	return out
}
