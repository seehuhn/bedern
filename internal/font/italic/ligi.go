// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"fmt"

	"seehuhn.de/go/bedern/internal/stroke"
)

// LigDotless returns the dotless form of next (i or j) as the ligatures fi,
// ffi and f_j set it where Params.LigBarRun is not 0: its entry starts at x
// (in the drawing of the letter), at the height and with the thickness of the
// crossbar of f, runs straight and level to LigBarRun left of the stem, and
// rises into the top curl, so that the bar and the curl are one stroke.
func LigDotless(p Params, next string, x float64) (*Glyph, error) {
	var l letter
	var name string
	var r rune
	var e float64
	switch next {
	case "i":
		l, name, r, e = i(p), "dotlessi", 'ı', p.SideStemLeft
	case "j":
		l, name, r, e = j(p), "uni0237", 'ȷ', p.JSideLeft
	default:
		return nil, fmt.Errorf("italic: no dotless %q for a ligature", next)
	}
	l.dots = nil
	st := l.strokes[0]
	n0 := st.Nodes[0]
	n0.P = pt(x, p.XHeight-p.Hair/2)
	n0.Dir = 0
	n0.W = p.Hair
	n0.DW = 0
	n0.K = 0
	n1 := n0
	n1.P = pt(e-p.LigBarRun, n0.P.Y)
	st.Nodes = append([]stroke.Node{n0, n1}, st.Nodes[1:]...)
	st.Start = stroke.End{Kind: stroke.Cut}
	l.strokes[0] = st
	return buildLetter(p, name, r, l)
}
