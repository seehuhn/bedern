// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package assembly

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// The fit of the side spaces.
//
// The table fitTable (fit_table.go) gives for every glyph which is not
// composed its two side spaces, measured horizontally in the italic from the
// edges of the advance to the leftmost and the rightmost ink of the band of
// the glyph: from the baseline to the x-height for the lowercase, to the cap
// height for the others, and the whole ink where the band has none.  A shear
// about the baseline moves both edges of the white at one height by the same
// amount, so that these distances are those of the upright description.  The
// table describes the glyphs as sides, not as changes of the drawing: the
// assembly moves each glyph so that its left side is that of the table and
// sets its advance from the right side.

// Sides are the side spaces of a glyph.
type Sides struct{ Left, Right float64 }

// band returns the heights between which the sides of a glyph are measured.
func band(name string, r rune) (lo, hi float64) {
	rp := design.Regular()
	if r >= 'a' && r <= 'z' || name == "dotlessi" || name == "uni0237" {
		return 0, rp.XHeight
	}
	return 0, rp.CapHeight
}

// sidesOf returns the sides of the glyph as it stands, and false for a glyph
// without ink.
func sidesOf(g glyphs.Glyph) (Sides, bool) {
	if len(g.Path) == 0 {
		return Sides{}, false
	}
	lo, hi := band(g.Name, g.Rune)
	x0, x1 := inkSpan(g.Path, lo, hi)
	if math.IsInf(x0, 0) {
		x0, _, x1, _ = g.Path.BBox()
	}
	return Sides{x0, g.Advance - x1}, true
}

// fitted returns the glyph moved and with the advance which give it the
// sides s.
func fitted(g glyphs.Glyph, s Sides) glyphs.Glyph {
	now, ok := sidesOf(g)
	if !ok {
		return g
	}
	dx := fitShift(g, s)
	g.Path = moved(g.Path, dx, 0)
	g.Advance = math.Round(g.Advance + dx + s.Right - now.Right)
	return g
}

// fitShift returns how far fitted moves the glyph to give it the sides s.
func fitShift(g glyphs.Glyph, s Sides) float64 {
	now, ok := sidesOf(g)
	if !ok {
		return 0
	}
	return math.Round(s.Left - now.Left)
}

// Sidings returns the sides of the bases as the table would have them for
// the glyphs as they are built with p (with or without the fit), by
// name.
func Sidings(p Params) (map[string]Sides, error) {
	gs, err := bases(p)
	if err != nil {
		return nil, err
	}
	if p.Fit {
		for i := range gs {
			if s, ok := p.Fits[gs[i].Name]; ok {
				gs[i] = fitted(gs[i], s)
			}
		}
	}
	out := map[string]Sides{}
	for _, g := range gs {
		if s, ok := sidesOf(g); ok {
			out[g.Name] = Sides{math.Round(s.Left), math.Round(s.Right)}
		}
	}
	return out, nil
}

// BoldAnchorSpace is what the bold italic adds to each drawn side of the
// anchors of its fit, n and o for the lowercase and H and O for the capitals.
const BoldAnchorSpace = 16

// boldAnchors are the letters whose sides in the bold italic are their drawn
// sides plus BoldAnchorSpace.
const boldAnchors = "noHO"

// boldLike gives for the letters of the bold italic which are made from
// others the letters whose fitted sides they follow, left and right; an
// empty name keeps the rule of the figures for that side.
var boldLike = map[string][2]string{
	"AE": {"A", "E"}, "Dcroat": {"D", "D"}, "Eng": {"N", "N"}, "Eth": {"D", "D"},
	"Hbar": {"H", "H"}, "IJ": {"I", "J"}, "Ldot": {"L", ""}, "Lslash": {"L", "L"},
	"OE": {"O", "E"}, "Oslash": {"O", "O"}, "Tbar": {"T", "T"}, "Thorn": {"P", "P"},
	"ae": {"a", "e"}, "dcroat": {"d", "d"}, "dotlessi": {"i", "i"}, "eng": {"n", "n"},
	"eth": {"o", "o"}, "f_b": {"f", "b"}, "f_h": {"f", "h"}, "f_k": {"f", "k"},
	"ff": {"f", "f"}, "ffl": {"f", "l"}, "fl": {"f", "l"}, "hbar": {"h", "h"},
	"ij": {"i", "j"}, "kgreenlandic": {"k", "k"}, "ldot": {"l", ""}, "longs": {"f", "f"},
	"lslash": {"l", "l"}, "mu": {"u", "u"}, "oe": {"o", "e"}, "oslash": {"o", "o"},
	"tbar": {"t", "t"}, "thorn": {"p", "p"}, "uni0237": {"j", "j"},
}

// BoldSidings returns the sides which the fit table of the bold italic is to
// hold.  The letters a to z and A to Z keep the sides of the table, except
// the anchors, whose sides are their drawn sides plus BoldAnchorSpace; the
// others are fitted against the anchors by measurement
// (tools/measure/fititalic.py --bold in the private repository), which
// changes the table through cmd/italicfont -bold -write-fit -apply.  The
// figures and the other letters follow a rule: the sides of the glyph as the
// bold italic draws it, changed by what the fit table of the italic changes
// in the italic as drawn; a letter of boldLike then moves each side by as
// much as the fit moves that side of the letter it follows from the rule.
func BoldSidings() (map[string]Sides, error) {
	pb, pi := Bold(), Default()
	pb.Fit, pi.Fit = false, false
	bold, err := bases(pb)
	if err != nil {
		return nil, err
	}
	drawn, err := bases(pi)
	if err != nil {
		return nil, err
	}
	was := map[string]glyphs.Glyph{}
	for _, g := range drawn {
		was[g.Name] = g
	}
	rule := map[string]Sides{}
	out := map[string]Sides{}
	for _, g := range bold {
		want, ok := fitTable[g.Name]
		k := kind(g)
		if !ok || !(k == "lower" || k == "upper" || k == "other" && g.Name != ".notdef" || g.Name == "dotlessi" || g.Name == "uni0237") {
			continue
		}
		now, ok1 := sidesOf(g)
		old, ok2 := sidesOf(was[g.Name])
		if !ok1 || !ok2 {
			continue
		}
		rule[g.Name] = Sides{math.Round(now.Left + want.Left - old.Left), math.Round(now.Right + want.Right - old.Right)}
		out[g.Name] = rule[g.Name]
		switch {
		case len(g.Name) == 1 && strings.Contains(boldAnchors, g.Name):
			out[g.Name] = Sides{math.Round(now.Left + BoldAnchorSpace), math.Round(now.Right + BoldAnchorSpace)}
		case len(g.Name) == 1 && (k == "lower" || k == "upper"):
			if s, ok := fitTableBold[g.Name]; ok {
				out[g.Name] = s
			}
		}
	}
	for n, like := range boldLike {
		s, ok := out[n]
		if !ok {
			continue
		}
		if l := like[0]; l != "" {
			s.Left += out[l].Left - rule[l].Left
		}
		if r := like[1]; r != "" {
			s.Right += out[r].Right - rule[r].Right
		}
		out[n] = s
	}
	return out, nil
}

// WriteTable writes the Go source of the fit table with the given sides.
func WriteTable(w io.Writer, sides map[string]Sides) error {
	return writeTable(w, "fitTable", "go run ./cmd/italicfont -write-fit",
		"the side spaces of the glyphs which are not composed (fit.go)", sides)
}

// WriteBoldTable writes the Go source of the fit table of the bold italic.
func WriteBoldTable(w io.Writer, sides map[string]Sides) error {
	return writeTable(w, "fitTableBold", "go run ./cmd/italicfont -bold -write-fit",
		"the side spaces of the letters and figures of the bold italic (fit.go)", sides)
}

// writeTable writes the source of a fit table, the variable name, produced
// by the command cmd.
func writeTable(w io.Writer, name, cmd, what string, sides map[string]Sides) error {
	names := make([]string, 0, len(sides))
	for n := range sides {
		names = append(names, n)
	}
	slices.Sort(names)
	if _, err := fmt.Fprintf(w, `// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

// Code generated by %s; DO NOT EDIT.

package assembly

// %s gives %s.
var %s = map[string]Sides{
`, cmd, name, what, name); err != nil {
		return err
	}
	for _, n := range names {
		s := sides[n]
		if _, err := fmt.Fprintf(w, "\t%q: {%g, %g},\n", n, s.Left, s.Right); err != nil {
			return err
		}
	}
	_, err := fmt.Fprint(w, "}\n")
	return err
}

// ItalicCorrection returns the italic correction of the glyph: the rightmost
// ink above half its height (half the x-height for the lowercase letters
// without ascender, half the cap height for the others) less the advance,
// plus pad, and zero where that is negative.
func ItalicCorrection(g glyphs.Glyph, pad float64) float64 {
	if len(g.Path) == 0 {
		return 0
	}
	rp := design.Regular()
	h := rp.CapHeight
	if _, _, _, top := g.Path.BBox(); top < rp.XHeight+40 {
		h = rp.XHeight
	}
	_, x1 := inkSpan(g.Path, h/2, 2*rp.CapHeight)
	return math.Max(0, math.Round(x1-g.Advance+pad))
}

// WriteGlyphTable writes for every glyph its name, group, advance, sides and
// italic correction (with the pad of 10).
func WriteGlyphTable(w io.Writer, gs []glyphs.Glyph) error {
	for _, g := range gs {
		s, _ := sidesOf(g)
		if _, err := fmt.Fprintf(w, "%-16s %-8s %5.0f %6.0f %6.0f %4.0f\n", g.Name, kind(g), g.Advance, s.Left, s.Right, ItalicCorrection(g, 10)); err != nil {
			return err
		}
	}
	return nil
}
