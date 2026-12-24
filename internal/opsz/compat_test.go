// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

// Compare names the first difference of two outlines by its kind, and takes
// outlines of other measures with the same structure for compatible.
func TestCompare(t *testing.T) {
	ref := box(30, 0, 530, 448, 20)
	wide := box(40, 0, 640, 448, 30)

	// The same box from its second corner.
	var turned outline.Path
	turned.MoveTo(640, 0)
	turned.LineTo(640, 448)
	turned.CurveTo(610, 478, 70, 478, 40, 448)
	turned.LineTo(40, 0)
	// The box with its top in two curves.
	var cut outline.Path
	cut.MoveTo(40, 0)
	cut.LineTo(640, 0)
	cut.LineTo(640, 448)
	cut.CurveTo(625, 463, 482.5, 470.5, 340, 470.5)
	cut.CurveTo(197.5, 470.5, 55, 463, 40, 448)
	// The box with a straight top.
	var flat outline.Path
	flat.MoveTo(40, 0)
	flat.LineTo(640, 0)
	flat.LineTo(640, 448)
	flat.LineTo(40, 448)
	// The straight box with the line which closes it, and the other way
	// round.
	closed := outline.Path{{Start: flat[0].Start, Segs: append(flat[0].Segs[:3:3], outline.Segment{P3: flat[0].Start})}}
	var back outline.Path
	back.MoveTo(40, 0)
	back.LineTo(40, 448)
	back.LineTo(640, 448)
	back.LineTo(640, 0)

	for _, tc := range []struct {
		name string
		p    outline.Path
		want string
	}{
		{"wider", wide, ""},
		{"two contours", append(outline.Path{wide[0]}, wide[0]), "contours"},
		{"another start", turned, "start"},
		{"a node more", cut, "points"},
		{"a line for a curve", flat, "kinds"},
	} {
		d := Compare(ref, tc.p)
		got := ""
		if d != nil {
			got = d.Kind
		}
		if got != tc.want {
			t.Errorf("%s: the difference is %q (%v), want %q", tc.name, got, d, tc.want)
		}
	}

	if d := Compare(flat, closed); d != nil {
		t.Errorf("with the line which closes it: %v, want no difference", d)
	}
	if d := Compare(flat, back); d == nil || d.Kind != "direction" {
		t.Errorf("the other way round: %v, want the difference of the direction", d)
	}

	d := Compare(ref, cut)
	if d == nil || len(d.Extra) != 1 || d.Extra[0].InA || d.Extra[0].Kind != "extreme" || d.Extra[0].At != (outline.Point{X: 340, Y: 470.5}) {
		t.Errorf("a node more: %v, want the node (340, 470.5) of the other outline, where one curve is cut", d)
	}
}
