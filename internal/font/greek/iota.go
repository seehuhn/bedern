// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['ι'] = iota_ }

// ι: a stem which leans a little and bends at the foot into an exit.
func iota_(c *ctx) letter {
	sx := 30 + penWidth(c.pen, -90)/2
	nodes := append([]stroke.Node{stemTopA(c, sx, 0)}, footI(c, sx, 120, 72)...)
	return letter{adv: advA(c, nodes[len(nodes)-1]), strokes: []stroke.Stroke{
		{Nodes: nodes, Start: topA, End: cut},
	}}
}

// footI is footA with a fixed curvature at the end of the exit, which keeps
// the curvature of the inner edge steady.
func footI(c *ctx, sx, ey0, d float64) []stroke.Node {
	yb := -c.o + penWidth(c.pen, 180)/2
	eb := ey0 - yb
	ex0 := sx + d
	nodes := []stroke.Node{
		ellipseAt(ex0, ey0, d, eb, 200, true),
		ellipseNode(ex0, ey0, d, eb, -40, true),
		ellipseNode(ex0, ey0, d, eb, 55, true),
	}
	nodes[len(nodes)-1].DW = 0
	nodes[len(nodes)-1].K = 0.02
	return nodes
}
