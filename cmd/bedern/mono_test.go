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
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/font/mono"
	"seehuhn.de/go/bedern/internal/tex"
	"seehuhn.de/go/bedern/internal/tfm"
)

// needMonos returns the monospaced fonts of the full tier, with their files
// for TeX, which the tests share (see ran), and skips the test in the routine
// tier, which does not place their glyphs.
func needMonos(t *testing.T) []*renderedMono {
	t.Helper()
	if testing.Short() {
		t.Skip("places the glyphs of the monospaced fonts")
	}
	return ran(t).monos
}

// TestMonoNames requires the names of the fonts which the package sets under
// LuaLaTeX and XeLaTeX to be the names of the files of the fonts.
func TestMonoNames(t *testing.T) {
	t.Parallel()
	names := []string{tex.MonoRegular, tex.MonoBold, tex.MonoOblique, tex.MonoBoldOblique}
	for i, m := range monoFonts {
		if want := names[i] + ".otf"; m.file != want {
			t.Errorf("the font %s is in the file %s, the package sets %s", m.name, m.file, want)
		}
	}
	for i, f := range ran(t).monos {
		if f.tex.Style.PostScript != names[i] {
			t.Errorf("the PostScript name %s differs from %s", f.tex.Style.PostScript, names[i])
		}
	}
}

// TestMonoMetrics reads the metric files of the monospaced fonts back: they
// are free of findings, every character is the advance of the cell wide, no
// character has a ligature or a kern, the interword space is the advance of
// the space without stretch and shrink, the slant parameter is that of the
// font and the face byte names its weight and slope.
func TestMonoMetrics(t *testing.T) {
	t.Parallel()
	monos := needMonos(t)
	r := ran(t)
	fix := func(v float64) tfm.Fix { return tfm.FixFromFloat(v / 1000) }
	for _, f := range monos {
		cell := 0.0
		for _, g := range f.tex.Glyphs {
			if g.Name == "space" {
				cell = g.Advance
			}
		}
		for _, e := range tex.Encodings {
			name := tex.DirTFM + "/" + f.tex.TFM(e) + ".tfm"
			file, err := tfm.Read(bytes.NewReader(r.tree[name]))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, finding := range file.Check() {
				t.Errorf("%s: %s", name, finding.Text)
			}
			index, _ := e.Resolve(f.tex.Glyphs)
			chars := 0
			for c, i := range index {
				if file.Exists(c) != (i >= 0) {
					t.Errorf("%s: the character %#02x exists: %t, its glyph: %t", name, c, file.Exists(c), i >= 0)
				}
				if i < 0 {
					continue
				}
				chars++
				if got, want := file.CharWidth(c), fix(f.tex.Glyphs[i].Advance); got != want {
					t.Errorf("%s: width of %s is %v, want %v", name, f.tex.Glyphs[i].Name, got, want)
				}
				if prog := file.Program(c); len(prog) > 0 {
					t.Errorf("%s: %s has a ligature and kern program of %d steps", name, f.tex.Glyphs[i].Name, len(prog))
				}
			}
			if chars == 0 {
				t.Errorf("%s has no characters", name)
			}
			if _, ok := file.BoundaryChar(); ok {
				t.Errorf("%s has a boundary character", name)
			}
			if len(file.Param) != 16 {
				t.Fatalf("%s: %d parameters", name, len(file.Param))
			}
			slant := tfm.FixFromFloat(f.tex.Slant)
			for i, want := range map[int]tfm.Fix{0: slant, 1: fix(cell), 2: 0, 3: 0, 5: fix(1000), 6: fix(cell)} {
				if file.Param[i] != want {
					t.Errorf("%s: parameter %d is %v, want %v", name, i+1, file.Param[i], want)
				}
			}
		}
	}
}

// TestMonoCell requires every glyph of the monospaced fonts which has an
// advance to have the advance of the space.
func TestMonoCell(t *testing.T) {
	t.Parallel()
	for _, f := range needMonos(t) {
		cell := -1.0
		for _, g := range f.tex.Glyphs {
			if g.Name == "space" {
				cell = g.Advance
			}
		}
		if cell <= 0 {
			t.Fatalf("%s has no space", f.tex.Style.PostScript)
		}
		for _, g := range f.tex.Glyphs {
			if g.Advance != 0 && g.Advance != cell {
				t.Errorf("%s: the advance of %s is %v, that of the space %v", f.tex.Style.PostScript, g.Name, g.Advance, cell)
			}
		}
	}
}

// TestMonoConverters runs TFtoPL and PLtoTF on the metric files of the
// monospaced fonts: the PL text which TFtoPL writes is read by ReadPL, and
// PLtoTF gives back the bytes of the file.
func TestMonoConverters(t *testing.T) {
	t.Parallel()
	monos := needMonos(t)
	tftopl, pltotf := needTool(t, "tftopl"), needTool(t, "pltotf")
	r := ran(t)
	dir := t.TempDir()
	for _, f := range monos {
		for _, e := range tex.Encodings {
			name := tex.DirTFM + "/" + f.tex.TFM(e) + ".tfm"
			path := filepath.Join(dir, filepath.Base(name))
			if err := os.WriteFile(path, r.tree[name], 0o666); err != nil {
				t.Fatal(err)
			}
			var pl, msg bytes.Buffer
			cmd := exec.Command(tftopl, path)
			cmd.Stdout, cmd.Stderr = &pl, &msg
			if err := cmd.Run(); err != nil || msg.Len() > 0 {
				t.Errorf("%s: TFtoPL: %v %s", name, err, msg.String())
				continue
			}
			if _, err := tfm.ReadPL(bytes.NewReader(pl.Bytes())); err != nil {
				t.Errorf("%s: the PL text does not read: %v", name, err)
			}
			plPath, out := filepath.Join(dir, "in.pl"), filepath.Join(dir, "out.tfm")
			if err := os.WriteFile(plPath, pl.Bytes(), 0o666); err != nil {
				t.Fatal(err)
			}
			os.Remove(out)
			msg.Reset()
			cmd = exec.Command(pltotf, plPath, out)
			cmd.Stderr = &msg
			if err := cmd.Run(); err != nil || msg.Len() > 0 {
				t.Errorf("%s: PLtoTF: %v %s", name, err, msg.String())
				continue
			}
			back, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(back, r.tree[name]) {
				t.Errorf("%s: PLtoTF gives other bytes", name)
			}
		}
	}
}

// TestMonoFiles checks the files of the monospaced fonts in the tree: the
// OpenType files are those of the command otf, the map file has one line for
// each metric file, the oblique fonts are drawn slanted and not slanted by the
// map file, and the encoding files and the font definition files declare the
// family.
func TestMonoFiles(t *testing.T) {
	t.Parallel()
	monos := needMonos(t)
	r := ran(t)
	mapFile := string(r.tree[tex.DirMap+"/"+tex.MapFile])
	for _, f := range monos {
		if !bytes.HasPrefix(r.tree[tex.DirOpenType+"/"+f.spec.file], []byte("OTTO")) {
			t.Errorf("%s in the tree is no CFF font", f.spec.file)
		}
		if !bytes.Equal(r.tree[tex.DirOpenType+"/"+f.spec.file], f.otf) {
			t.Errorf("%s in the tree differs from the font", f.spec.file)
		}
		if len(r.tree[tex.DirPFB+"/"+f.tex.PFBName()]) == 0 {
			t.Errorf("no file %s", f.tex.PFBName())
		}
		for _, e := range tex.Encodings {
			if n := strings.Count(mapFile, "\n"+f.tex.TFM(e)+" "); n != 1 {
				t.Errorf("the map file has %d lines for %s", n, f.tex.TFM(e))
			}
		}
	}
	if strings.Contains(mapFile, "bedernmono") && strings.Contains(mapFile, "SlantFont \"BedernMono") {
		t.Error("the map file slants a monospaced font")
	}
	for _, e := range tex.Encodings {
		enc := string(r.tree[tex.DirEnc+"/"+tex.MonoEncFile(e)])
		if !strings.Contains(enc, "\n/"+tex.MonoVectorName(e)+" [") {
			t.Errorf("the encoding file of %s has the wrong vector name", e.Name)
		}
		if !strings.Contains(mapFile, "<"+tex.MonoEncFile(e)+" ") {
			t.Errorf("the map file does not use %s", tex.MonoEncFile(e))
		}
		fd := string(r.tree[tex.DirLaTeX+"/"+tex.MonoFDFile(e)])
		if !strings.Contains(fd, "{"+e.Name+"}{"+tex.MonoFamily+"}") {
			t.Errorf("%s does not declare the family", tex.MonoFDFile(e))
		}
	}
	for path, data := range r.tree {
		if strings.Contains(path, "mono") && !strings.HasSuffix(path, ".pfb") && !strings.HasSuffix(path, ".tfm") &&
			!strings.HasSuffix(path, ".otf") && !strings.Contains(string(data), "SPDX-License-Identifier: LPPL-1.3c") {
			t.Errorf("%s has no licence line", path)
		}
	}
	// the glyphs of the oblique fonts are drawn slanted
	for _, f := range monos {
		if f.tex.Style.Italic != (f.tex.Slant != 0) {
			t.Errorf("%s: the slant is %v", f.tex.Style.PostScript, f.tex.Slant)
		}
	}
	if len(monos) != len(monoFonts) || monos[0].tex.Style != mono.Style(mono.Default()) {
		t.Error("the fonts are not the monospaced fonts of the command")
	}
}

// monoDocument is the body of the documents which set the monospaced fonts:
// \texttt in the shapes and series, a verbatim environment and symbols of
// TS1.
const monoDocument = `\begin{document}\tracinglostchars=3
\texttt{make -j4 all, for (i = 0; i < n; i++) f(a[i]);}\par
\textbf{\texttt{Bold: make -j4 all}}\par
\textit{\texttt{Italic: make -j4 all}}\par
\texttt{\textsl{Slanted: make -j4 all}}\par
\texttt{\textbf{\textit{Bold italic: make -j4 all}}}\par
\texttt{Symbols \textcopyright\ \textdegree\ \textsterling\ \textbullet\ \texteuro\ \textregistered\ \textperthousand}\par
\begin{verbatim}
int main(void) {
  return x != y && p->q ? 1 : 0; /* -- << >> '' ,, */
}
!"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\]^_
` + "`" + `abcdefghijklmnopqrstuvwxyz{|}~
\end{verbatim}
\end{document}
`

// monoFontsOf returns the names of the fonts of the PDF file as pdffonts
// lists them, each with its marks of embedding and subsetting.
func monoFontsOf(t *testing.T, pdf string) map[string]string {
	t.Helper()
	out, err := exec.Command(needTool(t, "pdffonts"), pdf).Output()
	if err != nil {
		t.Fatal(err)
	}
	fonts := map[string]string{}
	for _, line := range strings.Split(string(out), "\n")[2:] {
		f := strings.Fields(line)
		if len(f) >= 5 {
			// the last five columns are emb, sub, uni and the two of the object
			fonts[f[0]] = f[len(f)-5] + " " + f[len(f)-4]
		}
	}
	return fonts
}

// substitution matches the notes and warnings in the log of LaTeX, whose
// lines are joined, about another font shape in use, a lost character and a
// font which does not load.
var substitution = regexp.MustCompile(`Font Warning|Font shape|tried instead|not available|Missing character|undefined|pdfTeX warning|not loadable`)

// TestMonoLaTeX typesets the document of monoDocument with each engine: the
// log has no missing character and no font substitution, the PDF file embeds
// the four monospaced fonts as subsets, and the text of the printable ASCII
// characters copies out as typed.
func TestMonoLaTeX(t *testing.T) {
	t.Parallel()
	needMonos(t)
	pdftotext := needTool(t, "pdftotext")
	for _, engine := range []string{"pdflatex", "lualatex", "xelatex"} {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()
			dir := typeset(t, engine, `\usepackage{bedern}`, monoDocument)
			log, err := os.ReadFile(filepath.Join(dir, "doc.log"))
			if err != nil {
				t.Fatal(err)
			}
			flat := bytes.ReplaceAll(log, []byte("\n"), nil)
			if m := substitution.Find(flat); m != nil {
				i := bytes.Index(flat, m)
				t.Errorf("the log says %q: %s", m, flat[i:min(len(flat), i+200)])
			}
			fonts := monoFontsOf(t, filepath.Join(dir, "doc.pdf"))
			for _, name := range []string{tex.MonoRegular, tex.MonoBold, tex.MonoOblique, tex.MonoBoldOblique} {
				found := false
				for font, marks := range fonts {
					if strings.HasSuffix(strings.TrimSuffix(font, "-Identity-H"), "+"+name) {
						found = true
						if marks != "yes yes" {
							t.Errorf("%s is not embedded as a subset: %s", font, marks)
						}
					}
				}
				if !found {
					t.Errorf("the PDF file does not embed %s: %v", name, fonts)
				}
			}
			text, err := exec.Command(pdftotext, filepath.Join(dir, "doc.pdf"), "-").Output()
			if err != nil {
				t.Fatal(err)
			}
			// the quotes of T1 stand at the positions of the ASCII quotes
			got := strings.NewReplacer("\u2019", "'", "\u2018", "`", "\u201d", "\"", "\u201c", "\"").Replace(string(text))
			got = strings.Join(strings.Fields(got), "")
			for _, want := range []string{
				"!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~",
				"return x != y && p->q ? 1 : 0; /* -- << >> '' ,, */",
				"make -j4 all, for (i = 0; i < n; i++) f(a[i]);",
			} {
				if !strings.Contains(got, strings.Join(strings.Fields(want), "")) {
					t.Errorf("the text does not hold %q", want)
				}
			}
		})
	}
}

// TestMonoOption loads the package with the option nomono: \ttdefault stays
// that of LaTeX and the PDF file holds no monospaced font of Bedern, and
// without the option \ttdefault is the monospaced family.
func TestMonoOption(t *testing.T) {
	t.Parallel()
	needMonos(t)
	for _, c := range []struct {
		option string
		tt     string
		mono   bool
	}{{"", tex.MonoFamily, true}, {"[nomono]", "cmtt", false}} {
		t.Run("pdflatex"+c.option, func(t *testing.T) {
			t.Parallel()
			dir := typeset(t, "pdflatex", `\usepackage`+c.option+`{bedern}`,
				`\begin{document}\tracinglostchars=3 \typeout{[tt \ttdefault]}\texttt{make -j4 all}\end{document}`+"\n")
			log, err := os.ReadFile(filepath.Join(dir, "doc.log"))
			if err != nil {
				t.Fatal(err)
			}
			if want := fmt.Sprintf("[tt %s]", c.tt); !bytes.Contains(log, []byte(want)) {
				t.Errorf("the log lacks %s", want)
			}
			has := false
			for font := range monoFontsOf(t, filepath.Join(dir, "doc.pdf")) {
				has = has || strings.Contains(font, "+BedernMono-")
			}
			if has != c.mono {
				t.Errorf("a font of Bedern Mono is in the PDF file: %t, want %t", has, c.mono)
			}
		})
	}
	t.Run("lualatex", func(t *testing.T) {
		t.Parallel()
		dir := typeset(t, "lualatex", `\usepackage[nomono]{bedern}`,
			`\begin{document}\tracinglostchars=3 \texttt{make -j4 all}\end{document}`+"\n")
		for font := range monoFontsOf(t, filepath.Join(dir, "doc.pdf")) {
			if strings.Contains(font, "+BedernMono-") {
				t.Errorf("the PDF file has %s, despite nomono", font)
			}
		}
	})
}
