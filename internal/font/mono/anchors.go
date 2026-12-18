// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"errors"
	"math"
	"unicode"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// setAnchors gives the letters and the combining marks of the monospace the
// anchors of the regular (glyphs.BaseAnchors, glyphs.MarkAnchor), moved with
// the glyphs into the cell.  With them the font builder sets a combining mark
// on the letter before it (GPOS mark), takes the capital form of a mark
// above after a capital or a letter with an ascender and the dotless i and j
// before a mark above (GSUB ccmp), and marks the combining marks as such
// (GDEF).  Without the positioning a mark stands over the middle of the cell
// before it.
func setAnchors(gs []Glyph, b design.Params, r Rules) {
	for i := range gs {
		g := &gs[i]
		if len(g.Path) == 0 {
			continue
		}
		if g.Name == "uni0332" {
			// The low line stays at the cell before it (lowLine).
			g.Anchors = []glyphs.Anchor{{Class: "unpositioned"}}
			continue
		}
		if a, ok := glyphs.MarkAnchor(b, g.Name); ok {
			// markGlyph moves the frame of the mark by this much.
			a.X += math.Round(design.NAdvance(b)/2 - r.Advance/2)
			g.Anchors = append([]glyphs.Anchor{a}, markMarkAnchors(g.Path, a.Class)...)
			continue
		}
		if !anchoredLetter(g.Name) || g.Base != "" {
			if anchored(*g) {
				g.Anchors = ownAnchors(g.Path, b)
			}
			continue
		}
		raw, _, err := draw(g.Name, g.Params)
		if err != nil || len(raw) == 0 {
			continue
		}
		// The glyph stands in the cell where the fit has moved the
		// rounded outline; l is placed by its stem, whose foot is drawn.
		rx0, _, _, _ := raw.Round().BBox()
		x0, _, _, _ := g.Path.BBox()
		if g.Name == "l" {
			h := g.Params.XHeight / 2
			x0, rx0 = g.Path.CrossingsX(h)[0], raw.Round().CrossingsX(h)[0]
		}
		for _, a := range glyphs.BaseAnchors(g.Params, g.Name, raw) {
			a.X += x0 - rx0
			if g.Name == "h" && a.Class == "top" {
				a.X, a.Y = hTop(g.Path, b)
			}
			g.Anchors = append(g.Anchors, a)
		}
	}
	if r.Oblique {
		y0 := b.XHeight / 2
		for i := range gs {
			for k := range gs[i].Anchors {
				a := &gs[i].Anchors[k]
				a.X = math.Round(a.X + r.Slant*(a.Y-y0))
			}
		}
	}
}

// anchored says whether the glyph is a letter or a figure beyond those of
// anchoredLetter, which takes the anchors of its own outline (ownAnchors).
func anchored(g Glyph) bool {
	return g.Advance > 0 && len(g.Path) > 0 && (unicode.IsLetter(g.Rune) || unicode.IsDigit(g.Rune))
}

// ownAnchors returns the anchors of a glyph for the combining marks, from its
// outline.  The anchors stand over the middle of the ink.  The top anchor
// stands where the letters have it: at the x-height for a glyph which does
// not rise above it, and at the height which the capitals and the letters with
// an ascender have (glyphs.BaseAnchors) for a glyph whose top is near the cap
// height or the ascender, so that it takes the capital forms of the marks as
// they do; the top of any other glyph carries the anchor at the same gap over
// the ink.  The bottom anchor stands on the baseline, or under the lowest ink
// of a glyph with a descender.
func ownAnchors(path outline.Path, b design.Params) []glyphs.Anchor {
	x0, y0, x1, y1 := path.BBox()
	x := math.Round((x0 + x1) / 2)
	// The tolerance is that of the overshoot of the capitals: a round
	// capital or figure stands above the cap height by as much.
	tol := 2 * b.OvershootUpper
	over := b.Acc.GapCap - b.Acc.Gap
	top := y1 + over
	switch {
	case y1 <= b.XHeight+tol:
		top = b.XHeight
	case math.Abs(y1-b.CapHeight) <= tol:
		top = b.CapHeight + over
	case math.Abs(y1-b.Ascender) <= tol:
		top = b.Ascender + over
	}
	bottom := 0.0
	if y0 < -2*math.Max(math.Max(b.OvershootLower, b.OvershootUpper), b.DiagOvershoot) {
		bottom = math.Round(y0)
	}
	return []glyphs.Anchor{
		{Class: "top", X: x, Y: math.Round(top)},
		{Class: "bottom", X: x, Y: bottom},
	}
}

// markMarkAnchors returns the anchor of a combining mark of the class class
// on which a second mark is set (GPOS mkmk): over the middle of the ink of
// the mark and at its top, or under it and at its bottom.  The second mark
// then stands at the gap of the marks over the first.
func markMarkAnchors(path outline.Path, class string) []glyphs.Anchor {
	x0, y0, x1, y1 := path.BBox()
	x := math.Round((x0 + x1) / 2)
	switch class {
	case "top":
		return []glyphs.Anchor{{Class: "mktop", X: x, Y: math.Round(y1)}}
	case "bottom":
		return []glyphs.Anchor{{Class: "mkbottom", X: x, Y: math.Round(y0)}}
	}
	return nil
}

// anchoredLetter says whether the glyph is a letter which carries the anchors
// of the marks: a to z, A to Z, the dotless i and j and the Turkish i.
func anchoredLetter(name string) bool {
	if len(name) == 1 {
		c := name[0]
		return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	return name == "dotlessi" || name == "uni0237" || name == "i.loclTRK"
}

// hTop returns the anchor of the marks above h, whose outline is path: over
// the middle of its arch, at the height of the anchor of the capitals, so
// that the capital form of the mark, which h takes, stands beside the
// ascender and not above it.
func hTop(path outline.Path, b design.Params) (x, y float64) {
	c := path.CrossingsX(b.XHeight / 2)
	a, _ := glyphs.MarkAnchor(b, "uni0302.case")
	return math.Round((c[1] + c[len(c)-1]) / 2), a.Y
}

// hCircumflex draws ĥ: h with the capital form of the circumflex at the
// anchor which hTop gives, joined to it.
func hCircumflex(b design.Params, r Rules) Glyph {
	h := place("h", b, r)
	m := place("uni0302.case", b, r)
	out := Glyph{Glyph: glyphs.Glyph{Name: "hcircumflex", Rune: runeOf("hcircumflex"), Advance: r.Advance}, Params: h.Params}
	if h.Err != nil || m.Err != nil {
		out.Err = errors.Join(h.Err, m.Err)
		return out
	}
	a, _ := glyphs.MarkAnchor(b, "uni0302.case")
	a.X += math.Round(design.NAdvance(b)/2 - r.Advance/2)
	x, y := hTop(h.Path, b)
	// The narrow h of the cell brings the circumflex onto the ascender:
	// the two are joined into one outline.
	path, err := unionSafe(append(append(outline.Path{}, h.Path...), moveXY(m.Path, x-a.X, y-a.Y)...))
	if err != nil {
		out.Err = err
		return out
	}
	out.Path = path.Round()
	out.Ink = inkWidth(out.Path)
	return out
}

func init() { drawings["hcircumflex"] = hCircumflex }
