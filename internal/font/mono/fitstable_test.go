// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"flag"
	"os"
	"slices"
	"strings"
	"testing"
)

var updateFits = flag.Bool("update", false, "write the table of fits, fitsdata.go, anew from a fresh search")

// TestFitsTable requires the table of fits of the package to hold exactly
// the fits which a fresh search finds for the upright fonts of Default and
// BoldDefault; with -update it writes the table anew from that search.
func TestFitsTable(t *testing.T) {
	if testing.Short() && !*updateFits {
		t.Skip("searches the fits of the monospaced fonts afresh")
	}
	dir := t.TempDir()
	fitted.Clear()
	for _, r := range []Rules{Default(), BoldDefault()} {
		r.Fresh = true
		if _, _, err := GlyphsStored(r, nil, dir); err != nil {
			t.Fatal(err)
		}
	}
	fitted.Clear()
	fresh, err := openFitTable(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := fresh.entries
	if *updateFits {
		src, err := formatFits(got)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("fitsdata.go", src, 0o666); err != nil {
			t.Fatal(err)
		}
		return
	}
	want := fitsTable
	var stale []string
	for k, e := range got {
		if w, ok := want[k]; !ok || w != e {
			stale = append(stale, e.Name)
		}
	}
	for k, w := range want {
		if _, ok := got[k]; !ok {
			stale = append(stale, w.Name)
		}
	}
	if len(stale) > 0 {
		slices.Sort(stale)
		t.Errorf("the table of fits differs from a fresh search for %s; write it anew with -update",
			strings.Join(slices.Compact(stale), " "))
	}
}

// TestFitsData requires fitsdata.go to be what formatFits writes of the
// table it holds.
func TestFitsData(t *testing.T) {
	src, err := formatFits(fitsTable)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.ReadFile("fitsdata.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(src) != string(file) {
		t.Error("fitsdata.go is not what formatFits writes of fitsTable; write it anew with -update")
	}
}
