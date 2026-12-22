// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package fair_test

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
)

// countsDir holds the counts of the findings of the fonts other than the
// regular, one file for each font: a line for each glyph and kind with
// findings, the name of the glyph, the kind and the count.
const countsDir = "testdata/counts"

// countFonts lists the fonts whose counts TestFairCounts holds, with their
// glyphs and the scales of their analysis.
// The italic fonts, which take long to put together, are not held with
// -short.
var countFonts = []struct {
	name   string
	long   bool
	glyphs func() ([]glyphs.Glyph, error)
	scale  func(name string) float64
}{
	{"bold", false, func() ([]glyphs.Glyph, error) { return glyphs.Set(design.Bold()), nil },
		func(name string) float64 { return glyphs.AnalysisScale(design.Bold(), name) }},
	{"italic", true, func() ([]glyphs.Glyph, error) { return assembly.Table(assembly.Default()) },
		func(string) float64 { return 1 }},
	{"bolditalic", true, func() ([]glyphs.Glyph, error) { return assembly.Table(assembly.Bold()) },
		func(string) float64 { return 1 }},
}

// TestFairCounts holds the fairness of the bold, the italic and the bold
// italic, whose findings are not judged one by one as those of the regular
// (TestFair): it counts the findings of each glyph by kind and fails where a
// count differs from that in testdata/counts.  A count may only fall:
// `go test ./internal/fair -run TestFairCounts -update-fair` writes the
// counts which fell and the glyphs and kinds which lost their findings, and
// keeps a count which rose, which still fails; a count raised by hand states
// that the new findings are accepted.  Where a file is missing, -update-fair
// writes it with the counts as they are.
func TestFairCounts(t *testing.T) {
	for _, f := range countFonts {
		t.Run(f.name, func(t *testing.T) {
			if f.long && testing.Short() {
				t.Skip("the italic fonts take long to put together")
			}
			t.Parallel()
			gs, err := f.glyphs()
			if err != nil {
				t.Fatal(err)
			}
			now := countFindings(gs, f.scale)
			path := filepath.Join(countsDir, f.name+".txt")
			was, err := readCounts(path)
			if os.IsNotExist(err) && *updateFair {
				if err := writeCounts(path, f.name, now); err != nil {
					t.Fatal(err)
				}
				return
			} else if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			keys := map[string]bool{}
			for k := range now {
				keys[k] = true
			}
			for k := range was {
				keys[k] = true
			}
			var problems []string
			next := map[string]int{}
			for k := range keys {
				switch n, w := now[k], was[k]; {
				case n > w:
					problems = append(problems, fmt.Sprintf("%s: %d findings, %d in %s", k, n, w, path))
					if w > 0 {
						next[k] = w
					}
				case n < w:
					problems = append(problems, fmt.Sprintf("%s: %d findings, %d in %s; lower the count (or run with -update-fair)", k, n, w, path))
					if n > 0 {
						next[k] = n
					}
				default:
					next[k] = n
				}
			}
			if *updateFair {
				if err := writeCounts(path, f.name, next); err != nil {
					t.Fatal(err)
				}
				for i := 0; i < len(problems); i++ {
					if strings.Contains(problems[i], "lower the count") {
						problems = append(problems[:i], problems[i+1:]...)
						i--
					}
				}
			}
			sort.Strings(problems)
			if len(problems) > 0 {
				t.Errorf("the counts of the findings differ from %s:\n%s", path, strings.Join(problems, "\n"))
			}
		})
	}
}

// countFindings returns the number of the findings of each glyph by kind,
// keyed by the name of the glyph and the kind, separated by a space.
func countFindings(gs []glyphs.Glyph, scale func(string) float64) map[string]int {
	results := make([][]fair.Finding, len(gs))
	gate := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, g := range gs {
		wg.Go(func() {
			gate <- struct{}{}
			defer func() { <-gate }()
			results[i] = fair.Analyse(g.Name, g.Path, fair.Default.Scaled(scale(g.Name))).Findings
		})
	}
	wg.Wait()
	counts := map[string]int{}
	for i, g := range gs {
		for _, f := range results[i] {
			counts[g.Name+" "+string(f.Kind)]++
		}
	}
	return counts
}

// readCounts reads a file of counts.
func readCounts(path string) (map[string]int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	s := bufio.NewScanner(bytes.NewReader(data))
	for line := 1; s.Scan(); line++ {
		text := s.Text()
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fs := strings.Fields(text)
		if len(fs) != 3 {
			return nil, fmt.Errorf("%s:%d: want a glyph, a kind and a count", path, line)
		}
		n, err := strconv.Atoi(fs[2])
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("%s:%d: %q is not a count", path, line, fs[2])
		}
		counts[fs[0]+" "+fs[1]] = n
	}
	return counts, s.Err()
}

// writeCounts writes a file of counts, sorted by glyph and kind.
func writeCounts(path, font string, counts map[string]int) error {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# The counts of the fairness findings of the %s by glyph and kind, which may only fall.\n", font)
	for _, k := range keys {
		fmt.Fprintf(&buf, "%s %d\n", k, counts[k])
	}
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, buf.Bytes()) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o666)
}
