// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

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

// ArcNode returns the node on the circle about (cx, cy) of the radius r at
// which the stroke travels in the direction dir, anticlockwise if ccw.
func ArcNode(cx, cy, r, dir float64, ccw bool) Node {
	return EllipseNode(cx, cy, r, r, dir, ccw)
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

// MeetEllipse returns the angle (degrees) of the parameter between lo and hi
// at which the ellipse about (cx, cy) with the half axes a and b meets the
// centre line through the nodes, coming from inside it at lo.
func MeetEllipse(cx, cy, a, b, lo, hi float64, nodes []Node) float64 {
	f := func(phi float64) float64 {
		t := phi * math.Pi / 180
		return cx + a*math.Cos(t) - CentreX(nodes, cy+b*math.Sin(t))
	}
	flo := f(lo)
	for range 50 {
		m := (lo + hi) / 2
		if fm := f(m); (fm < 0) == (flo < 0) {
			lo, flo = m, fm
		} else {
			hi = m
		}
	}
	return (lo + hi) / 2
}
