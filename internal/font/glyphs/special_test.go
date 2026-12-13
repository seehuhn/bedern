// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package glyphs

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// The forms of the special letters which can go wrong when the parameters
// move: the bars must cross their stems and keep clear of the rest of the
// letter, the stroke of ø must cut the counter in two, ß must keep its open
// lower terminal and its waist, and the shared stroke of œ and æ must stay one
// stroke.

// barCase is a bar of a barred letter: its height, and the stretch of it which
// lies outside the stem, from x0 to x1.
type barCase struct {
	glyph  string
	y      func(p design.Params) float64
	x0, x1 func(p design.Params) float64
}

func barCases() []barCase {
	lc := func(f float64) func(design.Params) float64 {
		return func(p design.Params) float64 { return f * p.Ascender }
	}
	cp := func(f float64) func(design.Params) float64 {
		return func(p design.Params) float64 { return f * p.CapHeight }
	}
	dStem := func(p design.Params) float64 { return design.DStemLeft(p) + design.AscenderInset(p) }
	hStem := func(p design.Params) float64 { return p.SideStemLeft + design.AscenderInset(p) }
	dLeft := func(p design.Params) float64 { return capBowlStem(p, false).Left }
	return []barCase{
		{"dcroat", dcroatY,
			func(p design.Params) float64 { return dStem(p) - 1.5*p.Stem },
			func(p design.Params) float64 { return dStem(p) - 10 }},
		{"hbar", lc(hbarCentre),
			func(p design.Params) float64 { return hStem(p) + p.AscenderStem + 10 },
			func(p design.Params) float64 { return hStem(p) + 1.5*p.Stem }},
		{"tbar", func(p design.Params) float64 { return tbarCentre * p.XHeight },
			func(p design.Params) float64 { return design.TStemLeft(p) + p.Stem + 5 },
			func(p design.Params) float64 { return design.TStemLeft(p) + p.Stem + p.TBarRight - 5 }},
		{"Dcroat", cp(capDcroatCentre),
			func(p design.Params) float64 { return dLeft(p) + p.Caps.Stem + 10 },
			func(p design.Params) float64 { return dLeft(p) + p.Caps.Stem + 1.5*p.Caps.Stem }},
		{"Hbar", cp(capHbarCentre),
			func(p design.Params) float64 { return design.CapStemLeft(p) + p.Caps.Stem + 10 },
			func(p design.Params) float64 { return design.CapStemLeft(p) + p.Caps.Stem + p.Caps.HCounter - 10 }},
	}
}

// TestDcroatBarStaysInTheCounter asks that the bar of Đ ends inside the
// counter of D: the white between its end and the bowl is at least half the
// part of the bar inside the counter.
func TestDcroatBarStaysInTheCounter(t *testing.T) {
	t.Parallel()
	for _, np := range derivedParams() {
		p := np.params
		y := capDcroatCentre * p.CapHeight
		barred, _ := cachedOutline(np, "Dcroat")
		base, _ := cachedOutline(np, "D")
		b, d := runs(barred, y), runs(base, y)
		if len(b) != 2 || len(d) != 2 {
			t.Errorf("%s: Đ has %d runs of ink at the bar and D %d, want 2 each", np.name, len(b), len(d))
			continue
		}
		inside, white := b[0][1]-d[0][1], b[1][0]-b[0][1]
		if white < inside/2 {
			t.Errorf("%s: the bar of Đ reaches %.0f into the counter and ends %.0f from the bowl", np.name, inside, white)
		}
	}
}

// TestBarReachIsTheRegulars asks that the bars of đ, ħ and Đ reach no further
// past their stems, over the bowl, the arch or into the counter, in the bold
// than in the regular: a heavier stem does not lengthen them.
func TestBarReachIsTheRegulars(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the bold")
	}
	t.Parallel()
	reach := func(np namedParams, glyph, base string, y float64, left bool) float64 {
		barred, _ := cachedOutline(np, glyph)
		plain, _ := cachedOutline(np, base)
		b, d := runs(barred, y), runs(plain, y)
		if left {
			// the stem is the last run of the base; the bar ends at the left of
			// the run which holds it
			st := d[len(d)-1]
			for _, r := range b {
				if r[1] >= st[1]-1 {
					return st[0] - r[0]
				}
			}
		}
		return b[0][1] - d[0][1]
	}
	reg, bold := paramSets(nil)[0], boldParams()
	for _, c := range []struct {
		glyph, base string
		y           func(p design.Params) float64
		left        bool
	}{
		{"dcroat", "d", dcroatY, true},
		{"hbar", "h", func(p design.Params) float64 { return hbarCentre * p.Ascender }, false},
		{"Dcroat", "D", func(p design.Params) float64 { return capDcroatCentre * p.CapHeight }, false},
	} {
		r := reach(reg, c.glyph, c.base, c.y(reg.params), c.left)
		b := reach(bold, c.glyph, c.base, c.y(bold.params), c.left)
		if b > r+1 {
			t.Errorf("the bar of %s reaches %.0f past the stem in the bold and %.0f in the regular", c.glyph, b, r)
		}
	}
}

// TestBarsKeepClear asks that the bar of đ, ħ, ŧ, Đ and Ħ, where it lies
// outside the stem, keeps the clearance floor from the ink above and below it:
// the bowl of d, the arch of h, the crossbar of t and of H.
func TestBarsKeepClear(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		for _, c := range barCases() {
			path, _ := cachedOutline(np, c.glyph)
			y, x0, x1 := c.y(np.params), c.x0(np.params), c.x1(np.params)
			floor := design.ClearanceFloor(np.params)
			least := math.Inf(1)
			for x := x0; x <= x1; x += 4 {
				rs := vruns(path, x)
				for i, r := range rs {
					if r[0] > y || r[1] < y {
						continue
					}
					if i > 0 {
						least = math.Min(least, r[0]-rs[i-1][1])
					}
					if i+1 < len(rs) {
						least = math.Min(least, rs[i+1][0]-r[1])
					}
				}
			}
			if least < floor {
				t.Errorf("%s: the bar of %s comes %.1f from the rest of the letter, want at least %.1f", np.name, c.glyph, least, floor)
			}
		}
	}
}

// TestEthKeepsClear asks that the bar of ð keeps the clearance floor from
// the bowl over the left half of the bowl, and from the end of the arm left
// of the end.
func TestEthKeepsClear(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		path, _ := cachedOutline(np, "eth")
		l, r := design.OBowlLeft(p), design.OBowlRight(p)
		top := p.XHeight + p.OvershootLower
		floor := design.ClearanceFloor(p)
		for x := l; x <= (l+r)/2; x += 4 {
			rs := vruns(path, x)
			for i := 1; i < len(rs); i++ {
				if rs[i-1][1] < top-p.ThinLower || (i > 2 && x > l+ethTopX*(r-l)) {
					continue
				}
				if g := rs[i][0] - rs[i-1][1]; g < floor {
					t.Errorf("%s: ð has %.1f of white at x = %.0f between %.0f and %.0f, want at least %.1f", np.name, g, x, rs[i-1][1], rs[i][0], floor)
				}
			}
		}
	}
}

// TestLdotDotIsClear asks that the dot of ŀ and of Ŀ keep the clearance floor
// from the stem and, in Ŀ, from the serif of the arm, at the height of the
// middle of the dot.
func TestLdotDotIsClear(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		dot, _ := cachedOutline(np, "periodcentered")
		_, y0, _, y1 := dot.BBox()
		floor := design.ClearanceFloor(p)
		for _, name := range []string{"ldot", "Ldot"} {
			path, _ := cachedOutline(np, name)
			rs := runs(path, (y0+y1)/2)
			if len(rs) < 2 {
				t.Errorf("%s: %s has %d runs at the height of the dot, want at least 2", np.name, name, len(rs))
				continue
			}
			for i := 1; i < len(rs); i++ {
				if g := rs[i][0] - rs[i-1][1]; g < floor {
					t.Errorf("%s: %s has %.1f of white beside the dot, want at least %.1f", np.name, name, g, floor)
				}
			}
		}
	}
}

// TestBarsCrossTheStem asks that the bars of ł, Ł, đ, Đ, ħ, Ħ, ŧ and Ŧ reach
// beyond both edges of the stems they cross, by at least a quarter of the
// stem, at the heights of the bar.
func TestBarsCrossTheStem(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		for _, c := range []struct {
			glyph, base string
			y, band     float64 // the middle of the bar and half the band of heights it covers at the stem
			stems       []int   // the runs of the base at y which are stems the bar crosses; -1 is the last
		}{
			{"lslash", "l", lslashCentre * p.Ascender, 0.15 * p.Ascender, []int{0}},
			{"Lslash", "L", capLslashCentre * p.CapHeight, 0.15 * p.CapHeight, []int{0}},
			{"dcroat", "d", dcroatY(p), 5, []int{-1}},
			{"Dcroat", "D", capDcroatCentre * p.CapHeight, 5, []int{0}},
			{"hbar", "h", hbarCentre * p.Ascender, 5, []int{0}},
			{"Hbar", "H", capHbarCentre * p.CapHeight, 5, []int{0, -1}},
			{"tbar", "t", tbarCentre * p.XHeight, 5, []int{0}},
			{"Tbar", "T", capTbarCentre * p.CapHeight, 5, []int{0}},
		} {
			barred, _ := cachedOutline(np, c.glyph)
			base, _ := cachedOutline(np, c.base)
			stems := runs(base, c.y)
			for _, i := range c.stems {
				if i < 0 {
					i += len(stems)
				}
				st := stems[i]
				left, right := st[0], st[1]
				for y := c.y - c.band; y <= c.y+c.band; y += 2 {
					for _, r := range runs(barred, y) {
						if r[0] <= st[1] && r[1] >= st[0] {
							left, right = math.Min(left, r[0]), math.Max(right, r[1])
						}
					}
				}
				w := st[1] - st[0]
				if st[0]-left < w/4 || right-st[1] < w/4 {
					t.Errorf("%s: the bar of %s reaches %.1f left and %.1f right of a stem of %.1f", np.name, c.glyph, st[0]-left, right-st[1], w)
				}
			}
		}
	}
}

// TestOslashCutsTheCounter asks that the stroke of ø and Ø stands free in the
// middle of the counter, with at least a third of the counter's width of
// white on either side at half the height.
func TestOslashCutsTheCounter(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		for _, c := range []struct {
			glyph string
			y     float64
		}{{"oslash", np.params.XHeight / 2}, {"Oslash", np.params.CapHeight / 2}} {
			path, _ := cachedOutline(np, c.glyph)
			rs := runs(path, c.y)
			if len(rs) != 3 {
				t.Errorf("%s: %s has %d runs of ink at half the height, want 3", np.name, c.glyph, len(rs))
				continue
			}
			counter := rs[2][0] - rs[0][1]
			if l, r := rs[1][0]-rs[0][1], rs[2][0]-rs[1][1]; l < counter/3 || r < counter/3 {
				t.Errorf("%s: the stroke of %s leaves %.1f and %.1f of white in a counter of %.1f", np.name, c.glyph, l, r, counter)
			}
		}
	}
}

// TestEszettForm asks that ß keeps its form: three runs of ink just above the
// baseline (the stem, the ball and the lower bowl), with the white between the
// stem and the ball at least the clearance floor; the waist on the right
// between 0.57 and 0.76 of the ink width from the left of the ink; and the
// upper bowl narrower than the lower one.  ẞ has the three runs as well (see
// TestCapEszettForm).
func TestEszettForm(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		t.Run(np.name, func(t *testing.T) {
			t.Parallel()
			eszettForm(t, np)
		})
	}
}

// eszettFeet asks for three runs of ink at 0.1 of the x-height, with the
// clearance floor between the stem and the ball.
func eszettFeet(t *testing.T, np namedParams, name string, path outline.Path) {
	rs := runs(path, 0.1*np.params.XHeight)
	if len(rs) != 3 {
		t.Errorf("%s: %s has %d runs of ink at 0.1 of the x-height, want 3", np.name, name, len(rs))
	} else if gap := rs[1][0] - rs[0][1]; gap < design.ClearanceFloor(np.params) {
		t.Errorf("%s: the ball of %s is %.1f from the stem", np.name, name, gap)
	}
}

func eszettForm(t *testing.T, np namedParams) {
	f := newEszettFrame(np.params)
	path, _ := cachedOutline(np, f.name)
	x0, _, x1, _ := path.BBox()
	eszettFeet(t, np, f.name, path)
	waist, upper, lower := math.Inf(1), 0.0, 0.0
	for y := 0.3 * f.top; y < 0.9*f.top; y += 5 {
		rs := runs(path, y)
		if len(rs) == 0 {
			continue
		}
		r := rs[len(rs)-1][1]
		waist = math.Min(waist, r)
	}
	for y := f.waist; y < f.top-20; y += 5 {
		if rs := runs(path, y); len(rs) > 0 {
			upper = math.Max(upper, rs[len(rs)-1][1])
		}
	}
	for y := 20.0; y < f.waist; y += 5 {
		if rs := runs(path, y); len(rs) > 0 {
			lower = math.Max(lower, rs[len(rs)-1][1])
		}
	}
	w := (waist - x0) / (x1 - x0)
	t.Logf("%s: %s: waist at %.3f of the ink, upper bowl %.1f, lower %.1f", np.name, f.name, w, upper, lower)
	if w < 0.57 || w > 0.76 {
		t.Errorf("%s: the waist of %s lies at %.3f of the ink width, want 0.57 to 0.76", np.name, f.name, w)
	}
	if upper >= lower {
		t.Errorf("%s: the upper bowl of %s reaches %.1f, the lower %.1f", np.name, f.name, upper, lower)
	}
}

// The form of ẞ.  At capTopHeight of the
// cap height the top reaches at least capTopReach of the ink width from its
// left; between capDiagLow and capDiagHigh of the cap height the scan meets
// the stem and the diagonal only, and the centre of the diagonal rises at
// capDiagMin to capDiagMax degrees from the horizontal; the advance is
// capAdvLow to capAdvHigh of that of H.
const (
	capTopHeight = 0.97
	capTopReach  = 0.80
	capDiagLow   = 0.62
	capDiagHigh  = 0.85
	capDiagMin   = 53.0
	capDiagMax   = 59.0
	capAdvLow    = 0.86
	capAdvHigh   = 0.99
)

// TestCapEszettForm asks that ẞ has a flat top and a diagonal and is
// neither a B nor an enlarged ß: the three runs of ß just above the baseline;
// a flat top which reaches to the right (capTopReach); a straight diagonal
// from the top into the lower bowl (capDiagMin to capDiagMax), which with the
// stem is all the scan meets in its band; nothing joined to the stem, whose
// right-hand edge bounds the first run of ink from above the bracket of the
// foot serif up to the inner corner under the top, so that no upper bowl
// closes on the stem and no waist joins it; and the advance of the capitals
// (capAdvLow to capAdvHigh of H).
func TestCapEszettForm(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		f := newCapEszettFrame(p)
		path, adv := cachedOutline(np, f.name)
		x0, _, x1, _ := path.BBox()
		eszettFeet(t, np, f.name, path)
		ch := p.CapHeight
		if rs := runs(path, capTopHeight*ch); len(rs) != 1 || (rs[0][1]-x0)/(x1-x0) < capTopReach {
			t.Errorf("%s: the top of ẞ at %.2f of the cap height is %v, want one run to %.2f of the ink width", np.name, capTopHeight, rs, capTopReach)
		}
		var ys, cs []float64
		for y := capDiagLow * ch; y <= capDiagHigh*ch; y += 5 {
			rs := runs(path, y)
			if len(rs) != 2 {
				t.Errorf("%s: ẞ has %d runs of ink at %.0f, want the stem and the diagonal", np.name, len(rs), y)
				continue
			}
			ys, cs = append(ys, y), append(cs, (rs[1][0]+rs[1][1])/2)
		}
		if n := len(ys); n >= 2 {
			a := math.Atan2(ys[n-1]-ys[0], cs[n-1]-cs[0]) * 180 / math.Pi
			if a < capDiagMin || a > capDiagMax {
				t.Errorf("%s: the diagonal of ẞ rises at %.1f degrees, want %.0f to %.0f", np.name, a, capDiagMin, capDiagMax)
			}
		}
		sr := f.stem + f.width
		for y := p.Caps.BracketHeight + 1; y < f.top-f.middle-capEszettInner; y += 5 {
			rs := runs(path, y)
			if len(rs) < 2 || math.Abs(rs[0][1]-sr) > 0.5 {
				t.Errorf("%s: at %.0f the first run of ẞ is %v, want the stem to %.1f with white beside it", np.name, y, rs, sr)
				break
			}
		}
		if r := adv / design.CapHAdvance(p); r < capAdvLow || r > capAdvHigh {
			t.Errorf("%s: the advance of ẞ is %.3f of H, want %.2f to %.2f", np.name, r, capAdvLow, capAdvHigh)
		}
	}
}

// TestSharedStroke asks that the stroke which o and e share in œ, and a and e
// in æ, is one stroke: at the height of the thickest part of e, or one unit
// below the bar of e where the bar stands on it, it is at least as thick as
// the round stroke of e and at most 1.15 times as thick.
func TestSharedStroke(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		for _, c := range []struct {
			glyph string
			dx    float64
		}{
			{"oe", math.Round(design.OBowlRight(p) - p.CurveLower + joinOverlap - design.EBowlLeft(p))},
			{"ae", math.Round(design.AStemLeft(p) + aeOverlap - design.EBowlLeft(p))},
		} {
			path, _ := cachedOutline(np, c.glyph)
			x := c.dx + design.EBowlLeft(p) + p.CurveLower/2 // the middle of the left stroke of e
			w := math.NaN()
			y := eThickY(p)
			if low, _ := eBar(p); low <= y {
				y = low - 1
			}
			for _, r := range runs(path, y) {
				if r[0] <= x && r[1] >= x {
					w = r[1] - r[0]
				}
			}
			if !(w >= p.CurveLower && w <= 1.15*p.CurveLower) {
				t.Errorf("%s: the shared stroke of %s is %.1f thick, want %.1f to %.1f", np.name, c.glyph, w, p.CurveLower, 1.15*p.CurveLower)
			}
		}
	}
}

// TestSuperiorFigures asks that the stem of the superior one is 0.67 to 0.94
// as thick as the stem of one, which a plain scaling by supScale would miss,
// and that the figures of a fraction keep at least 0.9 fracGap from the
// fraction slash.
func TestSuperiorFigures(t *testing.T) {
	t.Parallel()
	for _, np := range derivedParams() {
		if !boldApplies(t, np) {
			continue
		}
		p := np.params
		one, _ := cachedOutline(np, "one")
		sup, _ := cachedOutline(np, "uni00B9")
		_, y0, _, y1 := one.BBox()
		_, s0, _, s1 := sup.BBox()
		widest := func(path outline.Path, y float64) float64 {
			w := 0.0
			for _, r := range runs(path, y) {
				w = math.Max(w, r[1]-r[0])
			}
			return w
		}
		if r := widest(sup, (s0+s1)/2) / widest(one, (y0+y1)/2); r < 0.67 || r > 0.94 {
			t.Errorf("%s: the stem of the superior one is %.3f of that of one, want 0.67 to 0.94", np.name, r)
		}
		for _, g := range []string{"onequarter", "onehalf", "threequarters"} {
			path, _ := cachedOutline(np, g)
			bar := fractionBar(p)
			var slash, others outline.Path
			for _, c := range path {
				if b := (outline.Path{c}); sameBox(b, bar) {
					slash = b
				} else {
					others = append(others, c)
				}
			}
			if slash == nil {
				t.Errorf("%s: %s has no fraction slash", np.name, g)
				continue
			}
			if d := pathsDistance(slash, others, fracGap); d < 0.9*fracGap {
				t.Errorf("%s: the figures of %s come %.1f from the slash, want at least %.1f", np.name, g, d, 0.9*fracGap)
			}
		}
	}
}

// sameBox reports whether the two paths have boxes of the same size.
func sameBox(a, b outline.Path) bool {
	ax0, ay0, ax1, ay1 := a.BBox()
	bx0, by0, bx1, by1 := b.BBox()
	return math.Abs((ax1-ax0)-(bx1-bx0)) < 0.5 && math.Abs((ay1-ay0)-(by1-by0)) < 0.5
}

// TestFurtherPunctuation asks that the guillemets pointing left and right are
// mirror images with mirrored side spaces, that the inverted marks stand
// between 1.5 descenders below the baseline and the top of the x-height, and
// that the double dagger is symmetric about its middle.
func TestFurtherPunctuation(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		for _, pair := range [][2]string{{"guillemotleft", "guillemotright"}, {"guilsinglleft", "guilsinglright"}} {
			l, r := cachedRounded(np, pair[0]), cachedRounded(np, pair[1])
			lx0, ly0, lx1, ly1 := l.Path.BBox()
			rx0, ry0, rx1, ry1 := r.Path.BBox()
			if l.Advance != r.Advance || math.Abs(lx0-(r.Advance-rx1)) > 1 || math.Abs((l.Advance-lx1)-rx0) > 1 || ly0 != ry0 || ly1 != ry1 {
				t.Errorf("%s: %s and %s are not mirror images: advances %v and %v, boxes %v %v %v %v and %v %v %v %v",
					np.name, pair[0], pair[1], l.Advance, r.Advance, lx0, ly0, lx1, ly1, rx0, ry0, rx1, ry1)
			}
		}
		for _, g := range []string{"exclamdown", "questiondown"} {
			path, _ := cachedOutline(np, g)
			_, y0, _, y1 := path.BBox()
			if y0 < -1.5*p.Descender || y1 > p.XHeight+p.OvershootLower {
				t.Errorf("%s: %s reaches from %.1f to %.1f, want within %.1f to %.1f", np.name, g, y0, y1, -1.5*p.Descender, p.XHeight+p.OvershootLower)
			}
		}
		path, _ := cachedOutline(np, "daggerdbl")
		x0, y0, x1, y1 := path.BBox()
		back := turned(path, (x0+x1)/2, (y0+y1)/2)
		for y := y0 + 5; y < y1; y += 23 {
			a, b := runs(path, y), runs(back, y)
			if len(a) != len(b) {
				t.Errorf("%s: the double dagger has %d runs at %.0f and %d turned", np.name, len(a), y, len(b))
				continue
			}
			for i := range a {
				if math.Abs(a[i][0]-b[i][0]) > 1 || math.Abs(a[i][1]-b[i][1]) > 1 {
					t.Errorf("%s: the double dagger is not symmetric at %.0f: %v against %v", np.name, y, a[i], b[i])
				}
			}
		}
	}
}

// TestDcroatBarKeepsAwayFromTheSerif asks that the white between the bar of đ and the
// underside of the head serif of its stem is at least twice the white between the bar
// and the bowl, in every parameter set, so that the bar does not clump with the serif
// at text size.
func TestDcroatBarKeepsAwayFromTheSerif(t *testing.T) {
	t.Parallel()
	for _, np := range allParams() {
		p := np.params
		path, _ := cachedOutline(np, "dcroat")
		y := dcroatY(p)
		x := design.DStemLeft(p) + design.AscenderInset(p) - p.Stem/4
		rs := vruns(path, x)
		var above, below float64
		for _, r := range rs {
			if r[0] > y {
				above = r[0] - (y + p.ThinLower/2)
				break
			}
		}
		path0, _ := cachedOutline(np, "d")
		x0, _, _, _ := path0.BBox()
		ys := path0.CrossingsY((x0 + design.DStemLeft(p) + design.AscenderInset(p)) / 2)
		below = y - p.ThinLower/2 - ys[len(ys)-1]
		if above < 2*below {
			t.Errorf("%s: the bar of đ is %.1f below the head serif and %.1f above the bowl, want the first at least twice the second", np.name, above, below)
		}
	}
}
