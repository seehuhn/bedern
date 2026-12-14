// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package build

import (
	"testing"

	"seehuhn.de/go/sfnt/glyph"
	"seehuhn.de/go/sfnt/opentype/gtab"

	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/kern"
	"seehuhn.de/go/bedern/internal/outline"
)

// TestMarkMarkLookup checks that the feature mkmk exists when a mark has an
// anchor to set a second mark on, that every mark above or below can be
// set on such a mark, and that a mark whose anchor is of an unknown class
// stays a mark which is not positioned.
func TestMarkMarkLookup(t *testing.T) {
	t.Parallel()
	var box outline.Path
	box.MoveTo(0, 0)
	box.LineTo(100, 0)
	box.LineTo(100, 100)
	box.LineTo(0, 100)
	letter := glyphs.Glyph{Name: "a", Advance: 500, Path: box, Anchors: []glyphs.Anchor{{Class: "top", X: 250, Y: 400}, {Class: "bottom", X: 250}}}
	above := glyphs.Glyph{Name: "m", Path: box, Anchors: []glyphs.Anchor{{Class: "top", X: -250, Y: 400}, {Class: "mktop", X: -250, Y: 600}}}
	plain := glyphs.Glyph{Name: "n", Path: box, Anchors: []glyphs.Anchor{{Class: "top", X: -250, Y: 400}}}
	fixed := glyphs.Glyph{Name: "f", Path: box, Anchors: []glyphs.Anchor{{Class: "elsewhere"}}}
	for _, g := range []glyphs.Glyph{letter, above, plain, fixed} {
		if got, want := isMark(g), g.Advance == 0; got != want {
			t.Errorf("%s: isMark is %v", g.Name, got)
		}
	}

	info := gposInfo(&kern.Table{}, []glyphs.Glyph{letter, above, plain, fixed})
	var base *gtab.Gpos4_1
	var marks *gtab.Gpos6_1
	for _, l := range info.LookupList {
		for _, st := range l.Subtables {
			switch s := st.(type) {
			case *gtab.Gpos4_1:
				base = s
			case *gtab.Gpos6_1:
				marks = s
			}
		}
	}
	if base == nil || marks == nil {
		t.Fatalf("lookups: mark %v, mkmk %v", base != nil, marks != nil)
	}
	for id, want := range map[int]bool{1: true, 2: true, 3: false} {
		if _, ok := base.MarkCov[glyph.ID(id)]; ok != want {
			t.Errorf("glyph %d in the coverage of mark: %v", id, ok)
		}
		if _, ok := marks.Mark1Cov[glyph.ID(id)]; ok != want {
			t.Errorf("glyph %d in the coverage of mkmk marks: %v", id, ok)
		}
	}
	if _, ok := marks.Mark2Cov[1]; !ok || len(marks.Mark2Cov) != 1 {
		t.Errorf("the marks with an anchor for a second mark: %v", marks.Mark2Cov)
	}
	var tags []string
	for _, f := range info.FeatureList {
		tags = append(tags, f.Tag)
	}
	if len(tags) != 2 || tags[0] != "mark" || tags[1] != "mkmk" {
		t.Errorf("features %v, want mark and mkmk", tags)
	}

	// Without such an anchor there is no mkmk.
	info = gposInfo(&kern.Table{}, []glyphs.Glyph{letter, plain})
	for _, f := range info.FeatureList {
		if f.Tag == "mkmk" {
			t.Errorf("mkmk without an anchor for a second mark")
		}
	}
}
