// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"
	"testing"

	"seehuhn.de/go/bedern/internal/stroke"
)

// TestVarkappaForm checks the form of ϰ: its diagonal is the heaviest of
// its strokes; the arm turns one way all along, from its curl to its end in
// the foot; the white between the arm and the diagonal closes below 0.45 of
// the x-height; and the outer edge of the arm, from the foot up to the top
// of the curl, has no corner of more than mergeTurn degrees, the turn on
// the rounded outline where it runs out of the edge of the diagonal.
func TestVarkappaForm(t *testing.T) {
	const mergeTurn = 3.5
	p := Default()
	strokes := kappaVarC(newGreekFrame(p))
	if len(strokes) != 3 {
		t.Fatalf("ϰ has %d strokes, want the diagonal, the arm and the leg", len(strokes))
	}
	diag, arm := strokes[0].Nodes, strokes[1].Nodes
	w := math.Min(diag[0].W, diag[len(diag)-1].W)
	for _, s := range strokes[1:] {
		for _, nd := range s.Nodes {
			if nd.W >= w {
				t.Errorf("a node of ϰ at %.0f,%.0f is %.0f thick, the diagonal %.0f", nd.P.X, nd.P.Y, nd.W, w)
			}
		}
	}
	stem := 0.0 // the height of the longest straight stretch of the arm at the slant
	for i := 1; i < len(arm); i++ {
		a, b := arm[i-1], arm[i]
		if b.Dir > a.Dir+1e-9 {
			t.Errorf("the arm of ϰ turns left between %.0f,%.0f and %.0f,%.0f (directions %.1f, %.1f): it should turn one way only",
				a.P.X, a.P.Y, b.P.X, b.P.Y, a.Dir, b.Dir)
		}
		chord := math.Atan2(a.P.Y-b.P.Y, a.P.X-b.P.X) * 180 / math.Pi
		if math.Abs(a.Dir+90) < 3 && math.Abs(b.Dir+90) < 3 && math.Abs(chord-90) < 3 {
			stem = math.Max(stem, a.P.Y-b.P.Y)
		}
	}
	if stem < p.XHeight/5 {
		t.Errorf("the arm of ϰ runs straight at the slant over a height of %.0f, want at least %.0f", stem, p.XHeight/5)
	}

	g, err := Build(p, "kappaVar")
	if err != nil {
		t.Fatal(err)
	}
	// the top of the curl, in the upright description of the glyph
	top := arm[0].P
	for _, nd := range arm {
		if nd.P.Y > top.Y {
			top = nd.P
		}
	}
	// armX returns the x of the centre line of the arm at the height y below
	// the top of the curl, in the upright description, from its nodes.
	armX := func(y float64) float64 {
		for i := len(arm) - 1; i > 0; i-- {
			a, b := arm[i].P, arm[i-1].P
			if a.Y <= y && y <= b.Y {
				return a.X + (b.X-a.X)*(y-a.Y)/(b.Y-a.Y)
			}
		}
		return math.Inf(-1)
	}
	dx := g.Strokes[1].Nodes[len(arm)-1].P
	shift := p.unshear(pt(dx.X, dx.Y)).X - arm[len(arm)-1].P.X
	dir := func(a, b Point) float64 { return math.Atan2(b.Y-a.Y, b.X-a.X) * 180 / math.Pi }
	closeY := math.Inf(1)
	for _, c := range g.Path {
		n := len(c.Segs)
		for i, sg := range c.Segs {
			p0 := c.Start
			if i > 0 {
				p0 = c.Segs[i-1].P3
			}
			nx := c.Segs[(i+1)%n]
			in := p0
			if sg.IsCurve {
				in = sg.P2
			}
			out := nx.P3
			if nx.IsCurve {
				out = nx.P1
			}
			turn := math.Remainder(dir(sg.P3, out)-dir(in, sg.P3), 360)
			q := p.unshear(sg.P3)
			q.X -= shift
			switch {
			case math.Abs(turn) > 120 && math.Abs(turn) < 170 && q.Y > 0 && q.X < armX(q.Y)+100 && q.Y < closeY:
				closeY = q.Y
			case math.Abs(turn) > mergeTurn && q.Y > 2 && q.Y < top.Y && q.X < armX(q.Y) && q.X > armX(q.Y)-60:
				t.Errorf("the outer edge of the arm of ϰ turns by %.1f degrees at %.0f,%.0f", turn, sg.P3.X, sg.P3.Y)
			}
		}
	}
	if closeY > 0.40*p.XHeight {
		t.Errorf("the white between the arm and the diagonal of ϰ closes at %.0f, want below %.0f", closeY, 0.40*p.XHeight)
	}
}

// TestVarkappaRobust asks ϰ for a clean build, no warning and no finding
// beyond the intended ones, when the place of the crossing of the arm and the
// diagonal (footRun), the weight of the arm at its end, the height of its end
// cut, the foot of the diagonal or the radius of the curl changes by one
// unit.  It belongs to the full tier.
func TestVarkappaRobust(t *testing.T) {
	if testing.Short() {
		t.Skip("the variations of the proportions belong to the full tier")
	}
	p := Default()
	for _, field := range []string{"footRun", "armFootW", "footY", "foot", "curlR"} {
		for _, d := range []float64{-1, 1} {
			v := varkappaShape
			*map[string]*float64{"footRun": &v.footRun, "armFootW": &v.armFootW, "footY": &v.footY, "foot": &v.foot, "curlR": &v.curlR}[field] += d
			l := greekC(func(f greekFrame) []stroke.Stroke { return kappaVarWith(f, v) }, "round", v.right)(p)
			g, err := buildLetter(p, "kappaVar", 'ϰ', l)
			if err != nil {
				t.Errorf("%s%+v: %v", field, d, err)
				continue
			}
			for _, w := range g.Warnings {
				t.Errorf("%s%+v: %s", field, d, w)
			}
			for _, f := range g.Findings {
				t.Errorf("%s%+v: %s at %.0f,%.0f: %s", field, d, f.Kind, f.X, f.Y, f.Detail)
			}
		}
	}
}
