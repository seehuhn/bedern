// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"math"

	"seehuhn.de/go/bedern/internal/outline"
)

// maxTurn is the angle, in degrees, below which the turn of the outline at a
// node follows the turns at the masters in SmoothedOutline; a node which
// turns more at a master is a corner and is interpolated like any point.
const maxTurn = 15.0

// SmoothedOutline returns the outline at the coordinate t between the
// outlines of one glyph at the three masters, not rounded to whole units, in
// which the turn of the outline at a node follows the turns at the masters:
// ExactOutline, with the handles of each node which turns by less than
// maxTurn at both masters turned about the node to the interpolated turn,
// each by half of the difference and keeping its length.  A node which is
// smooth at both masters, with a turn of less than one degree, stays smooth.
// The points are interpolated linearly, which keeps a node smooth only where
// it lies at an extreme or its two handles have the same proportion at both
// masters; at other nodes the interpolated handles turn against each other,
// by up to six degrees in the fonts at 7 and 12 pt.  A handle which stands on
// its node, and a line, are not turned: the other side of the node follows.
func SmoothedOutline(masters [3]outline.Path, t float64) (outline.Path, error) {
	p, err := ExactOutline(masters, t)
	if err != nil {
		return nil, err
	}
	m, share := Share(t)
	for ci := range p {
		a, b := masters[1][ci], masters[m][ci]
		n := len(p[ci].Segs)
		closed := n > 0 && p[ci].Segs[n-1].P3 == p[ci].Start
		for j := 0; j < n; j++ {
			k := j + 1
			if k == n {
				if !closed {
					continue
				}
				k = 0
			}
			ta, tb := a.NodeTurn(j), b.NodeTurn(j)
			if math.Abs(ta) >= maxTurn || math.Abs(tb) >= maxTurn {
				continue
			}
			turnNode(&p[ci], j, k, ta+share*(tb-ta))
		}
	}
	return p, nil
}

// turnNode turns the handles at the node between segments j and k of the
// contour so that the outline turns by the angle turn, in degrees, there.
func turnNode(c *outline.Contour, j, k int, turn float64) {
	sj, sk := &c.Segs[j], &c.Segs[k]
	node := sj.P3
	start := c.Start
	if j > 0 {
		start = c.Segs[j-1].P3
	}
	// The directions in which the outline arrives and leaves, and the
	// handles which set them, if they can be turned.
	din := sub(node, start)
	var hin *outline.Point
	if sj.IsCurve {
		switch {
		case sj.P2 != node:
			din, hin = sub(node, sj.P2), &sj.P2
		case sj.P1 != node:
			din = sub(node, sj.P1)
		}
	}
	dout := sub(sk.P3, node)
	var hout *outline.Point
	if sk.IsCurve {
		switch {
		case sk.P1 != node:
			dout, hout = sub(sk.P1, node), &sk.P1
		case sk.P2 != node:
			dout = sub(sk.P2, node)
		}
	}
	if hin == nil && hout == nil {
		return
	}
	cur := math.Atan2(din.X*dout.Y-din.Y*dout.X, din.X*dout.X+din.Y*dout.Y) * 180 / math.Pi
	delta := (turn - cur) * math.Pi / 180
	rotIn, rotOut := -delta/2, delta/2
	switch {
	case hin == nil:
		rotOut = delta
	case hout == nil:
		rotIn = -delta
	}
	if hin != nil {
		*hin = turned(node, *hin, rotIn)
	}
	if hout != nil {
		*hout = turned(node, *hout, rotOut)
	}
}

// turned returns the point h turned about the node by the angle a, in
// radians, anticlockwise.
func turned(node, h outline.Point, a float64) outline.Point {
	v := sub(h, node)
	s, c := math.Sincos(a)
	return outline.Point{X: node.X + c*v.X - s*v.Y, Y: node.Y + s*v.X + c*v.Y}
}

func sub(a, b outline.Point) outline.Point { return outline.Point{X: a.X - b.X, Y: a.Y - b.Y} }
