// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"bytes"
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

// TestMathPDFLaTeX sets formulas under pdfLaTeX with the four symbol fonts
// of the kernel declared on the fonts of mathematics of the tree: letters,
// Greek, scripts, fractions, radicals and delimiters of several sizes up to
// the extensible ones, the big operators in text and display style, accents
// and the names of operators.  The log reports no missing character and no
// font warning, and every font of the PDF file is a subset of Bedern or
// Bedern Math, embedded.
func TestMathPDFLaTeX(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("Bedern Math is not built")
	}
	pdflatex := needTool(t, "pdflatex")
	pdffonts := needTool(t, "pdffonts")
	dir, tree := t.TempDir(), sharedTree(t)
	_, log, ok := compile(t, dir, tree, pdflatex, "formulas", mathDocument)
	if !ok {
		return
	}
	for _, bad := range []string{"Missing character", "Font Warning", "not loadable", "pdfTeX warning"} {
		if bytes.Contains(log, []byte(bad)) {
			t.Errorf("the log says %q", bad)
		}
	}
	out, err := exec.Command(pdffonts, filepath.Join(dir, "formulas.pdf")).Output()
	if err != nil {
		t.Fatal(err)
	}
	subset := regexp.MustCompile(`^[A-Z]{6}\+(Bedern-Regular|BedernMath-Regular)$`)
	math := false
	for _, line := range strings.Split(string(out), "\n")[2:] {
		f := strings.Fields(line)
		if len(f) < 7 {
			continue
		}
		if !subset.MatchString(f[0]) {
			t.Errorf("the PDF file has the font %s, not a subset of Bedern", f[0])
		}
		if emb := f[len(f)-5]; emb != "yes" {
			t.Errorf("the font %s is not embedded", f[0])
		}
		math = math || strings.HasSuffix(f[0], "+BedernMath-Regular")
	}
	if !math {
		t.Error("the PDF file does not have Bedern Math")
	}
}

// mathDocument is the document of TestMathPDFLaTeX.
const mathDocument = `\documentclass{article}
\usepackage{bedern}
\tracinglostchars=1
\begin{document}
Letters $a+b=c$, $f(x)=\alpha x^2+\beta_1 y_{ij}$, $\Gamma\Delta\Omega$, $T_n^2$,
$f_j V_k P^2_3$, $\sin x\cos y+\log z$, $\mathrm{diff}\,f$,
$\hat x+\vec f+\widehat{abc}+\tilde y+\widetilde{xyz}$.
Fractions $\frac{1}{2}+\frac{a+b}{c}$ and roots $\sqrt{x}+\sqrt{\frac{a}{b}}$.
Operators $\sum_{i=1}^n a_i$ and $\int_0^1 f(x)\,dx$ and $\oint g$.
\[
  \sum_{i=1}^{n} \int_{0}^{\infty} e^{-x^2}\,dx
  = \sqrt{\pi}\cdot\prod_{k} \bigcup_j A_j \leq \left(\frac{a}{b}\right)
  \left[\frac{\frac{a}{b}}{\frac{c}{d}}\right]
  \left\{\begin{array}{c}1\\2\\3\\4\\5\\6\end{array}\right\}
  \left(\begin{array}{c}1\\2\\3\\4\\5\\6\\7\\8\\9\end{array}\right)
\]
\[
  \bigl(\Bigl(\biggl(\Biggl(x\Biggr)\biggr)\Bigr)\bigr)
  \bigl\{\Bigl\{\biggl\{\Biggl\{x\Biggr\}\biggr\}\Bigr\}\bigr\}
  \bigl\langle\Bigl\langle\biggl\langle\Biggl\langle x\Biggr\rangle\biggr\rangle\Bigr\rangle\bigr\rangle
  \bigl\lfloor\Bigl\lceil\biggl|\Biggl\| x\Biggr\|\biggr|\Bigr\rceil\bigr\rfloor
  \sqrt{\frac{\frac{a}{b}}{\frac{c}{d}}}
  \sqrt{\begin{array}{c}1\\2\\3\\4\\5\\6\\7\end{array}}
  \left|\begin{array}{c}1\\2\\3\\4\\5\\6\\7\end{array}\right\|
  \left\lfloor\begin{array}{c}1\\2\\3\\4\\5\\6\\7\end{array}\right\rceil
  \overbrace{a+b+c+d}^{n}\underbrace{x+y}_{2}
\]
\end{document}
`

// TestMathPackage requires that the package sets mathematics in Bedern Math
// unless the option nomath is given: under pdfLaTeX alone, with amssymb
// loaded before or after it and with exscale, and under LuaLaTeX.  The fonts
// of the letters, the operators and the large symbols are then those of
// Bedern, and with nomath no font of the PDF file is Bedern Math.
func TestMathPackage(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("Bedern Math is not built")
	}
	pdffonts := needTool(t, "pdffonts")
	tree := sharedTree(t)
	const body = `\begin{document}\tracinglostchars=1
$a+b=\sum_{i=1}^n \alpha_i$, $\oldstylenums{123}$, $\left(\frac ab\right)\leq\sqrt{x}$, $\mathbb{R}$
\[\int_0^1 f\,\mathrm{d}x\]
\end{document}
`
	for _, c := range []struct {
		name, engine, preamble string
		math                   bool
	}{
		{"alone", "pdflatex", `\usepackage{amsfonts}\usepackage{bedern}`, true},
		{"before", "pdflatex", `\usepackage{amsmath,amssymb}\usepackage{bedern}`, true},
		{"after", "pdflatex", `\usepackage{bedern}\usepackage{amssymb,amsmath,exscale}`, true},
		{"nomath", "pdflatex", `\usepackage[nomath]{bedern}\usepackage{amssymb}`, false},
		{"unicode", "lualatex", `\usepackage{amssymb}\usepackage{bedern}`, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			engine := needTool(t, c.engine)
			dir := t.TempDir()
			src := `\documentclass{article}` + c.preamble + "\n" + body
			if c.engine == "lualatex" {
				// \oldstylenums gives a font warning in a formula there.
				src = strings.Replace(src, `$\oldstylenums{123}$, `, "", 1)
			}
			if err := os.WriteFile(filepath.Join(dir, "doc.tex"), []byte(src), 0o666); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(engine, "-interaction=nonstopmode", "-halt-on-error", "doc.tex")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "TEXMFHOME="+tree)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			log, err := os.ReadFile(filepath.Join(dir, "doc.log"))
			if err != nil {
				t.Fatal(err)
			}
			for _, bad := range []string{"Missing character", "Font Warning", "not loadable"} {
				if bytes.Contains(log, []byte(bad)) {
					t.Errorf("the log says %q", bad)
				}
			}
			out, err := exec.Command(pdffonts, filepath.Join(dir, "doc.pdf")).Output()
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Contains(out, []byte("+BedernMath-Regular")); got != c.math {
				t.Errorf("the PDF file has Bedern Math: %v, want %v\n%s", got, c.math, out)
			}
			if c.math {
				for _, other := range []string{"CMMI", "CMR", "CMEX", "LatinModernMath"} {
					if bytes.Contains(out, []byte("+"+other)) {
						t.Errorf("the PDF file has a font %s\n%s", other, out)
					}
				}
			}
		})
	}
}
