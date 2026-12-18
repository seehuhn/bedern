// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The glyphs beyond ASCII.  A composed letter of the regular is its base
// letter as the monospace fits it, with the mark which the regular's
// composition code places on it with the parameters of that fit, standing
// where the base stands in the cell.  The other glyphs of the regular are
// built by the fit of the glyph which they resemble (like), or with the base
// parameters, and kept where their ink fits the cell.

// like names, for a glyph of the regular which is not composed, the ASCII
// glyph whose fit it takes.
var like = map[string]string{
	"dotlessi": "i",
	"dotlessj": "j",
	"oslash":   "o",
	"eth":      "o",
	"Eth":      "D",
	"thorn":    "p",
	"Thorn":    "P",

	"minus":        "plus",
	"plusminus":    "plus",
	"logicalnot":   "plus",
	"mu":           "u",
	"kgreenlandic": "k",
	"Lslash":       "L",
	"Tbar":         "T",
	"Hbar":         "H",
	"Dcroat":       "D",
	"Eng":          "N",
	"dcroat":       "d",
	"hbar":         "h",
}

// left names the glyphs of the regular which the monospace leaves out, with the
// reason.  There are none: the ligatures and the ellipsis are drawn narrower
// (more.go).
var left = map[string]string{}

// composed holds the compositions of the regular by name.
var composed = sync.OnceValue(func() map[string]glyphs.Composition {
	out := map[string]glyphs.Composition{}
	for _, c := range glyphs.Compositions() {
		out[c.Name] = c
	}
	return out
})

// regularNames returns the names and code points of the glyphs of the
// regular which have a code point beyond ASCII and are no combining marks,
// in the order of their code points.
var regularNames = sync.OnceValue(func() []glyphs.Glyph {
	combining := map[string]bool{}
	for _, m := range glyphs.MarkGlyphs() {
		if m.Combining {
			combining[m.Name] = true
		}
	}
	var out []glyphs.Glyph
	for _, g := range glyphs.Set(design.Regular()) {
		if g.Rune <= '~' || combining[g.Name] || len(g.Parts) > 0 {
			continue
		}
		out = append(out, glyphs.Glyph{Name: g.Name, Rune: g.Rune})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Rune < out[j].Rune })
	return out
})

// compose builds the composed letter c on the base as the monospace fits
// it, with the marks at the weights of the monospace.
func compose(m *memo, c glyphs.Composition, b design.Params, r Rules) Glyph {
	baseName := c.Base
	base := m.place(baseName, b, r)
	out := Glyph{Glyph: glyphs.Glyph{Name: c.Name, Rune: c.Rune, Advance: r.Advance, Base: c.Base}}
	if base.Err != nil || base.Placeholder || len(base.Path) == 0 {
		out.Err = base.Err
		return out
	}
	p := lowMarks(c, base.Params)
	path, _, err := draw(c.Name, p)
	if err != nil {
		out.Err = err
		return out
	}
	if err := checkGlyph(p, c.Name); err != nil {
		out.Err = err
		return out
	}
	rb, _, err := draw(baseName, p)
	if err != nil {
		out.Err = err
		return out
	}
	if capHeads[baseName] {
		// The base has its longer serif in both drawings.
		path, rb = headSerif(path, p, CapHead), headSerif(rb, p, CapHead)
	}
	// The composed letter stands where its base stands: the shift of the
	// base in the cell, measured on the base as the regular's code draws it.
	rbx0, _, _, _ := rb.Round().BBox()
	bx0, _, _, _ := base.Path.BBox()
	if baseName == "l" {
		// The drawn foot of l moves its ink; the stem stays in place.
		bx0 = base.Path.CrossingsX(p.XHeight / 2)[0] - (rb.Round().CrossingsX(p.XHeight / 2)[0] - rbx0)
	}
	if c.Joined {
		out.Path = shift(path.Round(), bx0-rbx0)
	} else {
		// The marks are the contours which the composed letter adds to
		// its base; they join the base as the monospace draws it.
		marks := shift(shallowCommas(path[len(rb):], p).Round(), bx0-rbx0)
		out.Path = append(append(outline.Path{}, base.Path...), marks...)
		out.Marks = marks
	}
	if x0, _, x1, _ := out.Path.BBox(); x0 < r.MinSide || r.Advance-x1 < r.MinSide || math.Abs(x0-(r.Advance-x1)) > 1 {
		// The mark reaches too near the edge (the circumflex of J, over
		// the hook, the ogonek of u) or beyond the ink of the base on one
		// side (the caron of l): the letter is centred as a whole and is
		// no longer its base in place.
		if x1-x0 > r.Advance-2*r.MinSide {
			out.Err = fmt.Errorf("mono: %s is wider than the cell", c.Name)
			return out
		}
		out.Path = shift(out.Path, math.Round((r.Advance-x0-x1)/2))
		out.Base, out.Marks = "", nil
	}
	out.Params = p
	out.Ink = inkWidth(out.Path)
	return out
}

// AscenderGap is the least white between an ascender and a mark above it
// which stands closer so that it rises less high above the mark of the
// capital (lowMarks).
const AscenderGap = 30.0

// lowMarks returns the parameters p with which the composed letter c is
// drawn: where the mark above an ascender rises higher than the same mark
// above the capital, the capital form of the mark stands closer to the
// ascender, down to AscenderGap.
func lowMarks(c glyphs.Composition, p design.Params) design.Params {
	capName := strings.ToUpper(c.Name[:1]) + c.Name[1:]
	if _, ok := composed()[capName]; !ok || capName == c.Name {
		return p
	}
	marks := func(name, base string) (outline.Path, float64) {
		path, _, err := draw(name, p)
		rb, _, err2 := draw(base, p)
		if err != nil || err2 != nil || len(path) <= len(rb) {
			return nil, 0
		}
		_, _, _, top := rb.BBox()
		return path[len(rb):], top
	}
	m, top := marks(c.Name, c.Base)
	cm, _ := marks(capName, composed()[capName].Base)
	if len(m) == 0 || len(cm) == 0 {
		return p
	}
	_, y0, _, y1 := m.BBox()
	_, _, _, limit := cm.BBox()
	if y0 < top || y1 <= limit {
		return p
	}
	p.Acc.GapCap -= math.Min(y1-limit, math.Max(0, p.Acc.GapCap-AscenderGap))
	return p
}

// fitLike builds the glyph name with the fit of the glyph l: the tweak and
// the factor of the knob which the fit of l finds for l.
func fitLike(name, l string, b design.Params, r Rules) Glyph {
	base := Fit(l, b, r)
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}}
	p := base.Params
	path, _, err := draw(name, p)
	if err != nil {
		out.Err = err
		return out
	}
	if name == "Eng" {
		// The ball of the hook stands under the foot of the left stem,
		// and the ball of the bold would nearly touch it: it is as
		// large as leaves EngWhite below the baseline.
		for range 4 {
			over := engTop(path) + EngWhite
			if over <= 0 {
				break
			}
			p.Caps.CGSJQ.JBall = whole(p.Caps.CGSJQ.JBall - over)
			if path, _, err = draw(name, p); err != nil {
				out.Err = err
				return out
			}
		}
	}
	if err := checkGlyph(p, name); err != nil {
		out.Err = err
	}
	if name == "Tbar" {
		path = shortBar(path, base.Path, p)
	}
	rounded := path.Round()
	out.Ink = inkWidth(rounded)
	if len(rounded) > 0 {
		x0, _, x1, _ := rounded.BBox()
		rounded = shift(rounded, math.Round((r.Advance-x0-x1)/2))
	}
	out.Path = rounded
	out.Params = p
	return out
}

// EngWhite is the least white between the baseline and the ball of the
// hook of Ŋ.
const EngWhite = 26

// engTop returns the height of the top of the ball of the hook of Ŋ: the
// highest ink below the baseline in the left third of the letter.
func engTop(path outline.Path) float64 {
	x0, _, x1, _ := path.BBox()
	top := math.Inf(-1)
	for x := x0 + 1; x < x0+(x1-x0)/3; x += 2 {
		for _, y := range path.CrossingsY(x) {
			if y < -0.5 {
				top = math.Max(top, y)
			}
		}
	}
	return top
}

// TbarMost is the longest the bar of Ŧ is, over the ink of the T.  The bar
// of the regular grows with the stem, and the heavy stem of the bold would
// carry it past the arms of the narrow T of the cell.
const TbarMost = 0.9

// shortBar returns the path of Ŧ with the ends of its bar moved in to
// TbarMost of the ink of the T t, if they reach further.
func shortBar(path, t outline.Path, p design.Params) outline.Path {
	x0, _, x1, _ := t.BBox()
	half := TbarMost * (x1 - x0) / 2
	xs := path.CrossingsX(p.CapHeight / 2)
	if len(xs) < 2 || xs[len(xs)-1]-xs[0] <= 2*half {
		return path
	}
	cx := (xs[0] + xs[len(xs)-1]) / 2
	// The bar is the pair of crossings, beyond the cut, around the
	// middle of the cap height.
	ys := path.CrossingsY(cx + half + 1)
	lo, hi := 0.0, 0.0
	for i := 0; i+1 < len(ys); i += 2 {
		if ys[i] <= p.CapHeight/2 && ys[i+1] >= p.CapHeight/2 {
			lo, hi = ys[i], ys[i+1]
		}
	}
	return mapPath(path, func(q pt) pt {
		if q.Y >= lo-1 && q.Y <= hi+1 && math.Abs(q.X-cx) > half {
			q.X = cx + math.Copysign(half, q.X-cx)
		}
		return q
	})
}

// fitsCell reports whether the ink of g keeps the least side in the cell.
func fitsCell(g Glyph, r Rules) bool {
	if len(g.Path) == 0 || zeroWidth(g.Name) || edgeToEdge[g.Name] {
		return true
	}
	x0, _, x1, _ := g.Path.BBox()
	return x0 >= r.MinSide-1 && r.Advance-x1 >= r.MinSide-1
}
