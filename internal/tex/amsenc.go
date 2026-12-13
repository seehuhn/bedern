// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package tex

import "fmt"

// The encodings of the symbol fonts of the American Mathematical Society,
// which amssymb and amsfonts use under pdfTeX through the symbol fonts AMSa
// and AMSb.  A position holds the glyph of Bedern Math at the position of the
// symbol in msam10 (MSA) or msbm10 (MSB): the glyph with the given code
// point, or the glyph with the given name for a second form of a sign or a
// sign without a code point.
var (
	MSA = &Encoding{Name: "MSA", Scheme: "UNSPECIFIED", Slots: amsSlots(msaSlots)}
	MSB = &Encoding{Name: "MSB", Scheme: "UNSPECIFIED", Slots: amsSlots(msbSlots)}

	// BB is the encoding of \mathbb: the double-struck letters and figures
	// at their ASCII positions, which msbm10 leaves to symbols (the figures)
	// or does not have (the lowercase letters).  The commands of amssymb
	// keep their positions in MSB.
	BB = &Encoding{Name: "BB", Scheme: "UNSPECIFIED", Slots: bbSlots()}
)

// isAMS says whether e is MSA, MSB or BB, the encodings whose fonts are
// declared by the package and are named after the fonts of amsfonts.
func (e *Encoding) isAMS() bool { return e == MSA || e == MSB || e == BB }

// amsFont returns the name of the metric file of the font of the AMS
// encoding e, without the ending: bedern-msam, bedern-msbm or bedern-bb.
func amsFont(e *Encoding) string {
	switch e {
	case MSA:
		return Family + "-msam"
	case BB:
		return Family + "-bb"
	}
	return Family + "-msbm"
}

// bbSlots returns the slots of BB: the double-struck capitals of MSB, and the
// double-struck figures and lowercase letters which Bedern Math has.
func bbSlots() [256]Slot {
	var s [256]Slot
	for c := 'A'; c <= 'Z'; c++ {
		s[c].Rune = msbSlots[int(c)].(rune)
	}
	s['1'].Rune = 0x1D7D9
	s['k'].Rune = 0x1D55C
	return s
}

func amsSlots(table map[int]any) [256]Slot {
	var s [256]Slot
	for c, v := range table {
		switch v := v.(type) {
		case rune:
			s[c].Rune = v
		case string:
			s[c].Name = v
		default:
			panic(fmt.Sprintf("tex: the slot %#02x of an AMS encoding holds a %T", c, v))
		}
	}
	return s
}

// msaSlots and msbSlots give the glyph of each position of msam10 and msbm10,
// with the command of amssymb which sets it.
var msaSlots = map[int]any{
	0x00: rune(0x22A1),    // \boxdot
	0x01: rune(0x229E),    // \boxplus
	0x02: rune(0x22A0),    // \boxtimes
	0x03: rune(0x25A1),    // \square
	0x04: rune(0x25A0),    // \blacksquare
	0x05: rune(0x2B1D),    // \centerdot
	0x06: rune(0x25CA),    // \lozenge
	0x07: rune(0x29EB),    // \blacklozenge
	0x08: rune(0x21BB),    // \circlearrowright
	0x09: rune(0x21BA),    // \circlearrowleft
	0x0A: rune(0x21CC),    // \rightleftharpoons
	0x0B: rune(0x21CB),    // \leftrightharpoons
	0x0C: rune(0x229F),    // \boxminus
	0x0D: rune(0x22A9),    // \Vdash
	0x0E: rune(0x22AA),    // \Vvdash
	0x0F: rune(0x22A8),    // \vDash
	0x10: rune(0x21A0),    // \twoheadrightarrow
	0x11: rune(0x219E),    // \twoheadleftarrow
	0x12: rune(0x21C7),    // \leftleftarrows
	0x13: rune(0x21C9),    // \rightrightarrows
	0x14: rune(0x21C8),    // \upuparrows
	0x15: rune(0x21CA),    // \downdownarrows
	0x16: rune(0x21BE),    // \upharpoonright
	0x17: rune(0x21C2),    // \downharpoonright
	0x18: rune(0x21BF),    // \upharpoonleft
	0x19: rune(0x21C3),    // \downharpoonleft
	0x1A: rune(0x21A3),    // \rightarrowtail
	0x1B: rune(0x21A2),    // \leftarrowtail
	0x1C: rune(0x21C6),    // \leftrightarrows
	0x1D: rune(0x21C4),    // \rightleftarrows
	0x1E: rune(0x21B0),    // \Lsh
	0x1F: rune(0x21B1),    // \Rsh
	0x20: rune(0x21DD),    // \rightsquigarrow
	0x21: rune(0x21AD),    // \leftrightsquigarrow
	0x22: rune(0x21AB),    // \looparrowleft
	0x23: rune(0x21AC),    // \looparrowright
	0x24: rune(0x2257),    // \circeq
	0x25: rune(0x227F),    // \succsim
	0x26: rune(0x2273),    // \gtrsim
	0x27: rune(0x2A86),    // \gtrapprox
	0x28: rune(0x22B8),    // \multimap
	0x29: rune(0x2234),    // \therefore
	0x2A: rune(0x2235),    // \because
	0x2B: rune(0x2251),    // \doteqdot
	0x2C: rune(0x225C),    // \triangleq
	0x2D: rune(0x227E),    // \precsim
	0x2E: rune(0x2272),    // \lesssim
	0x2F: rune(0x2A85),    // \lessapprox
	0x30: rune(0x2A95),    // \eqslantless
	0x31: rune(0x2A96),    // \eqslantgtr
	0x32: rune(0x22DE),    // \curlyeqprec
	0x33: rune(0x22DF),    // \curlyeqsucc
	0x34: rune(0x227C),    // \preccurlyeq
	0x35: rune(0x2266),    // \leqq
	0x36: rune(0x2A7D),    // \leqslant
	0x37: rune(0x2276),    // \lessgtr
	0x38: rune(0x2035),    // \backprime
	0x39: rune(0xE503),    // the dash of \dashrightarrow and \dashleftarrow
	0x3A: rune(0x2253),    // \risingdotseq
	0x3B: rune(0x2252),    // \fallingdotseq
	0x3C: rune(0x227D),    // \succcurlyeq
	0x3D: rune(0x2267),    // \geqq
	0x3E: rune(0x2A7E),    // \geqslant
	0x3F: rune(0x2277),    // \gtrless
	0x40: rune(0x228F),    // \sqsubset
	0x41: rune(0x2290),    // \sqsupset
	0x42: rune(0x22B3),    // \vartriangleright
	0x43: rune(0x22B2),    // \vartriangleleft
	0x44: rune(0x22B5),    // \trianglerighteq
	0x45: rune(0x22B4),    // \trianglelefteq
	0x46: rune(0x2605),    // \bigstar
	0x47: rune(0x226C),    // \between
	0x48: rune(0x25BE),    // \blacktriangledown
	0x49: rune(0x25B6),    // \blacktriangleright
	0x4A: rune(0x25C0),    // \blacktriangleleft
	0x4B: rune(0xE504),    // the head of \dashrightarrow
	0x4C: rune(0xE505),    // the head of \dashleftarrow
	0x4D: rune(0x25B5),    // \vartriangle
	0x4E: rune(0x25B4),    // \blacktriangle
	0x4F: rune(0x25BF),    // \triangledown
	0x50: rune(0x2256),    // \eqcirc
	0x51: rune(0x22DA),    // \lesseqgtr
	0x52: rune(0x22DB),    // \gtreqless
	0x53: rune(0x2A8B),    // \lesseqqgtr
	0x54: rune(0x2A8C),    // \gtreqqless
	0x55: rune(0x00A5),    // \yen
	0x56: rune(0x21DB),    // \Rrightarrow
	0x57: rune(0x21DA),    // \Lleftarrow
	0x58: rune(0x2713),    // \checkmark
	0x59: rune(0x22BB),    // \veebar
	0x5A: rune(0x22BC),    // \barwedge
	0x5B: rune(0x2A5E),    // \doublebarwedge
	0x5C: rune(0x2220),    // \angle
	0x5D: rune(0x2221),    // \measuredangle
	0x5E: rune(0x2222),    // \sphericalangle
	0x5F: "uni221D.alt",   // \varpropto
	0x60: "uni2323.small", // \smallsmile
	0x61: "uni2322.small", // \smallfrown
	0x62: rune(0x22D0),    // \Subset
	0x63: rune(0x22D1),    // \Supset
	0x64: rune(0x22D3),    // \Cup
	0x65: rune(0x22D2),    // \Cap
	0x66: rune(0x22CF),    // \curlywedge
	0x67: rune(0x22CE),    // \curlyvee
	0x68: rune(0x22CB),    // \leftthreetimes
	0x69: rune(0x22CC),    // \rightthreetimes
	0x6A: rune(0x2AC5),    // \subseteqq
	0x6B: rune(0x2AC6),    // \supseteqq
	0x6C: rune(0x224F),    // \bumpeq
	0x6D: rune(0x224E),    // \Bumpeq
	0x6E: rune(0x22D8),    // \lll
	0x6F: rune(0x22D9),    // \ggg
	0x70: rune(0x231C),    // \ulcorner
	0x71: rune(0x231D),    // \urcorner
	0x72: rune(0x24C7),    // \circledR
	0x73: rune(0x24C8),    // \circledS
	0x74: rune(0x22D4),    // \pitchfork
	0x75: rune(0x2214),    // \dotplus
	0x76: rune(0x223D),    // \backsim
	0x77: rune(0x22CD),    // \backsimeq
	0x78: rune(0x231E),    // \llcorner
	0x79: rune(0x231F),    // \lrcorner
	0x7A: rune(0x2720),    // \maltese
	0x7B: rune(0x2201),    // \complement
	0x7C: rune(0x22BA),    // \intercal
	0x7D: rune(0x229A),    // \circledcirc
	0x7E: rune(0x229B),    // \circledast
	0x7F: rune(0x229D),    // \circleddash
}

var msbSlots = map[int]any{
	0x00: "uni2268.alt",   // \lvertneqq
	0x01: "uni2269.alt",   // \gvertneqq
	0x02: rune(0x2270),    // \nleq
	0x03: rune(0x2271),    // \ngeq
	0x04: rune(0x226E),    // \nless
	0x05: rune(0x226F),    // \ngtr
	0x06: rune(0x2280),    // \nprec
	0x07: rune(0x2281),    // \nsucc
	0x08: rune(0x2268),    // \lneqq
	0x09: rune(0x2269),    // \gneqq
	0x0A: "uni2A7D0338",   // \nleqslant
	0x0B: "uni2A7E0338",   // \ngeqslant
	0x0C: rune(0x2A87),    // \lneq
	0x0D: rune(0x2A88),    // \gneq
	0x0E: "uni2AAF0338",   // \npreceq
	0x0F: "uni2AB00338",   // \nsucceq
	0x10: rune(0x22E8),    // \precnsim
	0x11: rune(0x22E9),    // \succnsim
	0x12: rune(0x22E6),    // \lnsim
	0x13: rune(0x22E7),    // \gnsim
	0x14: "uni22660338",   // \nleqq
	0x15: "uni22670338",   // \ngeqq
	0x16: rune(0x2AB5),    // \precneqq
	0x17: rune(0x2AB6),    // \succneqq
	0x18: rune(0x2AB9),    // \precnapprox
	0x19: rune(0x2ABA),    // \succnapprox
	0x1A: rune(0x2A89),    // \lnapprox
	0x1B: rune(0x2A8A),    // \gnapprox
	0x1C: rune(0x2241),    // \nsim
	0x1D: rune(0x2247),    // \ncong
	0x1E: rune(0x27CB),    // \diagup
	0x1F: rune(0x27CD),    // \diagdown
	0x20: "uni228A.alt",   // \varsubsetneq
	0x21: "uni228B.alt",   // \varsupsetneq
	0x22: "uni2AC50338",   // \nsubseteqq
	0x23: "uni2AC60338",   // \nsupseteqq
	0x24: rune(0x2ACB),    // \subsetneqq
	0x25: rune(0x2ACC),    // \supsetneqq
	0x26: "uni2ACB.alt",   // \varsubsetneqq
	0x27: "uni2ACC.alt",   // \varsupsetneqq
	0x28: rune(0x228A),    // \subsetneq
	0x29: rune(0x228B),    // \supsetneq
	0x2A: rune(0x2288),    // \nsubseteq
	0x2B: rune(0x2289),    // \nsupseteq
	0x2C: rune(0x2226),    // \nparallel
	0x2D: rune(0x2224),    // \nmid
	0x2E: "uni2224.short", // \nshortmid
	0x2F: "uni2226.short", // \nshortparallel
	0x30: rune(0x22AC),    // \nvdash
	0x31: rune(0x22AE),    // \nVdash
	0x32: rune(0x22AD),    // \nvDash
	0x33: rune(0x22AF),    // \nVDash
	0x34: rune(0x22ED),    // \ntrianglerighteq
	0x35: rune(0x22EC),    // \ntrianglelefteq
	0x36: rune(0x22EA),    // \ntriangleleft
	0x37: rune(0x22EB),    // \ntriangleright
	0x38: rune(0x219A),    // \nleftarrow
	0x39: rune(0x219B),    // \nrightarrow
	0x3A: rune(0x21CD),    // \nLeftarrow
	0x3B: rune(0x21CF),    // \nRightarrow
	0x3C: rune(0x21CE),    // \nLeftrightarrow
	0x3D: rune(0x21AE),    // \nleftrightarrow
	0x3E: rune(0x22C7),    // \divideontimes
	0x3F: rune(0x2205),    // \varnothing
	0x40: rune(0x2204),    // \nexists
	0x41: rune(0x1D538),   // \mathbb{A}
	0x42: rune(0x1D539),   // \mathbb{B}
	0x43: rune(0x2102),    // \mathbb{C}
	0x44: rune(0x1D53B),   // \mathbb{D}
	0x45: rune(0x1D53C),   // \mathbb{E}
	0x46: rune(0x1D53D),   // \mathbb{F}
	0x47: rune(0x1D53E),   // \mathbb{G}
	0x48: rune(0x210D),    // \mathbb{H}
	0x49: rune(0x1D540),   // \mathbb{I}
	0x4A: rune(0x1D541),   // \mathbb{J}
	0x4B: rune(0x1D542),   // \mathbb{K}
	0x4C: rune(0x1D543),   // \mathbb{L}
	0x4D: rune(0x1D544),   // \mathbb{M}
	0x4E: rune(0x2115),    // \mathbb{N}
	0x4F: rune(0x1D546),   // \mathbb{O}
	0x50: rune(0x2119),    // \mathbb{P}
	0x51: rune(0x211A),    // \mathbb{Q}
	0x52: rune(0x211D),    // \mathbb{R}
	0x53: rune(0x1D54A),   // \mathbb{S}
	0x54: rune(0x1D54B),   // \mathbb{T}
	0x55: rune(0x1D54C),   // \mathbb{U}
	0x56: rune(0x1D54D),   // \mathbb{V}
	0x57: rune(0x1D54E),   // \mathbb{W}
	0x58: rune(0x1D54F),   // \mathbb{X}
	0x59: rune(0x1D550),   // \mathbb{Y}
	0x5A: rune(0x2124),    // \mathbb{Z}

	// the wide accents, which amsfonts takes for \widehat and \widetilde of
	// an argument wider than two em
	0x5B: "uni0302.h5", 0x5C: "uni0302.h6",
	0x5D: "tildecomb.h5", 0x5E: "tildecomb.h6",
	0x60: rune(0x2132),    // \Finv
	0x61: rune(0x2141),    // \Game
	0x66: rune(0x2127),    // \mho
	0x67: rune(0x00F0),    // \eth
	0x68: rune(0x2242),    // \eqsim
	0x69: rune(0x2136),    // \beth
	0x6A: rune(0x2137),    // \gimel
	0x6B: rune(0x2138),    // \daleth
	0x6C: rune(0x22D6),    // \lessdot
	0x6D: rune(0x22D7),    // \gtrdot
	0x6E: rune(0x22C9),    // \ltimes
	0x6F: rune(0x22CA),    // \rtimes
	0x70: "uni2223.short", // \shortmid
	0x71: "uni2225.short", // \shortparallel
	0x72: "uni2216.small", // \smallsetminus
	0x73: "uni223C.thick", // \thicksim
	0x74: "uni2248.thick", // \thickapprox
	0x75: rune(0x224A),    // \approxeq
	0x76: rune(0x2AB8),    // \succapprox
	0x77: rune(0x2AB7),    // \precapprox
	0x78: rune(0x21B6),    // \curvearrowleft
	0x79: rune(0x21B7),    // \curvearrowright
	0x7A: rune(0x03DD),    // \digamma
	0x7B: rune(0x1D718),   // \varkappa
	0x7C: rune(0x1D55C),   // \Bbbk
	0x7D: "uni210F.alt",   // \hslash
	0x7E: rune(0x210F),    // \hbar
	0x7F: rune(0x03F6),    // \backepsilon
}

// amsAccents lists the positions of MSB which hold the wide accents, in
// increasing width: the circumflex and the tilde.
var amsAccents = [][]int{{0x5B, 0x5C}, {0x5D, 0x5E}}
