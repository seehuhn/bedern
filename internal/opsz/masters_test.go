// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"sort"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// TestMastersAreCompatible checks that every glyph of the regular and of the
// bold has the same contours, nodes and directions at the three masters, with
// the nodes of the master at 10 pt taken by the masters at 5 and 17 pt, so
// that the outlines can be interpolated.
func TestMastersAreCompatible(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every glyph at six masters")
	}
	for _, font := range []struct {
		name  string
		base  design.Params
		rules Rules
	}{
		{"regular", design.Regular(), RegularRules()},
		{"bold", design.Bold(), BoldRules()},
	} {
		t.Run(font.name, func(t *testing.T) {
			ms := Masters(font.base, font.rules)
			ref := glyphs.Set(font.base)
			for _, k := range []int{0, 2} {
				_, failed := Conformed(ms[k].Params, font.base, ref)
				var names []string
				for name := range failed {
					names = append(names, name)
				}
				sort.Strings(names)
				for _, name := range names {
					t.Errorf("%g pt: %s: %v", ms[k].Size, name, failed[name])
				}
			}
		})
	}
}
