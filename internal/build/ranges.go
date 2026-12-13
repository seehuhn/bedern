// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package build

import (
	"golang.org/x/text/encoding/charmap"

	"seehuhn.de/go/sfnt/cmap"
	"seehuhn.de/go/sfnt/os2"
)

// unicodeBlock is a range of code points, inclusive, of the bit of the OS/2
// field ulUnicodeRange.
type unicodeBlock struct {
	bit      os2.UnicodeRangeBit
	from, to rune
}

// unicodeBlocks are the ranges of ulUnicodeRange.  The bit 57, for the code
// points beyond the Basic Multilingual Plane, is set by the library.
var unicodeBlocks = []unicodeBlock{
	{0, 0x0020, 0x007F}, {1, 0x0080, 0x00FF}, {2, 0x0100, 0x017F},
	{3, 0x0180, 0x024F}, {4, 0x0250, 0x02AF}, {4, 0x1D00, 0x1DBF},
	{5, 0x02B0, 0x02FF}, {5, 0xA700, 0xA71F}, {6, 0x0300, 0x036F},
	{6, 0x1DC0, 0x1DFF}, {7, 0x0370, 0x03FF}, {8, 0x2C80, 0x2CFF},
	{9, 0x0400, 0x052F}, {9, 0x2DE0, 0x2DFF}, {9, 0xA640, 0xA69F},
	{10, 0x0530, 0x058F}, {11, 0x0590, 0x05FF}, {12, 0xA500, 0xA63F},
	{13, 0x0600, 0x06FF}, {13, 0x0750, 0x077F}, {14, 0x07C0, 0x07FF},
	{15, 0x0900, 0x097F}, {16, 0x0980, 0x09FF}, {17, 0x0A00, 0x0A7F},
	{18, 0x0A80, 0x0AFF}, {19, 0x0B00, 0x0B7F}, {20, 0x0B80, 0x0BFF},
	{21, 0x0C00, 0x0C7F}, {22, 0x0C80, 0x0CFF}, {23, 0x0D00, 0x0D7F},
	{24, 0x0E00, 0x0E7F}, {25, 0x0E80, 0x0EFF}, {26, 0x10A0, 0x10FF},
	{26, 0x2D00, 0x2D2F}, {27, 0x1B00, 0x1B7F}, {28, 0x1100, 0x11FF},
	{29, 0x1E00, 0x1EFF}, {29, 0x2C60, 0x2C7F}, {29, 0xA720, 0xA7FF},
	{30, 0x1F00, 0x1FFF}, {31, 0x2000, 0x206F}, {31, 0x2E00, 0x2E7F},
	{32, 0x2070, 0x209F}, {33, 0x20A0, 0x20CF}, {34, 0x20D0, 0x20FF},
	{35, 0x2100, 0x214F}, {36, 0x2150, 0x218F}, {37, 0x2190, 0x21FF},
	{37, 0x27F0, 0x27FF}, {37, 0x2900, 0x297F}, {37, 0x2B00, 0x2BFF},
	{38, 0x2200, 0x22FF}, {38, 0x27C0, 0x27EF}, {38, 0x2980, 0x29FF},
	{38, 0x2A00, 0x2AFF}, {39, 0x2300, 0x23FF}, {40, 0x2400, 0x243F},
	{41, 0x2440, 0x245F}, {42, 0x2460, 0x24FF}, {43, 0x2500, 0x257F},
	{44, 0x2580, 0x259F}, {45, 0x25A0, 0x25FF}, {46, 0x2600, 0x26FF},
	{47, 0x2700, 0x27BF}, {48, 0x3000, 0x303F}, {49, 0x3040, 0x309F},
	{50, 0x30A0, 0x30FF}, {50, 0x31F0, 0x31FF}, {51, 0x3100, 0x312F},
	{51, 0x31A0, 0x31BF}, {52, 0x3130, 0x318F}, {53, 0xA840, 0xA87F},
	{54, 0x3200, 0x32FF}, {55, 0x3300, 0x33FF}, {56, 0xAC00, 0xD7AF},
	{58, 0x10900, 0x1091F}, {59, 0x2E80, 0x2FFF}, {59, 0x3400, 0x4DBF},
	{59, 0x4E00, 0x9FFF}, {59, 0x20000, 0x2A6DF}, {60, 0xE000, 0xF8FF},
	{61, 0xF900, 0xFAFF}, {61, 0x2F800, 0x2FA1F}, {62, 0xFB00, 0xFB4F},
	{63, 0xFB50, 0xFDFF}, {64, 0xFE20, 0xFE2F}, {65, 0xFE10, 0xFE1F},
	{65, 0xFE30, 0xFE4F}, {66, 0xFE50, 0xFE6F}, {67, 0xFE70, 0xFEFF},
	{68, 0xFF00, 0xFFEF}, {69, 0xFFF0, 0xFFFF}, {70, 0x0F00, 0x0FFF},
	{71, 0x0700, 0x074F}, {72, 0x0780, 0x07BF}, {73, 0x0D80, 0x0DFF},
	{74, 0x1000, 0x109F}, {75, 0x1200, 0x139F}, {75, 0x2D80, 0x2DDF},
	{76, 0x13A0, 0x13FF}, {77, 0x1400, 0x167F}, {78, 0x1680, 0x169F},
	{79, 0x16A0, 0x16FF}, {80, 0x1780, 0x17FF}, {80, 0x19E0, 0x19FF},
	{81, 0x1800, 0x18AF}, {82, 0x2800, 0x28FF}, {83, 0xA000, 0xA4CF},
	{84, 0x1700, 0x177F}, {88, 0x1D000, 0x1D24F}, {89, 0x1D400, 0x1D7FF},
	{90, 0xF0000, 0x10FFFD}, {91, 0xFE00, 0xFE0F}, {91, 0xE0100, 0xE01EF},
	{92, 0xE0000, 0xE007F}, {99, 0x4DC0, 0x4DFF}, {122, 0x1F000, 0x1F09F},
}

// minScriptLetters is the number of characters of a script which a font needs
// to declare the script.
const minScriptLetters = 10

// isScript says whether the Unicode range of the bit is that of a script
// other than Latin, Greek and Cyrillic, rather than of signs.
func isScript(bit os2.UnicodeRangeBit) bool {
	return (bit >= 10 && bit <= 28) || (bit >= 70 && bit <= 87) || bit == 8
}

// codePages are the Windows code pages with a bit of ulCodePageRange.
var codePages = []struct {
	bit os2.CodePage
	cm  *charmap.Charmap
}{
	{os2.CP1252, charmap.Windows1252},
	{os2.CP1250, charmap.Windows1250},
	{os2.CP1251, charmap.Windows1251},
	{os2.CP1253, charmap.Windows1253},
	{os2.CP1254, charmap.Windows1254},
	{os2.CP1257, charmap.Windows1257},
}

// rangesOf returns the fields ulUnicodeRange and ulCodePageRange of the OS/2
// table for a font with the character map cm.  A Unicode range is set if the
// font has a character in it.  A code page is set if the font has all of its
// printable characters.
func rangesOf(cm cmap.Subtable) (os2.UnicodeRange, os2.CodePageRange) {
	var ur os2.UnicodeRange
	var cp os2.CodePageRange
	has := func(r rune) bool { return cm.Lookup(r) != 0 }
	lo, hi := cm.CodeRange()
	var count [128]int
	for _, b := range unicodeBlocks {
		if b.to < lo || b.from > hi {
			continue
		}
		for r := max(b.from, lo); r <= min(b.to, hi); r++ {
			if has(r) {
				count[b.bit]++
			}
		}
	}
	for bit, n := range count {
		// A single sign of a script, such as the baht sign among the
		// currency signs, does not make a font one for that script.
		need := 1
		if isScript(os2.UnicodeRangeBit(bit)) {
			need = minScriptLetters
		}
		if n >= need {
			ur.Set(os2.UnicodeRangeBit(bit))
		}
	}
	for _, page := range codePages {
		all := true
		for c := 0x20; c < 0x100 && all; c++ {
			if c == 0x7F {
				continue
			}
			if r := page.cm.DecodeByte(byte(c)); r != '�' && !has(r) {
				all = false
			}
		}
		if all {
			cp.Set(page.bit)
		}
	}
	return ur, cp
}
