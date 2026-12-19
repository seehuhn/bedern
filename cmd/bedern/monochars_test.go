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
	"slices"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/tex"
	"seehuhn.de/go/bedern/internal/tfm"
)

// TestMonoReachable requires every glyph of the monospaced fonts which has a
// code point to be reachable under pdfLaTeX: in a metric file of T1, TS1 or
// the further characters, and in the encoding and the position which the
// metric file of the font has for it.  The glyphs which are not are the Latin
// letters below U+0250 which T1 lacks.
func TestMonoReachable(t *testing.T) {
	t.Parallel()
	monos := needMonos(t)
	r := ran(t)
	for _, f := range monos {
		encodings := slices.Concat(tex.Encodings, tex.MonoFurther(f.tex.Glyphs))
		reached := make(map[rune]bool)
		for _, e := range encodings {
			name := tex.DirTFM + "/" + f.tex.TFM(e) + ".tfm"
			file, err := tfm.Read(bytes.NewReader(r.tree[name]))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			index, _ := e.Resolve(f.tex.Glyphs)
			for c, i := range index {
				if i >= 0 && file.Exists(c) {
					reached[f.tex.Glyphs[i].Rune] = true
				}
			}
		}
		lost := 0
		for i, g := range f.tex.Glyphs {
			if i == 0 || g.Rune == 0 || reached[g.Rune] {
				continue
			}
			lost++
			if g.Rune >= tex.MonoFirstFurther {
				t.Errorf("%s: %s (%U) is not reachable", f.tex.Style.PostScript, g.Name, g.Rune)
			}
		}
		if lost == 0 {
			t.Errorf("%s: every glyph is reachable, the rule for the Latin letters below %U is not needed", f.tex.Style.PostScript, tex.MonoFirstFurther)
		}
		n := 0
		for _, e := range tex.MonoFurther(f.tex.Glyphs) {
			for _, s := range e.Slots {
				if s.Rune != 0 {
					n++
				}
			}
		}
		t.Logf("%s: %d further characters in %d families, %d glyphs below %U unreachable",
			f.tex.Style.PostScript, n, len(tex.MonoFurther(f.tex.Glyphs)), lost, tex.MonoFirstFurther)
	}
}

// leanBlock is a few lines of code with Greek letters, arrows, quantifiers,
// relations, subscripts and superscripts, double-struck letters, and a table
// drawn with box-drawing characters.
const leanBlock = `theorem add.comm (α : Type) (a b : ℕ) : a + b = b + a := by
  λ x ↦ ∀ y ∈ ℝ, x₁ ≤ y² ∧ x ≠ y → ∃ z, z ⊆ α
  ⟨a, b⟩ ⊢ a ≈ b ↔ b ← a ∘ c ∨ ∞
┌───────┬───────┐
│ x     │ λ → ∀ │
├───────┼───────┤
│ ℕ     │ ℝ ∞   │
└───────┴───────┘
`

// monoShapes are the four fonts of the monospaced family as switches of
// LaTeX: the opening and the closing of a group.
var monoShapes = [][2]string{
	{`{\ttfamily`, `}`}, {`{\ttfamily\bfseries`, `}`},
	{`{\ttfamily\itshape`, `}`}, {`{\ttfamily\bfseries\itshape`, `}`},
}

// typesetRuns runs the engine runs times over the document src in a new
// directory, against the shared tree, and returns the directory, which holds
// doc.pdf and the log of the last run, doc.log.  Errors of TeX do not fail
// the test.
func typesetRuns(t *testing.T, engine, src string, runs int) string {
	t.Helper()
	tool := needTool(t, engine)
	tree := sharedTree(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "doc.tex"), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	for range runs {
		cmd := exec.Command(tool, "-interaction=nonstopmode", "doc.tex")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "TEXMFHOME="+tree, "TEXMFAUXTREES=") // an installed tree must not shadow the generated one
		cmd.Run()
	}
	if _, err := os.Stat(filepath.Join(dir, "doc.pdf")); err != nil {
		log, _ := os.ReadFile(filepath.Join(dir, "doc.log"))
		t.Fatalf("no PDF file: %s", log)
	}
	return dir
}

// logOf returns the log of the run in dir with the line breaks which TeX
// inserts removed.
func logOf(t *testing.T, dir string) string {
	t.Helper()
	log, err := os.ReadFile(filepath.Join(dir, "doc.log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(bytes.ReplaceAll(log, []byte("\n"), nil))
}

// textOf returns the text of the PDF file in dir without white space.
func textOf(t *testing.T, dir string) string {
	t.Helper()
	text, err := exec.Command(needTool(t, "pdftotext"), "-enc", "UTF-8", filepath.Join(dir, "doc.pdf"), "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(text)), "")
}

// fontNames returns the names of the fonts of the PDF file in dir without the
// prefix of the subset.
func fontNames(t *testing.T, dir string) []string {
	t.Helper()
	var names []string
	for font := range monoFontsOf(t, filepath.Join(dir, "doc.pdf")) {
		_, name, ok := strings.Cut(strings.TrimSuffix(font, "-Identity-H"), "+")
		if !ok {
			name = font
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// TestMonoFurtherCharacters typesets the block of leanBlock in \texttt and in
// a verbatim environment, in each of the four monospaced fonts, with pdfLaTeX:
// the log has no error, no missing character and no substitution of a font,
// the PDF file embeds the four monospaced fonts and no other font, and the
// text of the PDF file is the text of the document.
func TestMonoFurtherCharacters(t *testing.T) {
	t.Parallel()
	monos := needMonos(t)
	needTool(t, "pdftotext")
	have := make(map[rune]bool)
	for _, g := range monos[0].tex.Glyphs {
		have[g.Rune] = true
	}
	for _, r := range leanBlock {
		if r != '\n' && r != ' ' && !have[r] {
			t.Fatalf("the test uses %U, which the monospaced font does not have", r)
		}
	}
	var body, want strings.Builder
	body.WriteString("\\documentclass{article}\\usepackage{bedern}\\pagestyle{empty}\n\\begin{document}\\tracinglostchars=3\n")
	for _, s := range monoShapes {
		for line := range strings.SplitSeq(strings.TrimSuffix(leanBlock, "\n"), "\n") {
			fmt.Fprintf(&body, "%s\\texttt{%s}%s\\par\n", s[0], strings.ReplaceAll(line, " ", "\\ "), s[1])
			want.WriteString(line)
		}
	}
	for _, s := range monoShapes {
		fmt.Fprintf(&body, "%s\\begin{verbatim}\n%s\\end{verbatim}%s\n", s[0], leanBlock, s[1])
		want.WriteString(leanBlock)
	}
	body.WriteString("\\end{document}\n")
	dir := typesetRuns(t, "pdflatex", body.String(), 1)
	log := logOf(t, dir)
	for _, bad := range []string{"! ", "Missing character", "Font Warning", "Font shape", "tried instead", "not available"} {
		if i := strings.Index(log, bad); i >= 0 {
			t.Errorf("the log says %q: %s", bad, log[i:min(len(log), i+200)])
		}
	}
	names := fontNames(t, dir)
	if !slices.Equal(names, []string{tex.MonoBold, tex.MonoBoldOblique, tex.MonoOblique, tex.MonoRegular}) {
		t.Errorf("the PDF file embeds the fonts %v", names)
	}
	if got, want := textOf(t, dir), strings.Join(strings.Fields(want.String()), ""); got != want {
		t.Errorf("the text of the PDF file is\n%s\nwant\n%s", got, want)
	}
}

// TestMonoFurtherEngines typesets some further characters in \texttt and in a
// verbatim environment with LuaLaTeX and XeLaTeX, which need no code of the
// package for them: the log has no missing character and the PDF file
// embeds Bedern fonts only.
func TestMonoFurtherEngines(t *testing.T) {
	t.Parallel()
	needMonos(t)
	needTool(t, "pdftotext")
	for _, engine := range []string{"lualatex", "xelatex"} {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()
			src := "\\documentclass{article}\\usepackage{bedern}\\pagestyle{empty}\n\\begin{document}\\tracinglostchars=3\n" +
				"\\texttt{λ x → ∀ y ∈ ℝ, x₁ ≤ y² ┌─┐}\n\\begin{verbatim}\n" + leanBlock + "\\end{verbatim}\n\\end{document}\n"
			dir := typesetRuns(t, engine, src, 1)
			if log := logOf(t, dir); strings.Contains(log, "Missing character") || strings.Contains(log, "\n! ") {
				t.Errorf("the log reports an error or a missing character")
			}
			for _, name := range fontNames(t, dir) {
				if !strings.HasPrefix(name, "Bedern") {
					t.Errorf("the PDF file embeds %s", name)
				}
			}
			want := strings.Join(strings.Fields("λx→∀y∈ℝ,x₁≤y²┌─┐"+leanBlock), "")
			if got := textOf(t, dir); !strings.Contains(got, want) {
				t.Errorf("the text of the PDF file is\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// unicodeErrors returns the messages of the errors of the log about a Unicode
// character which is not set up, one for each error, in order.
func unicodeErrors(log string) []string {
	return regexp.MustCompile(`! LaTeX Error: Unicode character \S+ \(U\+[0-9A-F]+\)\s*not set up for use with LaTeX\.`).FindAllString(log, -1)
}

// TestMonoFurtherOutside typesets further characters outside the monospaced
// family and in maths, with pdfLaTeX, with and without the package: an
// undefined character gives the error of LaTeX for a character which is not
// set up, as without the package, and a character which the document defined
// before or after loading the package, with \DeclareUnicodeCharacter or
// \newunicodechar, keeps its definition outside the monospaced family and is
// the glyph of the font inside it.
func TestMonoFurtherOutside(t *testing.T) {
	t.Parallel()
	needMonos(t)
	needTeXFile(t, "newunicodechar.sty")
	needTool(t, "pdftotext")
	const (
		before = "\\usepackage{newunicodechar}\\newunicodechar{∀}{\\textbf{FA}}\\DeclareUnicodeCharacter{2208}{\\textbf{IN}}\n"
		after  = "\\newunicodechar{∃}{\\textbf{EX}}\\DeclareUnicodeCharacter{2286}{\\textbf{SU}}\n"
	)
	// ℕ and ℝ are not defined
	body := "\\begin{document}\n" +
		"roman ℕ ∀ ∈ ∃ ⊆ ℝ.\\par $x ℕ y ∀ ∈ ∃ ⊆$\\par $\\mathtt{ℝ}$\\par \\textit{ℕ ∀}\\par\n"
	plain := "\\documentclass{article}\n" + before + after + body + "\\end{document}\n"
	with := "\\documentclass{article}\n" + before + "\\usepackage{bedern}\n" + after + body +
		"\\texttt{ℕ ∀ ∈ ∃ ⊆ ℝ}\\par \\texttt{\\textit{ℕ ∀}}\n\\end{document}\n"
	base := typesetRuns(t, "pdflatex", plain, 1)
	dir := typesetRuns(t, "pdflatex", with, 1)
	baseErrors, errors := unicodeErrors(logOf(t, base)), unicodeErrors(logOf(t, dir))
	// three roman or maths uses of two undefined characters: roman ℕ, ℝ,
	// \textit{ℕ}, and in maths ℕ and \mathtt{ℝ}
	if len(baseErrors) != 5 || !slices.Equal(baseErrors, errors) {
		t.Errorf("errors without the package:\n%q\nwith the package:\n%q", baseErrors, errors)
	}
	text := textOf(t, dir)
	for _, want := range []string{"FA", "IN", "EX", "SU"} {
		if !strings.Contains(text, want) {
			t.Errorf("the definition %s of a character is not used outside the monospaced font", want)
		}
	}
	// inside the monospaced family, the glyphs of the font
	if !strings.Contains(text, "ℕ∀∈∃⊆ℝ") || !strings.Contains(text, "ℕ∀") {
		t.Errorf("the text lacks the characters in the monospaced family: %s", text)
	}
	if n := strings.Count(text, "FA"); n != 3 {
		t.Errorf("the definition of ∀ is used %d times, want 3", n)
	}
}

// TestMonoFurtherHeading sets a further character in \texttt in a section
// title, with the table of contents, in two runs of pdfLaTeX: the characters
// are in the title, the table of contents and the file of it, there is no
// error, and every font is a font of Bedern.
func TestMonoFurtherHeading(t *testing.T) {
	t.Parallel()
	needMonos(t)
	needTool(t, "pdftotext")
	src := "\\documentclass{article}\\usepackage{bedern}\\usepackage{fancyhdr}\\pagestyle{fancy}\n\\begin{document}\\tracinglostchars=3\n" +
		"\\tableofcontents\n\\section{The type \\texttt{λ → ℕ}}\n\\markright{\\texttt{∀ ℝ}}\n" +
		"\\texttt{x₁ ≤ y}\n\\end{document}\n"
	dir := typesetRuns(t, "pdflatex", src, 2)
	log := logOf(t, dir)
	if strings.Contains(log, "\n! ") || strings.Contains(log, "Missing character") {
		t.Error("the log reports an error or a missing character")
	}
	toc, err := os.ReadFile(filepath.Join(dir, "doc.toc"))
	if err != nil || !strings.Contains(string(toc), "\\texttt") || !strings.Contains(string(toc), "λ → ℕ") {
		t.Errorf("the table of contents is %q, %v", toc, err)
	}
	if n := strings.Count(textOf(t, dir), "λ→ℕ"); n != 2 {
		t.Errorf("the title is %d times in the text, want 2", n)
	}
	for _, name := range fontNames(t, dir) {
		if !strings.HasPrefix(name, "Bedern") {
			t.Errorf("the PDF file embeds %s", name)
		}
	}
}

// TestMonoFurtherOptions loads the package with the option nomono and with
// the option nomath under pdfLaTeX: with nomono the family of \texttt, the
// characters and \mathtt are those of LaTeX, which has an error for a
// character which is not set up; with nomath \mathtt stays as it was and the
// monospaced family is Bedern's.
func TestMonoFurtherOptions(t *testing.T) {
	t.Parallel()
	needMonos(t)
	body := "\\begin{document}\\tracinglostchars=1\n\\texttt{ℕ} $\\mathtt{A}$\n\\end{document}\n"
	for _, c := range []struct {
		option         string
		mono, mathMono bool
		errors         int
	}{{"[nomono]", false, false, 1}, {"[nomath]", true, false, 0}, {"", true, true, 0}} {
		t.Run("pdflatex"+c.option, func(t *testing.T) {
			t.Parallel()
			dir := typesetRuns(t, "pdflatex", "\\documentclass{article}\\usepackage"+c.option+"{bedern}\n"+body, 1)
			log := logOf(t, dir)
			if n := len(unicodeErrors(log)); n != c.errors {
				t.Errorf("%d errors about a character which is not set up, want %d", n, c.errors)
			}
			if strings.Contains(log, "bedernmono") != c.mono {
				t.Errorf("the log has bedernmono: %t, want %t", !c.mono, c.mono)
			}
			names := fontNames(t, dir)
			hasMono := slices.Contains(names, tex.MonoRegular)
			// with nomath the symbol A of \mathtt is set in the font of LaTeX
			hasCM := slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "CMTT") })
			if hasMono != c.mono || hasCM == c.mathMono {
				t.Errorf("the fonts are %v: Bedern Mono %t, Computer Modern typewriter %t", names, hasMono, hasCM)
			}
		})
	}
}

// TestMathtt sets \mathtt{A\Gamma 1} in the normal and in the bold version of
// mathematics with pdfLaTeX, where the fonts are Bedern Mono Regular and
// Bold, \mathtt{Ax1} with LuaLaTeX and XeLaTeX, where the text font of the
// monospaced family is used and the bold version has the bold font, and the
// typewriter font of plain TeX in mathematics.
func TestMathtt(t *testing.T) {
	t.Parallel()
	needMonos(t)
	pdftotext := needTool(t, "pdftotext")
	for _, c := range []struct {
		engine, formula string
		bold            bool
		text            string
	}{
		{"pdflatex", `\mathtt{A\Gamma 1}`, false, "AΓ1"},
		{"pdflatex", `\mathtt{A\Gamma 1}`, true, "AΓ1"},
		{"pdflatex", `\mathtt{\Gamma\Delta\Theta\Lambda\Xi\Pi\Sigma\Upsilon\Phi\Psi\Omega}`, false, "ΓΔΘΛΞΠΣΥΦΨΩ"},
		{"lualatex", `\mathtt{A\Gamma 1}`, false, "AΓ1"},
		{"lualatex", `\mathtt{A\Gamma 1}`, true, "AΓ1"},
		{"lualatex", `\mathtt{\Gamma\Delta\Theta\Lambda\Xi\Pi\Sigma\Upsilon\Phi\Psi\Omega}`, false, "ΓΔΘΛΞΠΣΥΦΨΩ"},
		{"lualatex", `\mathtt{\Gamma\Delta\Theta\Lambda\Xi\Pi\Sigma\Upsilon\Phi\Psi\Omega}`, true, "ΓΔΘΛΞΠΣΥΦΨΩ"},
		{"xelatex", `\mathtt{A\Gamma 1}`, false, "AΓ1"},
		{"xelatex", `\mathtt{A\Gamma 1}`, true, "AΓ1"},
	} {
		name := c.engine + "/" + c.formula
		want := []string{tex.MonoRegular}
		if c.bold {
			name += "/bold"
			want = []string{tex.MonoBold}
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bold := ""
			if c.bold {
				bold = `\boldmath`
			}
			dir := typesetRuns(t, c.engine, `\documentclass{article}\usepackage{bedern}\pagestyle{empty}`+"\n"+
				`\begin{document}\tracinglostchars=1 `+bold+`$`+c.formula+`$\end{document}`+"\n", 1)
			if log := logOf(t, dir); strings.Contains(log, "Missing character") || strings.Contains(log, "\n! ") {
				t.Error("the log reports an error or a missing character")
			}
			if got := fontNames(t, dir); !slices.Equal(got, want) {
				t.Errorf("the fonts are %v, want %v", got, want)
			}
			out, err := exec.Command(pdftotext, "-enc", "UTF-8", filepath.Join(dir, "doc.pdf"), "-").Output()
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(strings.Fields(string(out)), ""); got != c.text {
				t.Errorf("the text is %q, want %q", got, c.text)
			}
		})
	}
	t.Run("pdftex", func(t *testing.T) {
		t.Parallel()
		pdftex := needTool(t, "pdftex")
		out, log, ok := compile(t, t.TempDir(), sharedTree(t), pdftex, "plain",
			"\\input bedern \\tracinglostchars=1 \\message{[\\fontname\\textfont\\ttfam]}$\\tt Ax1$ \\bye\n")
		if !ok {
			return
		}
		if !bytes.Contains(log, []byte("[bedernmono-regular-ot1]")) || bytes.Contains(log, []byte("Missing character")) {
			t.Errorf("the log has no font of the typewriter family in mathematics: %s", log)
		}
		if !bytes.Contains(bytes.ReplaceAll(out, []byte("\n"), nil), []byte("BedernMono-Regular.pfb>")) {
			t.Error("the output does not name BedernMono-Regular.pfb")
		}
	})
}

// TestMathAlphabets typesets \mathrm and \mathsf with capital Greek letters
// under LuaLaTeX and XeLaTeX, in the regular and the bold version of
// mathematics: no character is missing, the text is the text of the formulas,
// and \mathrm sets no font other than Bedern.
func TestMathAlphabets(t *testing.T) {
	t.Parallel()
	needMonos(t)
	pdftotext := needTool(t, "pdftotext")
	pdffonts := needTool(t, "pdffonts")
	const greek = `\Gamma\Delta\Theta\Lambda\Xi\Pi\Sigma\Upsilon\Phi\Psi\Omega`
	for _, engine := range []string{"lualatex", "xelatex"} {
		for _, bold := range []bool{false, true} {
			name := engine
			version := ""
			if bold {
				name += "/bold"
				version = `\boldmath`
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				dir := typesetRuns(t, engine, `\documentclass{article}\usepackage{bedern}\pagestyle{empty}`+"\n"+
					`\begin{document}\tracinglostchars=1 `+version+`$\mathrm{A`+greek+`1}$\par$\mathsf{A`+greek+`1}$\end{document}`+"\n", 1)
				if log := logOf(t, dir); strings.Contains(log, "Missing character") || strings.Contains(log, "\n! ") {
					t.Error("the log reports an error or a missing character")
				}
				out, err := exec.Command(pdftotext, "-enc", "UTF-8", filepath.Join(dir, "doc.pdf"), "-").Output()
				if err != nil {
					t.Fatal(err)
				}
				want := "A" + "ΓΔΘΛΞΠΣΥΦΨΩ" + "1"
				if got := strings.Join(strings.Fields(string(out)), ""); got != want+want {
					t.Errorf("the text is %q, want %q", got, want+want)
				}
				fonts, err := exec.Command(pdffonts, filepath.Join(dir, "doc.pdf")).Output()
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(fonts, []byte("CMR")) || bytes.Contains(fonts, []byte("LMRoman")) {
					t.Errorf("\\mathrm sets a font other than Bedern:\n%s", fonts)
				}
			})
		}
	}
}
