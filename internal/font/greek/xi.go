// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package greek

import "seehuhn.de/go/bedern/internal/stroke"

func init() { draw['ξ'] = xi }

// ξ: three tiers.  The head is that of ζ, and a stroke runs from the top
// right to the left under the bar, down to the upper belly and back right
// along the waist, where it ends.  The lower stroke
// begins inside the waist, falls to the lower belly at the left and runs on
// into the outstroke of ζ.
func xi(c *ctx) letter {
	pen := c.pen
	lx := 20 + penWidth(pen, 90)/2
	ly := 190.0
	ucx, ucy, ua, ub := upperBow(c, lx)
	// the waist ends like the head: the bar bends up into the cut of the
	// turn of a flat loop
	tip := n(300, ucy-ub, 12, auto)
	up := []stroke.Node{
		zetaBar(),
		stroke.EllipseAt(ucx, ucy, ua, ub, 100, true),
		stroke.EllipseAt(ucx, ucy, ua, ub, 140, true),
		stroke.EllipseNode(ucx, ucy, ua, ub, -90, true),
		stroke.EllipseNode(ucx, ucy, ua, ub, -35, true),
		n(185, ucy-ub, 0, auto),
		tip,
	}
	la, lb := 150.0, 336-ly
	lcx := lx + la
	lowStart := stroke.EllipseAt(lcx, ly, la, lb, 96, true)
	lowStart.W = c.width(30)
	low := []stroke.Node{
		lowStart,
		stroke.EllipseNode(lcx, ly, la, lb, -90, true),
	}
	low = append(low, outstroke(c, lx, ly)...)
	return letter{adv: outRight + penWidth(pen, -90)/2 + 20, strokes: []stroke.Stroke{
		{Nodes: up, Start: loopTurn, End: loopTurn},
		zetaHead(c),
		{Nodes: low, Start: hidden, End: outEnd},
	}}
}
