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

// penNib returns the pen of the Greek.
func penNib(p design.Params) *stroke.Nib {
	return &stroke.Nib{Major: penMajor, Minor: penMinor, Angle: penAngle}
}

// penWidth returns the thickness which the pen gives to a stroke travelling
// in the direction dir (degrees).
func penWidth(b *stroke.Nib, dir float64) float64 {
	t := (dir + 90 - b.Angle) * math.Pi / 180
	return 2 * math.Hypot(math.Cos(t)*b.Major/2, math.Sin(t)*b.Minor/2)
}
