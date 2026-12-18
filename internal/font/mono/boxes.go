// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// The box drawing and block glyphs U+2500 to U+259F.  They fill the cell
// edge to edge, over exactly the line (the ascender and descender of the
// font), so that they join their neighbours without gaps, and they are never slanted.

// Weights of the arms of a box drawing glyph.
const (
	armNone = iota
	armLight
	armHeavy
	armDouble
)

// boxNames returns the names of the glyphs of this file.
func boxNames() []string {
	names := make([]string, 0, 160)
	for r := rune(0x2500); r <= 0x259F; r++ {
		names = append(names, boxName(r))
	}
	return names
}

func boxName(r rune) string { return fmt.Sprintf("uni%04X", r) }

// isBox says whether the glyph name is one of boxNames.
func isBox(name string) bool {
	var r rune
	if n, err := fmt.Sscanf(name, "uni%04X", &r); n != 1 || err != nil {
		return false
	}
	return r >= 0x2500 && r <= 0x259F && name == boxName(r)
}

func init() {
	for r := rune(0x2500); r <= 0x259F; r++ {
		drawings[boxName(r)] = func(b design.Params, rules Rules) Glyph { return boxGlyph(r, b, rules) }
	}
}

// boxGeom holds the measures of a cell of box drawing.
type boxGeom struct {
	w        float64 // cell width
	nlo, nhi float64 // the line: the vertical extent of lines and full blocks
	cx, cy   float64 // the centre; cy is that of + and =
	light    float64 // thickness of a light line, even
	heavy    float64 // thickness of a heavy line
	gap      float64 // gap of the double lines
}

// BoxLight is the thickness of the light lines over the stem of the
// monospace; the heavy lines are twice as thick, and the gap between the two
// lines of a double line is as wide as a light line.
const BoxLight = 0.9

// BoxAxis is the height of the horizontal lines, that of the centre of + and
// =.
const BoxAxis = 250.0

// newBoxGeom returns the measures of the cell of the rules r, whose
// parameters are b.  The bold has the measures of the regular (regularOf),
// so that the lines of a table join from one weight to the other.
func newBoxGeom(b design.Params, r Rules) boxGeom {
	if r.Bold {
		r = regularOf(r)
		b = paramsOf(r)
	}
	g := boxGeom{w: r.Advance}
	g.nlo = math.Round(b.TypoDescender - b.LineGap/2)
	g.nhi = math.Round(b.TypoAscender + b.LineGap/2)
	g.cx, g.cy = g.w/2, BoxAxis
	g.light = 2 * math.Round(b.Stem*BoxLight/2)
	g.heavy = 2 * g.light
	g.gap = g.light
	return g
}

type rect struct{ x0, y0, x1, y1 float64 }

// strip is a line along an arm: its offset from the centre line and thickness.
type strip struct{ o, t float64 }

func (g boxGeom) strips(w int) []strip {
	switch w {
	case armLight:
		return []strip{{0, g.light}}
	case armHeavy:
		return []strip{{0, g.heavy}}
	case armDouble:
		d := (g.light + g.gap) / 2
		return []strip{{-d, g.light}, {d, g.light}}
	}
	return nil
}

// armRects returns the rectangles of the glyph with the arms w (right, up,
// left, down), in the cell frame (x from 0, y of the font).
func (g boxGeom) armRects(w [4]int) []rect {
	// Horizontal arms in a frame centred on the cell, then the vertical arms
	// in the transposed frame.
	hs := g.hRects([4]int{w[0], w[1], w[2], w[3]}, g.w/2, g.w/2)
	// In the transposed frame the arms are (up, right, down, left).
	vs := g.hRects([4]int{w[1], w[0], w[3], w[2]}, g.nhi-g.cy, g.cy-g.nlo)
	var out []rect
	for _, r := range hs {
		out = append(out, rect{g.cx + r.x0, g.cy + r.y0, g.cx + r.x1, g.cy + r.y1})
	}
	for _, r := range vs {
		out = append(out, rect{g.cx + r.y0, g.cy + r.x0, g.cx + r.y1, g.cy + r.x1})
	}
	return out
}

// hRects returns the rectangles of the arms right (w[0]) and left (w[2]) in a
// frame with the origin at the centre, given the weights of the arms
// (right, up, left, down); half is the distance from the centre to the edge.
func (g boxGeom) hRects(w [4]int, halfR, halfL float64) []rect {
	// The extent of the strips of the perpendicular arms: the arm up/down
	// has strips whose offsets are the x positions.  Their thickness is
	// that of the arm, as given by the perpendicular frame's own half-length
	// handled by the caller.
	var out []rect
	for _, k := range []int{0, 2} {
		dir := 1.0
		if k == 2 {
			dir = -1
		}
		if w[k] == armNone {
			continue
		}
		opp := w[2-k]
		for _, s := range g.strips(w[k]) {
			var near []int
			switch {
			case s.o > 0:
				near = []int{1}
			case s.o < 0:
				near = []int{3}
			default:
				near = []int{1, 3}
			}
			var present []int
			for _, j := range near {
				if w[j] != armNone {
					present = append(present, j)
				}
			}
			start := 0.0
			switch {
			case s.o == 0 && opp != armNone:
				start = 0
			case len(present) > 0:
				// Reach the inner (for a double line) or outer (for a
				// single line) edge of the perpendicular strips.
				first := true
				for _, j := range present {
					e := dir * g.innerEdge(w[j], dir)
					if first || e < dir*start {
						start = dir * e
						first = false
					}
				}
			case opp != armNone:
				start = 0
			default:
				first := true
				for _, j := range []int{1, 3} {
					if w[j] == armNone {
						continue
					}
					e := g.outerEdge(w[j], dir)
					if first || dir*e < dir*start {
						start = e
						first = false
					}
				}
			}
			if dir > 0 {
				out = append(out, rect{start, s.o - s.t/2, halfR, s.o + s.t/2})
			} else {
				out = append(out, rect{-halfL, s.o - s.t/2, start, s.o + s.t/2})
			}
		}
	}
	return out
}

// innerEdge returns, for a perpendicular arm of weight w, the edge of its
// strip nearest the arm of direction dir which the arm joins: for dir
// positive the left edge of its rightmost strip, otherwise the right edge of
// its leftmost.
func (g boxGeom) innerEdge(w int, dir float64) float64 {
	ss := g.strips(w)
	e := 0.0
	if dir > 0 {
		e = math.Inf(-1)
		for _, s := range ss {
			e = math.Max(e, s.o-s.t/2)
		}
		return e
	}
	e = math.Inf(1)
	for _, s := range ss {
		e = math.Min(e, s.o+s.t/2)
	}
	return e
}

// outerEdge returns the edge of the strips of the arm of weight w farthest
// from the arm of direction dir: the left edge of the leftmost strip for dir
// positive.
func (g boxGeom) outerEdge(w int, dir float64) float64 {
	ss := g.strips(w)
	if dir > 0 {
		e := math.Inf(1)
		for _, s := range ss {
			e = math.Min(e, s.o-s.t/2)
		}
		return e
	}
	e := math.Inf(-1)
	for _, s := range ss {
		e = math.Max(e, s.o+s.t/2)
	}
	return e
}

// unionRects returns the outline of the union of the rectangles, with
// counter-clockwise outer contours and clockwise holes, and only the corner
// points.
func unionRects(rs []rect) outline.Path {
	if len(rs) == 0 {
		return nil
	}
	xset, yset := map[float64]bool{}, map[float64]bool{}
	for _, r := range rs {
		xset[r.x0], xset[r.x1], yset[r.y0], yset[r.y1] = true, true, true, true
	}
	var xs, ys []float64
	for x := range xset {
		xs = append(xs, x)
	}
	for y := range yset {
		ys = append(ys, y)
	}
	sort.Float64s(xs)
	sort.Float64s(ys)
	nx, ny := len(xs)-1, len(ys)-1
	occ := make([][]bool, nx)
	for i := range occ {
		occ[i] = make([]bool, ny)
		for j := range occ[i] {
			for _, r := range rs {
				if r.x0 <= xs[i] && xs[i+1] <= r.x1 && r.y0 <= ys[j] && ys[j+1] <= r.y1 {
					occ[i][j] = true
					break
				}
			}
		}
	}
	at := func(i, j int) bool { return i >= 0 && j >= 0 && i < nx && j < ny && occ[i][j] }
	type pt struct{ i, j int }
	next := map[pt][]pt{}
	add := func(a, b pt) { next[a] = append(next[a], b) }
	for i := 0; i < nx; i++ {
		for j := 0; j < ny; j++ {
			if !occ[i][j] {
				continue
			}
			if !at(i, j-1) {
				add(pt{i, j}, pt{i + 1, j})
			}
			if !at(i+1, j) {
				add(pt{i + 1, j}, pt{i + 1, j + 1})
			}
			if !at(i, j+1) {
				add(pt{i + 1, j + 1}, pt{i, j + 1})
			}
			if !at(i-1, j) {
				add(pt{i, j + 1}, pt{i, j})
			}
		}
	}
	var path outline.Path
	for {
		var start pt
		found := false
		for a, l := range next {
			if len(l) > 0 && (!found || a.i < start.i || a.i == start.i && a.j < start.j) {
				start, found = a, true
			}
		}
		if !found {
			break
		}
		cur := start
		var ring []pt
		var prev pt
		for {
			ring = append(ring, cur)
			l := next[cur]
			k := 0
			if len(l) > 1 {
				// A node of two contours: turn left, keeping the ink on
				// the left separate.
				din := pt{cur.i - prev.i, cur.j - prev.j}
				for m, c := range l {
					d := pt{c.i - cur.i, c.j - cur.j}
					if din.i*d.j-din.j*d.i > 0 {
						k = m
					}
				}
			}
			n := l[k]
			next[cur] = append(l[:k:k], l[k+1:]...)
			prev, cur = cur, n
			if cur == start {
				break
			}
		}
		// Keep only the corners.
		var corners []pt
		for m := range ring {
			a, b, c := ring[(m+len(ring)-1)%len(ring)], ring[m], ring[(m+1)%len(ring)]
			if (b.i-a.i)*(c.j-b.j)-(b.j-a.j)*(c.i-b.i) != 0 {
				corners = append(corners, b)
			}
		}
		for m, q := range corners {
			if m == 0 {
				path.MoveTo(xs[q.i], ys[q.j])
			} else {
				path.LineTo(xs[q.i], ys[q.j])
			}
		}
	}
	return path
}

// boxLayout is the weights of the arms (right, up, left, down) of the glyph
// whose Unicode name is given, or ok false if the name is not a line glyph.
func armsOf(name string) (arms [4]int, ok bool) {
	words := strings.Fields(strings.TrimPrefix(name, "BOX DRAWINGS "))
	var groups [][]string
	cur := []string{}
	for _, w := range words {
		if w == "AND" {
			groups = append(groups, cur)
			cur = []string{}
			continue
		}
		cur = append(cur, w)
	}
	groups = append(groups, cur)
	weightOf := func(w string) int {
		switch w {
		case "LIGHT", "SINGLE":
			return armLight
		case "HEAVY":
			return armHeavy
		case "DOUBLE":
			return armDouble
		}
		return 0
	}
	wts := make([]int, len(groups))
	for i, gr := range groups {
		for _, w := range gr {
			if x := weightOf(w); x != 0 {
				wts[i] = x
			}
		}
	}
	for i := range wts {
		if wts[i] == 0 {
			for _, v := range wts {
				if v != 0 {
					wts[i] = v
				}
			}
		}
	}
	for i, gr := range groups {
		for _, w := range gr {
			switch w {
			case "RIGHT":
				arms[0] = wts[i]
			case "UP":
				arms[1] = wts[i]
			case "LEFT":
				arms[2] = wts[i]
			case "DOWN":
				arms[3] = wts[i]
			case "VERTICAL":
				arms[1], arms[3] = wts[i], wts[i]
			case "HORIZONTAL":
				arms[0], arms[2] = wts[i], wts[i]
			}
		}
	}
	return arms, arms != [4]int{}
}

// boxNameOf returns the Unicode name of r from the table of names.
func boxNameOf(r rune) string { return boxUnicodeNames[int(r-0x2500)] }

func newBoxGlyph(r rune, b design.Params, rules Rules, path outline.Path) Glyph {
	g := Glyph{Glyph: glyphs.Glyph{Name: boxName(r), Rune: r, Advance: rules.Advance}, Params: b}
	g.Path = path
	g.Ink = inkWidth(path)
	return g
}

func boxGlyph(r rune, b design.Params, rules Rules) Glyph {
	g := newBoxGeom(b, rules)
	name := boxNameOf(r)
	var path outline.Path
	switch {
	case r >= 0x2580:
		path = g.block(r)
	case strings.Contains(name, "DASH"):
		path = g.dashes(name)
	case strings.Contains(name, "ARC"):
		path = g.arc(name)
	case strings.Contains(name, "DIAGONAL"):
		path = g.diagonal(name)
	default:
		arms, _ := armsOf(name)
		path = unionRects(g.armRects(arms))
	}
	return newBoxGlyph(r, b, rules, path)
}

// dashes draws the dashed lines: n dashes per cell with a gap between them
// which is DashGap of the pitch, half of it at each end, so that the dashes
// run on evenly from cell to cell.
const (
	DashGap    = 1.3 // gap over the light thickness
	DashGapMax = 0.6 // gap over the pitch, at most
)

func (g boxGeom) dashes(name string) outline.Path {
	n := 2
	switch {
	case strings.Contains(name, "TRIPLE"):
		n = 3
	case strings.Contains(name, "QUADRUPLE"):
		n = 4
	}
	t := g.light
	if strings.Contains(name, "HEAVY") {
		t = g.heavy
	}
	var rs []rect
	gapOf := func(p float64) float64 { return math.Min(DashGap*g.light, DashGapMax*p) }
	if strings.Contains(name, "HORIZONTAL") {
		p := g.w / float64(n)
		gp := gapOf(p)
		for i := 0; i < n; i++ {
			a := math.Round(float64(i)*p + gp/2)
			z := math.Round(float64(i+1)*p - gp/2)
			rs = append(rs, rect{a, g.cy - t/2, z, g.cy + t/2})
		}
	} else {
		p := (g.nhi - g.nlo) / float64(n)
		gp := gapOf(p)
		for i := 0; i < n; i++ {
			a := math.Round(g.nlo + float64(i)*p + gp/2)
			z := math.Round(g.nlo + float64(i+1)*p - gp/2)
			rs = append(rs, rect{g.cx - t/2, a, g.cx + t/2, z})
		}
	}
	return unionRects(rs)
}

// A seg is a line or a cubic piece of a contour, from the end of the one
// before.
type seg struct {
	c    bool
	a, b outline.Point // controls
	p    outline.Point // end
}

// arc draws a light arc, a quarter circle of the radius BoxArc times half
// the cell width on the centre lines of the two arms, which meets the
// straight lines of the neighbours tangentially.
const BoxArc = 1.0

func (g boxGeom) arc(name string) outline.Path {
	right := strings.Contains(name, "RIGHT")
	down := strings.Contains(name, "DOWN")
	R := math.Round(BoxArc * g.w / 2)
	t := g.light / 2
	// The glyph is built for down and right, then mirrored.
	sx, sy := 1.0, 1.0
	if !right {
		sx = -1
	}
	if !down {
		sy = -1
	}
	X := func(x float64) float64 { return g.cx + sx*(x-g.cx) }
	Y := func(y float64) float64 { return g.cy + sy*(y-g.cy) }
	P := func(x, y float64) outline.Point { return outline.Point{X: X(x), Y: Y(y)} }
	const k = 0.5522847498
	// Down and right: the centre of the circle is at (cx+R, cy-R).
	ccx, ccy := g.cx+R, g.cy-R
	quarter := func(rad float64, outer bool) []seg {
		// Outer: from angle 180 (left) to 90 (top); inner: from 90 to 180.
		l, u := P(ccx-rad, ccy), P(ccx, ccy+rad)
		c1, c2 := P(ccx-rad, ccy+k*rad), P(ccx-k*rad, ccy+rad)
		if outer {
			return []seg{{c: true, a: c1, b: c2, p: u}}
		}
		return []seg{{c: true, a: c2, b: c1, p: l}}
	}
	// The arm ends at the edge of the cell: the cell is not symmetric
	// about cy, so that the mirror image of an arm which runs up starts
	// at the image of the upper edge.
	end := g.nlo
	if !down {
		end = 2*g.cy - g.nhi
	}
	start := P(g.cx-t, end)
	var segs []seg
	line := func(x, y float64) { segs = append(segs, seg{p: P(x, y)}) }
	line(g.cx-t, ccy)
	segs = append(segs, quarter(R+t, true)...)
	if g.cx+g.w/2 > ccx {
		line(g.w, g.cy+t)
		line(g.w, g.cy-t)
	}
	line(ccx, g.cy-t)
	segs = append(segs, quarter(R-t, false)...)
	line(g.cx+t, end)
	// The contour runs clockwise for down and right, and a mirror in one
	// direction turns it round: the ink lies on the left.
	if sx*sy > 0 {
		start, segs = reverseSegs(start, segs)
	}
	var path outline.Path
	path.MoveTo(start.X, start.Y)
	for _, s := range segs {
		if s.c {
			path.CurveTo(s.a.X, s.a.Y, s.b.X, s.b.Y, s.p.X, s.p.Y)
		} else {
			path.LineTo(s.p.X, s.p.Y)
		}
	}
	return path.Round()
}

// reverseSegs returns the closed contour from start through segs, run the
// other way round.
func reverseSegs(start outline.Point, segs []seg) (outline.Point, []seg) {
	pts := []outline.Point{start}
	for _, s := range segs {
		pts = append(pts, s.p)
	}
	var out []seg
	for i := len(segs) - 1; i >= 0; i-- {
		s := segs[i]
		out = append(out, seg{c: s.c, a: s.b, b: s.a, p: pts[i]})
	}
	// The contour is closed by the line from the last point to the start.
	return pts[len(pts)-1], out
}

// diagonal draws the diagonals of the cell from corner to corner, light.
func (g boxGeom) diagonal(name string) outline.Path {
	var rs []outline.Path
	if strings.Contains(name, "UPPER RIGHT TO LOWER LEFT") || strings.Contains(name, "CROSS") {
		rs = append(rs, g.diag(true))
	}
	if strings.Contains(name, "UPPER LEFT TO LOWER RIGHT") || strings.Contains(name, "CROSS") {
		rs = append(rs, g.diag(false))
	}
	if len(rs) == 1 {
		return rs[0]
	}
	return glyphs.Union(rs...)
}

// diag returns one diagonal: a stripe of the light thickness, measured
// across, clipped to the cell.  If up the stripe rises to the right.
func (g boxGeom) diag(up bool) outline.Path {
	h := g.nhi - g.nlo
	dx := g.light * math.Hypot(g.w, h) / h / 2
	// Stripe about the line from (0, nlo) to (w, nhi) (rising to the right).
	type v struct{ x, y float64 }
	poly := []v{{-dx, g.nlo}, {dx, g.nlo}, {g.w + dx, g.nhi}, {g.w - dx, g.nhi}}
	// Clip to the cell: 0 <= x <= w.
	clip := func(in []v, keep func(v) bool, cut func(a, b v) v) []v {
		var out []v
		for i := range in {
			a, b := in[i], in[(i+1)%len(in)]
			ka, kb := keep(a), keep(b)
			if ka {
				out = append(out, a)
			}
			if ka != kb {
				out = append(out, cut(a, b))
			}
		}
		return out
	}
	at := func(x float64) func(a, b v) v {
		return func(a, b v) v { t := (x - a.x) / (b.x - a.x); return v{x, a.y + t*(b.y-a.y)} }
	}
	poly = clip(poly, func(p v) bool { return p.x >= 0 }, at(0))
	poly = clip(poly, func(p v) bool { return p.x <= g.w }, at(g.w))
	var path outline.Path
	for i, p := range poly {
		x, y := p.x, p.y
		if !up {
			x = g.w - x
		}
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	if !up {
		// The mirror reverses the direction.
		c := path[0]
		pts := []outline.Point{c.Start}
		for _, s := range c.Segs {
			pts = append(pts, s.P3)
		}
		path = nil
		for i := len(pts) - 1; i >= 0; i-- {
			if i == len(pts)-1 {
				path.MoveTo(pts[i].X, pts[i].Y)
			} else {
				path.LineTo(pts[i].X, pts[i].Y)
			}
		}
	}
	return path.Round()
}

// block draws the block elements, shades and quadrants: whole fractions of
// the cell width and the line height.
func (g boxGeom) block(r rune) outline.Path {
	h := g.nhi - g.nlo
	fx := func(f float64) float64 { return math.Round(g.w * f) }
	fy := func(f float64) float64 {
		switch f {
		case 0:
			return g.nlo
		case 1:
			return g.nhi
		}
		return g.nlo + math.Round(h*f)
	}
	var rs []rect
	switch {
	case r == 0x2580:
		rs = []rect{{0, fy(0.5), g.w, g.nhi}}
	case r >= 0x2581 && r <= 0x2588:
		rs = []rect{{0, g.nlo, g.w, fy(float64(r-0x2580) / 8)}}
	case r >= 0x2589 && r <= 0x258F:
		rs = []rect{{0, g.nlo, fx(float64(0x2590-r) / 8), g.nhi}}
	case r == 0x2590:
		rs = []rect{{fx(0.5), g.nlo, g.w, g.nhi}}
	case r == 0x2591:
		return g.dots(12, 5, 0.5, false)
	case r == 0x2592:
		return g.checker(24, 10)
	case r == 0x2593:
		return g.dots(12, 5, 0.5, true)
	case r == 0x2594:
		rs = []rect{{0, fy(7.0 / 8), g.w, g.nhi}}
	case r == 0x2595:
		rs = []rect{{fx(7.0 / 8), g.nlo, g.w, g.nhi}}
	default:
		// Quadrants: bits 1 upper left, 2 upper right, 4 lower left, 8 lower right.
		mask := map[rune]int{0x2596: 4, 0x2597: 8, 0x2598: 1, 0x2599: 1 | 4 | 8, 0x259A: 1 | 8,
			0x259B: 1 | 2 | 4, 0x259C: 1 | 2 | 8, 0x259D: 2, 0x259E: 2 | 4, 0x259F: 2 | 4 | 8}[r]
		mx, my := fx(0.5), fy(0.5)
		quads := []rect{{0, my, mx, g.nhi}, {mx, my, g.w, g.nhi}, {0, g.nlo, mx, my}, {mx, g.nlo, g.w, my}}
		for i, q := range quads {
			if mask&(1<<i) != 0 {
				rs = append(rs, q)
			}
		}
	}
	return unionRects(rs)
}

// dots draws the shades as squares on a grid of rows by cols cells, one
// square per grid cell, of the side frac of the grid cell, centred in it;
// with holes true the full cell with these squares cut out.
func (g boxGeom) dots(rows, cols int, frac float64, holes bool) outline.Path {
	h := g.nhi - g.nlo
	pw, ph := g.w/float64(cols), h/float64(rows)
	var path outline.Path
	if holes {
		path.MoveTo(0, g.nlo)
		path.LineTo(g.w, g.nlo)
		path.LineTo(g.w, g.nhi)
		path.LineTo(0, g.nhi)
	}
	for j := 0; j < rows; j++ {
		for i := 0; i < cols; i++ {
			cx, cy := (float64(i)+0.5)*pw, g.nlo+(float64(j)+0.5)*ph
			x0, x1 := math.Round(cx-frac*pw/2), math.Round(cx+frac*pw/2)
			y0, y1 := math.Round(cy-frac*ph/2), math.Round(cy+frac*ph/2)
			if holes {
				path.MoveTo(x0, y0)
				path.LineTo(x0, y1)
				path.LineTo(x1, y1)
				path.LineTo(x1, y0)
			} else {
				path.MoveTo(x0, y0)
				path.LineTo(x1, y0)
				path.LineTo(x1, y1)
				path.LineTo(x0, y1)
			}
		}
	}
	return path
}

// checker draws the squares of a checkerboard of rows by cols cells over
// the line height, the squares at the corners of the cell included.
func (g boxGeom) checker(rows, cols int) outline.Path {
	pw, ph := g.w/float64(cols), (g.nhi-g.nlo)/float64(rows)
	var rs []rect
	for j := 0; j < rows; j++ {
		for i := 0; i < cols; i++ {
			if (i+j)%2 == 0 {
				continue
			}
			y0, y1 := g.nlo+float64(j)*ph, g.nlo+float64(j+1)*ph
			if j == 0 {
				y0 = g.nlo
			}
			if j == rows-1 {
				y1 = g.nhi
			}
			rs = append(rs, rect{float64(i) * pw, y0, float64(i+1) * pw, y1})
		}
	}
	return unionRects(rs)
}
