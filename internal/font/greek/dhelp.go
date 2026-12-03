// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import (
	"math"

	"seehuhn.de/go/bedern/internal/stroke"
)

// dgCentre returns the centre of the ellipse with the half axes a and b whose
// node travelling in the direction dir lies at (px, py).
func dgCentre(a, b, dir float64, ccw bool, px, py float64) (float64, float64) {
	o := stroke.EllipseNode(0, 0, a, b, dir, ccw).P
	return px - o.X, py - o.Y
}

// dgLineX returns the abscissa at height y of the line through (x0, y0)
// travelling in the direction dir.
func dgLineX(x0, y0, dir, y float64) float64 {
	return x0 + (y-y0)/math.Tan(dir*math.Pi/180)
}

// dgHook returns the nodes of the entry hook of a letter: the arc of the
// upright ellipse with the half axes a and b, travelled clockwise from the
// node at which the stroke travels in the direction start to the node at
// which it travels in the direction end.  The top of the ellipse is at
// height top, its left at x = left.
func dgHook(left, top, a, b, start, end float64) []stroke.Node {
	cy := top - b
	cx := left + a
	return []stroke.Node{
		stroke.EllipseNode(cx, cy, a, b, start, false),
		stroke.EllipseNode(cx, cy, a, b, end, false),
	}
}
