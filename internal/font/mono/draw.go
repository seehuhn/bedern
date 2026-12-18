// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"
)

// drawings holds the glyphs of the monospace which are drawn here and not
// taken from the regular's code alone.
var drawings = map[string]func(b design.Params, r Rules) Glyph{
	"zero":   zero,
	"l":      lFoot,
	"lslash": func(b design.Params, r Rules) Glyph { return lFootOf("lslash", b, r) },

	"Oslash": oslashCap,

	"copyright":  func(b design.Params, r Rules) Glyph { return circled("copyright", "C", b, r) },
	"registered": func(b design.Params, r Rules) Glyph { return circled("registered", "R", b, r) },
	"uni2117":    func(b design.Params, r Rules) Glyph { return circled("uni2117", "P", b, r) },
	"uni2103":    celsius,
	"uni25EF":    func(b design.Params, r Rules) Glyph { return circled("uni25EF", "", b, r) },
	"u1F12F":     copyleft,
	"leaf":       leafGlyph,
}

func init() { drawings["uni2219"] = bulletOperator }

// bulletOperator draws ∙: the dot of the middle dot ⋅, scaled about its centre
// by the ratio of the bullet to the middle dot of the regular, which is that
// of Bedern Math (where ∙ is the bullet), so that the sign is between the
// middle dot and the text bullet in size.
func bulletOperator(b design.Params, r Rules) Glyph {
	dot := place("periodcentered", b, r)
	out := Glyph{Glyph: glyphs.Glyph{Name: "uni2219", Rune: runeOf("uni2219"), Advance: r.Advance}, Params: b, Err: dot.Err}
	if dot.Err != nil || len(dot.Path) == 0 {
		return out
	}
	diameter := func(name string) float64 {
		path, _, err := draw(name, r.base())
		if err != nil {
			return 0
		}
		return inkWidth(path)
	}
	k := 1.0
	if d := diameter("periodcentered"); d > 0 {
		k = diameter("bullet") / d
	}
	x0, y0, x1, y1 := dot.Path.BBox()
	cx, cy := (x0+x1)/2, (y0+y1)/2
	out.Path = mapPath(dot.Path, func(q outline.Point) outline.Point {
		return outline.Point{X: cx + k*(q.X-cx), Y: cy + k*(q.Y-cy)}
	}).Round()
	out.Ink = inkWidth(out.Path)
	return out
}

// The foot of l is a slab which reaches LFootLeft times the head serif to the
// left of the stem and LFootRight times it to the right, so that l differs
// from I, whose serifs reach equally far on both sides, and from 1.
const (
	LFootLeft  = 0.6
	LFootRight = 1.15
)

// lFoot draws the l of the regular's code, fitted to the cell, with the left
// half of its foot shortened and the right half lengthened: the outline below
// the bracket of the foot is compressed in x to the left of the stem and
// stretched to the right of it, which keeps the stem and the brackets
// continuous.  The glyph is centred again by its ink.
func lFoot(b design.Params, r Rules) Glyph { return lFootOf("l", b, r) }

// lFootOf draws the glyph name of the regular's code with the parameters of
// the fitted l, its foot changed as lFoot changes that of l, standing where
// the l of the monospace stands: ł is the l of the monospace with its bar.
func lFootOf(name string, b design.Params, r Rules) Glyph {
	g := Fit("l", b, r)
	if g.Err != nil || len(g.Path) == 0 {
		return g
	}
	p := g.Params
	xs := g.Path.CrossingsX(p.XHeight / 2)
	if len(xs) != 2 {
		return g
	}
	left, right := xs[0], xs[1]
	path := g.Path
	if name != "l" {
		raw, _, err := draw(name, p)
		if err != nil {
			g.Err = err
			return g
		}
		if err := checkGlyph(p, name); err != nil {
			g.Err = err
		}
		// The l of the fit is the l of the regular's code moved by its
		// centring; the glyph moves with it.
		rl, _, err := draw("l", p)
		if err != nil {
			g.Err = err
			return g
		}
		lx0, _, _, _ := rl.Round().BBox()
		gx0, _, _, _ := g.Path.BBox()
		path = shift(raw.Round(), gx0-lx0)
		g.Name, g.Rune = name, runeOf(name)
	}
	top := p.SerifThick + p.BracketReach + 10
	move := func(q outline.Point) outline.Point {
		if q.Y > top {
			return q
		}
		switch {
		case q.X < left:
			q.X = left - (left-q.X)*LFootLeft
		case q.X > right:
			q.X = right + (q.X-right)*LFootRight
		}
		return q
	}
	// The l is centred by its ink; the glyph moves as the l does.
	l := mapPath(g.Path, move).Round()
	x0, _, x1, _ := l.BBox()
	dx := math.Round((r.Advance - x0 - x1) / 2)
	g.Path = shift(mapPath(path, move).Round(), dx)
	g.Ink = inkWidth(g.Path)
	return g
}

// The dot of the zero is a circle in the middle of the counter; ZeroDot is
// its diameter over the width of the counter, and ZeroDotBold that of the
// bold, whose counter is narrower; it keeps the clearance floor from the
// ring.  A dot narrower than ZeroDotLeast is an
// upright oval with the area of a circle ZeroDotLeast across, so that it
// shows at small sizes.
const (
	ZeroDot      = 0.46
	ZeroDotBold  = 0.50
	ZeroDotLeast = 70.0
)

// zero draws the figure zero of the regular's code, fitted to the cell, with
// a dot in its counter, which tells it from the capital O.
func zero(b design.Params, r Rules) Glyph {
	g := Fit("zero", b, r)
	if g.Err != nil || len(g.Path) != 2 {
		return g
	}
	x0, y0, x1, y1 := g.Path.BBox()
	cx, cy := math.Round((x0+x1)/2), math.Round((y0+y1)/2)
	a0, _, a1, _ := g.Path[1:].BBox()
	f := ZeroDot
	if r.Bold {
		f = ZeroDotBold
	}
	// The dot keeps the clearance floor from the ring.
	rd := whole(math.Min(f*(a1-a0), a1-a0-2*design.ClearanceFloor(g.Params)) / 2)
	ry := math.Max(rd, whole(ZeroDotLeast*ZeroDotLeast/4/rd))
	path := append(outline.Path{}, g.Path...)
	ellipse(&path, cx, cy, rd, ry, g.Path[0].SignedArea() > 0)
	g.Path = path
	return g
}

// ellipse adds an axis-parallel ellipse as a contour of four quarter arcs
// with nodes at the extremes, counter-clockwise if ccw is true.  The handles are those of the
// best cubic approximation of a quarter circle, rounded to whole units.
func ellipse(path *outline.Path, cx, cy, rx, ry float64, ccw bool) {
	const kappa = 0.5522847498
	hx, hy := math.Round(kappa*rx), math.Round(kappa*ry)
	if !ccw {
		ry, hy = -ry, -hy
	}
	path.MoveTo(cx+rx, cy)
	path.CurveTo(cx+rx, cy+hy, cx+hx, cy+ry, cx, cy+ry)
	path.CurveTo(cx-hx, cy+ry, cx-rx, cy+hy, cx-rx, cy)
	path.CurveTo(cx-rx, cy-hy, cx-hx, cy-ry, cx, cy-ry)
	path.CurveTo(cx+hx, cy-ry, cx+rx, cy-hy, cx+rx, cy)
}

// The stroke of Ø is a bar of the thin stroke of the capitals through the
// middle of the O, from below its overshoot to above its top, whose ends
// reach the extremes of the ink of the O, so that it is steeper than the
// stroke of the regular, which is 624 wide.
const oslashBeyond = 30.0

// oslashCap draws the O of the monospace, fitted to the cell, with a
// straight stroke from the lower left to the upper right through its
// middle, as steep as keeps the ink of the glyph that of the O.
func oslashCap(b design.Params, r Rules) Glyph {
	g := Fit("O", b, r)
	if g.Err != nil || len(g.Path) == 0 {
		return g
	}
	p := g.Params
	x0, y0, x1, y1 := g.Path.BBox()
	cx := (x0 + x1) / 2
	ya, yb := y0-oslashBeyond, y1+oslashBeyond
	t := p.Caps.Bar
	// The corners of the ends at the top right and the bottom left lie on
	// the extremes of the ink: the horizontal run of the centre line is
	// the ink width less the horizontal thickness, found by iteration.
	dx := x1 - x0
	for range 20 {
		sin := (yb - ya) / math.Hypot(yb-ya, dx)
		dx = x1 - x0 - t/sin
	}
	w := t / ((yb - ya) / math.Hypot(yb-ya, dx)) / 2
	pts := [][2]float64{{cx - dx/2 - w, ya}, {cx - dx/2 + w, ya}, {cx + dx/2 + w, yb}, {cx + dx/2 - w, yb}}
	var bar outline.Path
	for i, q := range pts {
		if i == 0 {
			bar.MoveTo(q[0], q[1])
		} else {
			bar.LineTo(q[0], q[1])
		}
	}
	g.Path = glyphs.Union(g.Path, bar.Round())
	g.Ink = inkWidth(g.Path)
	g.Rune = runeOf("Oslash")
	g.Name = "Oslash"
	return g
}

// The ring of © and ® is a circle CircleDiameter across, with the strokes
// CircleRing thick, on the middle of the cap height; the capital in it is
// the capital of the monospace scaled until its farthest ink keeps
// CircleGap from the inside of the ring.
const (
	CircleDiameter = CellInk
	CircleRing     = 38.0
	CircleGap      = 20.0
)

// circled draws ©, ® or ℗: the ring and in it the capital letter of the
// monospace, scaled and centred; with no letter, the large circle ◯.
func circled(name, letter string, b design.Params, r Rules) Glyph {
	out := Glyph{Glyph: glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance}}
	if letter == "" {
		var path outline.Path
		cx, cy := r.Advance/2, math.Round(b.CapHeight/2)
		ellipse(&path, cx, cy, CircleDiameter/2, CircleDiameter/2, true)
		ellipse(&path, cx, cy, CircleDiameter/2-CircleRing, CircleDiameter/2-CircleRing, false)
		out.Path = path.Round()
		out.Ink = inkWidth(out.Path)
		out.Params = b
		return out
	}
	l := Fit(letter, b, r)
	if l.Err != nil || len(l.Path) == 0 {
		out.Err = l.Err
		return out
	}
	p := l.Params
	cx, cy := r.Advance/2, math.Round(p.CapHeight/2)
	rad := CircleDiameter / 2
	var path outline.Path
	ellipse(&path, cx, cy, rad, rad, true)
	ellipse(&path, cx, cy, rad-CircleRing, rad-CircleRing, false)
	x0, y0, x1, y1 := l.Path.BBox()
	lx, ly := (x0+x1)/2, (y0+y1)/2
	reach := 0.0
	for _, c := range l.Path {
		for _, q := range c.Flatten() {
			reach = math.Max(reach, math.Hypot(q.X-lx, q.Y-ly))
		}
	}
	s := (rad - CircleRing - CircleGap) / reach
	inner := scaleXY(moveXY(l.Path, -lx, -ly), s)
	path = append(path, moveXY(inner, cx, cy)...)
	out.Path = path.Round()
	out.Ink = inkWidth(out.Path)
	out.Params = p
	return out
}

// copyleft draws 🄯: the copyright sign of the monospace with its C turned
// over about its middle.
func copyleft(b design.Params, r Rules) Glyph {
	g := circled("copyright", "C", b, r)
	g.Name, g.Rune = "u1F12F", runeOf("u1F12F")
	if g.Err != nil || len(g.Path) < 3 {
		return g
	}
	c := g.Path[2:]
	x0, _, x1, _ := c.BBox()
	turned := reflected(c, func(q pt) pt { return pt{X: x0 + x1 - q.X, Y: q.Y} })
	g.Path = append(append(outline.Path{}, g.Path[:2]...), turned...)
	return g
}

// moveXY returns the path moved by dx and dy.
func moveXY(path outline.Path, dx, dy float64) outline.Path {
	return mapPath(path, func(q outline.Point) outline.Point { return outline.Point{X: q.X + dx, Y: q.Y + dy} })
}

// scaleXY returns the path scaled by s about the origin.
func scaleXY(path outline.Path, s float64) outline.Path {
	return mapPath(path, func(q outline.Point) outline.Point { return outline.Point{X: q.X * s, Y: q.Y * s} })
}

func mapPath(path outline.Path, f func(outline.Point) outline.Point) outline.Path {
	out := make(outline.Path, len(path))
	for i, c := range path {
		d := outline.Contour{Start: f(c.Start)}
		for _, sg := range c.Segs {
			sg.P1, sg.P2, sg.P3 = f(sg.P1), f(sg.P2), f(sg.P3)
			d.Segs = append(d.Segs, sg)
		}
		out[i] = d
	}
	return out
}

// CapHead is the factor by which the serif at the top left of the capitals
// in capHeads is longer than the other serifs of the capitals: these have
// a stem on the left only, and the longer serif balances the arms and
// bowls on the right.  CapHeadInk is the ink which the longer serif adds
// to these capitals.
const (
	CapHead    = 1.6
	CapHeadInk = 23
)

var capHeads = map[string]bool{"B": true, "D": true, "E": true, "F": true, "P": true, "R": true}

// headSerif returns the outline path of a capital with the serif at the
// top left of its stem lengthened by the factor k: the outline above the
// bracket of the serif is stretched in x to the left of the stem.
func headSerif(path outline.Path, p design.Params, k float64) outline.Path {
	xs := path.CrossingsX(p.CapHeight * 0.25)
	if len(xs) < 2 {
		return path
	}
	left := xs[0]
	bottom := p.CapHeight - p.SerifThick - p.Caps.BracketReach - 10
	move := func(q outline.Point) outline.Point {
		if q.Y > bottom && q.X < left {
			q.X = left - (left-q.X)*k
		}
		return q
	}
	out := make(outline.Path, len(path))
	for i, c := range path {
		d := outline.Contour{Start: move(c.Start)}
		for _, sg := range c.Segs {
			sg.P1, sg.P2, sg.P3 = move(sg.P1), move(sg.P2), move(sg.P3)
			d.Segs = append(d.Segs, sg)
		}
		out[i] = d
	}
	return out
}
