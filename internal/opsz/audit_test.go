// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// The audit looks for parts of a glyph whose length is a fixed number of
// units, so that they stay as long when the glyph widens at the master of 5
// pt, or as short when it narrows at the master of 17 pt.  A glyph of a
// master is compared with the glyph at 10 pt in three ways, and a part which
// does not follow is reported unless the glyph is exempt from that check
// with a reason (auditExempt).
//
//   - Edges: where the ink of a row of the glyph at 10 pt reaches the left
//     or the right edge of the ink, the ink of the master must still reach
//     it, up to auditEdge of the width of the ink, for at least auditRows
//     rows.  A bar which ends at the edge at 10 pt and falls short at 5 pt
//     is found here.
//   - Parts: the outer contours of a glyph of several contours have the
//     width which the glyph has gained or lost, up to auditPart of its width,
//     and their height changes by at most auditHigh units: a part which does
//     not grow with the glyph is found here.  Glyphs which do not have the
//     same contours at both masters are left out.
//   - Mass: the centre of the ink, as a share of the width of the ink, moves
//     by at most auditMass: a stem or a diagonal which keeps its place while
//     the ink widens is found here.
//
// The accents of a composed letter have the widths of the accents, and the
// base the rules of its own glyph, so composed letters are left out.
const (
	auditEdge = 0.08
	auditRows = 8
	auditPart = 0.10
	auditHigh = 40.0
	auditMass = 0.030
)

// auditExempt lists the glyphs which are exempt from a check, with the
// reason.  Its keys are the check and the glyph name, "edges:Lslash".
var auditExempt = map[string]string{
	"edges:uni20A6": "the bars end at the tips of the serifs of N, which are as long as the serifs of the letters (Jut); at 17 pt the thin tips leave the edge in the rows of their brackets",

	"mass:two":          "the strokes of the bowl gain less than the white inside it (Round 1.17 against RoundWidth 1.31), so that the ink moves to the left strokes, the diagonal and the ball",
	"mass:two.prop":     "see two",
	"mass:uni00B2":      "see two",
	"mass:bracketleft":  "the arms of the brackets reach as far as the serifs do (BracketReach follows Jut), so the stem keeps its place in the ink",
	"mass:bracketright": "see bracketleft",
	"mass:uni27E6":      "see bracketleft",
	"mass:uni27E7":      "see bracketleft",
	"mass:uni2045":      "see bracketleft",
	"mass:uni2046":      "see bracketleft",

	"mass:prescription": "the stroke across the leg ends a fixed 60 under the baseline and its thickness follows the thin strokes, while R widens at 5 pt; the centre of the ink moves by 0.031 of the width against the limit of 0.030",

	"parts:onequarter":      "the slash of a fraction has the height of the figures and a fixed lean, so its width is the same at every master while the figures beside it widen",
	"parts:threequarters":   "see onequarter",
	"parts:copyright":       "the ring is a symbol of one size at every master, and the letter inside follows the rules of the letters",
	"parts:uni2117":         "see copyright",
	"parts:u1F12F":          "see copyright",
	"parts:uni203D":         "the stem of the interrobang is as long as the space above the dot, which grows with the dot",
	"parts:uni2E18":         "see uni203D",
	"parts:uni26AD":         "the contour is the lens between the two rings, which follows the stroke of the rings",
	"parts:dollar.oldstyle": "the stub of the stroke of the dollar which stands out of the S is cut by the union at other places at the masters",
}

// auditFonts holds the families of the regular and the bold, built once for
// all tests.
var auditFonts = sync.OnceValue(func() map[string]*Family {
	m := map[string]*Family{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, f := range []struct {
		name  string
		base  design.Params
		rules Rules
	}{{"regular", design.Regular(), RegularRules()}, {"bold", design.Bold(), BoldRules()}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fam := NewFamily(f.base, f.rules)
			mu.Lock()
			m[f.name] = fam
			mu.Unlock()
		}()
	}
	wg.Wait()
	return m
})

// rowEnds returns the left and the right end of the ink at the height y.
func rowEnds(p outline.Path, y float64) (l, r float64, ok bool) {
	xs := p.CrossingsX(y)
	if len(xs) == 0 {
		return 0, 0, false
	}
	return xs[0], xs[len(xs)-1], true
}

// inkCentre returns where the middle of the ink lies in the width of the
// ink, from 0 to 1.
func inkCentre(p outline.Path) float64 {
	x0, y0, x1, y1 := p.BBox()
	sum, area := 0.0, 0.0
	for y := math.Ceil(y0) + 1; y < y1; y += 3 {
		xs := p.CrossingsX(y)
		for i := 0; i+1 < len(xs); i += 2 {
			w := xs[i+1] - xs[i]
			sum += w * (xs[i] + xs[i+1]) / 2
			area += w
		}
	}
	if area == 0 {
		return 0.5
	}
	return (sum/area - x0) / (x1 - x0)
}

// auditProblems returns the parts which do not follow the glyph from the
// master at 10 pt to the master k, each as "check:glyph: description".
func auditProblems(f *Family, k int) []string {
	var out []string
	for i, g10 := range f.Masters[1] {
		gm := f.Masters[k][i]
		if g10.Path == nil || gm.Path == nil || g10.Base != "" || g10.Marks != nil {
			continue
		}
		report := func(check, format string, args ...any) {
			if _, ok := auditExempt[check+":"+g10.Name]; !ok {
				out = append(out, fmt.Sprintf("%s:%s: %s", check, g10.Name, fmt.Sprintf(format, args...)))
			}
		}
		ax0, ay0, ax1, ay1 := g10.Path.BBox()
		bx0, _, bx1, _ := gm.Path.BBox()
		width := bx1 - bx0
		kw := width / (ax1 - ax0)

		// Edges.
		var left, right int
		for y := math.Ceil(ay0) + 1; y < ay1; y += 4 {
			l1, r1, ok1 := rowEnds(g10.Path, y)
			l2, r2, ok2 := rowEnds(gm.Path, y)
			if !ok1 || !ok2 {
				continue
			}
			if l1-ax0 < 4 && l2-bx0 > auditEdge*width {
				left++
			}
			if ax1-r1 < 4 && bx1-r2 > auditEdge*width {
				right++
			}
		}
		if left >= auditRows || right >= auditRows {
			report("edges", "%d rows leave the left edge and %d the right edge", left, right)
		}

		// Parts.
		if len(g10.Path) == len(gm.Path) && len(g10.Path) > 1 && f.Failed[k][g10.Name] == nil {
			for c := range g10.Path {
				if g10.Path[c].SignedArea()*g10.Path[0].SignedArea() < 0 {
					continue // a counter
				}
				a0, b0, a1, b1 := g10.Path[c : c+1].BBox()
				c0, d0, c1, d1 := gm.Path[c : c+1].BBox()
				dw := (c1 - c0) - kw*(a1-a0)
				dh := (d1 - d0) - (b1 - b0)
				if math.Abs(dw) > auditPart*width || math.Abs(dh) > auditHigh {
					report("parts", "contour %d is %.0f wide and %.0f high at 10 pt and %.0f and %.0f here, where the glyph is %.2f as wide",
						c, a1-a0, b1-b0, c1-c0, d1-d0, kw)
				}
			}
		}

		// Mass.
		if d := inkCentre(gm.Path) - inkCentre(g10.Path); math.Abs(d) > auditMass {
			report("mass", "the centre of the ink moves by %.3f of the width", d)
		}
	}
	sort.Strings(out)
	return out
}

// No part of the glyphs of the masters has a fixed length beyond those which
// auditExempt names.
func TestAuditFixedLengths(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the masters of both fonts")
	}
	fams := auditFonts()
	for _, name := range []string{"regular", "bold"} {
		for _, k := range []int{0, 2} {
			size := []float64{SizeSmall, SizeDefault, SizeLarge}[k]
			for _, s := range auditProblems(fams[name], k) {
				t.Errorf("%s at %g pt: %s", name, size, s)
			}
		}
	}
}

// Every exemption is needed: a glyph which passes its check is not exempt
// from it.
func TestAuditExemptionsNeeded(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the masters of both fonts")
	}
	fams := auditFonts()
	used := map[string]bool{}
	saved := auditExempt
	auditExempt = map[string]string{}
	defer func() { auditExempt = saved }()
	for _, name := range []string{"regular", "bold"} {
		for _, k := range []int{0, 2} {
			for _, s := range auditProblems(fams[name], k) {
				var check, glyph string
				for i := range s {
					if s[i] == ':' {
						check = s[:i]
						rest := s[i+1:]
						for j := range rest {
							if rest[j] == ':' {
								glyph = rest[:j]
								break
							}
						}
						break
					}
				}
				used[check+":"+glyph] = true
			}
		}
	}
	for key, reason := range saved {
		if reason == "" {
			t.Errorf("the exemption %s has no reason", key)
		}
		if !used[key] {
			t.Errorf("the exemption %s is not needed", key)
		}
	}
}
