// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"seehuhn.de/go/bedern/internal/diag"
	"seehuhn.de/go/bedern/internal/fair"
)

var updateFair = flag.Bool("update-fair", false, "rewrite the baseline files of testdata/fair: keep the judged entries which still occur, drop the others, add new findings as unjudged defects")

// monoFairDir holds the baseline of the fairness gate of the monospace, one
// file for each glyph which has findings, named by diag.FileName.  The
// baseline of the regular font in bedern/internal/fair is not touched.
const monoFairDir = "testdata/fair"

// TestMonoFair is the fairness gate of the monospace.  It analyses the
// outline of every glyph of the monospace, as it stands in its cell, with
// bedern/internal/fair and compares the findings with the baseline in testdata/fair
// by the rules of the gate of the regular font: it fails on a new finding, on
// an entry which no longer occurs and on an entry which is not judged.  `go
// test ./internal/mono -run TestMonoFair -update-fair` rewrites the files.  It
// runs in the full tier.
func TestMonoFair(t *testing.T) {
	gs := trial(t)
	results := make([][]fair.Finding, len(gs))
	gate := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, g := range gs {
		if len(g.Path) == 0 {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			results[i] = fair.Analyse(g.Name, g.Path, fair.Default).Findings
		}()
	}
	wg.Wait()

	baseline := func(name string) []fair.Entry {
		data, err := os.ReadFile(filepath.Join(monoFairDir, diag.FileName(name)+".txt"))
		if os.IsNotExist(err) {
			return nil
		} else if err != nil {
			t.Fatal(err)
		}
		es, err := fair.ParseBaseline(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return es
	}
	files := map[string]bool{}
	var problems []string
	total := 0
	for i, g := range gs {
		name := diag.FileName(g.Name) + ".txt"
		path := filepath.Join(monoFairDir, name)
		es := baseline(g.Name)
		fs := results[i]
		total += len(fs)
		if len(fs) > 0 || len(es) > 0 {
			files[name] = true
		}
		if *updateFair {
			writeMonoFair(t, path, g.Name, fair.UpdateBaseline(fs, es))
			continue
		}
		newFs, gone, _ := fair.Compare(fs, es)
		for _, f := range newFs {
			problems = append(problems, fmt.Sprintf("%s: new finding %s at (%.0f, %.0f), edge %s: %s",
				g.Name, f.Kind, f.X, f.Y, fair.Compass(f.Dir), f.Detail))
		}
		for _, en := range gone {
			problems = append(problems, fmt.Sprintf("%s: the baseline entry %q no longer occurs; remove it from %s (or run with -update-fair)",
				g.Name, en.String(), path))
		}
		for _, en := range es {
			if en.Reason == fair.Unjudged {
				problems = append(problems, fmt.Sprintf("%s: the baseline entry %q is not judged in %s", g.Name, en.String(), path))
			}
		}
	}
	t.Logf("%d findings in %d glyphs", total, len(files))
	entries, err := os.ReadDir(monoFairDir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, en := range entries {
		if files[en.Name()] {
			continue
		}
		if *updateFair {
			if err := os.Remove(filepath.Join(monoFairDir, en.Name())); err != nil {
				t.Fatal(err)
			}
			continue
		}
		problems = append(problems, fmt.Sprintf("%s/%s belongs to no glyph with findings; remove it", monoFairDir, en.Name()))
	}
	sort.Strings(problems)
	if len(problems) > 0 {
		t.Errorf("the fairness of the monospace differs from its baseline in %s:\n%s", monoFairDir, strings.Join(problems, "\n"))
	}
}

// writeMonoFair writes the baseline file of a glyph of the monospace, or
// removes it when there is nothing to write.  Judged entries keep their
// reasons.
func writeMonoFair(t *testing.T, path, glyph string, es []fair.Entry) {
	t.Helper()
	if len(es) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# Fairness findings of %s in the monospace which are known: kind x y direction status: reason.\n", glyph)
	for _, e := range es {
		fmt.Fprintln(&buf, e.String())
	}
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, buf.Bytes()) {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
