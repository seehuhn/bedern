// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

// Command bedern generates the Bedern fonts.
//
// Usage:
//
//	bedern [-o DIR] [-tex TREE] [-font NAME] [-nokern]
//	bedern -private-use
//
// The command writes the font files Bedern-Regular.otf, Bedern-Bold.otf,
// Bedern-BoldItalic.otf, Bedern-Italic.otf and BedernMath-Regular.otf, the file
// bedern-math-ranges.tex and the licence OFL.txt into the directory DIR, which
// is the current directory by default.
// BedernMath-Regular.otf is the mathematics font for unicode-math, and
// bedern-math-ranges.tex defines the list of its code points for the option
// range of \setmathfont and the command \setBedernMath, which loads the font
// with that list.  If the environment variable SOURCE_DATE_EPOCH holds a time in
// seconds since 1970, the fonts carry that time instead of the time of the
// run, and the unique identifier of each font ends in the date of that time;
// otherwise the unique identifier is the full name and the version.
//
// With -font the command builds only the font NAME, which is regular, bold,
// italic, bolditalic or math, and writes only its file (with math, also
// bedern-math-ranges.tex); the default is all, which builds everything.
// With -nokern the text fonts are built without the feature kern.  -font and
// -nokern do not go with -tex.
//
// With -tex the command also writes the files with which pdfTeX uses the
// fonts, below the directory TREE in the layout of the TeX Directory
// Structure: the fonts in the PFB format and as OpenType fonts, the metric
// files of the encodings T1 and TS1, the encoding files, the map file, the
// font definition files, which declare the shapes n, sl and it (in the series
// m and b), and the
// package bedern for LaTeX, the macro file
// bedern.tex for plain TeX, the mappings of the glyphs to Unicode and the
// licence; and for mathematics BedernMath-Regular.otf, bedern-math-ranges.tex,
// the fonts of the encodings OT1, OML, OMS and OMX over the font program
// BedernMath-Regular.pfb and the fonts of OT1, OML and OMS over
// BedernMath-Bold.pfb, with their metric, encoding and font definition
// files, and the metric files of Bedern Italic and Bedern Bold Italic in
// the variant of OT1 for \mathit, whose PFB files then hold the italic Greek
// capitals of Bedern Math.
//
// With -private-use the command writes no files and prints the table of the
// glyphs in the Private Use Area: one line for each glyph with the code
// point, the glyph name, the TeX command which selects the glyph and a
// description, separated by tabs.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"seehuhn.de/go/bedern/internal/build"
	bedern "seehuhn.de/go/bedern/internal/font"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/kern"
	"seehuhn.de/go/bedern/internal/tex"
	"seehuhn.de/go/sfnt"
)

// A fontSpec is one font of the family: the name of its file, its parameters,
// its style and its series in LaTeX.  The glyphs of a font with asm set are
// those of the italic or the bold italic (assembly), with their own kerning;
// the parameters are then those of that kerning.
type fontSpec struct {
	name   string // the name for the option -font
	file   string
	params func() design.Params
	style  func() design.Style
	series string
	asm    func() assembly.Params
}

// italic says whether the glyphs of the font are put together by assembly.
func (f fontSpec) italic() bool { return f.asm != nil }

// fonts lists the fonts which the command writes.
var fonts = []fontSpec{
	{"regular", "Bedern-Regular.otf", design.Regular, design.RegularStyle, "m", nil},
	{"bold", "Bedern-Bold.otf", design.Bold, design.BoldStyle, "b", nil},
	{"italic", assembly.File, assembly.Kerning, design.ItalicStyle, "m", assembly.Default},
	{"bolditalic", assembly.BoldFile, assembly.BoldKerning, assembly.BoldStyle, "b", assembly.Bold},
}

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), "usage: bedern [-o DIR] [-tex TREE] [-font NAME] [-nokern]\n       bedern -private-use\n")
	flag.PrintDefaults()
}

func main() {
	dir := flag.String("o", ".", "write the font files into `DIR`")
	tree := flag.String("tex", "", "write the files for TeX below `TREE`")
	only := flag.String("font", "all", "build only the font `NAME`: regular, bold, italic, bolditalic or math; all builds every font")
	nokern := flag.Bool("nokern", false, "build the text fonts without the feature kern")
	table := flag.Bool("private-use", false, "print the table of the glyphs in the Private Use Area and write no files")
	flag.Usage = usage
	flag.Parse()
	log.SetFlags(0)
	log.SetPrefix("bedern: ")
	if flag.NArg() > 0 {
		usage()
		os.Exit(2)
	}
	if *table {
		if err := glyphs.WritePrivateUse(os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	epoch := os.Getenv("SOURCE_DATE_EPOCH")
	now, err := build.SourceDate(epoch, time.Now())
	if err != nil {
		log.Print(err)
		os.Exit(2)
	}
	if *only != "all" && *only != "math" && !slices.ContainsFunc(fonts, func(f fontSpec) bool { return f.name == *only }) {
		log.Printf("unknown font %q", *only)
		os.Exit(2)
	}
	if *tree != "" && (*only != "all" || *nokern) {
		log.Print("-tex does not go with -font or -nokern")
		os.Exit(2)
	}
	if err := run(*dir, *tree, *only, *nokern, now, epoch != ""); err != nil {
		log.Fatal(err)
	}
}

// run writes the font files and the licence into dir and, if tree is not
// empty, the files for TeX below tree.  If dated is false, the unique
// identifiers carry no date.
func run(dir, tree, only string, noKern bool, now time.Time, dated bool) error {
	if only != "all" {
		return runOne(dir, only, noKern, now, dated)
	}
	if noKern {
		names := []string{"math"}
		for _, f := range fonts {
			names = append(names, f.name)
		}
		for _, name := range names {
			if err := runOne(dir, name, true, now, dated); err != nil {
				return err
			}
		}
		return writeFiles(dir, map[string][]byte{bedern.LicenseFile: []byte(bedern.OFL)})
	}
	var (
		math    *renderedMath
		mathErr error
		wg      sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		math, mathErr = renderMath(now, dated, tree != "")
	}()
	out, err := renderAll(now, dated, tree != "")
	wg.Wait()
	if err != nil {
		return err
	}
	if mathErr != nil {
		return mathErr
	}
	return write(dir, tree, out, math, now)
}

// runOne writes the file of the single font named only, and for math also
// the file of its ranges, into dir.
func runOne(dir, only string, noKern bool, now time.Time, dated bool) error {
	if only == "math" {
		math, err := renderMath(now, dated, false)
		if err != nil {
			return err
		}
		return writeFiles(dir, math.files)
	}
	for _, f := range fonts {
		if f.name != only {
			continue
		}
		r, err := render(f, now, dated, false, noKern)
		if err != nil {
			return fmt.Errorf("%s: %w", f.file, err)
		}
		return writeFiles(dir, map[string][]byte{f.file: r.otf})
	}
	return fmt.Errorf("no font %q", only)
}

// renderAll builds the fonts side by side, with the PFB files if withPFB is
// set.
func renderAll(now time.Time, dated, withPFB bool) ([]*rendered, error) {
	out := make([]*rendered, len(fonts))
	errs := make([]error, len(fonts))
	var wg sync.WaitGroup
	for i, f := range fonts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i], errs[i] = render(f, now, dated, withPFB, false)
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fonts[i].file, err)
		}
	}
	return out, nil
}

// write writes the font files, the files of the mathematics font, if math is
// not nil, and the licence into dir and, if tree is not empty, the files for
// TeX below tree.
func write(dir, tree string, out []*rendered, math *renderedMath, now time.Time) error {
	files := map[string][]byte{bedern.LicenseFile: []byte(bedern.OFL)}
	if math != nil {
		maps.Copy(files, math.files)
	}
	for i, f := range fonts {
		files[f.file] = out[i].otf
	}
	if err := writeFiles(dir, files); err != nil {
		return err
	}
	if tree == "" {
		return nil
	}
	files, _, err := texFiles(out, math, now)
	if err != nil {
		return err
	}
	return writeFiles(tree, files)
}

// writeFiles writes the files, whose names are paths with slashes, below dir.
func writeFiles(dir string, files map[string][]byte) error {
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o666); err != nil {
			return err
		}
	}
	return nil
}

// texFiles returns the files for TeX of the rendered fonts and, if math is
// not nil, of the fonts of mathematics, as a map from the path of each file
// in the tree to its content, and the reports on the metric files of the
// text fonts.  With the fonts of mathematics, the font program of each
// italic also carries the italic Greek capitals of Bedern Math of its weight
// (tex.MathItalicCapitals), which its metric file of tex.OT1Italic encodes.
func texFiles(out []*rendered, math *renderedMath, now time.Time) (map[string][]byte, []tex.Report, error) {
	var (
		tf     []*tex.Font
		params []design.Params
		kerns  []tex.KernFunc
	)
	for i, f := range fonts {
		t := &tex.Font{Style: f.style(), Series: f.series, Glyphs: out[i].tex}
		kern := out[i].kern.Kern
		if f.italic() {
			t.Angle, t.Correction = f.asm().Slant(), assembly.TeXItalicCorrection
			if math != nil {
				gs := math.glyphs
				if f.series == "b" {
					gs = math.bold
				}
				t.Glyphs = append(slices.Clone(t.Glyphs), tex.MathItalicCapitals(gs)...)
				n := len(out[i].tex)
				kern = func(a, b int) int {
					if a >= n || b >= n {
						return 0
					}
					return out[i].kern.Kern(a, b)
				}
			}
		}
		tf = append(tf, t)
		params = append(params, out[i].params)
		kerns = append(kerns, kern)
	}
	files, reports, err := tex.Files(tf, params, kerns, now)
	if err != nil {
		return nil, nil, err
	}
	for i, f := range fonts {
		files[tex.DirOpenType+"/"+f.file] = out[i].otf
		pfb := out[i].pfb
		if len(tf[i].Glyphs) != len(out[i].tex) {
			if pfb, err = build.PFB(out[i].params, f.style(), tf[i].Glyphs, now); err != nil {
				return nil, nil, fmt.Errorf("%s: %w", tf[i].PFB(), err)
			}
		}
		files[tex.DirPFB+"/"+tf[i].PFB()] = pfb
	}
	files[tex.DirDoc+"/"+bedern.LicenseFile] = []byte(bedern.OFL)
	if math != nil {
		if err := mathTeXFiles(files, tf, out, math, now); err != nil {
			return nil, nil, err
		}
	}
	return files, reports, nil
}

// mathTeXFiles adds the files of the fonts of mathematics for TeX to files:
// those of tex.AddMath, the font programs of the regular and of the bold,
// the OpenType font and the file of its ranges.  The fonts of mathematics
// take the glyphs and the kerns of the regular, or of the bold, where Bedern
// Math lacks a glyph of OT1.  tf are the text fonts for TeX.
func mathTeXFiles(files map[string][]byte, tf []*tex.Font, out []*rendered, math *renderedMath, now time.Time) error {
	var ms []*tex.MathFonts
	for i, f := range fonts {
		if f.italic() {
			continue
		}
		reg := out[i]
		var kern tex.KernFunc
		if reg.kern != nil {
			kern = reg.kern.Kern
		}
		var (
			mf  *tex.MathFonts
			err error
		)
		switch f.series {
		case "m":
			mf, err = tex.NewMathFonts(reg.params, math.glyphs, reg.tex, kern)
		case "b":
			if math.bold == nil {
				continue
			}
			mf, err = tex.NewBoldMathFonts(reg.params, math.bold, reg.tex, kern)
		}
		if err != nil {
			return err
		}
		pfb, err := build.PFB(reg.params, mf.Style(), mf.Glyphs, now)
		if err != nil {
			return fmt.Errorf("%s: %w", mf.PFB(), err)
		}
		files[tex.DirPFB+"/"+mf.PFB()] = pfb
		ms = append(ms, mf)
	}
	if err := tex.AddMath(files, tf, ms, now); err != nil {
		return err
	}
	files[tex.DirOpenType+"/"+mathfont.File] = math.files[mathfont.File]
	files[tex.DirLaTeX+"/"+mathfont.RangesFile] = math.files[mathfont.RangesFile]
	return nil
}

// mathGlyphs returns the glyphs of Bedern Math.  Tests replace it by a
// function which shares the builds.
var mathGlyphs = mathfont.Glyphs

// renderedMath holds what is built for Bedern Math: the font file and the file
// of the ranges of its code points, by name, the glyphs and, if they are
// built, the glyphs of the bold.
type renderedMath struct {
	files  map[string][]byte
	glyphs []mathfont.Glyph
	bold   []mathfont.Glyph
}

// renderMath builds Bedern Math, and its glyphs for the bold if bold is set.
// If dated is false, the unique identifier carries no date.
func renderMath(now time.Time, dated, bold bool) (*renderedMath, error) {
	var (
		boldGlyphs []mathfont.Glyph
		boldErr    error
		wg         sync.WaitGroup
	)
	if bold {
		wg.Add(1)
		go func() {
			defer wg.Done()
			boldGlyphs, boldErr = mathGlyphs(design.Bold())
		}()
	}
	p := design.Regular()
	gs, err := mathGlyphs(p)
	wg.Wait()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", mathfont.File, err)
	}
	if boldErr != nil {
		return nil, fmt.Errorf("the bold of %s: %w", mathfont.File, boldErr)
	}
	font, err := mathfont.Font(p, gs, now)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", mathfont.File, err)
	}
	var buf bytes.Buffer
	if _, err := build.Write(&buf, font); err != nil {
		return nil, fmt.Errorf("%s: %w", mathfont.File, err)
	}
	otf := buf.Bytes()
	if !dated {
		if otf, err = build.Undated(otf); err != nil {
			return nil, fmt.Errorf("%s: %w", mathfont.File, err)
		}
	}
	var ranges bytes.Buffer
	ranges.WriteString(tex.Header("%", mathfont.RangesFile, "the code points of Bedern Math for unicode-math"))
	if err := mathfont.WriteRanges(&ranges, gs); err != nil {
		return nil, fmt.Errorf("%s: %w", mathfont.RangesFile, err)
	}
	files := map[string][]byte{mathfont.File: otf, mathfont.RangesFile: ranges.Bytes()}
	return &renderedMath{files: files, glyphs: gs, bold: boldGlyphs}, nil
}

// glyphSet returns the glyphs of a parameter set.  Tests replace it by a
// function which shares the builds.
var glyphSet = glyphs.Set

// A rendered font holds what is built for one font: the OpenType file, the
// PFB file if it is asked for, and the parameters, the glyphs and the kerns
// from which they are made.
type rendered struct {
	otf, pfb []byte
	params   design.Params
	glyphs   []glyphs.Glyph
	kern     *kern.Table

	// tex holds the glyphs as the files for TeX need them (tex.ForTeX).
	tex []glyphs.Glyph
}

// render builds the font f, with the PFB file if withPFB is set.  If dated
// is false, the unique identifier carries no date.  If noKern is set, the
// font has no kerning.
func render(f fontSpec, now time.Time, dated, withPFB, noKern bool) (*rendered, error) {
	p := f.params()
	r := &rendered{params: p}
	var (
		font *sfnt.Font
		err  error
	)
	if f.italic() {
		ip := f.asm()
		if r.glyphs, err = assembly.Table(ip); err != nil {
			return nil, err
		}
		if !noKern {
			r.kern = ip.KernTable(r.glyphs)
		}
		if font, err = assembly.FontOf(ip, r.glyphs, r.kern, now); err != nil {
			return nil, err
		}
	} else {
		r.glyphs = glyphSet(p)
		if !noKern {
			r.kern = kern.Compute(p, r.glyphs)
		}
		if font, err = build.FontWith(p, f.style(), r.glyphs, now, build.Options{Kern: r.kern, NoKern: noKern}); err != nil {
			return nil, err
		}
	}
	r.tex = tex.ForTeX(p, r.glyphs)
	var buf bytes.Buffer
	if _, err := build.Write(&buf, font); err != nil {
		return nil, err
	}
	r.otf = buf.Bytes()
	if !dated {
		if r.otf, err = build.Undated(r.otf); err != nil {
			return nil, err
		}
	}
	if withPFB {
		if r.pfb, err = build.PFB(p, f.style(), r.tex, now); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// renderFont builds the font f and writes its bytes to w.  If dated is
// false, the unique identifier carries no date.
func renderFont(w io.Writer, f fontSpec, now time.Time, dated bool) error {
	r, err := render(f, now, dated, false, false)
	if err != nil {
		return err
	}
	_, err = w.Write(r.otf)
	return err
}
