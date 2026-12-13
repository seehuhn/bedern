// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package assembly

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/stroke"
)

// TestBallOnTheDot asks that the last f of fi, ffi and f_j ends in a ball
// whose centre is that of the dot of the i or j which the ligature leaves
// out, and that its hook builds cleanly.
func TestBallOnTheDot(t *testing.T) {
	for _, set := range []struct {
		name string
		p    Params
	}{{"italic", Default()}, {"bold italic", Bold()}} {
		if set.name == "bold italic" && testing.Short() {
			continue // the bold italic is checked in the full tier
		}
		gs, shift, err := set.p.fittedBases()
		if err != nil {
			t.Fatal(err)
		}
		by := map[string]glyphs.Glyph{}
		for _, g := range gs {
			by[g.Name] = g
		}
		xh := set.p.Design.XHeight
		for _, l := range ligatures {
			n := len(l.parts)
			name, next := l.parts[n-2], l.parts[n-1]
			h, err := set.p.dotHooked(by, shift, name, next)
			if err != nil {
				t.Errorf("%s %s: %v", set.name, l.name, err)
				continue
			}
			for _, w := range h.Warnings {
				t.Errorf("%s %s: warning: %s", set.name, l.name, w)
			}
			for _, f := range h.Findings {
				t.Errorf("%s %s: %s at %.0f,%.0f (dir %.1f): %s", set.name, l.name, f.Kind, f.X, f.Y, f.Dir, f.Detail)
			}
			// The ball of the hook: the highest ball of the strokes.
			var ball stroke.Point
			ball.Y = math.Inf(-1)
			for _, s := range h.Strokes {
				if s.Start.Kind != stroke.Ball {
					continue
				}
				placed, err := s.Placed()
				if err != nil {
					t.Fatal(err)
				}
				if c := placed.Start.Ball.Centre; c.Y > ball.Y {
					ball = c
				}
			}
			ball.X += shift[name]
			// The dot of next, where the ligature sets the dotless letter.
			_, dot := withoutDot(by[next].Path, xh)
			x0, y0, x1, y1 := dot.BBox()
			want := stroke.Point{
				X: (x0+x1)/2 - shift[next] + shift[dotless[next]] + by[name].Advance - set.p.Lower.LigIIn,
				Y: (y0 + y1) / 2,
			}
			if math.Hypot(ball.X-want.X, ball.Y-want.Y) > 1 {
				t.Errorf("%s %s: the ball stands at %.1f,%.1f, the dot at %.1f,%.1f", set.name, l.name, ball.X, ball.Y, want.X, want.Y)
			}
		}
	}
}
