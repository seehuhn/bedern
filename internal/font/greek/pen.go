// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/stroke"
)

// The broad pen of the Greek: its edge at penAngle degrees above the
// horizontal, near upright, so that horizontals are heavy and verticals light;
// penMajor and penMinor are its thickest and thinnest line.
const (
	penAngle = 80.0
	penMajor = 80.0
	penMinor = 50.0
)

// regularPen is the pen of the Greek of the regular, for which the widths
// and the inks given in the letters are drawn.
var regularPen = &stroke.Nib{Major: penMajor, Minor: penMinor, Angle: penAngle}

// penNib returns the pen of the Greek for the weights of p: that of the
// regular with its thinnest line, which the upright strokes take, grown with
// the stem of the roman, and its thickest, which the horizontal strokes take,
// with the thin strokes of the roman.
func penNib(p design.Params) *stroke.Nib {
	reg := design.Regular()
	minor := penMinor * p.Stem / reg.Stem
	major := penMajor * p.ThinLower / reg.ThinLower
	return &stroke.Nib{Major: math.Max(major, minor), Minor: minor, Angle: penAngle}
}

// weightedNib returns the pen of the Greek grown with the weights of p over
// those of the regular: its thickest line with the stem, its thinnest with
// the cube root of the product of the stem and the thin stroke.  For the
// regular it is penNib.
func weightedNib(p design.Params) *stroke.Nib {
	reg := design.Regular()
	major := penMajor * p.Stem / reg.Stem
	minor := penMinor * math.Cbrt(p.Stem*p.ThinLower/(reg.Stem*reg.ThinLower))
	return &stroke.Nib{Major: major, Minor: math.Min(minor, major), Angle: penAngle}
}

// penWidth returns the thickness which the pen gives to a stroke travelling
// in the direction dir (degrees).
func penWidth(b *stroke.Nib, dir float64) float64 {
	t := (dir + 90 - b.Angle) * math.Pi / 180
	return 2 * math.Hypot(math.Cos(t)*b.Major/2, math.Sin(t)*b.Minor/2)
}

// width returns the thickness which the pen of c gives to a stroke which the
// pen of the regular makes w thick: that of the direction in which the pen of
// the regular is w thick, or w grown with the thinnest or the thickest line
// of the pen where it is thinner or thicker than any line of that pen.
func (c *ctx) width(w float64) float64 {
	r, q := regularPen, c.pen
	if *r == *q {
		return w
	}
	switch {
	case w <= r.Minor:
		return w * q.Minor / r.Minor
	case w >= r.Major:
		return w * q.Major / r.Major
	}
	c2 := (w*w - r.Minor*r.Minor) / (r.Major*r.Major - r.Minor*r.Minor)
	return math.Sqrt(q.Major*q.Major*c2 + q.Minor*q.Minor*(1-c2))
}

// ink returns the width of the ink of a round letter which is w wide in the
// regular: it grows with the upright strokes on both sides.
func (c *ctx) ink(w float64) float64 {
	return w + penWidth(c.pen, 90) - penWidth(regularPen, 90)
}

// inner returns the half axis of a small turn whose half axis is r in the
// regular, grown with the thickest line of the pen, so that the inner edge of
// the turn keeps its size and the turn stays wider than the pen.
func (c *ctx) inner(r float64) float64 {
	return r + innerGrowth*(c.pen.Major-regularPen.Major)
}

// innerGrowth is the share of the growth of the thickest line of the pen
// which the half axis of a small turn takes (see inner).
const innerGrowth = 0.625

// drop returns how much further the centre line of a stroke travelling in the
// direction dir lies inside the edge which it is drawn to than in the
// regular: half the growth of its thickness.
func (c *ctx) drop(dir float64) float64 {
	return (penWidth(c.pen, dir) - penWidth(regularPen, dir)) / 2
}
