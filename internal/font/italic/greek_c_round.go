// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import (
	"math"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/stroke"
)

func init() {
	arm := "the left arm of ω, υ, ψ and φ turns from the entry into the bowl: the sense of its turn changes once"
	intendedFindings["omega"] = []intended{
		{Kind: fair.Inflection, X: 92, Y: 265, Dir: -111, Reason: arm},
		{Kind: fair.Inflection, X: 163, Y: 244, Dir: 70, Reason: arm},
	}
	intendedFindings["upsilon"] = []intended{
		{Kind: fair.Inflection, X: 92, Y: 265, Dir: -111, Reason: arm},
		{Kind: fair.Inflection, X: 161, Y: 239, Dir: 70, Reason: arm},
	}
	intendedFindings["psi"] = []intended{
		{Kind: fair.Inflection, X: 91, Y: 267, Dir: -111, Reason: arm},
		{Kind: fair.Inflection, X: 162, Y: 245, Dir: 69, Reason: arm},
	}
	intendedFindings["kappaVar"] = []intended{
		{Kind: fair.Wiggle, X: 249, Y: 366, Dir: -96, Reason: "the entry of ϰ is that of η and turns into the stem as there"},
		{Kind: fair.Jump, X: 552, Y: 453, Dir: -135, Reason: "the diagonal of ϰ ends round: its edge runs straight into the half circle"},
	}
	intendedFindings["phiLoop"] = []intended{
		{Kind: fair.Inflection, X: 87, Y: 278, Dir: -116, Reason: arm},
		{Kind: fair.Inflection, X: 154, Y: 255, Dir: 64, Reason: arm},
	}
}

// The Greek letters ω, ϖ, υ, φ, ψ, σ and ϰ, drawn as α and η are (greekC):
// the centre lines of the upright Greek lowercase, narrowed, sheared and
// stroked with the pen of the italic.  υ, φ, ψ and ω begin their left arm
// with the entry of η.

// roundC holds the proportions of ω, ϖ, υ, φ, ψ, σ and ϰ, in the upright
// Greek frame (before the narrowing), those of σ and ϰ, which are drawn on
// ο and k, in the upright description of the italic: lengths in units,
// directions in degrees.
var roundC = struct {
	OmegaA        float64 // the half-width of the left half-bowl of ω, less half the thickness of a side
	OmegaB        float64 // its half-height
	OmegaRA       float64 // the half width of the right half-bowl, less half the thickness of a side
	OmegaMid      float64 // the middle of ω, where the half-bowls meet, right of the centre line of the left side, less the thickness of a side
	OmegaArmIn    float64 // the left arm, where the entry joins it, right of the left side of the bowl, in the italic
	OmegaEnd      float64 // the end of the right arm left of the centre line of the right side
	OmegaEndDir   float64 // its direction
	OmegaEndW     float64 // its thickness, in thins
	OmegaEndUp    float64 // the rise of its centre over half its thickness below the x-height
	OmegaLoopX    float64 // the crossing of the loop right of the middle
	OmegaLoopY    float64 // its height
	OmegaLoop     float64 // the length of the loop from the crossing to the turn
	OmegaEye      float64 // the eye of the loop between the strands at the turn
	OmegaLoopW    float64 // the distance of the strands of the loop at the turn, less the eye
	OmegaRiseW    float64 // the thickness of the rising strand of the loop, in thins
	OmegaTurnW    float64 // of the turn
	OmegaFallW    float64 // of the falling strand
	OmegaCross    float64 // the angle of the strands to the vertical at the crossing
	OmegaLoopIn   float64 // the nodes of the strands along them from the crossing
	OmegaFillFrom float64 // the start of the stroke which fills the eye of the loop, as a share of the strands from the crossing
	UpsilonA      float64 // the half-width of the left half of the bowl of υ, in the Greek frame
	UpsilonB      float64 // its half-height
	UpsilonRA     float64 // the half-width of the right half of the bowl
	UpsilonRB     float64 // its half-height
	UpsilonArmIn  float64 // the left arm, where the entry joins it, right of the left side of the bowl, in the italic
	UpsilonEnd    float64 // the end of the right arm left of the right side of the bowl
	UpsilonEndDir float64 // the direction of the right arm there
	UpsilonEndW   float64 // the thickness of the right arm there, in thins
	UpsilonEndUp  float64 // how far its top rises above the top
	PsiA          float64 // the half-width of the left half of the bowl of ψ, in the Greek frame
	PsiRA         float64 // that of its right half
	PsiStem       float64 // the centre line of its stem right of the bottom of the bowl, in the Greek frame
	PhiA          float64 // the half-width of the bowl of φ, in the Greek frame
	PhiStem       float64 // the centre line of its stem right of the centre of the bowl, in the Greek frame
	PhiArmIn      float64 // the left arm, where the entry joins it, right of the left side of the bowl, in the italic
	PhiArmReach   float64 // the most of PhiArmIn which a heavier pen allows, over the height of the arm from the join to the side: the S of the arm turns no tighter than the pen is thick
	PhiTop        float64 // the top of the bowl, where it runs level, right of the stem, in the Greek frame
	PhiJoin       float64 // the height where the stroke from the top joins the stem
	Depth         float64 // the depth of the stems of φ and ψ, that of the descender of η
	SigmaOut      float64 // the end of the bar of σ right of the right of its bowl
	SigmaBar      float64 // the left end of the straight bar right of the middle of the bowl
	SigmaClose    float64 // the end of the stroke of the bowl, inside the bar, right of the middle
	SigmaDip      float64 // and below the centre line of the bar
	SigmaCloseDir float64 // its direction there
	SigmaCloseW   float64 // its thickness there, in thins
	KappaLow      float64 // the start of the diagonal of ϰ on the centre line of its left stroke
	KappaCounter  float64 // the white between the left stroke of ϰ and the stem of its right stroke
	KappaEndX     float64 // the round end of the diagonal right of the centre line of that stem
	KappaEndW     float64 // its thickness, in thins
	KappaBow      float64 // how far the ends of the diagonal turn from its chord, bowing down and to the right
	KappaLegDir   float64 // the direction, in the italic, in which the right stroke leaves the round end
	KappaLegW     float64 // its thickness there, as a share of the round end
	VarpiOver     float64 // how far the bar of ϖ reaches beyond the sides of its ω
	VarpiArmIn    float64 // the left arm of ϖ, in the bar, right of the left side of its half-bowl, in the italic
	VarpiArmLean  float64 // its direction there, to the left of the vertical of the italic
	VarpiDrop     float64 // how far below the bar its start lies
	VarpiRise     float64 // how far right of its start the bar runs level
	VarpiStartDir float64 // the direction of the start of the bar
	VarpiStartW   float64 // the thickness of the start of the bar, in thins
}{
	OmegaA:        110,
	OmegaB:        192,
	OmegaRA:       91,
	OmegaMid:      172.5,
	OmegaArmIn:    60,
	OmegaEnd:      78,
	OmegaEndDir:   135,
	OmegaEndW:     1.8,
	OmegaEndUp:    23,
	OmegaLoopX:    10,
	OmegaLoopY:    100,
	OmegaLoop:     190,
	OmegaEye:      6,
	OmegaLoopW:    44,
	OmegaRiseW:    1.2,
	OmegaTurnW:    1.0,
	OmegaFallW:    1.5,
	OmegaCross:    22,
	OmegaLoopIn:   30,
	OmegaFillFrom: 0.15,
	UpsilonA:      155,
	UpsilonB:      192,
	UpsilonRA:     175,
	UpsilonRB:     230,
	UpsilonArmIn:  60,
	UpsilonEnd:    70,
	UpsilonEndDir: 130,
	UpsilonEndW:   1.8,
	UpsilonEndUp:  26,
	PsiA:          180,
	PsiRA:         190,
	PsiStem:       10,
	PhiA:          215,
	PhiStem:       -10,
	PhiArmIn:      70,
	PhiArmReach:   0.47,
	PhiTop:        100,
	PhiJoin:       310,
	Depth:         228,
	SigmaOut:      90,
	SigmaBar:      20,
	SigmaClose:    95,
	SigmaDip:      4,
	SigmaCloseDir: 145,
	SigmaCloseW:   1.4,
	KappaLow:      130,
	KappaCounter:  150,
	KappaEndX:     30,
	KappaEndW:     1.65,
	KappaBow:      -6,
	KappaLegDir:   -108,
	KappaLegW:     0.85,
	VarpiOver:     40,
	VarpiArmIn:    100,
	VarpiArmLean:  32,
	VarpiDrop:     40,
	VarpiRise:     70,
	VarpiStartDir: 50,
	VarpiStartW:   0.63,
}

// entry returns the entry of η, υ, φ, ψ and ω, in the upright description
// of the italic: the entry of the italic n into a stem at the x-height
// whose left edge stands at edge, from its start, which rises to the right,
// over the round top to the node EntryVert below the top, where the stroke
// has the weight of the stem and runs in the direction dir (that of the
// stem of η is p.vertical()).
func (f greekFrame) entry(edge, dir float64) []stroke.Node {
	nodes := f.p.entry(edge, f.p.XHeight)[:3]
	nodes[2].Dir = dir
	return nodes
}

// entryInto returns the entry (entry) into an arm which passes, EntryVert
// below the top, through the node m of the upright description of the
// italic.
func (f greekFrame) entryInto(m stroke.Node) []stroke.Node {
	p := f.p
	top := p.XHeight + p.TopLift
	// the third node of the entry lies (y-ys)/12 left of the centre line of
	// the stem, EntryJoin below the top
	y := top - p.EntryVert
	edge := m.P.X + (y-(top-p.EntryJoin))/12 - p.Stem/2
	return f.entry(edge, m.Dir)
}

// omegaC draws ω: one stroke from the entry at the top left down the left
// arm, round the left half-bowl, up into the narrow loop in the middle,
// whose eye is filled, across itself, round the right half-bowl and up the
// right arm to a cut at the top.
func omegaC(f greekFrame) []stroke.Stroke {
	left, right, fill := omegaBody(f)
	nodes := append(f.entryInto(left[0]), left[1:]...)
	nodes = append(nodes, right...)
	return []stroke.Stroke{
		{Nib: f.p.nib(), Nodes: nodes, Start: round, End: f.end(gcut)},
		fill,
	}
}

// varpiC draws ϖ: the ω under a flat bar, whose top stands on the x-height
// and which reaches beyond it on both sides and curls down at its left
// end; the left arm of the ω starts inside the bar, and the right arm ends
// there.
func varpiC(f greekFrame) []stroke.Stroke {
	p, g := f.p, roundC
	left, right, fill := omegaBody(f)
	w := p.ZBarW * p.Hair
	yc := p.XHeight + p.Overshoot - w/2
	// The left arm starts inside the bar, VarpiArmIn right of the left side
	// of the half-bowl (left[2]) in the italic, leaning VarpiArmLean, and
	// runs round the half-bowl.
	side := left[2]
	sx := side.P.X + f.k*side.P.Y
	start := gs(sx+g.VarpiArmIn-f.k*yc, yc, f.upDir(-90-g.VarpiArmLean), auto)
	start.W, start.DW = f.p.nibWidth(start.Dir), 0
	end := &right[len(right)-1]
	end.P.Y = yc
	nodes := append([]stroke.Node{start}, left[2:]...)
	nodes = append(nodes, right...)
	// The bar runs from left of the left side of the ω (left[2], where it
	// is vertical in the italic) to right of its right side.
	rs := right[1]
	x0 := side.P.X - p.nibWidth(side.Dir)/2 - g.VarpiOver
	x1 := rs.P.X + p.nibWidth(rs.Dir)/2 + g.VarpiOver
	bar := []stroke.Node{
		{P: pt(x0, yc-g.VarpiDrop), Dir: g.VarpiStartDir, K: auto, W: f.thin(g.VarpiStartW), DW: auto},
		{P: pt(x0+g.VarpiRise, yc), Dir: 0, K: 0, W: w, DW: 0},
		{P: pt(x1, yc), Dir: 0, K: 0, W: w, DW: 0},
	}
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: nodes, Start: ghidden, End: ghidden},
		fill,
		{Nodes: bar, Start: gcut, End: gcut},
	}
}

// upsilonC draws υ: one stroke from the entry at the top left down the
// left arm, round the bowl and up its right side to a cut at the top.
func upsilonC(f greekFrame) []stroke.Stroke {
	g := roundC
	nodes, _ := cupNodes(f, g.UpsilonA, g.UpsilonRA)
	return []stroke.Stroke{{Nib: f.p.nib(), Nodes: nodes, Start: round, End: f.end(gcut)}}
}

// psiC draws ψ: the cup of υ, wider, and a straight stem through its
// bottom from the height of the ascenders to the depth of the descenders,
// cut square at both ends.
func psiC(f greekFrame) []stroke.Stroke {
	p, g := f.p, roundC
	nodes, cx := cupNodes(f, g.PsiA, g.PsiRA)
	c := (cx + g.PsiStem) * f.sx
	stem := []stroke.Node{p.stemNode(c, p.Ascender+p.Overshoot), p.stemNode(c, -g.Depth)}
	return []stroke.Stroke{
		{Nib: p.nib(), Nodes: nodes, Start: round, End: f.end(gcut)},
		{Nodes: stem, Start: foot, End: foot},
	}
}

// cupNodes returns the nodes, of the upright description of the italic, of
// the cup of υ and ψ, whose bowl is a quarter of an ellipse of half-width a
// left of its bottom and one of half-width ra right of it, and the bottom
// in the Greek frame: from the entry down the left arm, as that of ω,
// round the bowl and up its right side to the end at the top.
func cupNodes(f greekFrame, a, ra float64) ([]stroke.Node, float64) {
	p, g := f.p, roundC
	top := f.x + p.TopLift
	yb := -f.o + f.wh/2
	b, rb := g.UpsilonB, g.UpsilonRB
	cx := f.wv/2 + a
	side := f.node(autoK(flatW(stroke.EllipseNode(cx, yb+b, a, b, f.greekDir(p.vertical()), true))))
	arm := f.sArm(side, g.UpsilonArmIn)
	w := f.thin(g.UpsilonEndW)
	end := gn(cx+ra-g.UpsilonEnd, top+g.UpsilonEndUp-w/2, g.UpsilonEndDir, w)
	end.DW = 0
	bottom := f.node(autoK(flatW(stroke.EllipseNode(cx, yb+b, a, b, 0, true))))
	rs := f.node(stroke.EllipseNode(cx, yb+rb, ra, rb, 90, true))
	rs.DW = 0
	nodes := append(f.entryInto(arm[0]), arm[1:]...)
	return append(nodes, side, bottom, rs, f.node(end)), cx
}

// phiC draws φ: one stroke from the entry at the top left down the left
// arm, as that of ω, round the bowl, up its right side and over its top to
// the left, and down a straight stem through the bowl to the depth of the
// descenders, where it is cut square.
func phiC(f greekFrame) []stroke.Stroke {
	p, g := f.p, roundC
	yb := -f.o + f.wh/2
	yt := f.x + f.o - f.wh/2
	a, b := g.PhiA, (yt-yb)/2
	cx, cy := f.wv/2+a, yb+b
	c := cx + g.PhiStem
	side := f.node(autoK(flatW(stroke.EllipseNode(cx, cy, a, b, f.greekDir(p.vertical()), true))))
	armIn := math.Min(g.PhiArmIn, g.PhiArmReach*(p.XHeight+p.TopLift-p.EntryVert-cy))
	arm := f.sArm(side, armIn)
	nodes := append(f.entryInto(arm[0]), arm[1:]...)
	nodes = append(nodes, side,
		f.node(flatW(stroke.EllipseNode(cx, cy, a, b, 0, true))),
		f.node(flatW(stroke.EllipseNode(cx, cy, a, b, 90, true))),
		f.node(gne(c+g.PhiTop, yt, 180, auto)),
		p.stemNode(c*f.sx, g.PhiJoin),
		p.stemNode(c*f.sx, -g.Depth),
	)
	return []stroke.Stroke{{Nib: p.nib(), Nodes: nodes, Start: round, End: foot}}
}

// sigmaC draws σ: one stroke from the square end of a flat bar at the top
// right, whose top stands on the x-height and which has the weight of the
// bars of z, left along the top of the bowl of ο, down its left side,
// round the bottom and up the right side into the bar, inside which it
// ends.
func sigmaC(f greekFrame) []stroke.Stroke {
	p, g := f.p, roundC
	l, r := 0.0, p.OBowlWidth
	bowl := p.roundNodes(l, r, -p.Overshoot, p.XHeight+p.Overshoot, 0, oTurn)
	w := p.ZBarW * p.Hair
	yc := p.XHeight + p.Overshoot - w/2
	cx := (l + r) / 2
	end := gn(cx+g.SigmaClose, yc-g.SigmaDip, g.SigmaCloseDir, f.thin(g.SigmaCloseW))
	// The bowl below the bar is that of ο, an ellipse between the centre
	// lines of its sides.
	ex, ea := (bowl[0].P.X+bowl[2].P.X)/2, (bowl[0].P.X-bowl[2].P.X)/2
	eb := bowl[2].P.Y - bowl[3].P.Y
	nodes := []stroke.Node{
		ge(r+g.SigmaOut, yc, 180, w),
		ge(cx+g.SigmaBar, yc, 180, w),
		flatW(stroke.EllipseNode(ex, bowl[2].P.Y, ea, eb, -90, true)),
		flatW(stroke.EllipseNode(ex, bowl[2].P.Y, ea, eb, 0, true)),
		flatW(stroke.EllipseNode(ex, bowl[2].P.Y, ea, eb, 90, true)),
		end,
	}
	return []stroke.Stroke{{Nib: p.nib(), Nodes: nodes, Start: gcut, End: ghidden}}
}

// kappaVarC draws ϰ in three strokes: the left stroke, which begins with
// the entry at the x-height and runs down along the slant into the tail of
// j, raised so that it stands on the baseline, a curl of the foot to the
// left which ends in a ball; the diagonal from inside the left stroke,
// KappaLow above the baseline, up to a round end at the upper right,
// KappaEndX right of the centre line of the right stroke and touching the
// x-height, which bows by KappaBow and thickens to KappaEndW thins; and the
// right stroke, which leaves the round end down and to the left, in the
// direction KappaLegDir and KappaLegW of its thickness, and runs into the
// stem of an exit KappaCounter right of the left stroke.
func kappaVarC(f greekFrame) []stroke.Stroke {
	p, g := f.p, roundC
	e := p.SideStemLeft - p.HLeftLess
	c := e + p.Stem/2
	tail, end := p.tail(e)
	lift := p.TailDepth - p.Overshoot
	for i := range tail {
		tail[i].P.Y += lift
	}
	left := append(f.entry(e, p.vertical()), p.stemNode(c, p.XHeight+p.TopLift-p.EntryJoin))
	left = append(left, tail...)
	e2 := e + p.Stem + g.KappaCounter
	w := f.thin(g.KappaEndW)
	top := pt(e2+p.Stem/2+g.KappaEndX, p.XHeight+p.Overshoot-w/2)
	s := pt(c, g.KappaLow)
	ch := degrees(math.Atan2(top.Y-s.Y, top.X-s.X))
	diag := []stroke.Node{
		{P: s, Dir: ch - g.KappaBow, K: auto, W: p.nibWidth(ch - g.KappaBow), DW: auto},
		{P: top, Dir: ch + g.KappaBow, K: auto, W: w, DW: 0},
	}
	leg := append([]stroke.Node{{P: top, Dir: f.upDir(g.KappaLegDir), K: auto, W: g.KappaLegW * w, DW: auto}}, p.exit(e2)...)
	return []stroke.Stroke{
		{Nodes: left, Start: round, End: end},
		{Nodes: diag, Start: ghidden, End: stroke.End{Kind: stroke.Round}},
		{Nib: p.nib(), Nodes: leg, Start: ghidden, End: round},
	}
}

// omegaBody returns the nodes of ω in the upright description of the
// italic: the left arm from the node where the entry joins it round the
// left half-bowl and through the loop, the right half-bowl and arm, and the
// stroke which fills the eye of the loop.  The half-bowls are drawn in the
// upright Greek frame; the loop, which points up the slant, is drawn in the
// italic, so that its turn is round after the shear.
func omegaBody(f greekFrame) (left, right []stroke.Node, fill stroke.Stroke) {
	p, g := f.p, roundC
	top := f.x + p.TopLift
	yb := -f.o + f.wh/2
	lx := f.wv / 2
	// The bowls widen with the pen, so that their counters keep their
	// width: half the thickness of a side, in the Greek frame.
	h := p.nibWidth(p.vertical()) / 2 / f.sx
	a, b := g.OmegaA+h, g.OmegaB
	by := yb + b
	cx := lx + g.OmegaMid + 2*h
	lbx := lx + a
	ra := g.OmegaRA + h
	rbx := cx - 8 + ra
	// The left arm runs from the join of the entry, EntryVert below the top,
	// where it is vertical in the italic, in an S to the left side of the
	// half-bowl, where it is vertical again, OmegaArmIn further left.
	side := f.node(autoK(flatW(stroke.EllipseNode(lbx, by, a, b, f.greekDir(p.vertical()), true))))
	left = append(f.sArm(side, g.OmegaArmIn), side,
		f.node(flatW(stroke.EllipseNode(lbx, by, a, b, 0, true))))
	ly := g.OmegaLoopY
	cross := pt((cx+g.OmegaLoopX)*f.sx+f.k*ly, ly)
	axis := 90 - degrees(math.Atan(f.k))
	lp := p.loopNodes(cross, axis, g.OmegaLoop, g.OmegaEye, 0, g.OmegaLoopW, 1, 0, 0,
		g.OmegaCross, g.OmegaCross, g.OmegaLoopIn, g.OmegaLoopIn)
	for i, w := range []float64{g.OmegaRiseW, g.OmegaTurnW, g.OmegaTurnW, g.OmegaTurnW, g.OmegaFallW} {
		lp[i].W, lp[i].DW = f.thin(w), auto
	}
	left = append(left, lp...)
	end := gn(rbx+ra-g.OmegaEnd, top+g.OmegaEndUp-f.thin(g.OmegaEndW)/2, g.OmegaEndDir, f.thin(g.OmegaEndW))
	end.DW = 0
	right = []stroke.Node{
		f.node(flatW(stroke.EllipseNode(rbx, by, ra, b, 0, true))),
		f.node(stroke.EllipseNode(rbx, by, ra, b, 90, true)),
		f.node(end),
	}
	right[1].DW = 0
	return left, right, loopFill(p, lp, g.OmegaFillFrom)
}

// loopFill returns the stroke which fills the eye of the loop of the nodes
// lp (loopNodes): it runs midway between the centre lines of the strands
// and is as wide as they are apart, so that its edges lie inside the ink;
// it starts at the share from of the way from the crossing to the turn and
// ends round at the centre of the turn.
func loopFill(p Params, lp []stroke.Node, from float64) stroke.Stroke {
	lower := stroke.CentreLine(lp[0], lp[1])
	upper := stroke.CentreLine(lp[3], lp[4])
	mid := func(t float64) Point {
		a, b := lower.At(t), upper.At(1-t)
		return pt((a.X+b.X)/2, (a.Y+b.Y)/2)
	}
	var fill []stroke.Node
	for _, t := range []float64{from, 1} {
		a, b := lower.At(t), upper.At(1-t)
		q, r := mid(t-0.01), mid(min(t+0.01, 1))
		ux, uy := r.X-q.X, r.Y-q.Y
		l := math.Hypot(ux, uy)
		w := math.Abs((b.X-a.X)*uy-(b.Y-a.Y)*ux) / l
		fill = append(fill, stroke.Node{P: mid(t), Dir: math.Atan2(uy, ux) * 180 / math.Pi, K: auto, W: w, DW: auto})
	}
	return stroke.Stroke{Nodes: fill, Start: ghidden, End: stroke.End{Kind: stroke.Round}}
}

// upDir returns the direction in the upright description of the italic
// whose shear is the direction a of the italic.
func (f greekFrame) upDir(a float64) float64 {
	s, c := math.Sincos(a * math.Pi / 180)
	return degrees(math.Atan2(s, c-f.k*s))
}

// autoK returns the node with its curvature left to the rule.
func autoK(nd stroke.Node) stroke.Node { nd.K = auto; return nd }

// flatW returns the node with its thickness not changing.
func flatW(nd stroke.Node) stroke.Node { nd.DW = 0; return nd }

// greekDir returns the direction in the upright Greek frame which the
// narrowing turns into the direction d of the upright description.
func (f greekFrame) greekDir(d float64) float64 {
	s, c := math.Sincos(d * math.Pi / 180)
	return degrees(math.Atan2(s, c/f.sx))
}

// sArm returns the nodes of an arm, in the upright description of the
// italic, which runs from the node where the entry (entry) joins it,
// EntryVert below the top and vertical in the italic, in an S down to the
// node side, where it is vertical again, in further left: the join and the
// inflection, halfway between them in the italic, where the arm runs
// straight towards the side.
func (f greekFrame) sArm(side stroke.Node, in float64) []stroke.Node {
	p, k := f.p, f.k
	y := p.XHeight + p.TopLift - p.EntryVert
	sx := side.P.X + k*side.P.Y // the side in the italic
	jx := sx + in
	join := gn(jx-k*y, y, p.vertical(), auto)
	my := (y + side.P.Y) / 2
	lean := degrees(math.Atan(1.5 * in / (y - side.P.Y)))
	m := gs((jx+sx)/2-k*my, my, f.upDir(-90-lean), auto)
	return []stroke.Node{join, m}
}
