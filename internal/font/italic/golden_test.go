// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/outline"
)

var update = flag.Bool("update", false, "rewrite the files of testdata/golden")

// goldenDir holds one file per glyph, named after the glyph, with the advance
// and the rounded outline (outlineText) at the default parameters.
const goldenDir = "testdata/golden"

// goldenTolerance is the largest difference, in units, between a coordinate
// or an advance and its value in the files of goldenDir which the test
// accepts, as in the roman: the arithmetic of different machines differs in
// the last bits, which can move a rounded point by a unit or two.
const goldenTolerance = 2

// outlineText returns the rounded outline as text: for each contour "M" and
// its start, then "C" and three points for a curve or "L" and one point for a
// line, and "Z".
func outlineText(path outline.Path) string {
	var sb strings.Builder
	pt := func(q outline.Point) { fmt.Fprintf(&sb, " %d %d", int(q.X), int(q.Y)) }
	for _, c := range path {
		sb.WriteString(" M")
		pt(c.Start)
		for _, s := range c.Segs {
			if s.IsCurve {
				sb.WriteString(" C")
				pt(s.P1)
				pt(s.P2)
			} else {
				sb.WriteString(" L")
			}
			pt(s.P3)
		}
		sb.WriteString(" Z")
	}
	return sb.String()
}

// goldenMatch reports whether two lines of the golden files agree: the same
// words, and numbers which differ by at most goldenTolerance.
func goldenMatch(a, b string) bool {
	fa, fb := strings.Fields(a), strings.Fields(b)
	if len(fa) != len(fb) {
		return false
	}
	for i := range fa {
		if fa[i] == fb[i] {
			continue
		}
		x, errx := strconv.ParseFloat(fa[i], 64)
		y, erry := strconv.ParseFloat(fb[i], 64)
		if errx != nil || erry != nil || math.Abs(x-y) > goldenTolerance {
			return false
		}
	}
	return true
}

// TestGolden catches unintended changes of the outlines: it compares the
// advance and the rounded outline of every letter, special letter and
// ligature at the default parameters with the file of the glyph in
// testdata/golden, within goldenTolerance.  An intended change is accepted
// with `go test . -run TestGolden -update`, which keeps the files which still
// match.
func TestGolden(t *testing.T) {
	want := map[string]bool{}
	for _, name := range Names() {
		want[name+".txt"] = true
		g := glyph(t, name)
		line := fmt.Sprintf("regular %s %g%s\n", name, g.Advance, outlineText(g.Path))
		file := filepath.Join(goldenDir, name+".txt")
		if *update {
			old, _ := os.ReadFile(file)
			if !goldenMatch(string(old), line) {
				if err := os.MkdirAll(goldenDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(line), 0o644); err != nil {
					t.Fatal(err)
				}
				t.Logf("%s: rewritten", name)
			}
			continue
		}
		old, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("%s: no golden file (%v)", name, err)
			continue
		}
		if !goldenMatch(string(old), line) {
			t.Errorf("%s: the outline changed: %q, want %q", name, strings.TrimSpace(line), strings.TrimSpace(string(old)))
		}
	}
	files, err := os.ReadDir(goldenDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !want[f.Name()] {
			t.Errorf("%s: the golden file of no glyph", f.Name())
		}
	}
}
