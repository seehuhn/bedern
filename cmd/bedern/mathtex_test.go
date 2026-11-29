// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/sfnt"
	"seehuhn.de/go/sfnt/cmap"
)

// setMath sets the formulas, each in a box of its own, in a document which
// loads Latin Modern Math first and Bedern Math last with \setBedernMath,
// and returns the names of the fonts of the glyphs of each box.  It fails if
// the engine reports an error, or if one of the internals of unicode-math
// which \setBedernMath uses is missing.
func setMath(t *testing.T, engine string, formulas []string) [][]string {
	t.Helper()
	needTool(t, engine)
	r := ran(t)
	dir := t.TempDir()
	for _, f := range []string{mathfont.File, mathfont.RangesFile} {
		if err := os.WriteFile(filepath.Join(dir, f), r.files[f], 0o666); err != nil {
			t.Fatal(err)
		}
	}
	var doc strings.Builder
	doc.WriteString("\\documentclass{article}\n\\usepackage{unicode-math}\n\\input{" + mathfont.RangesFile + "}\n" +
		"\\setmathfont{latinmodern-math.otf}\n\\setBedernMath\n\\showboxbreadth=1000 \\showboxdepth=1000 \\tracingonline=1\n" +
		"\\begin{document}\n")
	for _, name := range []string{"g__um_switchto_bb_tl", "__um_prime_single_mchar", "__um_prime_double_mchar",
		"__um_prime_triple_mchar", "__um_prime_quad_mchar"} {
		doc.WriteString("\\expandafter\\ifx\\csname " + name + "\\endcsname\\relax\\typeout{MISSING " + name + "}\\fi\n")
	}
	for i, f := range formulas {
		fmt.Fprintf(&doc, "\\typeout{BOX %d}\\setbox0\\hbox{$%s$}\\showbox0\n", i, f)
	}
	doc.WriteString("\\end{document}\n")
	if err := os.WriteFile(filepath.Join(dir, "math.tex"), []byte(doc.String()), 0o666); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(engine, "-interaction=nonstopmode", "math.tex")
	cmd.Dir = dir
	// \showbox ends the run with an error status; the errors of the log are
	// found below.
	cmd.CombinedOutput()
	data, err := os.ReadFile(filepath.Join(dir, "math.log"))
	if err != nil {
		t.Fatal(err)
	}
	fontOf := regexp.MustCompile(`^\.+\\[A-Za-z0-9]+/([^/]*)\(`)
	got := make([][]string, len(formulas))
	box := -1
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, "MISSING "):
			t.Errorf("%s: unicode-math lacks %s, which \\setBedernMath uses", engine, strings.TrimPrefix(line, "MISSING "))
		case strings.HasPrefix(line, "BOX "):
			box, _ = strconv.Atoi(strings.TrimPrefix(line, "BOX "))
		case strings.HasPrefix(line, "! ") && line != "! OK.":
			t.Errorf("%s: the log says %q", engine, line)
		case box >= 0:
			if m := fontOf.FindStringSubmatch(line); m != nil {
				got[box] = append(got[box], m[1])
			}
		}
	}
	return got
}

// TestSetBedernMath sets a document with \setBedernMath after Latin Modern
// Math under LuaLaTeX with the unicode-math which is installed: the commands
// which \setBedernMath points at the font, and the signs it takes from it,
// come from Bedern Math.  The test fails if the internals of unicode-math
// which the command relies on are missing or the setup breaks.
func TestSetBedernMath(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("Bedern Math is not built")
	}
	formulas := []string{`-`, `*`, `:`, `x'`, `x''`, `x'''`, `x''''`, `\mathbb{1}`, `\mathbb{R}`, `\widecheck{a}`, `\vec{a}`, `\surd`, `\sqrt{a}`}
	got := setMath(t, "lualatex", formulas)
	for i, f := range formulas {
		if len(got[i]) == 0 {
			t.Errorf("$%s$ sets no glyph", f)
		}
		for _, name := range got[i] {
			if !strings.HasPrefix(name, "BedernMath") {
				t.Errorf("$%s$ is set in %s, not in Bedern Math", f, name)
			}
		}
	}
}

// TestNoCommandLeftToTheFirstFont requires, for every code point which the
// table of unicode-math lists with two commands (\vec and \overrightarrow,
// \surd and \sqrt), that all its commands set Bedern Math's glyph when
// Bedern Math has the code point and is loaded last, under both engines:
// unicode-math keeps only the first command of the two for a ranged font.
func TestNoCommandLeftToTheFirstFont(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("Bedern Math is not built")
	}
	out, err := exec.Command("kpsewhich", "unicode-math-table.tex").Output()
	if err != nil {
		t.Skip("unicode-math-table.tex not found")
	}
	table, err := os.ReadFile(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	symbol := regexp.MustCompile(`(?m)^\\UnicodeMathSymbol\{"([0-9A-F]+)\}\{(\\[A-Za-z]+)\s*\}\{\\(math[a-z]+)\}`)
	type command struct{ name, class string }
	byCode := map[int64][]command{}
	for _, m := range symbol.FindAllStringSubmatch(string(table), -1) {
		r, _ := strconv.ParseInt(m[1], 16, 32)
		byCode[r] = append(byCode[r], command{m[2], m[3]})
	}
	font, err := sfnt.ReadFile(writeTemp(t, mathfont.File, ran(t).files[mathfont.File]))
	if err != nil {
		t.Fatal(err)
	}
	cm, err := font.CMapTable.Get(cmap.Key{PlatformID: 3, EncodingID: 1})
	if err != nil {
		t.Fatal(err)
	}
	var codes []int64
	for r, cs := range byCode {
		if len(cs) > 1 && cm.Lookup(rune(r)) != 0 {
			codes = append(codes, r)
		}
	}
	sort.Slice(codes, func(i, j int) bool { return codes[i] < codes[j] })
	if len(codes) < 5 {
		t.Fatalf("only %d code points of the font have two commands in the table", len(codes))
	}
	var formulas, labels []string
	for _, r := range codes {
		for _, c := range byCode[r] {
			f := c.name
			if strings.Contains(c.class, "accent") || strings.Contains(c.class, "over") ||
				strings.Contains(c.class, "under") || c.name == `\sqrt` {
				f += "{a}"
			}
			formulas = append(formulas, f)
			labels = append(labels, fmt.Sprintf("%s (%U)", c.name, rune(r)))
		}
	}
	for _, engine := range []string{"lualatex", "xelatex"} {
		t.Run(engine, func(t *testing.T) {
			got := setMath(t, engine, formulas)
			for i, f := range formulas {
				if len(got[i]) == 0 {
					t.Errorf("%s sets no glyph", labels[i])
				}
				for _, name := range got[i] {
					if !strings.HasPrefix(name, "BedernMath") {
						t.Errorf("%s (%s) is set in %s, not in Bedern Math", labels[i], f, name)
					}
				}
			}
		})
	}
}

// writeTemp writes data to the file name in a new temporary directory and
// returns its path.
func writeTemp(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o666); err != nil {
		t.Fatal(err)
	}
	return path
}
