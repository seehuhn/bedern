// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"seehuhn.de/go/sfnt"
	"seehuhn.de/go/sfnt/cmap"

	"seehuhn.de/go/bedern/internal/font/mathfont"
)

// TestGreekLowercase checks that Bedern Math and its bold map the upright
// Greek lowercase U+03B1 to U+03C9 and the variants U+03D1, U+03D5, U+03D6,
// U+03F0, U+03F1 and U+03F5, and that the text fonts map none of it.
func TestGreekLowercase(t *testing.T) {
	t.Parallel()
	r := ran(t)
	for name, data := range r.files {
		if !strings.HasSuffix(name, ".otf") {
			continue
		}
		fname := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(fname, data, 0o666); err != nil {
			t.Fatal(err)
		}
		font, err := sfnt.ReadFile(fname)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		bmp, err := font.CMapTable.Get(cmap.Key{PlatformID: 3, EncodingID: 1})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		math := name == mathfont.File || name == mathfont.BoldFile
		cps := []rune{0x3D1, 0x3D5, 0x3D6, 0x3F0, 0x3F1, 0x3F5}
		for c := rune(0x3B1); c <= 0x3C9; c++ {
			cps = append(cps, c)
		}
		for _, c := range cps {
			if has := bmp.Lookup(c) != 0; has != math {
				t.Errorf("%s: %U mapped is %v, want %v", name, c, has, math)
			}
		}
	}
}
