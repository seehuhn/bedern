// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import "fmt"

// The encodings of the fonts which pdfTeX uses for mathematics.  Each uses the
// positions 0 to 127.  A position holds the glyph of Bedern Math with the
// given code point, or the glyph with the given name where a glyph has no code
// point: a larger form of a delimiter (.v1, .v3, .v5 and .v7 are the sizes of
// \big, \Big, \bigg and \Bigg), a part of an extensible delimiter (.top,
// .mid, .bot, .ext), the display size of an operator (.d), a wider form of an
// accent (.h1 to .h3) or a second form of a sign.
var (
	// OT1 is the encoding of the upright letters, the figures and the
	// accents, for the names of operators and for \mathrm.  The accents are
	// those of Bedern Math, with the accents of the text font as stand-ins.
	// The positions 128 to 255 hold the upright lowercase Greek, each at the
	// low byte of its code point.
	OT1 = &Encoding{Name: "OT1", Scheme: "TEX TEXT", Slots: ot1Slots()}

	// OML is the encoding of the letters of formulas.
	OML = &Encoding{Name: "OML", Scheme: "TEX MATH ITALIC", Slots: omlSlots()}

	// OMS is the encoding of the symbols.  The positions 128 to 255 hold
	// symbols which the kernel of LaTeX builds from pieces or has no command
	// for (omsUpper).
	OMS = &Encoding{Name: "OMS", Scheme: "TEX MATH SYMBOLS", Slots: omsSlots()}

	// OMX is the encoding of the large delimiters and operators.  The
	// positions 128 to 255 hold the sizes .v2, .v4 and .v6 of the delimiters
	// (omxDelimiters), the wider forms of the accents beyond the three of
	// Computer Modern (omxAccents), further integrals (omxOperators) and the
	// glyphs of omxMore.
	OMX = &Encoding{Name: "OMX", Scheme: "TEX MATH EXTENSION", Slots: omxSlots()}
)

// MathEncodings lists the encodings for which the fonts of mathematics are
// written, and BoldMathEncodings those of the bold fonts of mathematics.
var (
	MathEncodings     = []*Encoding{OT1, OML, OMS, OMX, MSA, MSB, BB}
	BoldMathEncodings = []*Encoding{OT1, OML, OMS, OMX}
)

// OT1Italic is OT1 as the italic text fonts hold it for \mathit: the
// positions 0 to 127 of OT1 with the italic Greek capitals of OML at 0 to
// 10, £ at 0x24, where the kernel's \mathsterling looks for it, and the
// spacing accents of the text font.
var OT1Italic = &Encoding{Name: "OT1", Scheme: "TEX TEXT", Variant: "it", Slots: ot1ItalicSlots()}

// ot1ItalicGreek is the number of the Greek capitals at the beginning of
// OT1 and of OT1Italic.
const ot1ItalicGreek = 11

func ot1ItalicSlots() [256]Slot {
	s := ot1Slots()
	oml := omlSlots()
	for c := range 128 {
		s[0x80+c] = Slot{}
		s[c].Name = ""
	}
	for c := range ot1ItalicGreek {
		s[c] = oml[c]
	}
	s[0x24].Rune = 0x00A3
	return s
}

func ot1Slots() [256]Slot {
	var s [256]Slot
	for c, r := range []rune{
		0x0393, 0x0394, 0x0398, 0x039B, 0x039E, 0x03A0, 0x03A3, 0x03A5,
		0x03A6, 0x03A8, 0x03A9, 0xFB00, 0xFB01, 0xFB02, 0xFB03, 0xFB04,
		0x0131, 0x0237, 0x0060, 0x00B4, 0x02C7, 0x02D8, 0x00AF, 0x02DA,
		0x00B8, 0x00DF, 0x00E6, 0x0153, 0x00F8, 0x00C6, 0x0152, 0x00D8,
		0x0000, 0x0021, 0x201D, 0x0023, 0x0024, 0x0025, 0x0026, 0x2019,
		0x0028, 0x0029, 0x002A, 0x002B, 0x002C, 0x002D, 0x002E, 0x002F,
		0x0030, 0x0031, 0x0032, 0x0033, 0x0034, 0x0035, 0x0036, 0x0037,
		0x0038, 0x0039, 0x003A, 0x003B, 0x00A1, 0x003D, 0x00BF, 0x003F,
		0x0040, 0x0041, 0x0042, 0x0043, 0x0044, 0x0045, 0x0046, 0x0047,
		0x0048, 0x0049, 0x004A, 0x004B, 0x004C, 0x004D, 0x004E, 0x004F,
		0x0050, 0x0051, 0x0052, 0x0053, 0x0054, 0x0055, 0x0056, 0x0057,
		0x0058, 0x0059, 0x005A, 0x005B, 0x201C, 0x005D, 0x02C6, 0x02D9,
		0x2018, 0x0061, 0x0062, 0x0063, 0x0064, 0x0065, 0x0066, 0x0067,
		0x0068, 0x0069, 0x006A, 0x006B, 0x006C, 0x006D, 0x006E, 0x006F,
		0x0070, 0x0071, 0x0072, 0x0073, 0x0074, 0x0075, 0x0076, 0x0077,
		0x0078, 0x0079, 0x007A, 0x2013, 0x2014, 0x02DD, 0x02DC, 0x00A8,
	} {
		s[c].Rune = r
	}
	for c, name := range map[int]string{
		0x12: "gravecomb",
		0x13: "acutecomb",
		0x14: "uni030C",
		0x15: "uni0306",
		0x16: "uni0304",
		0x17: "uni030A",
		0x5E: "uni0302",
		0x5F: "uni0307",
		0x7E: "tildecomb",
		0x7F: "uni0308",
	} {
		s[c].Name = name
	}
	for _, m := range ot1Greek() {
		s[m.Rune&0xFF].Rune = m.Rune
	}
	return s
}

// ot1Greek returns the upright lowercase Greek of the positions 128 to 255 of
// OT1, α to ω and the forms ϑ, ϕ, ϖ, ϰ, ϱ and ϵ, with the names of their
// commands: those of the package upgreek and of unicode-math, where \upepsilon
// is ϵ and \upvarepsilon ε, as \epsilon and \varepsilon of the kernel.
func ot1Greek() []mathSymbol {
	names := []string{
		"alpha", "beta", "gamma", "delta", "varepsilon", "zeta", "eta",
		"theta", "iota", "kappa", "lambda", "mu", "nu", "xi", "omicron", "pi",
		"rho", "varsigma", "sigma", "tau", "upsilon", "varphi", "chi", "psi",
		"omega",
	}
	var ms []mathSymbol
	for i, n := range names {
		ms = append(ms, mathSymbol{0x03B1 + rune(i), "ord", "up" + n})
	}
	return append(ms,
		mathSymbol{0x03D1, "ord", "upvartheta"}, mathSymbol{0x03D5, "ord", "upphi"},
		mathSymbol{0x03D6, "ord", "upvarpi"}, mathSymbol{0x03F0, "ord", "upvarkappa"},
		mathSymbol{0x03F1, "ord", "upvarrho"}, mathSymbol{0x03F5, "ord", "upepsilon"})
}

func omlSlots() [256]Slot {
	var s [256]Slot
	for c, r := range []rune{
		0x1D6E4, 0x1D6E5, 0x1D6E9, 0x1D6EC, 0x1D6EF, 0x1D6F1, 0x1D6F4, 0x1D6F6,
		0x1D6F7, 0x1D6F9, 0x1D6FA, 0x1D6FC, 0x1D6FD, 0x1D6FE, 0x1D6FF, 0x1D716,
		0x1D701, 0x1D702, 0x1D703, 0x1D704, 0x1D705, 0x1D706, 0x1D707, 0x1D708,
		0x1D709, 0x1D70B, 0x1D70C, 0x1D70E, 0x1D70F, 0x1D710, 0x1D719, 0x1D712,
		0x1D713, 0x1D714, 0x1D700, 0x1D717, 0x1D71B, 0x1D71A, 0x1D70D, 0x1D711,
		0x21BC, 0x21BD, 0x21C0, 0x21C1, 0xE501, 0xE502, 0x25B7, 0x25C1,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x002E, 0x002C, 0x003C, 0x002F, 0x003E, 0x22C6,
		0x1D715, 0x1D434, 0x1D435, 0x1D436, 0x1D437, 0x1D438, 0x1D439, 0x1D43A,
		0x1D43B, 0x1D43C, 0x1D43D, 0x1D43E, 0x1D43F, 0x1D440, 0x1D441, 0x1D442,
		0x1D443, 0x1D444, 0x1D445, 0x1D446, 0x1D447, 0x1D448, 0x1D449, 0x1D44A,
		0x1D44B, 0x1D44C, 0x1D44D, 0x266D, 0x266E, 0x266F, 0x2323, 0x2322,
		0x2113, 0x1D44E, 0x1D44F, 0x1D450, 0x1D451, 0x1D452, 0x1D453, 0x1D454,
		0x210E, 0x1D456, 0x1D457, 0x1D458, 0x1D459, 0x1D45A, 0x1D45B, 0x1D45C,
		0x1D45D, 0x1D45E, 0x1D45F, 0x1D460, 0x1D461, 0x1D462, 0x1D463, 0x1D464,
		0x1D465, 0x1D466, 0x1D467, 0x1D6A4, 0x1D6A5, 0x2118, 0x20D7, 0xEB65,
	} {
		s[c].Rune = r
	}
	for c, name := range map[int]string{
		0x30: "zero.taboldstyle",
		0x31: "one.taboldstyle",
		0x32: "two.taboldstyle",
		0x33: "three.taboldstyle",
		0x34: "four.taboldstyle",
		0x35: "five.taboldstyle",
		0x36: "six.taboldstyle",
		0x37: "seven.taboldstyle",
		0x38: "eight.taboldstyle",
		0x39: "nine.taboldstyle",
	} {
		s[c].Name = name
	}
	return s
}

func omsSlots() [256]Slot {
	var s [256]Slot
	for c, r := range []rune{
		0x2212, 0x22C5, 0x00D7, 0x2217, 0x00F7, 0x22C4, 0x00B1, 0x2213,
		0x2295, 0x2296, 0x2297, 0x2298, 0x2299, 0x25CB, 0x2218, 0x2022,
		0x224D, 0x2261, 0x2286, 0x2287, 0x2264, 0x2265, 0x2AAF, 0x2AB0,
		0x223C, 0x2248, 0x2282, 0x2283, 0x226A, 0x226B, 0x227A, 0x227B,
		0x2190, 0x2192, 0x2191, 0x2193, 0x2194, 0x2197, 0x2198, 0x2243,
		0x21D0, 0x21D2, 0x21D1, 0x21D3, 0x21D4, 0x2196, 0x2199, 0x221D,
		0x2032, 0x221E, 0x2208, 0x220B, 0x25B3, 0x25BD, 0x0338, 0xE500,
		0x2200, 0x2203, 0x00AC, 0x0000, 0x211C, 0x2111, 0x22A4, 0x22A5,
		0x2135, 0x1D49C, 0x212C, 0x1D49E, 0x1D49F, 0x2130, 0x2131, 0x1D4A2,
		0x210B, 0x2110, 0x1D4A5, 0x1D4A6, 0x2112, 0x2133, 0x1D4A9, 0x1D4AA,
		0x1D4AB, 0x1D4AC, 0x211B, 0x1D4AE, 0x1D4AF, 0x1D4B0, 0x1D4B1, 0x1D4B2,
		0x1D4B3, 0x1D4B4, 0x1D4B5, 0x222A, 0x2229, 0x228E, 0x2227, 0x2228,
		0x22A2, 0x22A3, 0x230A, 0x230B, 0x2308, 0x2309, 0x007B, 0x007D,
		0x27E8, 0x27E9, 0x007C, 0x2016, 0x2195, 0x21D5, 0x2216, 0x2240,
		0x221A, 0x2A3F, 0x2207, 0x0000, 0x2294, 0x2293, 0x2291, 0x2292,
		0x00A7, 0x2020, 0x2021, 0x00B6, 0x2663, 0x2662, 0x2661, 0x2660,
	} {
		s[c].Rune = r
	}
	for c, name := range map[int]string{
		0x3B: "uni2205.alt",
		0x73: "uni222B.small",
	} {
		s[c].Name = name
	}
	for i, m := range omsUpper {
		s[0x80+i].Rune = m.Rune
	}
	return s
}

// omsUpper are the symbols of the positions from 128 of OMS, in order, each
// with its class in TeX and the name of its command, which bedern.sty
// declares: the names of the kernel of LaTeX and, for a symbol without one,
// the name which unicode-math gives it.
var omsUpper = []mathSymbol{
	{0x2260, "rel", "neq"},
	{0x2245, "rel", "cong"},
	{0x2209, "rel", "notin"},
	{0x21A6, "rel", "mapsto"},
	{0x21AA, "rel", "hookrightarrow"},
	{0x27F5, "rel", "longleftarrow"},
	{0x27F6, "rel", "longrightarrow"},
	{0x27F7, "rel", "longleftrightarrow"},
	{0x27F8, "rel", "Longleftarrow"},
	{0x27F9, "rel", "Longrightarrow"},
	{0x27FA, "rel", "Longleftrightarrow"},
	{0x27FC, "rel", "longmapsto"},
	{0x2249, "rel", "napprox"},
	{0x2262, "rel", "nequiv"},
	{0x2284, "rel", "nsubset"},
	{0x2285, "rel", "nsupset"},
	{0x220C, "rel", "nni"},
	{0x2254, "rel", "coloneq"},
	{0x2255, "rel", "eqcolon"},
	{0x2026, "ord", "unicodeellipsis"},
	{0x22EF, "ord", "unicodecdots"},
	{0x22EE, "ord", "vdots"},
	{0x22F1, "ord", "ddots"},
	{0x22F0, "ord", "adots"},
}

// A mathSymbol is a symbol with its class in TeX (ord, op, rel) and the name
// of its command, without the backslash.
type mathSymbol struct {
	Rune  rune
	Class string
	Name  string
}

func omxSlots() [256]Slot {
	var s [256]Slot
	for c, r := range []rune{
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x2A06, 0x0000,
		0x222E, 0x0000, 0x2A00, 0x0000, 0x2A01, 0x0000, 0x2A02, 0x0000,
		0x2211, 0x220F, 0x222B, 0x22C3, 0x22C2, 0x2A04, 0x22C0, 0x22C1,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x2210, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
		0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000,
	} {
		s[c].Rune = r
	}
	for c, name := range map[int]string{
		0x00: "parenleft.v1",
		0x01: "parenright.v1",
		0x02: "bracketleft.v1",
		0x03: "bracketright.v1",
		0x04: "uni230A.v1",
		0x05: "uni230B.v1",
		0x06: "uni2308.v1",
		0x07: "uni2309.v1",
		0x08: "braceleft.v1",
		0x09: "braceright.v1",
		0x0A: "uni27E8.v1",
		0x0B: "uni27E9.v1",
		0x0C: "bar.v1",
		0x0D: "uni2016.v1",
		0x0E: "slash.v1",
		0x0F: "backslash.v1",
		0x10: "parenleft.v3",
		0x11: "parenright.v3",
		0x12: "parenleft.v5",
		0x13: "parenright.v5",
		0x14: "bracketleft.v5",
		0x15: "bracketright.v5",
		0x16: "uni230A.v5",
		0x17: "uni230B.v5",
		0x18: "uni2308.v5",
		0x19: "uni2309.v5",
		0x1A: "braceleft.v5",
		0x1B: "braceright.v5",
		0x1C: "uni27E8.v5",
		0x1D: "uni27E9.v5",
		0x1E: "slash.v5",
		0x1F: "backslash.v5",
		0x20: "parenleft.v7",
		0x21: "parenright.v7",
		0x22: "bracketleft.v7",
		0x23: "bracketright.v7",
		0x24: "uni230A.v7",
		0x25: "uni230B.v7",
		0x26: "uni2308.v7",
		0x27: "uni2309.v7",
		0x28: "braceleft.v7",
		0x29: "braceright.v7",
		0x2A: "uni27E8.v7",
		0x2B: "uni27E9.v7",
		0x2C: "slash.v7",
		0x2D: "backslash.v7",
		0x2E: "slash.v3",
		0x2F: "backslash.v3",
		0x30: "parenleft.top",
		0x31: "parenright.top",
		0x32: "bracketleft.top",
		0x33: "bracketright.top",
		0x34: "bracketleft.bot",
		0x35: "bracketright.bot",
		0x36: "bracketleft.ext",
		0x37: "bracketright.ext",
		0x38: "braceleft.top",
		0x39: "braceright.top",
		0x3A: "braceleft.bot",
		0x3B: "braceright.bot",
		0x3C: "braceleft.mid",
		0x3D: "braceright.mid",
		0x3E: "braceleft.ext",
		0x3F: "uni2191.ext",
		0x40: "parenleft.bot",
		0x41: "parenright.bot",
		0x42: "parenleft.ext",
		0x43: "parenright.ext",
		0x44: "uni27E8.v3",
		0x45: "uni27E9.v3",
		0x47: "uni2A06.d",
		0x49: "uni222E.d",
		0x4B: "uni2A00.d",
		0x4D: "uni2A01.d",
		0x4F: "uni2A02.d",
		0x58: "uni2211.d",
		0x59: "uni220F.d",
		0x5A: "uni222B.d",
		0x5B: "uni22C3.d",
		0x5C: "uni22C2.d",
		0x5D: "uni2A04.d",
		0x5E: "uni22C0.d",
		0x5F: "uni22C1.d",
		0x61: "uni2210.d",
		0x62: "uni0302.h1",
		0x63: "uni0302.h2",
		0x64: "uni0302.h3",
		0x65: "tildecomb.h1",
		0x66: "tildecomb.h2",
		0x67: "tildecomb.h3",
		0x68: "bracketleft.v3",
		0x69: "bracketright.v3",
		0x6A: "uni230A.v3",
		0x6B: "uni230B.v3",
		0x6C: "uni2308.v3",
		0x6D: "uni2309.v3",
		0x6E: "braceleft.v3",
		0x6F: "braceright.v3",
		0x70: "uni221A.v1",
		0x71: "uni221A.v3",
		0x72: "uni221A.v5",
		0x73: "uni221A.v7",
		0x74: "uni221A.bot",
		0x75: "uni221A.ext",
		0x76: "uni221A.top",
		0x77: "uni21D1.ext",
		0x78: "uni2191.top",
		0x79: "uni2193.bot",
		0x7A: "uni23DE.left",
		0x7B: "uni23DE.right",
		0x7C: "uni23DF.left",
		0x7D: "uni23DF.right",
		0x7E: "uni21D1.top",
		0x7F: "uni21D3.bot",
	} {
		s[c].Name = name
	}
	for i, base := range omxSized {
		for j, size := range []string{".v2", ".v4", ".v6"} {
			s[0x80+0x10*j+i].Name = base + size
		}
	}
	for i, base := range []string{"uni0302", "tildecomb"} {
		for j := range 3 {
			s[0xB0+3*i+j].Name = fmt.Sprintf("%s.h%d", base, j+4)
		}
	}
	for i, base := range []string{"uni030C", "uni0306"} {
		for j := range 6 {
			s[0xB6+6*i+j].Name = fmt.Sprintf("%s.h%d", base, j+1)
		}
	}
	for i, m := range omxIntegrals {
		s[0xC8+2*i].Rune = m.Rune
		s[0xC9+2*i].Name = fmt.Sprintf("uni%04X.d", m.Rune)
	}
	for c, name := range omxMore {
		s[c].Name = name
	}
	s[omxLgroup].Rune, s[omxRgroup].Rune = 0x27EE, 0x27EF
	return s
}

// omxMore are the glyphs of the positions of OMX beyond those of Computer
// Modern and of the lists above: the sizes .v2 to .v7 of | and ‖ and their
// extenders; the ends and the extenders of the floors and the ceilings, a
// ceiling taking the extender of the floor; the sizes of ⟮ and ⟯ and the
// parts of their assemblies, after ⟮ and ⟯ themselves at omxLgroup and
// omxRgroup; the parts of the moustaches; the middles of the
// braces over and under, which its \downbracefill and \upbracefill set; and
// the extender of the right brace.
var omxMore = map[int]string{
	0xC2: "uni230A.bot", 0xC3: "uni230B.bot", 0xC4: "uni2308.top", 0xC5: "uni2309.top",
	0xC6: "uni230A.ext", 0xC7: "uni230B.ext",
	0xD0: "bar.v2", 0xD1: "bar.v3", 0xD2: "bar.v4", 0xD3: "bar.v5", 0xD4: "bar.v6", 0xD5: "bar.v7",
	0xD6: "bar.ext",
	0xD7: "uni2016.v2", 0xD8: "uni2016.v3", 0xD9: "uni2016.v4", 0xDA: "uni2016.v5", 0xDB: "uni2016.v6",
	0xDC: "uni2016.v7", 0xDD: "uni2016.ext",
	0xE1: "uni27EE.v1", 0xE2: "uni27EE.v2", 0xE3: "uni27EE.v3", 0xE4: "uni27EE.v4",
	0xE5: "uni27EE.v5", 0xE6: "uni27EE.v6", 0xE7: "uni27EE.v7",
	0xE8: "uni27EE.bot", 0xE9: "uni27EE.top", 0xEA: "uni27EE.ext",
	0xEC: "uni27EF.v1", 0xED: "uni27EF.v2", 0xEE: "uni27EF.v3", 0xEF: "uni27EF.v4",
	0xF0: "uni27EF.v5", 0xF1: "uni27EF.v6", 0xF2: "uni27EF.v7",
	0xF3: "uni27EF.bot", 0xF4: "uni27EF.top", 0xF5: "uni27EF.ext",
	0xF6: "uni23B0.bot", 0xF7: "uni23B0.top", 0xF8: "uni23B1.bot", 0xF9: "uni23B1.top",
	0xFA: "uni23B0.ext",
	0xFB: "uni23DE.mid", 0xFC: "uni23DF.mid",
	0xFD: "braceright.ext",
}

// The positions of OMX which bedern.sty names: ⟮ and ⟯, which it declares
// as \lgroup and \rgroup, and the middles of the braces over and under.
const (
	omxLgroup  = 0xE0
	omxRgroup  = 0xEB
	omxBraceMd = 0xFB
	omxBraceMu = 0xFC
)

// omxIntegrals are the integrals at the positions from 0xC8 of OMX, each
// followed by its size for display style, with the names of their commands.
var omxIntegrals = []mathSymbol{
	{0x222C, "op", "iint"}, {0x222D, "op", "iiint"}, {0x222F, "op", "oiint"},
}

// omxWideAccents are the wide accents of OMX which the package declares,
// with the first positions of their lists and the names of their commands.
// \widehat and \widetilde are among them since amsfonts defines them to
// take a wide form from its own font.
var omxWideAccents = []struct {
	Pos  int
	Name string
}{{0x62, "widehat"}, {0x65, "widetilde"}, {0xB6, "widecheck"}, {0xBC, "widebreve"}}

// omxSized are the delimiters of OMX with seven sizes, in the order of
// omxDelimiters: the sizes .v2, .v4 and .v6 of the delimiter i are at the
// positions 0x80+i, 0x90+i and 0xA0+i.
var omxSized = []string{
	"parenleft", "parenright", "bracketleft", "bracketright",
	"uni230A", "uni230B", "uni2308", "uni2309", "braceleft", "braceright",
	"uni27E8", "uni27E9", "slash", "backslash", "uni221A",
}
