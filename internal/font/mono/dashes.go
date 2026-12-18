// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"math"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// The hyphens and the dashes are bars on the axis of the signs (BoxAxis),
// centred in the cell, which tell apart by their length: the hyphen is the
// shortest, and the others reach the share dashReach of the way from the
// hyphen to the edges of the cell; the em dash and the horizontal bar fill
// the cell, so that a row of them joins.  The thickness is that of the
// hyphen, or that of the dashes.
type dash struct {
	reach float64 // from the length of the hyphen (0) to the cell (1)
	thick func(q design.Punct) float64
	hyph  bool // a hyphen: the length of the hyphen
}

var dashReach = map[string]dash{
	"hyphen": {0, hyphenThick, true}, "uni2010": {0, hyphenThick, true}, "uni2011": {0, hyphenThick, true},
	"endash":              {0.25, dashThick, false},
	"figuredash":          {0.40, dashThick, false},
	"twelveudash":         {0.55, dashThick, false},
	"threequartersemdash": {0.70, dashThick, false},
	"emdash":              {1, dashThick, false},
	"uni2015":             {1, dashThick, false},
}

func hyphenThick(q design.Punct) float64 { return q.HyphenThick }
func dashThick(q design.Punct) float64   { return q.DashThick }

// edgeToEdge names the glyphs whose ink reaches both edges of the cell.
var edgeToEdge = map[string]bool{"emdash": true, "uni2015": true}

// dashLength returns the ink length of the dash d for the parameters b and
// the rules r, even so that the bar is centred in the cell.
func dashLength(d dash, b design.Params, r Rules) float64 {
	h := b.Punct.HyphenLength
	return 2 * math.Round((h+d.reach*(r.Advance-h))/2)
}

func init() {
	for name, d := range dashReach {
		drawings[name] = func(b design.Params, r Rules) Glyph {
			l := dashLength(d, b, r)
			t := d.thick(b.Punct)
			y0 := math.Round(BoxAxis - t/2)
			x0 := (r.Advance - l) / 2
			return Glyph{
				Glyph:  glyphs.Glyph{Name: name, Rune: runeOf(name), Advance: r.Advance, Path: rectPath(x0, y0, x0+l, y0+t)},
				Params: b, Ink: l,
			}
		}
	}
	drawings["uni0332"] = lowLine
}

// lowLine draws the combining low line: the underscore, one cell to the
// left of the pen, so that it stands under the cell before it and a run of
// letters with it is underlined without gaps.  The font does not position it
// on the anchors of the letters, which are not those of the middle of the
// cell (setAnchors).
func lowLine(b design.Params, r Rules) Glyph {
	u := place("underscore", b, r)
	out := Glyph{Glyph: glyphs.Glyph{Name: "uni0332", Rune: runeOf("uni0332")}, Params: b, Err: u.Err}
	if u.Err != nil || len(u.Path) == 0 {
		return out
	}
	_, y0, _, y1 := u.Path.BBox()
	out.Path = rectPath(-r.Advance, y0, 0, y1)
	out.Ink = r.Advance
	return out
}
