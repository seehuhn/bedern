// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// remapped are the ASCII signs which unicode-math sets as other characters
// (the hyphen as the minus, the asterisk as ∗, the colon as ∶).  A ranged font
// which names their code points sets the ASCII glyph in their place; the
// range leaves them out, and the file of ranges points them at the font's
// minus, ∗ and ∶ instead (WriteRanges).
var remapped = map[rune]bool{'*': true, ':': true}

// inRange reports whether a document takes the glyph from Bedern Math: a
// glyph with a code point other than the space and the remapped ASCII signs,
// unless it is a delimiter without its sizes.
func inRange(g Glyph) bool {
	switch {
	case g.Rune <= ' ' || remapped[g.Rune]:
		return false
	case delimiterNames[g.Name] && len(g.Variants) == 0, unsizedDelimiters[g.Name]:
		return false
	}
	return true
}

// Ranges returns the code points of the glyphs as runs of consecutive code
// points, in increasing order, of the glyphs which inRange takes.
func Ranges(gs []Glyph) [][2]rune {
	var rs []rune
	for _, g := range gs {
		if inRange(g) {
			rs = append(rs, g.Rune)
		}
	}
	slices.Sort(rs)
	rs = slices.Compact(rs)
	var out [][2]rune
	for _, r := range rs {
		if n := len(out); n > 0 && out[n-1][1]+1 == r {
			out[n-1][1] = r
			continue
		}
		out = append(out, [2]rune{r, r})
	}
	return out
}

// alphabets are the code points which unicode-math takes as alphabets and
// which the option range names by the style and the alphabet, not by code
// points.
var alphabets = []struct {
	cps  []rune
	name string
}{
	{runs('0', '9'), "up/num"}, {runs('A', 'Z'), "up/Latin"}, {runs('a', 'z'), "up/latin"},
	{runs(0x1D434, 0x1D44D), "it/Latin"},
	{append(append(runs(0x1D44E, 0x1D454), 0x210E), runs(0x1D456, 0x1D467)...), "it/latin"},
	{append(runs(0x391, 0x3A1), runs(0x3A3, 0x3A9)...), "up/Greek"},
	{runs(0x3B1, 0x3C9), "up/greek"},
	{runs(0x1D6E2, 0x1D6FA), "it/Greek"},
	{runs(0x1D6FC, 0x1D714), "it/greek"},
	{doubleStruckCapitals(), "bb/Latin"},
	{scriptCapitals(), "scr/Latin"}, {scriptCapitals(), "cal/Latin"},
	{runs(0x1D400, 0x1D419), "bfup/Latin"}, {runs(0x1D41A, 0x1D433), "bfup/latin"},
	{runs(0x1D7CE, 0x1D7D7), "bfup/num"},
	{append(runs(0x1D6A8, 0x1D6B8), runs(0x1D6BA, 0x1D6C0)...), "bfup/Greek"},
	{runs(0x1D6C2, 0x1D6DA), "bfup/greek"}, {runs(0x1D4D0, 0x1D4E9), "bfscr/Latin"},
	{runs(0x1D4D0, 0x1D4E9), "bfcal/Latin"},
	{runs(0x1D468, 0x1D481), "bfit/Latin"}, {runs(0x1D482, 0x1D49B), "bfit/latin"},
	{append(runs(0x1D71C, 0x1D72C), runs(0x1D72E, 0x1D734)...), "bfit/Greek"},
	{runs(0x1D736, 0x1D74E), "bfit/greek"},
}

// doubleStruckCapitals returns the code points of the double-struck capitals A
// to Z, the seven of the Letterlike Symbols among them.
func doubleStruckCapitals() []rune {
	var out []rune
	for _, l := range dsLetters {
		if l.base >= 'A' && l.base <= 'Z' {
			out = append(out, l.r)
		}
	}
	return out
}

// runs returns the code points from lo to hi.
func runs(lo, hi rune) []rune {
	var out []rune
	for r := lo; r <= hi; r++ {
		out = append(out, r)
	}
	return out
}

// mathClass names the command of TeX which sets its argument in the class
// with the number.
var mathClass = map[int]string{0: "mathord", 2: "mathbin", 3: "mathrel"}

// amsLeftovers are the commands of amssymb which unicode-math does not take
// from the maths font, since it has no command of that name or sets the
// command from another font, with the class of the command in TeX and the
// glyph of Bedern Math: the code point or, for a second form of a sign,
// which has none, the name of the glyph.
var amsLeftovers = []struct {
	cmd   string
	class int
	r     rune
	name  string
}{
	{"square", 0, 0x25A1, ""},
	{"blacksquare", 0, 0x25A0, ""},
	{"centerdot", 2, 0x2B1D, ""},
	{"lozenge", 0, 0x25CA, ""},
	{"blacklozenge", 0, 0x29EB, ""},
	{"circlearrowright", 3, 0x21BB, ""},
	{"circlearrowleft", 3, 0x21BA, ""},
	{"doteqdot", 3, 0x2251, ""},
	{"backprime", 0, 0x2035, ""},
	{"rhd", 2, 0x22B3, ""},
	{"lhd", 2, 0x22B2, ""},
	{"unrhd", 2, 0x22B5, ""},
	{"unlhd", 2, 0x22B4, ""},
	{"varpropto", 3, 0, "uni221D.alt"},
	{"smallsmile", 3, 0, "uni2323.small"},
	{"smallfrown", 3, 0, "uni2322.small"},
	{"circledS", 0, 0x24C8, ""},
	{"lvertneqq", 3, 0, "uni2268.alt"},
	{"gvertneqq", 3, 0, "uni2269.alt"},
	{"nleqslant", 3, 0, "uni2A7D0338"},
	{"ngeqslant", 3, 0, "uni2A7E0338"},
	{"npreceq", 3, 0, "uni2AAF0338"},
	{"nsucceq", 3, 0, "uni2AB00338"},
	{"nleqq", 3, 0, "uni22660338"},
	{"ngeqq", 3, 0, "uni22670338"},
	{"varsubsetneq", 3, 0, "uni228A.alt"},
	{"varsupsetneq", 3, 0, "uni228B.alt"},
	{"nsubseteqq", 3, 0, "uni2AC50338"},
	{"nsupseteqq", 3, 0, "uni2AC60338"},
	{"varsubsetneqq", 3, 0, "uni2ACB.alt"},
	{"varsupsetneqq", 3, 0, "uni2ACC.alt"},
	{"nshortmid", 3, 0, "uni2224.short"},
	{"nshortparallel", 3, 0, "uni2226.short"},
	{"ntriangleleft", 3, 0x22EA, ""},
	{"ntriangleright", 3, 0x22EB, ""},
	{"shortmid", 3, 0, "uni2223.short"},
	{"shortparallel", 3, 0, "uni2225.short"},
	{"thicksim", 3, 0, "uni223C.thick"},
	{"thickapprox", 3, 0, "uni2248.thick"},
}

// AMSLeftover is a command of amssymb which \setBedernMath points at a glyph
// of Bedern Math, by its code point or, if it has none, by its name.
type AMSLeftover struct {
	Command string
	Rune    rune
	Name    string
}

// AMSLeftovers returns the commands of amssymb which \setBedernMath points
// at Bedern Math itself, with their glyphs.
func AMSLeftovers() []AMSLeftover {
	var out []AMSLeftover
	for _, m := range amsLeftovers {
		out = append(out, AMSLeftover{m.cmd, m.r, m.name})
	}
	return out
}

// amsTextSigns are the commands of amssymb which set a sign of the maths font
// in text as well as in formulas, with the code point of the sign.
var amsTextSigns = []struct {
	cmd string
	r   rune
}{{"yen", 0xA5}, {"circledR", 0x24C7}, {"maltese", 0x2720}}

// amsRedefinitions returns the lines which \setBedernMath puts in the hook
// begindocument/end, after unicode-math has set its own commands, and which point the
// commands of amsLeftovers and amsTextSigns, where amssymb has defined them,
// at Bedern Math.  A second form of a sign has no code point; LuaTeX gives
// the glyph one of its own, which luaotfload is asked for by the name of the
// glyph; XeTeX has no character for it, and the command sets the glyph by its
// name in the font of the family, in a box of the class of the command, in
// the font of the style.  pdfTeX reaches the glyph through the metrics of
// amsenc.go.
func amsRedefinitions(has map[rune]bool) string {
	var b strings.Builder
	b.WriteString("  \\ifdefined\\directlua\\directlua{\n" +
		"    function bedern_ams(name)\n" +
		"      for i = 1, font.max() do\n" +
		"        local f = font.getfont(i)\n" +
		"        local u = f and f.psname == 'BedernMath-Regular' and f.resources and f.resources.unicodes\n" +
		"        if u and u[name] then return u[name] end\n" +
		"      end\n" +
		"      return 0\n" +
		"    end}\\fi\n")
	b.WriteString("  \\ifdefined\\XeTeXglyphindex\n" +
		"    \\protected\\def\\BedernAmsGlyph##1##2{\\hbox{\\the##1\\BedernMathFamily\\space\\XeTeXglyph\\XeTeXglyphindex\"##2\"\\relax}}\n" +
		"    \\protected\\def\\BedernAmsForm##1##2{##1{\\mathchoice{\\BedernAmsGlyph\\textfont{##2}}{\\BedernAmsGlyph\\textfont{##2}}\n" +
		"      {\\BedernAmsGlyph\\scriptfont{##2}}{\\BedernAmsGlyph\\scriptscriptfont{##2}}}}\\fi\n")
	for _, m := range amsLeftovers {
		switch {
		case m.name != "":
			fmt.Fprintf(&b, "  \\ifdefined\\XeTeXglyphindex\\ifdefined\\%s\\protected\\def\\%s{\\BedernAmsForm\\%s{%s}}\\fi\\fi\n",
				m.cmd, m.cmd, mathClass[m.class], m.name)
			fmt.Fprintf(&b, "  \\ifdefined\\directlua\\ifdefined\\%s\\edef\\BedernAmsCode{\\directlua{tex.sprint(bedern_ams('%s'))}}\\ifnum\\BedernAmsCode>0 \\Umathchardef\\%s=%d \\BedernMathFamily\\space\\BedernAmsCode\\relax\\fi\\fi\\fi\n",
				m.cmd, m.name, m.cmd, m.class)
		case has[m.r]:
			fmt.Fprintf(&b, "  \\ifdefined\\%s\\Umathchardef\\%s=%d \\BedernMathFamily\\space\"%X \\relax\\fi\n", m.cmd, m.cmd, m.class, m.r)
		}
	}
	for _, m := range amsTextSigns {
		if has[m.r] {
			fmt.Fprintf(&b, "  \\ifdefined\\%s\\DeclareRobustCommand\\%s{\\ensuremath{\\Umathchar 0 \\BedernMathFamily\\space\"%X }}\\fi\n", m.cmd, m.cmd, m.r)
		}
	}
	// The dashed arrows are built, as amssymb builds them, from two dashes
	// and a head, and \Join from \rtimes and \ltimes, for which no font has
	// a character of its own.
	if has[ArrowAxisShortRune] && has[ArrowAxisRightRune] && has[ArrowAxisLeftRune] {
		for _, m := range []struct {
			cmd string
			r   rune
		}{{"BedernDash", ArrowAxisShortRune}, {"BedernDashRight", ArrowAxisRightRune}, {"BedernDashLeft", ArrowAxisLeftRune}} {
			fmt.Fprintf(&b, "  \\Umathchardef\\%s=0 \\BedernMathFamily\\space\"%X \\relax\n", m.cmd, m.r)
		}
		b.WriteString("  \\ifdefined\\dashrightarrow\\protected\\def\\dashrightarrow{\\mathrel{\\BedernDash\\BedernDash\\BedernDashRight}}\\fi\n")
		b.WriteString("  \\ifdefined\\dashleftarrow\\protected\\def\\dashleftarrow{\\mathrel{\\BedernDashLeft\\BedernDash\\BedernDash}}\\fi\n")
		b.WriteString("  \\ifdefined\\dasharrow\\let\\dasharrow\\dashrightarrow\\fi\n")
	}
	if has[0x22C9] && has[0x22CA] {
		fmt.Fprintf(&b, "  \\ifdefined\\Join\\protected\\def\\Join{\\mathrel{\\rtimes\\mkern%s\\ltimes}}\\fi\n", joinKern)
	}
	return b.String()
}

// joinKern is the space between \rtimes and \ltimes in \Join, the overlap of
// their bows.
const joinKern = "-13.8mu"

// RangeList returns the ranges in the syntax of the option range of
// unicode-math: the alphabets by name, and the other code points in
// hexadecimal with a double quote, a hyphen between the ends of a run, and
// commas between the runs.  An alphabet which the font has only in part is
// left out.
func RangeList(rs [][2]rune) string {
	has := func(r rune) bool {
		for _, x := range rs {
			if x[0] <= r && r <= x[1] {
				return true
			}
		}
		return false
	}
	var parts []string
	in := func(r rune) bool { return false }
	for _, a := range alphabets {
		all := true
		for _, r := range a.cps {
			all = all && has(r)
		}
		if all {
			parts = append(parts, a.name)
		}
		prev := in
		in = func(r rune) bool { return slices.Contains(a.cps, r) || prev(r) }
	}
	for _, x := range rs {
		var run []rune
		flush := func() {
			if len(run) == 0 {
				return
			}
			if len(run) == 1 {
				parts = append(parts, fmt.Sprintf(`"%X`, run[0]))
			} else {
				parts = append(parts, fmt.Sprintf(`"%X-"%X`, run[0], run[len(run)-1]))
			}
			run = nil
		}
		for r := x[0]; r <= x[1]; r++ {
			if in(r) {
				flush()
				continue
			}
			run = append(run, r)
		}
		flush()
	}
	return strings.Join(parts, ",")
}

// WriteRanges writes the file of ranges, which LuaLaTeX and XeLaTeX read: it
// finds the family of the font by the mathematical code of a character of the
// font (\Umathcodenum, which both engines have) and uses no \directlua.  It
// defines \BedernMathRanges as the list of the code points of the font and
// \setBedernMath, which loads the font with that range and then points the
// hyphen, the asterisk and the colon at the font's minus, ∗ and ∶, the
// primes at its primes, \mathbb{1} at its double-struck one, \widecheck at
// its caron, \vec and \surd at its arrow and radical and \mapstochar at the
// bar of \xmapsto; the double-struck
// capitals come through the alphabet bb/Latin of the range.  A document loads
// another maths font first for what Bedern Math lacks and Bedern Math last,
// whose constants then hold:
//
//	\usepackage{unicode-math}
//	\input{bedern-math-ranges}
//	\setmathfont{other-math.otf}
//	\setBedernMath
//
// \setBedernMathBold sets Bedern Math Bold as the maths font of the version
// bold (\boldmath, \mathversion{bold}, \bm); a document loads the other maths
// font for that version first, with the option version=bold, and calls it
// directly after \setBedernMath.  The bold font takes the family which
// unicode-math has made for the ranged font (\setBedernMath records its
// number and the count of unicode-math's families of that moment), which a family of its own would make the font of the version
// normal.  The macro warns if the bold font did not get that family.
func WriteRanges(w io.Writer, gs []Glyph) error {
	has := map[rune]bool{}
	for _, g := range gs {
		if inRange(g) || remapped[g.Rune] {
			has[g.Rune] = true
		}
	}
	var remap []string
	for _, m := range []struct {
		from  rune
		class int
		to    rune
	}{{'-', 2, 0x2212}, {'*', 2, 0x2217}, {':', 3, 0x2236}} {
		if has[m.to] {
			remap = append(remap, fmt.Sprintf("  \\Umathcode%d=%d \\BedernMathFamily\\space\"%X \\relax\n", m.from, m.class, m.to))
		}
	}
	var primes []string
	for _, m := range []struct {
		name string
		to   rune
	}{{"single", 0x2032}, {"double", 0x2033}, {"triple", 0x2034}, {"quad", 0x2057}} {
		if has[m.to] {
			primes = append(primes, fmt.Sprintf(
				"  \\expandafter\\Umathchardef\\csname __um_prime_%s_mchar\\endcsname=0 \\BedernMathFamily\\space %d\n", m.name, m.to))
		}
	}
	// The capitals of \mathbb come from Bedern Math through the alphabet bb/Latin
	// of the range; unicode-math takes the figure of \mathbb{1} from the font
	// of the alphabet of the figures, which a ranged font does not replace;
	// the double-struck letters which are no capital are added to its
	// switch.
	var bb []string
	for _, l := range dsLetters {
		if has[l.r] && (l.base < 'A' || l.base > 'Z') {
			bb = append(bb, fmt.Sprintf("\\Umathcode%d=0 \\BedernMathFamily\\space\"%X ", l.base, l.r))
		}
	}
	if len(bb) > 0 {
		primes = append(primes, "  \\csname tl_gput_right:cn\\endcsname{g__um_switchto_bb_tl}{"+strings.Join(bb, "")+"}\n")
	}
	// unicode-math leaves \widecheck with the font loaded first when a
	// ranged font has U+030C; it is pointed at the font's caron.
	if has[0x30C] {
		primes = append(primes, "  \\protected\\def\\widecheck{\\Umathaccent 7 \\BedernMathFamily\\space\"030C }\n")
	}
	// \mapstochar, the bar which mathtools sets at the tail of \xmapsto, is
	// the character 0x37 of the symbol family, a figure 7 in a Unicode font;
	// it is pointed at the font's bar.
	// \lhook and \rhook, the ends of \hookrightarrow and \xhookleftarrow, are
	// the characters 0x2C and 0x2D of the letters font (OML); they are
	// pointed at the hooks of the font.
	for _, h := range []struct {
		cmd string
		r   rune
	}{{"lhook", ArrowHookLeftRune}, {"rhook", ArrowHookRightRune}} {
		if has[h.r] {
			primes = append(primes, fmt.Sprintf("  \\Umathchardef\\%s=3 \\BedernMathFamily\\space\"%X \\relax\n", h.cmd, h.r))
		}
	}
	if has[MapstocharRune] {
		primes = append(primes, fmt.Sprintf("  \\Umathchardef\\mapstochar=3 \\BedernMathFamily\\space\"%X \\relax\n", MapstocharRune))
	}
	// unicode-math keeps only the first command listed for a code point
	// (\vec after \overrightarrow, \surd after \sqrt), and with a ranged font
	// that command is left to the font loaded first; the other is pointed at
	// the font's glyph (\surd is the character U+221A, whose mathematical code
	// the font of the radical does not set).
	if has[0x20D7] {
		primes = append(primes, "  \\protected\\def\\vec{\\Umathaccent fixed 7 \\BedernMathFamily\\space\"20D7 }\n")
	}
	if has[0x221A] {
		primes = append(primes, "  \\Umathcode\"221A=0 \\BedernMathFamily\\space\"221A \\relax\n")
	}
	// The delimiter codes of the slash, the backslash and the vertical arrows
	// point at the font, so that \left, \big and the like reach their sizes
	// and assemblies (the codes unicode-math sets belong to the font loaded
	// first).
	for _, c := range []rune{'/', '\\', 0x2191, 0x2193, 0x2195, 0x21D1, 0x21D3, 0x21D5} {
		if has[c] {
			primes = append(primes, fmt.Sprintf("  \\Udelcode\"%X=\\BedernMathFamily\\space\"%X \\relax\n", c, c))
		}
	}
	// \mathbf is by default a font switch which leaves the Greek letters and
	// the digits of a ranged font out; as \symbf it reaches the bold
	// alphabets of the font.
	if has[0x1D400] {
		primes = append(primes, "  \\unimathsetup{mathbf=sym}\n")
	}
	// The same holds for \mathit and the italic capitals of Greek, which the
	// italic text font lacks.
	if has[0x1D434] && has[0x1D6E4] {
		primes = append(primes, "  \\unimathsetup{mathit=sym}\n")
	}
	primes = append(primes, "  \\AddToHook{begindocument/end}{%\n"+amsRedefinitions(has)+"  }\n")
	_, err := fmt.Fprintf(w, `\def\BedernMathRanges{%s}
\def\BedernMathFamily{\number\numexpr(\Umathcodenum"%X-8388608)/16777216\relax}
\protected\def\setBedernMath{%%
  \begingroup\edef\x{\endgroup
    \noexpand\setmathfont{%s}[range={\BedernMathRanges}]}\x
  \xdef\BedernMathFamilyNumber{\BedernMathFamily}%%
  \ifcsname g__um_fam_int\endcsname\xdef\BedernMathCounter{\the\csname g__um_fam_int\endcsname}\fi
%s%s}
\protected\def\setBedernMathBold{%%
  \ifcsname BedernMathCounter\endcsname
    \global\csname g__um_fam_int\endcsname=\numexpr\BedernMathCounter-1\relax
  \fi
  \begingroup\edef\x{\endgroup
    \noexpand\setmathfont{%s}[version=bold,range={\BedernMathRanges}]}\x
  \ifnum\BedernMathFamily=\BedernMathFamilyNumber\else
    \PackageWarning{bedern}{The bold maths font did not get the family of Bedern Math}%%
  \fi}
`, RangeList(Ranges(gs)), probeRune, File, strings.Join(remap, ""), strings.Join(primes, ""), BoldFile)
	return err
}

// probeRune is a code point of the font which no other font of a document
// sets, by whose mathematical code the file of ranges finds the family of
// the font.
const probeRune = 0x2264
