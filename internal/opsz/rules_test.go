// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: BSD-3-Clause

package opsz

import (
	"sort"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/font/glyphs"
)

// The brackets of the serifs of the diagonals build with the measured tips
// of the thin strokes at 5 pt, which are heavier than the bracket of the stem
// leaves room for: the rules lift the bracket (BracketRiseMin).
func TestDiagonalBracketsBuildWithHeavyTips(t *testing.T) {
	r := BoldRules()
	r.Small.Thin = 1.40
	p := From(design.Bold(), r.Small)
	if rise := p.BracketHeight - p.SerifThick; rise < BracketRiseMin {
		t.Errorf("the bracket of the stems has the rise %g over the tip, want at least %d", rise, BracketRiseMin)
	}
	for _, name := range []string{"v", "w", "x", "y", "k", "A", "K", "V", "W", "X", "Y", "R"} {
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Errorf("%s does not build with the tips at 1.40: %v", name, e)
				}
			}()
			glyphs.Outline(name, p)
		}()
	}
}

// fields returns the parameters as a map from the name of each field, with
// the fields of nested structures as Name.Field, to its value as text.
func fields(p design.Params) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(p.Describe(), "\n") {
		if i := strings.Index(l, " "); i > 0 {
			m[l[:i]] = l[i+1:]
		}
	}
	return m
}

// keptAtTheMasters lists the parameters which the derivation of the bold
// changes and the rules of the masters leave at their values at 10 pt, each
// with the reason.  A parameter which the derivation of the bold changes and
// which is in neither this list nor changed by the rules of the masters is a
// parameter added to one and not to the other.  In a name * stands for any text, ? for one
// letter and [abc] for one of the letters.
var keptAtTheMasters = map[string]string{
	"Acc.*Height*":           "the heights of the accents are those of 10 pt at every size (The Optical Size, What Is Kept)",
	"Acc.RingDiam*":          "the size of the ring is that of 10 pt",
	"Acc.Ced[DR]*":           "the depth and the reach of the cedilla are those of 10 pt",
	"Acc.CedTail":            "the tail of the cedilla is that of 10 pt",
	"Acc.Ogo[DR]*":           "the depth and the reach of the ogonek are those of 10 pt; its strokes follow the factors",
	"Acc.OgoTail":            "the tail of the ogonek is that of 10 pt",
	"Acc.Overhang":           "the overhang of the marks over the base letters is that of 10 pt",
	"Acc.DotBelowGap":        "the gap of the dot below is that of 10 pt",
	"Figures.Old.AdvanceCut": "the cut of the advance of the old-style figures belongs to the weight of the bold; the masters have the weight of the regular and no cut",
	"Sym.TildeHeight":        "the height of the tilde of the symbols is that of 10 pt",
	"Sym.*Ink":               "the ink widths of the symbols are those of 10 pt; TestAuditFixedLengths holds their parts to them",
	"Sym.DegDiam":            "the ring of the degree sign has one size at every master",
	"Sym.CircRing":           "the ring of the circled marks has one size at every master",
	"Sym.LargeRing":          "the ring of the large circle has one size at every master",
	"Sym.SterStemRef":        "a reference of the bold for the stem of the pound sign, which the masters take from the stem",
	"Sym.SterInkRef":         "a reference of the bold for the ink of the pound sign, which the masters take from its fixed width",

	"ArchJoin":    "the gap between the notch and the join of the arches is that of 10 pt; Join sets the thickness at the join (ArchThinJoin)",
	"RJoin":       "see ArchJoin",
	"UJoin":       "see ArchJoin",
	"?Bowl.Join*": "the heights of the joins of the bowls are those of 10 pt; Join sets the thickness (BowlJoinThick)",

	"BowlMatch":         "a setting of the bold for the connection of the bowls; the masters take that of 10 pt",
	"TerminalMatch":     "a setting of the bold for the upper edge of the terminals of c and e; the masters take that of 10 pt",
	"ATailScale":        "a scale of the radii of the tail of a, set for the bold; the masters keep the radii of 10 pt",
	"TTipScale":         "a scale of the radii of the tail of t, set for the bold; the masters keep the radii of 10 pt",
	"EBarHeight":        "the bar of e stays where the construction puts it (the bold lowers it to keep the eye)",
	"EBarSnap":          "a setting of the bold for the bar of e",
	"EszettInk":         "the ink of ß follows the letters at the masters",
	"AArcReach":         "the reach of the arc of a is that of 10 pt",
	"Caps.LslashWidth":  "the width of Ł is that of 10 pt at the masters, where its parts follow the capitals",
	"Figures.SupWeight": "the strokes of the superior figures are set against the figures at every master",
	"Punct.FracThick":   "the fraction slash has one stroke at every master, as it had before the bold gave it a parameter",
}

// exempt reports the reason why the parameter is kept, or "".
func exempt(name string) string {
	for pat, reason := range keptAtTheMasters {
		if matchStars(pat, name) {
			return reason
		}
	}
	return ""
}

// matchStars matches a name against a pattern in which * stands for any text
// and ? for one letter.
func matchStars(pat, name string) bool {
	if pat == "" {
		return name == ""
	}
	switch pat[0] {
	case '*':
		for i := 0; i <= len(name); i++ {
			if matchStars(pat[1:], name[i:]) {
				return true
			}
		}
		return false
	case '?':
		return name != "" && matchStars(pat[1:], name[1:])
	case '[':
		end := strings.IndexByte(pat, ']')
		return name != "" && strings.IndexByte(pat[1:end], name[0]) >= 0 && matchStars(pat[end+1:], name[1:])
	}
	return name != "" && name[0] == pat[0] && matchStars(pat[1:], name[1:])
}

// The rules of the masters follow the derivation of the bold: every
// parameter which that derivation changes is changed by the rules of the
// masters at both ends, or is kept on purpose and listed with its reason in
// keptAtTheMasters.  A parameter added to one of the two derivations alone
// fails here, so that the lists of parameters in derive.go and in
// bedern/internal/font/design/bold.go cannot drift apart.
func TestMastersFollowTheBold(t *testing.T) {
	reg, bold := fields(design.Regular()), fields(design.Bold())
	r := RegularRules()
	ends := map[string]map[string]string{
		"5 pt":  fields(From(design.Regular(), r.Small)),
		"17 pt": fields(From(design.Regular(), r.Large)),
	}
	var names []string
	for k := range reg {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if bold[k] == reg[k] {
			continue
		}
		reason := exempt(k)
		for end, m := range ends {
			if m[k] != reg[k] {
				continue
			}
			if reason == "" {
				t.Errorf("%s: the bold changes it (%s to %s) and the rules of the masters leave it at %s; add a rule to From or an entry to keptAtTheMasters", k, reg[k], bold[k], end)
			}
		}
	}
	// An exemption is needed: no parameter which it names is changed by the
	// rules at either end.
	for pat, reason := range keptAtTheMasters {
		if reason == "" {
			t.Errorf("the entry %s of keptAtTheMasters has no reason", pat)
		}
		needed := false
		for _, k := range names {
			if matchStars(pat, k) && bold[k] != reg[k] {
				needed = true
				for end, m := range ends {
					if m[k] != reg[k] {
						t.Errorf("%s is listed as kept and the rules change it at %s", k, end)
					}
				}
			}
		}
		if !needed {
			t.Errorf("the entry %s of keptAtTheMasters names no parameter which the bold changes", pat)
		}
	}
}
