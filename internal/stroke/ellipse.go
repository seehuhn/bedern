// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package stroke

import "math"

// Helpers for centre lines made of ellipses.

// EllipseNode returns the node of the centre line on the ellipse about
// (cx, cy) with the half axes a and b at which the stroke travels in the
// direction dir (degrees), anticlockwise if ccw, with the curvature of the
// ellipse there and the thickness from the pen.
func EllipseNode(cx, cy, a, b, dir float64, ccw bool) Node {
	th := dir * math.Pi / 180
	var phi float64
	if ccw {
		phi = math.Atan2(-b*math.Cos(th), a*math.Sin(th))
	} else {
		phi = math.Atan2(b*math.Cos(th), -a*math.Sin(th))
	}
	s, c := math.Sin(phi), math.Cos(phi)
	k := a * b / math.Pow(a*a*s*s+b*b*c*c, 1.5)
	if !ccw {
		k = -k
	}
	return Node{P: Point{X: cx + a*c, Y: cy + b*s}, Dir: dir, K: k, W: Auto, DW: Auto}
}

// EllipseAt returns the node of the centre line on the ellipse at the angle
// phi (degrees) of its parameter, travelling anticlockwise if ccw.
func EllipseAt(cx, cy, a, b, phi float64, ccw bool) Node {
	f := phi * math.Pi / 180
	s, c := math.Sin(f), math.Cos(f)
	t := Point{X: -a * s, Y: b * c}
	if !ccw {
		t = Point{X: a * s, Y: -b * c}
	}
	k := a * b / math.Pow(a*a*s*s+b*b*c*c, 1.5)
	if !ccw {
		k = -k
	}
	return Node{P: Point{X: cx + a*c, Y: cy + b*s}, Dir: math.Atan2(t.Y, t.X) * 180 / math.Pi, K: k, W: Auto, DW: Auto}
}

// CentreX returns the abscissa of the centre line through the nodes at the
// height y, for a centre line which runs downwards.
func CentreX(nodes []Node, y float64) float64 {
	for i := 1; i < len(nodes); i++ {
		c := CentreLine(nodes[i-1], nodes[i])
		const steps = 200
		for j := 0; j < steps; j++ {
			p, q := c.At(float64(j)/steps), c.At(float64(j+1)/steps)
			if (p.Y-y)*(q.Y-y) <= 0 && p.Y != q.Y {
				return p.X + (q.X-p.X)*(y-p.Y)/(q.Y-p.Y)
			}
		}
	}
	return math.NaN()
}
