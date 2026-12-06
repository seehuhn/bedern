// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
	"seehuhn.de/go/bedern/internal/outline"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/stroke"
)

// An sShape holds the numbers of S: the ear of the upper terminal from the
// right edge, the position of the terminal on the ellipse of the bowl in
// degrees from the right, the height of the ellipse over the height which
// makes its tangent at dsSSpine pass through the middle, the shape p of the
// fall of the curvature of the spine (sSpine), and how much of what a doubled
// stem adds to a stem the letter is wider than its roman.
type sShape struct {
	ear, terminal, tall, profile, widen float64
}

// dsSSpine is the direction in degrees of the line from the ellipse of the
// bowl through the middle of the letter which sets the height of the
// ellipse.
const dsSSpine = 325.0

// dsSNodes is the number of nodes of the stroke tool on the centre line of
// the spine from the join on the bowl to the middle, the middle not counted.
const dsSNodes = 3

// dsSShapes are the shapes of S which dsS tries in turn: the first is the
// shape which the fairness analysis accepts on the regular parameters and on
// almost every set at every level, the others make the bowls a little lower
// or higher, let the curvature of the spine fall faster or slower, and move
// the ear and the terminal a little, for the parameter sets and the levels on
// which the rounding to whole units leaves it a finding.
var dsSShapes = func() []sShape {
	var out []sShape
	for _, f := range [][2]float64{{0.95, -0.5}, {0.95, -0.7}, {0.9, -0.5}, {1, -0.5}, {0.95, -0.6}, {0.9, -0.7}, {1, -0.7}, {0.85, -0.5}} {
		for _, e := range [][2]float64{{0, 0}, {0, -2}, {0, 2}, {-5, 0}, {5, 0}, {0, 4}, {0, -4}} {
			out = append(out, sShape{55 + e[0], 14 + e[1], f[0], f[1], 0.4})
		}
	}
	return out
}()

// dsS draws 𝕊: one stroke from the upper terminal over the top and down the
// left of the upper bowl, along the spine and round the lower bowl to the
// lower terminal, the lower half the upper turned through half a turn about
// the middle of the spine.  The stroke is one line thick throughout, with an
// inner line inside each of the two curves.
func dsS(d dsFrame) outline.Path {
	return fairestWith("S", len(dsSShapes), func(i int) outline.Path { return d.settled(dsSOf(d, dsSShapes[i])) }, sSpineInflection)
}

// sSpineInflection reports whether the finding is an inflection in the spine
// of 𝕊: an inflection between a quarter and three quarters of the height of
// the letter, where the edges of the spine and of its white run from the curve
// of one bowl into that of the other.  The fairness baseline of the regular
// judges the inflection in the spine of S intended, and 𝕊 has one on each
// edge of its spine and of its white for the same reason.
func sSpineInflection(path outline.Path, f fair.Finding) bool {
	_, y0, _, y1 := path.BBox()
	return f.Kind == fair.Inflection && f.Y > y0+0.25*(y1-y0) && f.Y < y0+0.75*(y1-y0)
}

// dsSOf draws S with the shape sh.
//
// The centre line of the upper bowl is an ellipse with the half axis a from
// the extent of the letter and the other half axis b, tall times the one which
// makes its tangent at dsSSpine pass through the middle.  At the join the
// centre line leaves the ellipse with its direction and curvature and runs to
// the middle as a curve whose curvature falls to nought there (sSpine); the
// join and the direction in the middle are those for which the curve reaches
// the middle, found by Newton's method from the best point of a grid.  The
// stroke is one line thick throughout; its lower half is the upper turned
// through half a turn about the middle.  Inside the top left curve runs a
// vertical line of one line's thickness, and, turned, inside the bottom right.
func dsSOf(d dsFrame, sh sShape) outline.Path {
	cap := d.p.CapHeight
	x0, _, x1, y1 := d.roman.BBox()
	x0, x1 = d.x(x0), d.x(x1)
	x1 += sh.widen * d.extra
	cx, cy := (x0+x1)/2, cap/2
	t := d.t
	top := y1 - t/2
	xb := x0 + t/2
	ear := sh.ear * t / math.Round(dsLine*design.Regular().CapDiag.ThinStem)
	a := (x1 - ear - xb) / 2
	ux := xb + a
	// The point of the ellipse about (ux, top - b) at the parameter phi, in
	// degrees, the direction of travel there and the curvature.
	at := func(b, phi float64) (x, y, dir, k float64) {
		ph := phi * math.Pi / 180
		s, c := math.Sin(ph), math.Cos(ph)
		x, y = ux+a*c, top-b+b*s
		dir = math.Atan2(b*c, -a*s) * 180 / math.Pi
		k = a * b / math.Pow(a*a*s*s+b*b*c*c, 1.5)
		return x, y, math.Mod(dir+360, 360), k
	}
	// phiSpine returns the parameter at which the direction is dsSSpine, by
	// bisection between 180 and 270 degrees.
	phiSpine := func(b float64) float64 {
		lo, hi := 180.0, 270.0
		for range 60 {
			m := (lo + hi) / 2
			if _, _, dir, _ := at(b, m); dir > dsSSpine {
				hi = m
			} else {
				lo = m
			}
		}
		return (lo + hi) / 2
	}
	// miss is how far the line in the direction dsSSpine through its point on
	// the ellipse passes above the middle.
	th := dsSSpine * math.Pi / 180
	miss := func(b float64) float64 {
		x, y, _, _ := at(b, phiSpine(b))
		return y + (cx-x)*math.Tan(th) - cy
	}
	lo, hi := 40.0, 320.0
	for range 80 {
		m := (lo + hi) / 2
		if miss(m) > 0 {
			lo = m
		} else {
			hi = m
		}
	}
	b := sh.tall * (lo + hi) / 2
	spineOf := func(phi, dir float64) sSpine {
		jx, jy, jdir, jk := at(b, phi)
		turn := math.Remainder((dir-jdir)*math.Pi/180, 2*math.Pi)
		return sSpine{
			p0: pt(jx, jy), a0: jdir * math.Pi / 180, k0: jk, p: sh.profile,
			len: turn / (jk * (0.5 + sh.profile/6)),
		}
	}
	missAt := func(phi, dir float64) (float64, float64) {
		q := spineOf(phi, dir).at(1, 32)
		return q.X - cx, q.Y - cy
	}
	phi, dir := 0.0, 0.0
	best := math.Inf(1)
	for ph := 120.0; ph <= 240; ph += 4 {
		for th := 315.0; th <= 350; th += 2.5 {
			if fx, fy := missAt(ph, th); math.Hypot(fx, fy) < best {
				best, phi, dir = math.Hypot(fx, fy), ph, th
			}
		}
	}
	for range 40 {
		fx, fy := missAt(phi, dir)
		if math.Hypot(fx, fy) < 1e-6 {
			break
		}
		const h = 1e-4
		ax, ay := missAt(phi+h, dir)
		bx, by := missAt(phi, dir+h)
		j11, j21 := (ax-fx)/h, (ay-fy)/h
		j12, j22 := (bx-fx)/h, (by-fy)/h
		det := j11*j22 - j12*j21
		if math.Abs(det) < 1e-15 {
			panic("mathfont: the spine of S has no centre line")
		}
		dp := (fx*j22 - fy*j12) / det
		dd := (j11*fy - j21*fx) / det
		// Damped steps keep the search near the point of the grid.
		if m := math.Max(math.Abs(dp)/4, math.Abs(dd)/2); m > 1 {
			dp, dd = dp/m, dd/m
		}
		phi, dir = phi-dp, dir-dd
	}
	sp := spineOf(phi, dir)
	if fx, fy := missAt(phi, dir); math.Hypot(fx, fy) > 1e-3 || phi < 120 || phi > 240 || dir < 310 || dir > 355 || sp.len <= 0 {
		panic("mathfont: the spine of S has no centre line")
	}
	spineNode := func(x float64) stroke.Node {
		return stroke.Node{P: sp.at(x, 64), Dir: sp.angle(x) * 180 / math.Pi, K: sp.k(x), W: t}
	}
	var upper []stroke.Node
	for _, deg := range []float64{sh.terminal, 90, 180} {
		if deg > phi-15 {
			continue
		}
		x, y, dir, k := at(b, deg)
		upper = append(upper, stroke.Node{P: pt(x, y), Dir: dir, K: k, W: t})
	}
	for i := range dsSNodes {
		upper = append(upper, spineNode(float64(i)/dsSNodes))
	}
	nodes := append(upper, spineNode(1))
	turn := func(q outline.Point) outline.Point { return pt(2*cx-q.X, 2*cy-q.Y) }
	for i := len(upper) - 1; i >= 0; i-- {
		n := upper[i]
		n.P, n.K = turn(n.P), -n.K
		nodes = append(nodes, n)
	}
	r, err := stroke.Stroke{Nodes: nodes, Start: stroke.End{Kind: stroke.Cut}, End: stroke.End{Kind: stroke.Cut}}.Build()
	if err != nil {
		panic(err)
	}
	// The inner line inside the top left curve: a vertical line the doubled
	// stroke less a line inside the left of the bowl, from the centre line of
	// the bowl to that of the spine, and the same turned.
	x := xb + d.d - t
	yt := top - b + b*math.Sqrt(math.Max(0, 1-(x-ux)*(x-ux)/(a*a)))
	yl := yt
	for i := 0; i <= 400; i++ {
		if q := sp.at(float64(i)/400, 64); q.X >= x || i == 400 {
			yl = q.Y
			break
		}
	}
	inner := outline.Path{box(x-t/2, math.Min(yl, yt), x+t/2, math.Max(yl, yt))}
	return glyphs.Union(r.Path(), inner, mirroredX(mirroredY(inner, cy), cx))
}

// An sSpine is the centre line of the spine of S from the bowl to the middle:
// a curve from p0 in the direction a0, in radians, whose curvature at the
// share x of its length len is k0 (1 - x)(1 + p x), which falls to nought at
// its end, faster at first for a negative p.
type sSpine struct {
	p0             outline.Point
	a0, k0, p, len float64
}

func (e sSpine) k(x float64) float64 { return e.k0 * (1 - x) * (1 + e.p*x) }

// angle returns the direction of the curve at the share x of its length, in
// radians.
func (e sSpine) angle(x float64) float64 {
	x2, x3 := x*x, x*x*x
	return e.a0 + e.len*e.k0*(x+(e.p-1)*x2/2-e.p*x3/3)
}

// at returns the point of the curve at the share x of its length, in n steps
// of Simpson's rule.
func (e sSpine) at(x float64, n int) outline.Point {
	q := e.p0
	h := x / float64(n)
	for i := range n {
		s := float64(i) * h
		a, m, b := e.angle(s), e.angle(s+h/2), e.angle(s+h)
		q.X += e.len * h / 6 * (math.Cos(a) + 4*math.Cos(m) + math.Cos(b))
		q.Y += e.len * h / 6 * (math.Sin(a) + 4*math.Sin(m) + math.Sin(b))
	}
	return q
}

// pointed returns the contour with every straight segment shorter than max
// taken out, the ends which it joined meeting in its middle: the white of S
// begins and ends at a point and not in a cut.
func pointed(c outline.Contour, max float64) outline.Contour {
	pts := []outline.Point{c.Start}
	for _, sg := range c.Segs {
		pts = append(pts, sg.P3)
	}
	out := outline.Contour{Start: c.Start}
	for i, sg := range c.Segs {
		if !sg.IsCurve && math.Hypot(sg.P3.X-pts[i].X, sg.P3.Y-pts[i].Y) < max {
			m := pt((sg.P3.X+pts[i].X)/2, (sg.P3.Y+pts[i].Y)/2)
			if n := len(out.Segs); n > 0 {
				out.Segs[n-1].P3 = m
			} else {
				out.Start = m
			}
			pts[i+1] = m
			continue
		}
		out.Segs = append(out.Segs, sg)
	}
	// The closing segment returns to the start, which a cut may have moved.
	if n := len(out.Segs); n > 0 && !c.Segs[len(c.Segs)-1].IsCurve && pts[len(pts)-1] != c.Start {
		out.Segs[n-1].P3 = out.Start
	}
	return out
}
