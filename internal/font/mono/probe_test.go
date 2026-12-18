// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"seehuhn.de/go/bedern/internal/fair"
	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// TestFairCounts prints the number of fairness findings of every glyph of the
// monospace beside that of the glyph of the regular, by groups; it runs only when
// MONO_FAIRCOUNT is set.
func TestFairCounts(t *testing.T) {
	if os.Getenv("MONO_FAIRCOUNT") == "" {
		t.Skip("MONO_FAIRCOUNT not set")
	}
	gs := Glyphs(Default())
	reg := design.Regular()
	figures := map[string]bool{"zero": true, "one": true, "two": true, "three": true, "four": true,
		"five": true, "six": true, "seven": true, "eight": true, "nine": true}
	group := func(name string) string {
		switch {
		case runeOf(name) > '~':
			return "beyond"
		case len(name) == 1 && name[0] >= 'a' && name[0] <= 'z':
			return "lowercase"
		case len(name) == 1 && name[0] >= 'A' && name[0] <= 'Z':
			return "capitals"
		case figures[name]:
			return "figures"
		}
		return "signs"
	}
	type row struct {
		name   string
		m, reg int
	}
	var rows []row
	tm, tr := map[string]int{}, map[string]int{}
	for _, g := range gs {
		if len(g.Path) == 0 {
			continue
		}
		fs := fair.Analyse(g.Name, g.Path, fair.Default).Findings
		m := len(fs)
		if os.Getenv("MONO_FAIRCOUNT") == "detail" {
			for _, f := range fs {
				t.Logf("%s: %s (%.0f, %.0f) %s", g.Name, f.Kind, f.X, f.Y, f.Detail)
			}
		}
		rp, _, err := draw(g.Name, reg)
		n := 0
		if err == nil && len(rp) > 0 {
			n = len(fair.Analyse(g.Name, rp.Round(), fair.Default).Findings)
		}
		rows = append(rows, row{g.Name, m, n})
		tm[group(g.Name)] += m
		tr[group(g.Name)] += n
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].m-rows[i].reg > rows[j].m-rows[j].reg })
	for _, r := range rows {
		if r.m > 0 || r.reg > 0 {
			t.Logf("%-14s mono %3d regular %3d", r.name, r.m, r.reg)
		}
	}
	sm, sr := 0, 0
	for _, g := range []string{"lowercase", "capitals", "figures", "signs", "beyond"} {
		t.Logf("group %-10s mono %3d regular %3d", g, tm[g], tr[g])
		sm += tm[g]
		sr += tr[g]
	}
	t.Logf("total mono %d regular %d", sm, sr)
}

// TestProbe prints the ink width and the error of the glyph MONO_PROBE for a
// range of factors of its knob; it runs only when MONO_PROBE is set.
// MONO_THIN sets the factor of the thin strokes, MONO_SET single parameters
// ("Name=value" or "Caps.Stem=value") and MONO_K the factors.
func TestProbe(t *testing.T) {
	name := os.Getenv("MONO_PROBE")
	if name == "" {
		t.Skip("MONO_PROBE not set")
	}
	r := Default()
	if s := os.Getenv("MONO_THIN"); s != "" {
		r.Thin, _ = strconv.ParseFloat(s, 64)
	}
	if s := os.Getenv("MONO_CAP"); s != "" {
		r.CapHeight, _ = strconv.ParseFloat(s, 64)
	}
	b := Params(r)
	f := fits[name]
	p := b
	if f.tweak != nil {
		f.tweak(&p, r)
	}
	for _, set := range strings.Fields(os.Getenv("MONO_SET")) {
		name, val, _ := strings.Cut(set, "=")
		x, _ := strconv.ParseFloat(val, 64)
		v := reflect.ValueOf(&p).Elem()
		for _, part := range strings.Split(name, ".") {
			v = v.FieldByName(part)
		}
		t.Logf("%s: %v -> %v", name, v.Float(), x)
		v.SetFloat(x)
	}
	ks := []float64{0.5, 0.6, 0.7, 0.8, 0.9, 1.0, 1.1}
	if s := os.Getenv("MONO_K"); s != "" {
		ks = nil
		for _, v := range strings.Split(s, ",") {
			k, _ := strconv.ParseFloat(v, 64)
			ks = append(ks, k)
		}
	}
	for _, k := range ks {
		q := p
		if f.knob != nil {
			f.knob(&q, p, k)
		}
		path, _, err := draw(name, q)
		ink := inkWidth(path)
		if err == nil {
			err = checkGlyph(q, name)
		}
		nf, kinds := 0, ""
		if len(path) > 0 {
			for _, f := range fair.Analyse(name, path.Round(), fair.Default).Findings {
				nf++
				kinds += fmt.Sprintf(" %s(%.0f,%.0f)", f.Kind, f.X, f.Y)
			}
		}
		t.Logf("k=%.2f ink=%.0f err=%v fair=%d%s", k, ink, err, nf, kinds)
		if dir := os.Getenv("MONO_SVG"); dir != "" {
			writeSVG(t, filepath.Join(dir, fmt.Sprintf("%s-%.2f.svg", name, k)), path)
		}
	}
}

// TestGrid fits the glyph MONO_GRID to the cell for each of the settings of
// MONO_SETS (separated by ";", each as MONO_SET of TestProbe, applied after
// the tweak of the glyph) and prints the ink and the fairness findings; it
// runs only when MONO_GRID is set.
func TestGrid(t *testing.T) {
	name := os.Getenv("MONO_GRID")
	if name == "" {
		t.Skip("MONO_GRID not set")
	}
	r := Default()
	b := Params(r)
	f0 := fits[name]
	defer func() { fits[name] = f0 }()
	for _, sets := range strings.Split(os.Getenv("MONO_SETS"), ";") {
		f := f0
		f.tweak = func(p *design.Params, r Rules) {
			if f0.tweak != nil {
				f0.tweak(p, r)
			}
			for _, set := range strings.Fields(sets) {
				field, val, _ := strings.Cut(set, "=")
				x, _ := strconv.ParseFloat(val, 64)
				v := reflect.ValueOf(p).Elem()
				for _, part := range strings.Split(field, ".") {
					v = v.FieldByName(part)
				}
				v.SetFloat(x)
			}
		}
		fits[name] = f
		g := place(name, b, r)
		kinds := ""
		n := 0
		if len(g.Path) > 0 {
			for _, fd := range fair.Analyse(name, g.Path, fair.Default).Findings {
				n++
				kinds += fmt.Sprintf(" %s(%.0f,%.0f)", fd.Kind, fd.X, fd.Y)
			}
		}
		t.Logf("[%s] ink=%.0f err=%v fair=%d%s", sets, g.Ink, g.Err, n, kinds)
		if dir := os.Getenv("MONO_SVG"); dir != "" {
			writeSVG(t, filepath.Join(dir, fmt.Sprintf("%s-grid.svg", name)), g.Path)
		}
	}
}

// writeSVG writes the outline as an SVG drawing with its nodes marked.
func writeSVG(t *testing.T, file string, path outline.Path) {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-100 -300 900 1100" width="900" height="1100"><g transform="matrix(1 0 0 -1 0 750)">`)
	fmt.Fprintf(&b, `<path fill="#ccc" stroke="black" stroke-width="1" fill-rule="nonzero" d="`)
	for _, c := range path {
		fmt.Fprintf(&b, "M%.2f %.2f ", c.Start.X, c.Start.Y)
		for _, s := range c.Segs {
			if s.IsCurve {
				fmt.Fprintf(&b, "C%.2f %.2f %.2f %.2f %.2f %.2f ", s.P1.X, s.P1.Y, s.P2.X, s.P2.Y, s.P3.X, s.P3.Y)
			} else {
				fmt.Fprintf(&b, "L%.2f %.2f ", s.P3.X, s.P3.Y)
			}
		}
		b.WriteString("Z ")
	}
	b.WriteString(`"/></g></svg>`)
	if err := os.WriteFile(file, []byte(b.String()), 0o666); err != nil {
		t.Fatal(err)
	}
}
