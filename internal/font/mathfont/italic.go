// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"fmt"
	"io"
	"math"
	"runtime"
	"sync"

	"seehuhn.de/go/postscript/funit"
	"seehuhn.de/go/sfnt/opentype/mathtable"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"

	"seehuhn.de/go/bedern/internal/font/italic"
	"seehuhn.de/go/bedern/internal/font/italic/assembly"
	"seehuhn.de/go/bedern/internal/font/italic/upper"
)

// The maths italic: the 52 letters of mathematical italic at
// U+1D434 to U+1D467 with h at U+210E, the dotless i and j at U+1D6A4 and
// U+1D6A5, and ℏ.  The letters are those of the italic, built by
// bedern/internal/font/italic (the lowercase) and bedern/internal/font/italic/upper (the capitals)
// with the side spaces of the fit of the italic (bedern/internal/font/italic/assembly),
// and respaced for formulas.  The italics correction, the
// top accent attachment and the math kerns are computed from the outline of
// each glyph by the rules below.
const (
	// mathSide is what every lowercase letter gains on each side over the
	// fit of the text italic.  The right side is at least zero: x gains 34
	// there and c 18.
	mathSide = 15
	// maxOverhangLeft and maxOverhangRight are how far the ink of a letter
	// may reach before its origin and beyond its advance.  The tails of f and
	// j which reach further come within 20 units of an opening bracket before
	// them, and the hook of f of a closing one after it.
	maxOverhangLeft  = 40
	maxOverhangRight = 50
	// icPad is added to the overhang of the ink beyond the advance above
	// half the height of a letter for its italics correction, as in the text
	// italic.
	icPad = 10
	// accentLower and accentUpper move the top accent attachment of the
	// lowercase and of the capitals right of the middle of the ink of their
	// top band, as fractions of the x-height.
	accentLower = 0.05
	accentUpper = 0.02
	// accentBowl is the place of the accent of b, h and k between the middle
	// of the top of the ascender (0) and the middle of the ink between 0.80
	// and 0.95 of the x-height (1).
	accentBowl = 0.5
	// kernGap is the white which a math kern leaves between a letter and its
	// script: the space after a script (SpaceAfterScript).
	kernGap = 50
	// kernMin is the least kern which is written.
	kernMin = 20
)

// capLeft is what the capitals whose top reaches far right over the left
// edge of their advance lose on the left against the text italic: T, U, V, W
// and Y move left in their advance by 73.5, 38, 71, 76.5 and 72.
var capLeft = map[string]float64{"T": -73, "U": -38, "V": -71, "W": -76, "Y": -72}

// An italicLetter is a letter of the maths italic.
type italicLetter struct {
	name string // the glyph name
	r    rune
	from string // the letter of the italic
	cap  bool
}

// italicLetters returns the letters of the maths italic in the order of the
// font: the capitals, the lowercase and the dotless i and j.
func italicLetters() []italicLetter {
	var out []italicLetter
	for i := range 26 {
		r := rune(0x1D434 + i)
		out = append(out, italicLetter{name: glyphName(r), r: r, from: string(rune('A' + i)), cap: true})
	}
	for i := range 26 {
		r := rune(0x1D44E + i)
		if i == 'h'-'a' {
			r = 0x210E
		}
		out = append(out, italicLetter{name: glyphName(r), r: r, from: string(rune('a' + i))})
	}
	out = append(out, italicLetter{name: glyphName(0x1D6A4), r: 0x1D6A4, from: "dotlessi"},
		italicLetter{name: glyphName(0x1D6A5), r: 0x1D6A5, from: "uni0237"})
	return out
}

// glyphName returns the name of the glyph of a code point.
func glyphName(r rune) string {
	if r > 0xFFFF {
		return fmt.Sprintf("u%05X", r)
	}
	return fmt.Sprintf("uni%04X", r)
}

// An italicForm is one form of a letter of the maths italic as it is built,
// with what it needs to build it.
type italicForm struct {
	Glyph
	From     string   // the letter of the italic
	Warnings []string // the warnings of the stroke tool
	Findings []string // the findings of the italic profile of the smoothness check
}

// An italicSet is the italic of one weight from which the maths italic of
// that weight is built: the regular italic (assembly.Default) or the bold
// italic (assembly.Bold).
type italicSet struct {
	bold bool
	asm  assembly.Params
}

// italicSets are the two sets, the regular first, each made once.
var italicSets = [2]func() italicSet{
	sync.OnceValue(func() italicSet { return italicSet{asm: assembly.Default()} }),
	sync.OnceValue(func() italicSet { return italicSet{bold: true, asm: assembly.Bold()} }),
}

// italicSetOf returns the italic from which the maths italic for the
// parameters p is built: the bold italic for a font whose lowercase stem is
// heavier than that of the regular, and the regular italic otherwise.
func italicSetOf(p design.Params) italicSet {
	if p.Stem > design.Regular().Stem {
		return italicSets[1]()
	}
	return italicSets[0]()
}

// index returns 0 for the regular set and 1 for the bold.
func (s italicSet) index() int {
	if s.bold {
		return 1
	}
	return 0
}

// italicFormsBy holds the forms of the maths italic of each set, made once.
var italicFormsBy = [2]func() ([]italicForm, error){
	sync.OnceValues(func() ([]italicForm, error) { return buildItalicForms(italicSets[0]()) }),
	sync.OnceValues(func() ([]italicForm, error) { return buildItalicForms(italicSets[1]()) }),
}

// italicForms returns every form of the maths italic of the regular in the
// order of italicLetters, and ℏ last.
func italicForms() ([]italicForm, error) { return italicFormsBy[0]() }

// italicFormsOf returns every form of the maths italic of the set s.
func italicFormsOf(s italicSet) ([]italicForm, error) { return italicFormsBy[s.index()]() }

// buildItalicForms builds the forms of the maths italic of the set s in the
// order of italicLetters, and ℏ last.
func buildItalicForms(s italicSet) ([]italicForm, error) {
	ls := italicLetters()
	out := make([]italicForm, len(ls))
	errs := make([]error, len(out))
	gate := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, l := range ls {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			out[i], errs[i] = buildForm(s, l)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	for i := range out {
		finish(&out[i])
	}
	hbar, err := planck(s, out[26+'h'-'a'])
	if err != nil {
		return nil, err
	}
	return append(out, hbar), nil
}

// buildForm builds a letter of the italic s with the side spaces of the
// maths italic.
func buildForm(set italicSet, l italicLetter) (italicForm, error) {
	f := italicForm{From: l.from}
	f.Name, f.Rune, f.Class = l.name, l.r, Ord
	src := l.from
	switch src {
	case "dotlessi":
		src = "i"
	case "uni0237":
		src = "j"
	}
	var g glyphs.Glyph
	switch {
	case l.cap:
		u, err := upper.Build(set.asm.Caps, src)
		if err != nil {
			return f, err
		}
		g = glyphs.Glyph{Name: l.from, Rune: rune(l.from[0]), Advance: u.Advance, Path: u.Path}
	default:
		ig, err := italic.Build(set.asm.Lower, src)
		if err != nil {
			return f, err
		}
		f.Warnings = ig.Warnings
		for _, fd := range ig.Findings {
			f.Findings = append(f.Findings, fmt.Sprintf("%s at %.0f,%.0f: %s", fd.Kind, fd.X, fd.Y, fd.Detail))
		}
		g = glyphs.Glyph{Name: l.from, Rune: ig.Rune, Advance: ig.Advance, Path: ig.Path}
		if src != l.from {
			g.Path = assembly.WithoutDot(g.Path, design.Regular().XHeight)
			g.Rune = 'ı'
		}
	}
	s, ok := set.asm.Fits[l.from]
	if !ok {
		return f, fmt.Errorf("mathfont: the italic has no side spaces for %s", l.from)
	}
	if !l.cap {
		s.Left += mathSide
		s.Right = math.Max(s.Right+mathSide, 0)
	}
	s.Left += capLeft[l.from]
	g = assembly.Fitted(g, s)
	f.Path, f.Advance = clearOfBrackets(withinOverhang(g.Path, g.Advance))
	return f, nil
}

// withinOverhang returns the outline moved and the advance grown until the
// ink reaches no more than maxOverhangLeft left of the origin and
// maxOverhangRight beyond the advance.
func withinOverhang(path outline.Path, adv float64) (outline.Path, float64) {
	x0, _, x1, _ := path.BBox()
	if d := -x0 - maxOverhangLeft; d > 0 {
		d = math.Ceil(d)
		path = shifted(path, d, 0)
		adv += d
		x1 += d
	}
	if d := x1 - adv - maxOverhangRight; d > 0 {
		adv += math.Ceil(d)
	}
	return path, adv
}

// bracketGap is the least white between a letter and a parenthesis or a
// bracket of the regular set next to it without space, the floor of the
// kerning in text.
const bracketGap = 20

// brackets returns the outlines and advances of the opening and the closing
// parenthesis and bracket of the maths font, which are those of the regular.
var brackets = sync.OnceValue(func() (out [2][]glyphs.Glyph) {
	p := design.Regular()
	for i, ns := range [2][]string{{"parenleft", "bracketleft"}, {"parenright", "bracketright"}} {
		for _, n := range ns {
			path, adv, _ := glyphs.Outline(n, p)
			out[i] = append(out[i], glyphs.Glyph{Name: n, Advance: adv, Path: path.Round()})
		}
	}
	return out
})

// clearOfBrackets returns the outline moved and the advance grown until an
// opening parenthesis or bracket left of the letter and a closing one after
// it keep bracketGap of white to its ink.
func clearOfBrackets(path outline.Path, adv float64) (outline.Path, float64) {
	bs := brackets()
	path = path.Round()
	for range 40 {
		d := math.Inf(1)
		for _, b := range bs[0] {
			d = math.Min(d, inkDistance(b.Path, shifted(path, b.Advance, 0)))
		}
		if d >= bracketGap {
			break
		}
		dx := math.Ceil(bracketGap - d)
		path, adv = shifted(path, dx, 0), adv+dx
	}
	for range 40 {
		d := math.Inf(1)
		for _, b := range bs[1] {
			d = math.Min(d, inkDistance(path, shifted(b.Path, adv, 0)))
		}
		if d >= bracketGap {
			break
		}
		adv += math.Ceil(bracketGap - d)
	}
	return path, adv
}

// inkDistance returns the least distance between the outlines of a and b,
// or zero where they overlap.  It measures from the points of each outline to
// the segments of the other, so that a long straight edge with few points
// does not count as farther away than it is.
func inkDistance(a, b outline.Path) float64 {
	ax0, ay0, ax1, ay1 := a.BBox()
	bx0, by0, bx1, by1 := b.BBox()
	pa, sa := flatPoints(a)
	pb, sb := flatPoints(b)
	if ax0 < bx1 && bx0 < ax1 && ay0 < by1 && by0 < ay1 {
		for _, q := range pb {
			if inside(a, q) {
				return 0
			}
		}
		for _, q := range pa {
			if inside(b, q) {
				return 0
			}
		}
	}
	d := math.Inf(1)
	d = pointsToSegments(pa, sb, d)
	return pointsToSegments(pb, sa, d)
}

// A segment is a straight piece of a flattened outline.
type segment struct{ u, v outline.Point }

// flatPoints returns the points and the segments of the flattened contours.
func flatPoints(p outline.Path) ([]outline.Point, []segment) {
	var pts []outline.Point
	var segs []segment
	for _, c := range p {
		f := c.Flatten()
		pts = append(pts, f...)
		for i, u := range f {
			segs = append(segs, segment{u, f[(i+1)%len(f)]})
		}
	}
	return pts, segs
}

// pointsToSegments returns the least of d and the distances of the points
// from the segments.
func pointsToSegments(pts []outline.Point, segs []segment, d float64) float64 {
	for _, q := range pts {
		for _, s := range segs {
			if q.X < math.Min(s.u.X, s.v.X)-d || q.X > math.Max(s.u.X, s.v.X)+d ||
				q.Y < math.Min(s.u.Y, s.v.Y)-d || q.Y > math.Max(s.u.Y, s.v.Y)+d {
				continue
			}
			dx, dy := s.v.X-s.u.X, s.v.Y-s.u.Y
			t := 0.0
			if l := dx*dx + dy*dy; l > 0 {
				t = math.Max(0, math.Min(1, ((q.X-s.u.X)*dx+(q.Y-s.u.Y)*dy)/l))
			}
			d = math.Min(d, math.Hypot(q.X-s.u.X-t*dx, q.Y-s.u.Y-t*dy))
		}
	}
	return d
}

// inside says whether the point lies in the ink, by the crossings of the
// horizontal through it.
func inside(p outline.Path, q outline.Point) bool {
	n := 0
	for _, x := range p.CrossingsX(q.Y) {
		if x < q.X {
			n++
		}
	}
	return n%2 == 1
}

// finish computes the italics correction, the top accent attachment and the
// math kerns of a form from its outline.
func finish(f *italicForm) {
	g := glyphs.Glyph{Name: f.Name, Rune: f.Rune, Advance: f.Advance, Path: f.Path}
	f.Italic = assembly.ItalicCorrection(g, icPad)
	f.Attach, f.Attached = accentAttachment(f.From, f.Path), true
	f.Kern = mathKerns(f.From, f.Path, f.Advance)
}

// accentAttachment returns the top accent attachment of a letter of the
// italic from its outline: the middle of its ink in the top 15 per cent of
// its own height, moved right by accentLower or accentUpper of the x-height;
// for b, h and k the point accentBowl of the way from there to the middle
// of the ink between 0.80 and 0.95 of the x-height.
func accentAttachment(from string, path outline.Path) float64 {
	xh := design.Regular().XHeight
	_, _, _, top := path.BBox()
	lo, hi := inkSpan(path, 0.85*top, top)
	a := (lo + hi) / 2
	switch {
	case from >= "A" && from <= "Z":
		return math.Round(a + accentUpper*xh)
	case from == "b" || from == "h" || from == "k":
		blo, bhi := inkSpan(path, 0.80*xh, 0.95*xh)
		a += accentBowl * ((blo+bhi)/2 - a)
		return math.Round(a + accentLower*xh)
	}
	return math.Round(a + accentLower*xh)
}

// kernedLetters are the letters of the italic which may get math kerns at
// the bottom right: the capitals F, P, T, V, W and Y, which have an open
// corner at the lower right, A and L, and f and j, whose tails leave the
// corner open.  A corner gets a kern only where the outline leaves white for
// it (kernMin).  The top right gets none.
var kernedLetters = map[string]bool{
	"A": true, "F": true, "L": true, "P": true, "T": true, "V": true, "W": true, "Y": true,
	"f": true, "j": true,
}

// bottomKernHeights are the heights at which the kerns at the bottom right
// change: those of the top of a subscript, in steps of 100 (the top of a
// lowercase subscript lies at 94, of a capital or a figure at 258).
var bottomKernHeights = []float64{100, 200, 300}

// bottomKernReach is the height up to which the white at the bottom right is
// measured for every interval of bottomKernHeights.  The kerns of the
// intervals therefore differ only where the ink reaches higher.
var bottomKernReach = bottomKernHeights[len(bottomKernHeights)-1] + kernGap/2

// kernMax is the largest kern.
const kernMax = 250

// mathKerns returns the math kerns of a letter of kernedLetters at the
// bottom right (bottomKerns).
func mathKerns(from string, path outline.Path, adv float64) *mathtable.KernInfo {
	if !kernedLetters[from] {
		return nil
	}
	return bottomKerns(path, adv)
}

// bottomKerns returns the math kerns of a glyph at the bottom right: for the
// interval between two heights of bottomKernHeights, the white between the
// advance and the ink from the lowest ink up to the top of the interval, but
// at least up to half of kernGap above the highest of bottomKernHeights,
// less kernGap and at most kernMax.  The kern is negative, and zero where it
// is less than kernMin.  The white is measured that high for every interval
// because a subscript with an ascender can meet the kern of the lowest:
// LuaTeX takes the kern at the bottom of the letter where it is larger than
// that at the top of the subscript, and the metrics for pdfLaTeX carry only
// the lowest.  The top of such a subscript lies near 270, and ink which
// overhangs it stays about kernGap above it.
func bottomKerns(path outline.Path, adv float64) *mathtable.KernInfo {
	_, y0, _, y1 := path.BBox()
	// white returns the white between the advance and the left edge of a
	// box which reaches from below the letter up to hi and keeps kernGap
	// from the ink: first by the horizontal distance to the ink, then, since
	// an edge which slants away is nearer than that, by the distance of
	// the box itself.
	white := func(hi float64) float64 {
		x := math.Inf(-1)
		for y := y0; ; y = math.Min(y+2, hi) {
			if _, r := inkSpan(path, y, y); !math.IsInf(r, 0) {
				x = math.Max(x, r)
			}
			if y >= hi {
				break
			}
		}
		if math.IsInf(x, -1) {
			return math.Inf(1)
		}
		x += kernGap
		for range 40 {
			b := outline.Path{box(x, y0-200, x+300, math.Max(hi, y0))}
			d := inkDistance(path, b)
			if d >= kernGap-0.01 {
				break
			}
			x += kernGap - d
		}
		return adv - x
	}
	k := &mathtable.Kern{}
	any := false
	for i := 0; i <= len(bottomKernHeights); i++ {
		hi := y1
		if i < len(bottomKernHeights) {
			hi = bottomKernHeights[i]
		}
		v := 0.0
		if w := white(math.Max(math.Max(hi, bottomKernReach), y0)); !math.IsInf(w, 1) && w >= kernMin {
			v = -math.Round(math.Min(w, kernMax))
		}
		any = any || v != 0
		k.Kerns = append(k.Kerns, mathtable.Value{V: funit.Int16(v)})
	}
	if !any {
		return nil
	}
	for _, h := range bottomKernHeights {
		k.Heights = append(k.Heights, mathtable.Value{V: funit.Int16(h)})
	}
	return &mathtable.KernInfo{BottomRight: k}
}

// planck returns ℏ: the maths italic h with a bar of the hairline of the
// italic at 0.75 of the ascender, horizontal, reaching as far beyond the
// edges of the stem as the crossbar of t.
func planck(s italicSet, h italicForm) (italicForm, error) {
	p := s.asm.Lower
	y := 0.75 * p.Ascender
	xs := h.Path.CrossingsX(y)
	if len(xs) < 2 {
		return italicForm{}, fmt.Errorf("mathfont: no stem of h at %.0f", y)
	}
	lo, hi := xs[0], xs[1]
	bar := outline.Path{box(lo-p.CrossbarLeft, y-p.Hair/2, hi+p.CrossbarRight, y+p.Hair/2)}
	f := h
	f.Name, f.Rune = "uni210F", 0x210F
	f.Path = glyphs.Union(h.Path, bar)
	f.Path, f.Advance = withinOverhang(f.Path, h.Advance)
	finish(&f)
	return f, nil
}

// inkSpan returns the leftmost and the rightmost ink of the outline between
// the heights y0 and y1, and infinities where there is none.
func inkSpan(path outline.Path, y0, y1 float64) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, ct := range path {
		pts := ct.Flatten()
		n := len(pts)
		for i := range n {
			a, b := pts[i], pts[(i+1)%n]
			if a.Y >= y0 && a.Y <= y1 {
				lo, hi = math.Min(lo, a.X), math.Max(hi, a.X)
			}
			for _, y := range []float64{y0, y1} {
				if (a.Y < y) != (b.Y < y) {
					x := a.X + (y-a.Y)/(b.Y-a.Y)*(b.X-a.X)
					lo, hi = math.Min(lo, x), math.Max(hi, x)
				}
			}
		}
	}
	return lo, hi
}

// italicGlyphs returns the glyphs of the maths italic of the set s in the
// order of the font.
func italicGlyphs(s italicSet) ([]Glyph, error) {
	fs, err := italicFormsOf(s)
	if err != nil {
		return nil, err
	}
	out := make([]Glyph, len(fs))
	for i, f := range fs {
		out[i] = f.Glyph
	}
	return out, nil
}

// WriteItalicTable writes for every form of the maths italic its name, the
// letter of the italic, its advance, side spaces (as the fit of the
// italic measures them), overhangs, italics correction, top accent
// attachment, the number of warnings of the stroke
// tool and of findings of the smoothness check, and its kerns.
func WriteItalicTable(w io.Writer) error {
	fs, err := italicForms()
	if err != nil {
		return err
	}
	for _, f := range fs {
		g := glyphs.Glyph{Name: f.From, Rune: rune(f.From[0]), Advance: f.Advance, Path: f.Path}
		if f.From == "dotlessi" || f.From == "uni0237" {
			g.Name = f.From
		}
		s, _ := assembly.SidesOf(g)
		x0, _, x1, _ := f.Path.BBox()
		kern := ""
		if f.Kern != nil {
			for _, c := range []struct {
				tag string
				k   *mathtable.Kern
			}{{"BR", f.Kern.BottomRight}, {"TR", f.Kern.TopRight}} {
				if c.k == nil {
					continue
				}
				kern += " " + c.tag
				for _, v := range c.k.Kerns {
					kern += fmt.Sprintf(" %d", v.V)
				}
			}
		}
		if _, err := fmt.Fprintf(w, "%-12s %-8s %5.0f %5.0f %5.0f  over %4.0f %4.0f  ic %4.0f  acc %4.0f  warn %d fair %d%s\n",
			f.Name, f.From, f.Advance, s.Left, s.Right, -x0, x1-f.Advance, f.Italic, f.Attach,
			len(f.Warnings), len(f.Findings), kern); err != nil {
			return err
		}
	}
	return nil
}
