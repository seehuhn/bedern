// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

// Command bedern generates the Bedern fonts.
//
// Usage:
//
//	bedern otf [-font NAME] [-nokern] [-store DIR] DIR
//	bedern tex [-store DIR] DIR
//	bedern private-use
//	bedern help [COMMAND]
//
// The command otf writes the font files Bedern-Regular.otf, Bedern-Bold.otf,
// Bedern-BoldItalic.otf, Bedern-Italic.otf, BedernMath-Regular.otf and
// BedernMath-Bold.otf, the fonts of the regular and of the bold for the
// optical sizes 5, 6, 7, 8, 9, 12 and 17 pt, Bedern5-Regular.otf to
// Bedern17-Regular.otf and Bedern5-Bold.otf to Bedern17-Bold.otf
// (Bedern-Regular.otf and Bedern-Bold.otf are the fonts for 10 pt, and each
// font of a size has the range of the sizes for which it is meant in its OS/2
// table), the monospaced fonts BedernMono-Regular.otf,
// BedernMono-Bold.otf, BedernMono-Oblique.otf and BedernMono-BoldOblique.otf,
// the file bedern-math-ranges.tex and the licence OFL.txt into the directory
// DIR.  BedernMath-Regular.otf is the mathematics font for
// unicode-math, BedernMath-Bold.otf its bold, and bedern-math-ranges.tex
// defines the list of the code points of the regular for the option range of
// \setmathfont and the command \setBedernMath, which loads the font with that
// list.  With -font the command builds only the font NAME, which is regular,
// bold, italic, bolditalic, math, mathbold, mono, monobold, monooblique,
// monoboldoblique, or the font of an optical size: regular, bold, italic or
// bolditalic followed by 5, 6, 7, 8, 9, 12 or 17 (regular5, bolditalic17),
// and writes only its file (with math, also
// bedern-math-ranges.tex); the default is all, which builds everything.  With
// -nokern the text fonts are built without the feature kern.  The glyphs of the
// monospaced fonts are placed by a search, which takes the factors of the
// table of fits of the program where the glyphs still draw as they did when
// it was written; at its end the command names the glyphs whose fits the
// table lacks.  With -store the command keeps the placed glyphs in the
// directory DIR and reuses them as long as the program is unchanged, and
// without -store it keeps nothing.  If a glyph of a monospaced font fails to
// build, the command fails and names the glyph.
//
// The command tex writes the files with which TeX uses the fonts below the
// directory DIR, in the layout of the TeX Directory Structure, and nothing
// outside it: the fonts in the PFB format and as OpenType fonts, with those of
// the four text fonts for the optical sizes (Bedern5-Regular,
// Bedern5-BoldItalic and so on, as the command otf writes them), the metric
// files of the encodings T1 and TS1, each also of the fonts for the sizes
// (bedern5-regular-t1, bedern5-bolditalic-t1 and so on), the encoding files,
// the map file, the font definition files, which declare the shapes n, sl and
// it (in the series m and b) and, for every shape of both series, name the
// font of each optical size for its range of sizes, the package bedern for
// LaTeX, the macro file bedern.tex for plain TeX, the mappings of the glyphs to
// Unicode and the licence; for the
// monospaced fonts the four OpenType files and PFB files, the metric files of
// T1 and TS1 without ligatures and kerns, the encoding files bedernmono-t1.enc
// and bedernmono-ts1.enc, lines of the map file and the font definition files
// t1bedernmono.fd and ts1bedernmono.fd of the family bedernmono, whose shapes
// sl and it are the oblique fonts and whose series b and bx are the bold
// fonts; metric files of the upright fonts in the encoding OT1 for \mathtt
// (bedernmono-regular-ot1 and bedernmono-bold-ot1, the encoding file
// bedernmono-ot1.enc and the font definition file ot1bedernmono.fd); metric
// files in the encoding U for the glyphs from U+0250 upwards which T1 and TS1
// do not hold, in the families bedernmonou1, bedernmonou2 and so on with 256
// glyphs each, with the encoding files bedernmono-u1.enc and so on, the font
// definition files ubedernmonou1.fd and so on and the file
// bedernmono-setup.tex of their code points; and for
// mathematics BedernMath-Regular.otf, BedernMath-Bold.otf,
// bedern-math-ranges.tex, the fonts of the encodings OT1, OML, OMS and OMX
// over each of the font programs BedernMath-Regular.pfb and
// BedernMath-Bold.pfb, with their
// metric, encoding and font definition files, and the metric files of Bedern
// Italic and Bedern Bold Italic in the variant of OT1 for \mathit, whose PFB
// files then hold the italic Greek capitals of Bedern Math.  The package
// bedern makes the monospaced family the family of \texttt under pdfLaTeX, and
// sets the fonts of BedernMono-Regular.otf with \setmonofont under LuaLaTeX and
// XeLaTeX, unless the option nomono is given; under pdfLaTeX the package also
// makes the further characters print in the monospaced family and sets
// \mathtt in the monospaced font; the macro file bedern.tex makes it the font
// of \tt.  The option -store has the meaning which it has for otf.
//
// If the environment variable SOURCE_DATE_EPOCH holds a time in seconds since
// 1970, the fonts carry that time instead of the time of the run, and the
// unique identifier of each font ends in the date of that time; otherwise the
// unique identifier is the full name and the version.
//
// The command private-use writes no files and prints the table of the glyphs
// in the Private Use Area: one line for each glyph with the code point, the
// glyph name, the TeX command which selects the glyph and a description,
// separated by tabs.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"seehuhn.de/go/bedern/internal/build"
	bedern "seehuhn.de/go/bedern/internal/font"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
	"seehuhn.de/go/bedern/internal/font/mathfont"
	"seehuhn.de/go/bedern/internal/font/mono"
	"seehuhn.de/go/bedern/internal/kern"
	"seehuhn.de/go/bedern/internal/opsz"
	"seehuhn.de/go/bedern/internal/tex"
	"seehuhn.de/go/sfnt"
	"seehuhn.de/go/sfnt/os2"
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

// A sizeSpec is a font of the regular, the bold, the italic or the bold
// italic, as bold and italic say, for one optical size: the name for the option -font, the design size in points and
// the range of the sizes in points for which the font is meant, from lower up
// to, but excluding, upper (zero for no limit).
type sizeSpec struct {
	name         string
	size         float64
	lower, upper float64
	bold, italic bool
}

// file returns the name of the file of the font.
func (s sizeSpec) file() string { return s.style().PostScript + ".otf" }

// style returns the style of the font.
func (s sizeSpec) style() design.Style {
	st := design.RegularStyle()
	switch {
	case s.bold && s.italic:
		st = assembly.BoldStyle()
	case s.italic:
		st = design.ItalicStyle()
	case s.bold:
		st = design.BoldStyle()
	}
	st.Family = fmt.Sprintf("Bedern %g", s.size)
	st.PostScript = fmt.Sprintf("Bedern%g-%s", s.size, strings.ReplaceAll(st.Subfamily, " ", ""))
	return st
}

// series returns the series of the font in LaTeX.
func (s sizeSpec) series() string {
	if s.bold {
		return "b"
	}
	return "m"
}

// opticalSize returns the range of the sizes of the font as the OS/2 table
// holds it, in twentieths of a point.
func (s sizeSpec) opticalSize() os2.OpticalSize {
	o := os2.OpticalSize{Lower: uint16(math.Round(s.lower * 20)), Upper: 0xFFFF}
	if s.upper > 0 {
		o.Upper = uint16(math.Round(s.upper * 20))
	}
	return o
}

// texRange returns the range of the sizes of the font for the font definition
// files.
func (s sizeSpec) texRange() *tex.SizeRange {
	return &tex.SizeRange{Lower: s.lower, Upper: s.upper}
}

// textSizes holds, by the names of their fonts, the four text fonts
// themselves, the fonts for the size between those of sizeFonts.
var textSizes = map[string]sizeSpec{
	"regular":    {"regular", 10, 9.5, 11, false, false},
	"bold":       {"bold", 10, 9.5, 11, true, false},
	"italic":     {"italic", 10, 9.5, 11, false, true},
	"bolditalic": {"bolditalic", 10, 9.5, 11, true, true},
}

// sizeFonts lists the fonts of the four text fonts for the optical sizes.
var sizeFonts = func() []sizeSpec {
	var out []sizeSpec
	for _, w := range []struct {
		name         string
		bold, italic bool
	}{{"regular", false, false}, {"bold", true, false}, {"italic", false, true}, {"bolditalic", true, true}} {
		for _, r := range []struct{ size, lower, upper float64 }{
			{5, 0, 5.5}, {6, 5.5, 6.5}, {7, 6.5, 7.5}, {8, 7.5, 8.5}, {9, 8.5, 9.5}, {12, 11, 14.5}, {17, 14.5, 0},
		} {
			out = append(out, sizeSpec{fmt.Sprintf("%s%g", w.name, r.size), r.size, r.lower, r.upper, w.bold, w.italic})
		}
	}
	return out
}()

// A monoSpec is one monospaced font: the name of its file, its rules and the
// name for the option -font.
type monoSpec struct {
	name  string
	file  string
	rules func() mono.Rules
}

// monoFonts lists the monospaced fonts which the command otf writes.
var monoFonts = []monoSpec{
	{"mono", "BedernMono-Regular.otf", mono.Default},
	{"monobold", "BedernMono-Bold.otf", mono.BoldDefault},
	{"monooblique", "BedernMono-Oblique.otf", func() mono.Rules { r := mono.Default(); r.Oblique = true; return r }},
	{"monoboldoblique", "BedernMono-BoldOblique.otf", func() mono.Rules { r := mono.BoldDefault(); r.Oblique = true; return r }},
}

// A command is one of the commands of bedern.
type command struct {
	name  string
	args  string // the arguments, as the help shows them
	short string // what the command does, for the list of commands

	// nargs is the number of the arguments which follow the options.
	nargs int

	// setup declares the options of the command on fs and returns the
	// function which carries out the command with the arguments.
	setup func(fs *flag.FlagSet) func(args []string) error
}

var commands = []*command{
	{
		name:  "otf",
		args:  "[-font NAME] [-nokern] [-store DIR] DIR",
		short: "write the OpenType fonts, the ranges of Bedern Math and the licence into DIR",
		nargs: 1,
		setup: setupOTF,
	},
	{
		name:  "tex",
		args:  "[-store DIR] DIR",
		short: "write the files with which TeX uses the fonts below DIR",
		nargs: 1,
		setup: func(fs *flag.FlagSet) func([]string) error {
			store := storeFlag(fs)
			return func(args []string) error {
				now, dated, err := sourceDate()
				if err != nil {
					return err
				}
				return runTeX(args[0], *store, now, dated)
			}
		},
	},
	{
		name:  "private-use",
		short: "print the table of the glyphs in the Private Use Area",
		setup: func(*flag.FlagSet) func([]string) error {
			return func([]string) error { return glyphs.WritePrivateUse(os.Stdout) }
		},
	},
}

// errUsage reports a command line which bedern does not understand, after
// the help has been printed.
var errUsage = errors.New("usage")

// storeFlag declares the option -store on fs.
func storeFlag(fs *flag.FlagSet) *string {
	return fs.String("store", "", "keep the placed glyphs of the monospaced fonts in `DIR` and reuse them while the program is unchanged")
}

// knownFont reports whether name is a value of the option -font of the
// command otf.
func knownFont(name string) bool {
	return name == "all" || name == "math" || name == "mathbold" ||
		slices.ContainsFunc(fonts, func(f fontSpec) bool { return f.name == name }) ||
		slices.ContainsFunc(monoFonts, func(f monoSpec) bool { return f.name == name }) ||
		slices.ContainsFunc(sizeFonts, func(f sizeSpec) bool { return f.name == name })
}

// setupOTF declares the options of the command otf.
func setupOTF(fs *flag.FlagSet) func([]string) error {
	only := fs.String("font", "all", "build only the font `NAME`: regular, bold, italic, bolditalic, math, mathbold, mono, monobold, monooblique, monoboldoblique, or regular, bold, italic or bolditalic followed by 5, 6, 7, 8, 9, 12 or 17; all builds every font")
	nokern := fs.Bool("nokern", false, "build the text fonts without the feature kern")
	store := storeFlag(fs)
	return func(args []string) error {
		if !knownFont(*only) {
			fmt.Fprintf(fs.Output(), "bedern: unknown font %q\n", *only)
			return errUsage
		}
		now, dated, err := sourceDate()
		if err != nil {
			return err
		}
		return runOTF(args[0], *only, *nokern, *store, now, dated)
	}
}

// sourceDate returns the time which the fonts carry, from SOURCE_DATE_EPOCH or
// the time of the run, and whether it comes from SOURCE_DATE_EPOCH.
func sourceDate() (time.Time, bool, error) {
	epoch := os.Getenv("SOURCE_DATE_EPOCH")
	now, err := build.SourceDate(epoch, time.Now())
	return now, epoch != "", err
}

// usage prints the list of the commands to w.
func usage(w io.Writer) {
	fmt.Fprint(w, "usage: bedern COMMAND [ARGUMENTS]\n\nThe commands are:\n\n")
	for _, c := range commands {
		fmt.Fprintf(w, "\t%s\n\t\t%s\n", strings.TrimSpace("bedern "+c.name+" "+c.args), c.short)
	}
	fmt.Fprint(w, "\tbedern help [COMMAND]\n\t\tprint this help, or the help of COMMAND\n")
}

// flagSet returns the options of the command c, which print their help to w,
// and the function which carries out c.
func (c *command) flagSet(w io.Writer) (*flag.FlagSet, func([]string) error) {
	fs := flag.NewFlagSet("bedern "+c.name, flag.ContinueOnError)
	fs.SetOutput(w)
	do := c.setup(fs)
	fs.Usage = func() {
		fmt.Fprintf(w, "usage: %s\n\n%s\n", strings.TrimSpace("bedern "+c.name+" "+c.args), c.short)
		hasFlags := false
		fs.VisitAll(func(*flag.Flag) { hasFlags = true })
		if hasFlags {
			fmt.Fprintln(w)
			fs.PrintDefaults()
		}
	}
	return fs, do
}

// dispatch carries out the command line args, without the name of the
// program, and returns the exit status: 0 on success, 1 if the command
// failed and 2 if the command line is wrong.
func dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	name, args := args[0], args[1:]
	switch name {
	case "help", "-h", "-help", "--help":
		if len(args) == 0 {
			usage(stdout)
			return 0
		}
		for _, c := range commands {
			if len(args) == 1 && c.name == args[0] {
				fs, _ := c.flagSet(stdout)
				fs.Usage()
				return 0
			}
		}
		usage(stderr)
		return 2
	}
	for _, c := range commands {
		if c.name != name {
			continue
		}
		fs, do := c.flagSet(stderr)
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return 0
			}
			return 2
		}
		if fs.NArg() != c.nargs {
			fs.Usage()
			return 2
		}
		if err := do(fs.Args()); errors.Is(err, errUsage) {
			return 2
		} else if err != nil {
			fmt.Fprintf(stderr, "bedern: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(stderr, "bedern: unknown command %q\n\n", name)
	usage(stderr)
	return 2
}

func main() {
	code := dispatch(os.Args[1:], os.Stdout, os.Stderr)
	if names := mono.Missed(); len(names) > 0 {
		fmt.Fprintf(os.Stderr, "bedern: the table of fits of the monospaced fonts lacks the fits of %s;\n"+
			"go test ./internal/font/mono -run TestFitsTable -update writes it anew\n", strings.Join(names, " "))
	}
	os.Exit(code)
}

// runOTF writes the font files and the licence into dir, or with only other
// than all the file of that font alone.  If dated is false, the unique
// identifiers carry no date.  If noKern is set, the text fonts have no
// kerning.  The placed glyphs of the monospaced fonts are kept in the
// directory store, unless it is empty.
func runOTF(dir, only string, noKern bool, store string, now time.Time, dated bool) error {
	if only != "all" {
		return runOne(dir, only, noKern, store, now, dated)
	}
	var (
		monos   []*renderedMono
		monoErr error
		wg      sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		monos, monoErr = renderMonos(store, now, dated, false)
	}()
	var (
		sizes   map[string][]byte
		sizeErr error
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		sizes, sizeErr = renderSizes(sizeFonts, noKern, now, dated)
	}()
	var err error
	if noKern {
		names := []string{"math", "mathbold"}
		for _, f := range fonts {
			names = append(names, f.name)
		}
		for _, name := range names {
			if err = runOne(dir, name, true, store, now, dated); err != nil {
				break
			}
		}
	} else {
		var (
			out  []*rendered
			math *renderedMath
		)
		if out, math, err = renderFamily(now, dated, false); err == nil {
			err = writeOTF(dir, out, math)
		}
	}
	wg.Wait()
	if err != nil {
		return err
	}
	if monoErr != nil {
		return monoErr
	}
	if sizeErr != nil {
		return sizeErr
	}
	files := sizes
	for _, m := range monos {
		files[m.spec.file] = m.otf
	}
	if noKern {
		files[bedern.LicenseFile] = []byte(bedern.OFL)
	}
	return writeFiles(dir, files)
}

// A renderedMono is a monospaced font as the commands write it.
type renderedMono struct {
	spec monoSpec
	otf  []byte

	// tex is the font for TeX, with its PFB file if renderMonos was asked
	// for the files for TeX.
	tex *tex.MonoFont
}

// renderMonos builds the four monospaced fonts one after the other (the
// store admits only one build at a time); forTeX adds the PFB files.
func renderMonos(store string, now time.Time, dated, forTeX bool) ([]*renderedMono, error) {
	var out []*renderedMono
	for _, m := range monoFonts {
		r, err := renderMono(m, store, now, dated, forTeX)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.file, err)
		}
		out = append(out, r)
	}
	return out, nil
}

// renderMono builds the monospaced font m.  If dated is false, the unique
// identifier carries no date.
func renderMono(m monoSpec, store string, now time.Time, dated, forTeX bool) (*renderedMono, error) {
	r := m.rules()
	gs, err := mono.Build(r, store)
	if err != nil {
		return nil, err
	}
	font, err := mono.Font(r, gs, now)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if _, err := build.Write(&buf, font); err != nil {
		return nil, err
	}
	out := &renderedMono{spec: m, otf: buf.Bytes()}
	if !dated {
		if out.otf, err = build.Undated(out.otf); err != nil {
			return nil, err
		}
	}
	if forTeX {
		f := &tex.MonoFont{Style: mono.Style(r), Params: mono.Params(r)}
		for _, g := range gs {
			f.Glyphs = append(f.Glyphs, g.Glyph)
		}
		if r.Oblique {
			f.Slant = r.Slant
		}
		if f.PFB, err = build.PFB(f.Params, f.Style, f.Glyphs, now); err != nil {
			return nil, fmt.Errorf("%s: %w", f.PFBName(), err)
		}
		out.tex = f
	}
	return out, nil
}

// runTeX writes the files for TeX below tree, and nothing outside it.  If
// dated is false, the unique identifiers carry no date.  The placed glyphs of
// the monospaced fonts are kept in the directory store, unless it is empty.
func runTeX(tree, store string, now time.Time, dated bool) error {
	var (
		monos   []*renderedMono
		monoErr error
		wg      sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		monos, monoErr = renderMonos(store, now, dated, true)
	}()
	var (
		sizes   []*renderedSize
		sizeErr error
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		sizes, sizeErr = renderSizeFonts(sizeFonts, false, now, dated, true)
	}()
	out, math, err := renderFamily(now, dated, true)
	wg.Wait()
	if err != nil {
		return err
	}
	if monoErr != nil {
		return monoErr
	}
	if sizeErr != nil {
		return sizeErr
	}
	return writeTeX(tree, out, sizes, math, monos, now)
}

// renderFamily builds the text fonts and Bedern Math with its bold side by
// side; forTeX adds the PFB files.
func renderFamily(now time.Time, dated, forTeX bool) ([]*rendered, *renderedMath, error) {
	var (
		math    *renderedMath
		mathErr error
		wg      sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		math, mathErr = renderMath(now, dated, true, true)
	}()
	out, err := renderAll(now, dated, forTeX)
	wg.Wait()
	if err != nil {
		return nil, nil, err
	}
	if mathErr != nil {
		return nil, nil, mathErr
	}
	return out, math, nil
}

// runOne writes the file of the single font named only, and for math also
// the file of its ranges, into dir.
func runOne(dir, only string, noKern bool, store string, now time.Time, dated bool) error {
	for _, m := range monoFonts {
		if m.name != only {
			continue
		}
		r, err := renderMono(m, store, now, dated, false)
		if err != nil {
			return fmt.Errorf("%s: %w", m.file, err)
		}
		return writeFiles(dir, map[string][]byte{m.file: r.otf})
	}
	if only == "math" || only == "mathbold" {
		math, err := renderMath(now, dated, only == "math", only == "mathbold")
		if err != nil {
			return err
		}
		return writeFiles(dir, math.files)
	}
	for _, sz := range sizeFonts {
		if sz.name != only {
			continue
		}
		files, err := renderSizes([]sizeSpec{sz}, noKern, now, dated)
		if err != nil {
			return err
		}
		return writeFiles(dir, files)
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

// renderSizes builds the fonts for the optical sizes of the specs, side by
// side, and returns their files by name.  If noKern is set, the fonts have no kerning.
func renderSizes(specs []sizeSpec, noKern bool, now time.Time, dated bool) (map[string][]byte, error) {
	out, err := renderSizeFonts(specs, noKern, now, dated, false)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, r := range out {
		files[r.spec.file()] = r.otf
	}
	return files, nil
}

// A renderedSize is the font of one optical size.
type renderedSize struct {
	spec sizeSpec
	*rendered
}

// renderSizeFonts builds the fonts for the optical sizes of the specs, side by
// side, with the PFB files if withPFB is set: those of the regular from one
// family of masters and those of the bold from another, and those of the
// italic and the bold italic each from the parameters of its size
// (renderItalicSize).
func renderSizeFonts(specs []sizeSpec, noKern bool, now time.Time, dated, withPFB bool) ([]*renderedSize, error) {
	out := make([]*renderedSize, len(specs))
	errs := make([]error, len(specs))
	var wg sync.WaitGroup
	for i, sz := range specs {
		if !sz.italic {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i], errs[i] = renderItalicSize(sz, noKern, now, dated, withPFB)
		}()
	}
	for _, bold := range []bool{false, true} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var (
				fam  *opsz.Family
				each sync.WaitGroup
			)
			for i, sz := range specs {
				if sz.bold != bold || sz.italic {
					continue
				}
				if fam == nil {
					fam = sizeFamily(bold)
				}
				each.Add(1)
				go func() {
					defer each.Done()
					out[i], errs[i] = renderSize(fam, sz, noKern, now, dated, withPFB)
				}()
			}
			each.Wait()
		}()
	}
	wg.Wait()
	for i, sz := range specs {
		if errs[i] != nil {
			return nil, fmt.Errorf("%s: %w", sz.file(), errs[i])
		}
	}
	return out, nil
}

// sizeFamily returns the family of the masters of the regular or, if bold is
// set, of the bold.
func sizeFamily(bold bool) *opsz.Family {
	if bold {
		return opsz.NewFamily(design.Bold(), opsz.BoldRules())
	}
	return opsz.NewFamily(design.Regular(), opsz.RegularRules())
}

// renderSize builds the font of the optical size sz from the family of
// masters fam, with the PFB file if withPFB is set.
func renderSize(fam *opsz.Family, sz sizeSpec, noKern bool, now time.Time, dated, withPFB bool) (*renderedSize, error) {
	p, gs := fam.At(sz.size)
	r := &rendered{params: p, glyphs: gs}
	if !noKern {
		r.kern = kern.Compute(p, gs)
	}
	font, err := build.FontWith(p, sz.style(), gs, now, build.Options{Kern: r.kern, NoKern: noKern})
	if err != nil {
		return nil, err
	}
	font.OpticalSize = sz.opticalSize()
	r.tex = tex.ForTeX(p, gs)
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
		if r.pfb, err = build.PFB(p, sz.style(), r.tex, now); err != nil {
			return nil, err
		}
	}
	return &renderedSize{sz, r}, nil
}

// renderItalicSize builds the font of the optical size sz of the italic or
// the bold italic, from the parameters which assembly.Sized derives for its
// size by the factors of the rules of the regular or the bold
// (opsz.Rules.At), with the PFB file if withPFB is set.
func renderItalicSize(sz sizeSpec, noKern bool, now time.Time, dated, withPFB bool) (*renderedSize, error) {
	base, rules := assembly.Default(), opsz.RegularRules()
	if sz.bold {
		base, rules = assembly.Bold(), opsz.BoldRules()
	}
	ip, err := assembly.Sized(base, rules.At(opsz.DefaultAxis(), sz.size))
	if err != nil {
		return nil, err
	}
	ip.Style = sz.style()
	r := &rendered{params: ip.Kern}
	if r.glyphs, err = assembly.Table(ip); err != nil {
		return nil, err
	}
	if !noKern {
		r.kern = ip.KernTable(r.glyphs)
	}
	font, err := assembly.FontOf(ip, r.glyphs, r.kern, now)
	if err != nil {
		return nil, err
	}
	font.OpticalSize = sz.opticalSize()
	r.tex = tex.ForTeX(ip.Kern, r.glyphs)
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
		if r.pfb, err = build.PFB(ip.Kern, sz.style(), r.tex, now); err != nil {
			return nil, err
		}
	}
	return &renderedSize{sz, r}, nil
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

// writeOTF writes the font files, the files of the mathematics font, if math
// is not nil, and the licence into dir.
func writeOTF(dir string, out []*rendered, math *renderedMath) error {
	files := map[string][]byte{bedern.LicenseFile: []byte(bedern.OFL)}
	if math != nil {
		maps.Copy(files, math.files)
	}
	for i, f := range fonts {
		files[f.file] = out[i].otf
	}
	return writeFiles(dir, files)
}

// writeTeX writes the files for TeX of the fonts, of the fonts for the optical
// sizes and, if they are not nil, of the fonts of mathematics and of the
// monospaced fonts below tree.
func writeTeX(tree string, out []*rendered, sizes []*renderedSize, math *renderedMath, monos []*renderedMono, now time.Time) error {
	files, _, err := texFiles(out, sizes, math, monos, now)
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

// texFiles returns the files for TeX of the rendered fonts and, if they are
// not nil, of the fonts of mathematics and of the monospaced fonts, as a map from the path of each file
// in the tree to its content, and the reports on the metric files of the
// text fonts.  With the fonts of mathematics, the font program of each
// italic also carries the italic Greek capitals of Bedern Math of its weight
// (tex.MathItalicCapitals), which its metric file of tex.OT1Italic encodes.
// The fonts of the optical sizes, if there are any, are further fonts of the
// regular and of the bold, each with the range of its sizes, as are the regular
// and the bold themselves if fonts of their weight are among them.
func texFiles(out []*rendered, sizes []*renderedSize, math *renderedMath, monos []*renderedMono, now time.Time) (map[string][]byte, []tex.Report, error) {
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
		if sz, ok := textSizes[f.name]; ok && slices.ContainsFunc(sizes, func(s *renderedSize) bool { return s.spec.bold == sz.bold && s.spec.italic == sz.italic }) {
			t.Sizes = sz.texRange()
		}
		tf = append(tf, t)
		params = append(params, out[i].params)
		kerns = append(kerns, kern)
	}
	for _, sz := range sizes {
		t := &tex.Font{
			Style: sz.spec.style(), Series: sz.spec.series(), Glyphs: sz.tex,
			Sizes: sz.spec.texRange(), Variant: true,
		}
		kern := sz.kern.Kern
		if sz.spec.italic {
			// As the italic and the bold italic: with the italic Greek
			// capitals of Bedern Math of the weight, at 10 pt.
			t.Angle, t.Correction = assembly.Default().Slant(), assembly.TeXItalicCorrection
			if math != nil {
				gs := math.glyphs
				if sz.spec.bold {
					gs = math.bold
				}
				t.Glyphs = append(slices.Clone(t.Glyphs), tex.MathItalicCapitals(gs)...)
				n, k := len(sz.tex), sz.kern
				kern = func(a, b int) int {
					if a >= n || b >= n {
						return 0
					}
					return k.Kern(a, b)
				}
			}
		}
		tf = append(tf, t)
		params = append(params, sz.params)
		kerns = append(kerns, kern)
	}
	files, reports, err := tex.Files(tf, params, kerns, now)
	if err != nil {
		return nil, nil, err
	}
	for i, sz := range sizes {
		files[tex.DirOpenType+"/"+sz.spec.file()] = sz.otf
		files[tex.DirPFB+"/"+tf[len(fonts)+i].PFB()] = sz.pfb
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
	if monos != nil {
		var mf []*tex.MonoFont
		for _, m := range monos {
			mf = append(mf, m.tex)
			if m.otf != nil {
				files[tex.DirOpenType+"/"+m.spec.file] = m.otf
			}
		}
		if err := tex.AddMono(files, mf, now); err != nil {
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
	files[tex.DirOpenType+"/"+mathfont.BoldFile] = math.files[mathfont.BoldFile]
	files[tex.DirLaTeX+"/"+mathfont.RangesFile] = math.files[mathfont.RangesFile]
	return nil
}

// mathGlyphs returns the glyphs of Bedern Math.  Tests replace it by a
// function which shares the builds.
var mathGlyphs = mathfont.Glyphs

// renderedMath holds what is built for Bedern Math: the font files and the
// file of the ranges of its code points, by name, and the glyphs of the
// regular and of the bold, of those which are built.
type renderedMath struct {
	files  map[string][]byte
	glyphs []mathfont.Glyph
	bold   []mathfont.Glyph
}

// renderMath builds Bedern Math with the file of its ranges if regular is
// set, and its bold if bold is set.  If dated is false, the unique
// identifiers carry no date.
func renderMath(now time.Time, dated, regular, bold bool) (*renderedMath, error) {
	var (
		boldGlyphs []mathfont.Glyph
		boldOTF    []byte
		boldErr    error
		wg         sync.WaitGroup
	)
	if bold {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := design.Bold()
			if boldGlyphs, boldErr = mathGlyphs(p); boldErr == nil {
				boldOTF, boldErr = mathOTF(p, mathfont.BoldStyle(), boldGlyphs, now, dated)
			}
		}()
	}
	out := &renderedMath{files: map[string][]byte{}}
	var err error
	if regular {
		err = renderRegularMath(out, now, dated)
	}
	wg.Wait()
	if err != nil {
		return nil, err
	}
	if boldErr != nil {
		return nil, fmt.Errorf("%s: %w", mathfont.BoldFile, boldErr)
	}
	if bold {
		out.bold = boldGlyphs
		out.files[mathfont.BoldFile] = boldOTF
	}
	return out, nil
}

// renderRegularMath adds Bedern Math, its glyphs and the file of its ranges
// to out.
func renderRegularMath(out *renderedMath, now time.Time, dated bool) error {
	p := design.Regular()
	gs, err := mathGlyphs(p)
	if err != nil {
		return fmt.Errorf("%s: %w", mathfont.File, err)
	}
	otf, err := mathOTF(p, mathfont.Style(), gs, now, dated)
	if err != nil {
		return fmt.Errorf("%s: %w", mathfont.File, err)
	}
	var ranges bytes.Buffer
	ranges.WriteString(tex.Header("%", mathfont.RangesFile, "the code points of Bedern Math for unicode-math"))
	if err := mathfont.WriteRanges(&ranges, gs); err != nil {
		return fmt.Errorf("%s: %w", mathfont.RangesFile, err)
	}
	out.glyphs = gs
	out.files[mathfont.File] = otf
	out.files[mathfont.RangesFile] = ranges.Bytes()
	return nil
}

// mathOTF returns the OpenType file of a maths font of the given style.  If
// dated is false, the unique identifier carries no date.
func mathOTF(p design.Params, style design.Style, gs []mathfont.Glyph, now time.Time, dated bool) ([]byte, error) {
	font, err := mathfont.Font(p, style, gs, now)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if _, err := build.Write(&buf, font); err != nil {
		return nil, err
	}
	if !dated {
		return build.Undated(buf.Bytes())
	}
	return buf.Bytes(), nil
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
