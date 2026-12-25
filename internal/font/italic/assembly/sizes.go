// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package assembly

import (
	"math"
	"strings"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/italic"
	"seehuhn.de/go/bedern/internal/font/italic/upper"
	"seehuhn.de/go/bedern/internal/opsz"
)

// Sized returns the parameters of the font p, those at 10 pt, at another
// design size, by the factors f of the optical size (opsz.Factors).
//
// The upright font which supplies the signs, the spaces, the marks and the
// kerning, and from which the capitals, the figures and the signs are drawn,
// is that which opsz.From derives; the stems of the capitals and the figures
// follow CapStem and Stem.  The lowercase is that which italic.Sized
// derives, but for the letters of ª and º, which are those of 10 pt.  The
// word space follows Space.
//
// The fit table changes in two ways.  A side of a glyph which the upper
// package draws gains what the drawing gains at that side.  A side of a
// lowercase letter gains what the side of a stem of the roman gains, the
// side spaces of n times Side less one, at a stem and at the stroke which
// leaves a stem; at a round or a free end it gains RoundSide of that.
func Sized(p Params, f opsz.Factors) (Params, error) {
	s := p
	k := italic.SizeFactors{
		Stem: f.Stem, Round: f.Round, Thin: f.Thin, Join: f.Join, Ball: f.Ball, Dot: f.Dot,
		Counter: f.Counter, RoundWidth: f.RoundWidth,
	}
	s.Lower = p.Lower.Sized(k)
	s.Design = opsz.From(p.Design, f)
	s.Kern = opsz.From(p.Kern, f)
	s.Space = math.Round(p.Space * f.Space)
	s.Upper = sizedUpper(p.Upper, f)
	s.Caps = sizedUpper(p.Caps, f)
	if p.Figures != nil {
		fig := sizedUpper(*p.Figures, f)
		s.Figures = &fig
	}
	// The letters of ª and º are those of 10 pt.
	heavy := p.Heavy
	if heavy == nil {
		heavy = p.Lower.WithStem
	}
	s.Heavy = func(stem float64) italic.Params {
		return heavy(stem / f.Stem)
	}
	fits, err := sizedFits(p, s, f)
	if err != nil {
		return Params{}, err
	}
	s.Fits = fits
	return s, nil
}

// sizedUpper returns the parameters of the upper package at the design size.
func sizedUpper(u upper.Params, f opsz.Factors) upper.Params {
	base := u.Base
	if base == nil {
		base = design.Regular
	}
	u.Base = func() design.Params { return opsz.From(base(), f) }
	u.CapStem = math.Round(u.CapStem * f.CapStem)
	u.FigStem = math.Round(u.FigStem * f.Stem)
	return u
}

// sizedFits returns the fit table of s, the font p at another design size.
func sizedFits(p, s Params, f opsz.Factors) (map[string]Sides, error) {
	p.Fit, s.Fit = false, false
	was, err := bases(p)
	if err != nil {
		return nil, err
	}
	now, err := bases(s)
	if err != nil {
		return nil, err
	}
	drawn := map[string]Sides{}
	for _, g := range was {
		if sd, ok := sidesOf(g); ok {
			drawn[g.Name] = sd
		}
	}
	gain := (f.Side - 1) * (p.Lower.SideStemLeft + p.Lower.SideStemRight) / 2
	out := make(map[string]Sides, len(p.Fits))
	for n, sd := range p.Fits {
		out[n] = sd
	}
	for _, g := range now {
		sd, ok := p.Fits[g.Name]
		if !ok {
			continue
		}
		if l, r, ok := lowerClass(g.Name); ok && kind(g) != "upper" {
			sd.Left += math.Round(gain * sideWeight(l, f))
			sd.Right += math.Round(gain * sideWeight(r, f))
			out[g.Name] = sd
			continue
		}
		a, ok1 := drawn[g.Name]
		b, ok2 := sidesOf(g)
		if !ok1 || !ok2 {
			continue
		}
		out[g.Name] = Sides{math.Round(sd.Left + b.Left - a.Left), math.Round(sd.Right + b.Right - a.Right)}
	}
	return out, nil
}

// sideWeight returns the share of the gain of a stem side which a side of the
// class gains.
func sideWeight(round bool, f opsz.Factors) float64 {
	if round {
		return f.RoundSide
	}
	return 1
}

// The lowercase letters whose left and whose right side is at a round or a
// free end.
const (
	leftRound  = "acdegoqsxz"
	rightRound = "bcegkopsvwxz"
)

// lowerSource gives the letters whose sides the lowercase letters and
// ligatures with longer names have, left and right.
var lowerSource = map[string][2]string{
	"germandbls": {"f", "s"}, "uni0259": {"o", "o"}, "orogate": {"o", "o"},
	"ordfeminine": {"a", "a"}, "ordmasculine": {"o", "o"},
}

// lowerClass says, for a lowercase letter or a glyph made of lowercase
// letters, whether its left and its right side are at a round or a free
// end; ok is false for other glyphs.
func lowerClass(name string) (left, right bool, ok bool) {
	var l, r string
	switch {
	case len(name) == 1 && name[0] >= 'a' && name[0] <= 'z':
		l, r = name, name
	case boldLike[name] != [2]string{}:
		l, r = boldLike[name][0], boldLike[name][1]
	case lowerSource[name] != [2]string{}:
		l, r = lowerSource[name][0], lowerSource[name][1]
	default:
		return false, false, false
	}
	if len(l) != 1 || len(r) != 1 || l[0] < 'a' || l[0] > 'z' || r[0] < 'a' || r[0] > 'z' {
		return false, false, false
	}
	return strings.Contains(leftRound, l), strings.Contains(rightRound, r), true
}
