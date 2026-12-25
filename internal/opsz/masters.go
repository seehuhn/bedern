// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"reflect"

	"seehuhn.de/go/bedern/internal/font/design"
)

// The design sizes of the masters, in points.
const (
	SizeSmall   = 5.0
	SizeDefault = 10.0
	SizeLarge   = 17.0
)

// Rules holds the factors of the masters at 5 pt and at 17 pt of one font.
type Rules struct {
	Small, Large Factors
}

// RegularRules returns the factors of the masters of the regular.
func RegularRules() Rules {
	return Rules{
		Small: Factors{
			Stem: 1.22, CapStem: 1.17, Round: 1.17, CapRound: 1.13, Thin: 1.40, Join: 1.31,
			Ball: 1.15, Dot: 1.12, Jut: 1.08,
			Sign: 1.20, HyphenWidth: 1.25, SignWidth: 1.15,
			Counter: 1.25, RoundWidth: 1.31, Side: 1.40, RoundSide: 0.7,
			Space: 1.35, Figure: 1.30, MarkWidth: 1.25, Kern: 1.7,
		},
		Large: Factors{
			Stem: 0.88, CapStem: 0.84, Round: 0.88, CapRound: 0.84, Thin: 0.82, Join: 0.85,
			Ball: 0.88, Dot: 0.88, Jut: 0.86,
			Sign: 0.93, HyphenWidth: 0.93, SignWidth: 0.97,
			Counter: 0.96, RoundWidth: 0.97, Side: 0.89, RoundSide: 0.7,
			Space: 0.92, Figure: 0.93, MarkWidth: 0.93, Kern: 0.80,
		},
	}
}

// BoldRules returns the factors of the masters of the bold, which are
// applied to the parameters of the bold at 10 pt.  The stems of the bold
// take about two thirds of the change of those of the regular.
func BoldRules() Rules {
	r := RegularRules()
	s, l := &r.Small, &r.Large
	s.Stem, s.CapStem, s.Round, s.CapRound = 1.14, 1.10, 1.13, 1.10
	s.Thin, s.Join = 1.31, 1.22
	s.Counter, s.Jut, s.Dot = 1.30, 1.05, 1.08
	l.Stem, l.CapStem, l.Round, l.CapRound = 0.93, 0.92, 0.93, 0.93
	l.Thin, l.Join = 0.85, 0.89
	l.Counter, l.Side, l.Jut, l.Dot = 0.92, 0.88, 0.87, 0.95
	return r
}

// At returns the factors at the design size on the axis a: each interpolated
// from the identity to the factors of the master on the side of the size, by
// the share of the way on the axis.
func (r Rules) At(a Axis, size float64) Factors {
	t := a.Coordinate(size)
	if t == 0 {
		return Identity()
	}
	m, s := Share(t)
	end := r.Small
	if m == 2 {
		end = r.Large
	}
	var mix Factors
	x, y, c := reflect.ValueOf(Identity()), reflect.ValueOf(end), reflect.ValueOf(&mix).Elem()
	for i := range c.NumField() {
		u, v := x.Field(i).Float(), y.Field(i).Float()
		c.Field(i).SetFloat(u + s*(v-u))
	}
	return mix
}

// A Master is a parameter set at a design size.
type Master struct {
	Size   float64
	Params design.Params
}

// Masters returns the masters of the font whose parameters at 10 pt are
// base, by the rules r, in increasing order of the size.
func Masters(base design.Params, r Rules) []Master {
	return []Master{
		{SizeSmall, From(base, r.Small)},
		{SizeDefault, base},
		{SizeLarge, From(base, r.Large)},
	}
}

// DefaultAxis returns the axis of the optical size.  Between the masters a
// size stands by its reciprocal: the share of the way from the master at
// 10 pt to the master at 5 pt is (10/s - 1) / (10/5 - 1) for the size s, and
// to the master at 17 pt (1 - 10/s) / (1 - 10/17).  The map holds this at
// the whole sizes from 6 to 16 pt and is linear between them.
func DefaultAxis() Axis {
	a := Axis{Min: SizeSmall, Default: SizeDefault, Max: SizeLarge}
	a.Map = append(a.Map, [2]float64{-1, -1})
	for s := SizeSmall + 1; s < SizeLarge; s++ {
		var to float64
		switch {
		case s < SizeDefault:
			to = -(SizeDefault/s - 1) / (SizeDefault/SizeSmall - 1)
		case s > SizeDefault:
			to = (1 - SizeDefault/s) / (1 - SizeDefault/SizeLarge)
		}
		a.Map = append(a.Map, [2]float64{a.Linear(s), f2dot14(to)})
	}
	a.Map = append(a.Map, [2]float64{1, 1})
	return a
}
