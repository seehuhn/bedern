// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/font/design/designtest"
)

// TestIntegralHasNoAssembly requires the integral to have no vertical
// assembly: LuaTeX would set the display size from it upright, beside the
// slanted multiple integrals, with the limits misplaced.
func TestIntegralHasNoAssembly(t *testing.T) {
	gs, err := integralGlyphs(derivedSets(1)[0].Params)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gs {
		if len(g.Parts) > 0 || strings.Contains(g.Name, ".top") || strings.Contains(g.Name, ".ext") || strings.Contains(g.Name, ".bot") {
			t.Errorf("%s has a vertical assembly", g.Name)
		}
	}
}

// TestIntegralIsFair requires the integral at the text and the display size
// to have no finding of the fairness analysis on any parameter set, but the
// two inflections of the S-curve of its stem near its middle, which are
// intended; the stroke of the integral takes the shape (integralShape) which
// the heavier and the lighter strokes of caps-up and caps-down need.
func TestIntegralIsFair(t *testing.T) {
	warm(derivedSets(3), func(s designtest.Set) { integralGlyphs(s.Params) })
	for _, s := range derivedSets(3) {
		gs, err := integralGlyphs(s.Params)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range gs[:2] {
			path := g.Path.Round()
			_, y0, _, y1 := path.BBox()
			n := 0
			for _, f := range fair.Analyse(g.Name, path, fair.Default).Findings {
				if f.Kind == fair.Inflection && math.Abs(f.Y-(y0+y1)/2) < 0.15*(y1-y0) {
					n++
					continue
				}
				t.Errorf("%s: %s: a finding of the fairness analysis: %v", s.Name, g.Name, f)
			}
			if n != 2 {
				t.Errorf("%s: %s has %d inflections of the S-curve near its middle, want 2", s.Name, g.Name, n)
			}
		}
	}
}

// TestRecordedShapesAreFair checks that the recorded shapes of the integral
// have no findings, so that the build takes them without the search.
func TestRecordedShapesAreFair(t *testing.T) {
	for _, r := range recordedShapes {
		if n := integralFindings(r.params(), r.shape); n != 0 {
			t.Errorf("the recorded shape %v has %d findings", r.shape, n)
		}
	}
}

// TestRecordedShapesAreSearched checks that the search chooses the recorded
// shapes.
func TestRecordedShapesAreSearched(t *testing.T) {
	if testing.Short() {
		t.Skip("searches the shapes of the bold")
	}
	for _, r := range recordedShapes {
		if sh := searchIntegralShape(r.params()); sh != r.shape {
			t.Errorf("the search chooses %v, the recorded shape is %v", sh, r.shape)
		}
	}
}
