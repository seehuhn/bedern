// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"
	"slices"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// letterGet returns the glyph name of the monospace, which must build.
func letterGet(t *testing.T, name string) Glyph {
	t.Helper()
	g := glyphNamed(t, name)
	if g.Err != nil {
		t.Fatalf("%s: %v", name, g.Err)
	}
	return g
}

// crossings returns the sorted crossings of the path with the horizontal
// line at the height y.
func crossings(path outline.Path, y float64) []float64 {
	xs := path.CrossingsX(y)
	slices.Sort(xs)
	return xs
}

// topContour returns the contour of g whose lowest ink is highest: the mark
// above, or the dot.
func topContour(g Glyph) outline.Path {
	best, by := -1, math.Inf(-1)
	for i, c := range g.Path {
		if _, y0, _, _ := (outline.Path{c}).BBox(); y0 > by {
			best, by = i, y0
		}
	}
	return g.Path[best : best+1]
}

// TestBarredL asks that ł is the l of the monospace with its bar: the same
// head serif and the same foot, and that the l of ŀ keeps the head serif
// of l and ends its foot where the dot begins.
func TestBarredL(t *testing.T) {
	l, ls, ld := letterGet(t, "l"), letterGet(t, "lslash"), letterGet(t, "ldot")
	p := l.Params
	for _, y := range []float64{5, p.Ascender - p.HeadSerifDrop - 5} {
		a, b := crossings(l.Path, y), crossings(ls.Path, y)
		if !slices.Equal(a, b) {
			t.Errorf("at the height %.0f the l has the ink %v and ł %v", y, a, b)
		}
	}
	stem := crossings(l.Path, p.XHeight/2)
	head := crossings(l.Path, p.Ascender-p.HeadSerifDrop-5)
	dstem := crossings(ld.Path, p.XHeight/2)
	dhead := crossings(ld.Path, p.Ascender-p.HeadSerifDrop-5)
	if a, b := stem[0]-head[0], dstem[0]-dhead[0]; math.Abs(a-b) > 1 {
		t.Errorf("the head serif of l reaches %.0f left of the stem and that of ŀ %.0f", a, b)
	}
	dot := topContour(ld)
	dx0, _, _, _ := dot.BBox()
	foot := crossings(ld.Path[:1], 5)
	if end := foot[len(foot)-1]; end > dx0+1 {
		t.Errorf("the foot of ŀ ends at %.0f, beyond the dot at %.0f", end, dx0)
	}
}

// TestInnerSerifs asks that the inner head serifs of x and y leave at least
// InnerGap between their tips.
func TestInnerSerifs(t *testing.T) {
	for _, name := range []string{"v", "x", "y"} {
		g := letterGet(t, name)
		p := g.Params
		xs := crossings(g.Path, p.XHeight-p.SerifThick/2)
		if len(xs) != 4 {
			t.Fatalf("%s: %d crossings below the x-height, want 4", name, len(xs))
		}
		if gap := xs[2] - xs[1]; gap < InnerGap {
			t.Errorf("%s: the inner head serifs are %.0f apart, want at least %.0f", name, gap, InnerGap)
		}
	}
}

// InnerGap is the least white between the inner head serifs of v, x and y.
const InnerGap = 55.0

// TestMarkHeights asks that the comma above of ģ is at most a tenth taller
// than the acute of á, that the commas above and below are as wide as a dot
// of the dieresis (they are not thin), that no composed letter rises above
// the line, and that the comma below reaches no deeper than j.
func TestMarkHeights(t *testing.T) {
	gs := trial(t)
	_, ay0, _, ay1 := topContour(letterGet(t, "aacute")).BBox()
	cx0, cy0, cx1, cy1 := topContour(letterGet(t, "gcommaaccent")).BBox()
	if cy1-cy0 > 1.1*(ay1-ay0) {
		t.Errorf("the comma of ģ is %.0f tall, the acute of á %.0f", cy1-cy0, ay1-ay0)
	}
	dx0, _, dx1, _ := topContour(letterGet(t, "adieresis")).BBox()
	dot := dx1 - dx0
	if w := cx1 - cx0; w < 0.95*dot {
		t.Errorf("the comma of ģ is %.0f wide, a dot of the dieresis %.0f", w, dot)
	}
	k := letterGet(t, "kcommaaccent")
	low := k.Path[:1]
	for i := range k.Path {
		if _, _, _, y1 := (outline.Path{k.Path[i]}).BBox(); y1 < 0 {
			low = k.Path[i : i+1]
		}
	}
	if x0, _, x1, _ := low.BBox(); x1-x0 < 0.95*dot {
		t.Errorf("the comma of ķ is %.0f wide, a dot of the dieresis %.0f", x1-x0, dot)
	}
	_, jy0, _, _ := letterGet(t, "j").Path.BBox()
	lineTop := newBoxGeom(Params(Default()), Default()).nhi
	for _, g := range gs {
		c, ok := composed()[g.Name]
		if !ok || len(g.Path) == 0 {
			continue
		}
		_, y0, _, y1 := g.Path.BBox()
		if y1 > lineTop {
			t.Errorf("%s reaches %.0f, above the line at %.0f", g.Name, y1, lineTop)
		}
		if strings.Contains(c.Mark, "comma") && y0 < jy0 {
			t.Errorf("%s reaches %.0f, below the j at %.0f", g.Name, y0, jy0)
		}
	}
}

// TestApostropheGap asks that the apostrophe of ď, ľ and ť keeps ApoGap
// from the stem, and the letter the side spaces of the cell.
func TestApostropheGap(t *testing.T) {
	r := Default()
	for _, name := range []string{"dcaron", "lcaron", "tcaron"} {
		g := letterGet(t, name)
		mark := topContour(g)
		var base outline.Path
		for _, c := range g.Path {
			if c.Start != mark[0].Start {
				base = append(base, c)
			}
		}
		_, y0, _, y1 := mark.BBox()
		gap := math.Inf(1)
		for y := y0 + 1; y < y1; y++ {
			m, b := crossings(mark, y), crossings(base, y)
			if len(m) == 0 || len(b) == 0 {
				continue
			}
			gap = math.Min(gap, m[0]-b[len(b)-1])
		}
		if gap < ApoGap-1 {
			t.Errorf("%s: the apostrophe is %.0f from the stem, want %.0f", name, gap, ApoGap)
		}
		if x0, _, x1, _ := g.Path.BBox(); x0 < r.MinSide || r.Advance-x1 < r.MinSide {
			t.Errorf("%s: the ink runs from %.0f to %.0f in the cell", name, x0, x1)
		}
	}
}

// TestCapitalStrokes asks that the tail of Q is as heavy as the thin
// strokes of the capitals where it leaves the bowl, and that the bar of G
// is as thick as the bars of E, F and H.
func TestCapitalStrokes(t *testing.T) {
	q := letterGet(t, "Q")
	c := q.Params.Caps
	// Below the baseline the tail runs steeply: its width across is
	// about its thickness.
	_, qy0, _, _ := q.Path.BBox()
	xs := crossings(q.Path, qy0/3)
	if len(xs) != 2 || xs[1]-xs[0] < c.RoundThin {
		t.Errorf("Q: the tail is %v wide at the height %.0f, want at least %.0f", xs, qy0/3, c.RoundThin)
	}

	g := letterGet(t, "G")
	h := letterGet(t, "H")
	_, _, gx1, _ := g.Path.BBox()
	gs := g.Params.Caps.CGSJQ
	// The bar is the serif of the short stem into the counter.
	x := gx1 - gs.GSerifRight - g.Params.Caps.Stem - gs.GSerifLeft*0.3
	ys := g.Path.CrossingsY(x)
	slices.Sort(ys)
	bar := 0.0
	for i := 0; i+1 < len(ys); i += 2 {
		if ys[i] < gs.GStemTop && ys[i+1] >= gs.GStemTop-1 {
			bar = ys[i+1] - ys[i]
		}
	}
	hx0, _, hx1, _ := h.Path.BBox()
	hs := h.Path.CrossingsY((hx0 + hx1) / 2)
	slices.Sort(hs)
	if len(hs) != 2 || math.Abs(bar-(hs[1]-hs[0])) > 1 {
		t.Errorf("the bar of G is %.0f thick, that of H %v", bar, hs)
	}
}

// TestDotSizes asks that the dot above is the dot of i and that the dots of
// the dieresis have the share of the dot of i which they have in the
// regular.
func TestDotSizes(t *testing.T) {
	dot := func(name string) float64 {
		x0, _, x1, _ := topContour(letterGet(t, name)).BBox()
		return x1 - x0
	}
	i := dot("i")
	for _, name := range []string{"cdotaccent", "edotaccent", "zdotaccent", "Idotaccent"} {
		if d := dot(name); math.Abs(d-i) > 1 {
			t.Errorf("%s: the dot is %.0f across, the dot of i %.0f", name, d, i)
		}
	}
	want := design.Regular().Acc.DotScale
	if d := dot("adieresis"); math.Abs(d/i-want) > 0.02 {
		t.Errorf("the dots of ä are %.0f across, %.2f of the dot of i, want %.2f", d, d/i, want)
	}
}

// TestEngBall checks that Ŋ passes its checks in both weights and that the
// ball of its hook, which stands under the foot of the left stem, stays
// EngWhite below the baseline.
func TestEngBall(t *testing.T) {
	reg, bold := both(t)
	for what, gs := range map[string]map[string]Glyph{"regular": reg, "bold": bold} {
		g := gs["Eng"]
		if g.Err != nil || len(g.Path) == 0 {
			t.Errorf("%s: Ŋ: %v", what, g.Err)
			continue
		}
		top := engTop(g.Path)
		if top > -EngWhite+1 {
			t.Errorf("%s: the ball of the hook of Ŋ reaches %.0f, want at most %d", what, top, -EngWhite)
		}
	}
}
