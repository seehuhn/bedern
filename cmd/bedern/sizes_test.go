// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/opsz"
	"seehuhn.de/go/sfnt"
)

// A font of an optical size has its own names and the range of the sizes in
// its OS/2 table, and the last range has no upper limit.
func TestSizeFonts(t *testing.T) {
	if o := sizeFonts[len(sizeFonts)-1].opticalSize(); o.Upper != 0xFFFF {
		t.Errorf("the last range ends at %d, want no limit", o.Upper)
	}
	for _, sz := range sizeFonts {
		if !knownFont(sz.name) {
			t.Errorf("-font %s is not accepted", sz.name)
		}
	}
	for _, sz := range sizeFonts {
		if !sz.bold || !sz.italic || sz.size != 7 {
			continue
		}
		st := sz.style()
		if sz.file() != "Bedern7-BoldItalic.otf" || st.Subfamily != "Bold Italic" || st.PostScript != "Bedern7-BoldItalic" || !st.Bold || !st.Italic || sz.series() != "b" {
			t.Errorf("bold italic 7: %s, %+v, series %s", sz.file(), st, sz.series())
		}
	}
	for _, sz := range sizeFonts {
		if !sz.bold || sz.italic || sz.size != 7 {
			continue
		}
		st := sz.style()
		if sz.file() != "Bedern7-Bold.otf" || st.Family != "Bedern 7" || st.Subfamily != "Bold" || st.PostScript != "Bedern7-Bold" || !st.Bold || sz.series() != "b" {
			t.Errorf("bold 7: %s, %+v, series %s", sz.file(), st, sz.series())
		}
	}

	if testing.Short() {
		t.Skip("builds the masters")
	}
	sz := sizeFonts[2]
	if sz.name != "regular7" {
		t.Fatalf("the third size is %s", sz.name)
	}
	fam := opsz.NewFamily(design.Regular(), opsz.RegularRules())
	r, err := renderSize(fam, sz, true, time.Unix(1766000000, 0), false, false)
	if err != nil {
		t.Fatal(err)
	}
	fname := filepath.Join(t.TempDir(), sz.file())
	if err := os.WriteFile(fname, r.otf, 0o644); err != nil {
		t.Fatal(err)
	}
	font, err := sfnt.ReadFile(fname)
	if err != nil {
		t.Fatal(err)
	}
	if font.FamilyName != "Bedern 7" || font.Subfamily != "Regular" || font.FontName != "Bedern7-Regular" {
		t.Errorf("names: %q, %q, %q", font.FamilyName, font.Subfamily, font.FontName)
	}
	if o := font.OpticalSize; o.Lower != 6.5*20 || o.Upper != 7.5*20 {
		t.Errorf("optical size %d to %d, want %d to %d", o.Lower, o.Upper, 130, 150)
	}
}
