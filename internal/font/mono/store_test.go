// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

// TestStoreAgrees checks that the glyphs read from the store, and those
// placed with the fits of the table of fits, are those which a fresh
// placement gives, upright and slanted; the slanted glyphs are read from
// the store of the upright.
func TestStoreAgrees(t *testing.T) {
	if testing.Short() {
		t.Skip("places glyphs twice")
	}
	only := map[string]bool{"r": true, "R": true, "eacute": true, "plusminus": true}
	dir := t.TempDir()
	r := Default()
	r.Fresh = true // the table of the store, not that of the package
	// The first run finds the store empty and places every glyph anew.
	fresh, searched, err := GlyphsStored(r, only, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(searched, "r") {
		t.Errorf("the first run searched %v, not r", searched)
	}
	s, err := openStore(dir, upright(r))
	if err != nil {
		t.Fatal(err)
	}
	for name := range only {
		if _, ok := s.glyphs[name]; !ok {
			t.Errorf("the store lacks %s", name)
		}
	}
	stored, _, err := GlyphsStored(r, only, dir)
	if err != nil {
		t.Fatal(err)
	}
	compareGlyphs(t, "upright", fresh, stored)

	// Without the store of the program, the glyphs are placed with the
	// fits of the table.
	old, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, o := range old {
		if err := os.Remove(o); err != nil {
			t.Fatal(err)
		}
	}
	fitted.Clear()
	stored, searched, err = GlyphsStored(r, only, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(searched) > 0 {
		t.Errorf("with the table of fits, %v were searched again", searched)
	}
	compareGlyphs(t, "from the table of fits", fresh, stored)

	r.Oblique = true
	stored, _, err = GlyphsStored(r, only, dir)
	if err != nil {
		t.Fatal(err)
	}
	compareGlyphs(t, "oblique", GlyphsOf(r, only), stored)
}

// compareGlyphs reports the glyphs of got which differ from those of want.
func compareGlyphs(t *testing.T, what string, want, got []Glyph) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d glyphs, want %d", what, len(got), len(want))
	}
	msg := func(err error) string {
		if err == nil {
			return "<nil>"
		}
		return err.Error()
	}
	for i := range want {
		w, g := want[i], got[i]
		if msg(w.Err) != msg(g.Err) || msg(w.StepErr) != msg(g.StepErr) {
			t.Errorf("%s: %s: errors %q, %q, want %q, %q", what, w.Name, msg(g.Err), msg(g.StepErr), msg(w.Err), msg(w.StepErr))
		}
		w.Err, w.StepErr, g.Err, g.StepErr = nil, nil, nil, nil
		if !reflect.DeepEqual(w, g) {
			t.Errorf("%s: %s differs from the fresh placement", what, w.Name)
		}
	}
}
