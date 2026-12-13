// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['ι'] = iota_ }

// ι: a stem which grows heavier towards the top and bends at the foot into
// an exit.
func iota_(c *ctx) letter {
	sx := 30 + penWidth(c.pen, -90)/2
	// the stem is heavier towards the top, where it grows on the right: its
	// left edge is straight down to where the foot begins
	w := penWidth(c.pen, -90)
	left := sx - w/2
	top := stemTopA(c, sx, 0)
	top.W = w + 10
	top.P.X = left + top.W/2
	low := s(left+(w+4)/2, 260, -90, w+4)
	slope := (low.W - top.W) / (top.P.Y - low.P.Y)
	top.DW = slope
	low.DW = slope
	foot := footI(c, sx, 120, 86)
	nodes := append([]stroke.Node{top, low}, foot...)
	return letter{adv: advA(c, nodes[len(nodes)-1]), strokes: []stroke.Stroke{
		{Nodes: nodes, Start: cut, End: exitEnd},
	}}
}

// footI is footA with the width of the stem kept into the foot, which keeps
// the curvature of the inner edge steady.
func footI(c *ctx, sx, ey0, d float64) []stroke.Node {
	nodes := footA(c, sx, ey0, d)
	nodes[0].DW = 0
	return nodes
}
