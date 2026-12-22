// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mono

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"seehuhn.de/go/bedern/internal/font/design"
	"seehuhn.de/go/bedern/internal/outline"
)

// The store keeps the glyphs which placeAll placed, so that a later run of
// the same program with the same rules reads them instead of fitting them
// again.  A placed glyph depends on the code of the program, on the rules
// without the slant (GlyphsOf places the glyphs upright and slants them
// afterwards) and on the environment variables BEDERN_*, which select
// drawings of the glyph code; the key of a store is made of these, the code
// as the hash of the executable, so that any change of the program starts
// a new store.  A store is one file in the store directory, JSON, which
// keeps a nil outline apart from an empty one; writing a store removes the
// stores of other programs.

// A store holds the placed glyphs of one key, by name, encoded when they
// are added, so that later changes of the glyphs do not reach it.
type store struct {
	path   string
	mu     sync.Mutex
	glyphs map[string]json.RawMessage
	added  bool
	err    error // the first glyph which could not be encoded
}

// A storedGlyph is a Glyph with its errors as their messages.
type storedGlyph struct {
	Glyph       Glyph
	Err         *string
	StepErr     *string
	Placeholder bool
}

func toStored(g Glyph) storedGlyph {
	msg := func(err error) *string {
		if err == nil {
			return nil
		}
		s := err.Error()
		return &s
	}
	s := storedGlyph{Glyph: g, Err: msg(g.Err), StepErr: msg(g.StepErr)}
	s.Glyph.Err, s.Glyph.StepErr = nil, nil
	return s
}

func (s storedGlyph) glyph() Glyph {
	g := s.Glyph
	if s.Err != nil {
		g.Err = errors.New(*s.Err)
	}
	if s.StepErr != nil {
		g.StepErr = errors.New(*s.StepErr)
	}
	return g
}

// programHash is the hash of the executable.
var programHash = sync.OnceValues(func() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	f, err := os.Open(exe)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
})

// openStore returns the store in dir for the upright rules u, with the
// glyphs it holds; a store which does not exist yet is empty.
func openStore(dir string, u Rules) (*store, error) {
	prog, err := programHash()
	if err != nil {
		return nil, err
	}
	rules, err := json.Marshal(u)
	if err != nil {
		return nil, err
	}
	var env []string
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "BEDERN_") {
			env = append(env, kv)
		}
	}
	slices.Sort(env)
	h := sha256.New()
	fmt.Fprintf(h, "%s\n%s\n%q\n", prog, rules, env)
	key := hex.EncodeToString(h.Sum(nil))
	s := &store{
		path:   filepath.Join(dir, prog[:16]+"-"+key[:16]+".json"),
		glyphs: map[string]json.RawMessage{},
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &s.glyphs); err != nil {
		return nil, fmt.Errorf("mono: store %s: %w", s.path, err)
	}
	return s, nil
}

// get returns the stored glyph name.
func (s *store) get(name string) (Glyph, bool, error) {
	s.mu.Lock()
	data, ok := s.glyphs[name]
	s.mu.Unlock()
	if !ok {
		return Glyph{}, false, nil
	}
	var g storedGlyph
	if err := json.Unmarshal(data, &g); err != nil {
		return Glyph{}, false, fmt.Errorf("mono: store %s: glyph %s: %w", s.path, name, err)
	}
	return g.glyph(), true, nil
}

// put adds the glyph g.
func (s *store) put(g Glyph) {
	data, err := json.Marshal(toStored(g))
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		if s.err == nil {
			s.err = fmt.Errorf("mono: store %s: glyph %s: %w", s.path, g.Name, err)
		}
		return
	}
	s.glyphs[g.Name] = data
	s.added = true
}

// save writes the store, if glyphs were added, and removes the stores of
// other programs in its directory.
func (s *store) save() error {
	if s.err != nil {
		return s.err
	}
	if !s.added {
		return nil
	}
	data, err := json.Marshal(s.glyphs)
	if err != nil {
		return fmt.Errorf("mono: store %s: %w", s.path, err)
	}
	if err := writeAtomic(s.path, data); err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	prog := filepath.Base(s.path)[:16]
	old, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, o := range old {
		if !strings.HasPrefix(filepath.Base(o), prog) {
			os.Remove(o)
		}
	}
	return nil
}

// fail records the error err, which save returns.
func (s *store) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.err = err
	}
}

// A table of fits keeps, for the searches of the factor of a knob in fitBy,
// the factor found, across programs: when the program changes, the store of
// the placed glyphs no longer holds, but most glyphs draw as they did.  An
// entry is keyed by the caller of fitBy, the glyph, the ink aimed at and the
// hash of the drawing before the knob, at the factor 1 (fitsKey), and holds
// the factor with the hashes of that drawing and of the drawing at the
// factor.  A glyph whose two drawings hash as stored takes the stored factor;
// any other is searched again, so that a change of the parameters or of the
// program searches only the glyphs whose drawings it changes.  A change which alters only the drawings between these
// two could make a fresh search choose another factor; Rules.Fresh,
// TestStoreAgrees and TestFitsTable show that.  The package carries one table
// (fitstable.go), and a store has one of its own.

// fitStore is the table of fits while GlyphsStored runs, nil otherwise.
var fitStore atomic.Pointer[fitTable]

// A fitTable is the table of fits, by key.
type fitTable struct {
	path     string
	mu       sync.Mutex
	entries  map[string]fitEntry
	added    bool
	searched map[string]bool // the glyphs searched in this run
}

type fitEntry struct {
	Name, Tag    string // the glyph and the caller of fitBy
	K            float64
	Start, Final string // the hashes of the drawings at the factors 1 and K
}

// openFitTable returns the table of fits in dir.
func openFitTable(dir string) (*fitTable, error) {
	t := &fitTable{
		path:     filepath.Join(dir, "fits.table"),
		entries:  map[string]fitEntry{},
		searched: map[string]bool{},
	}
	data, err := os.ReadFile(t.path)
	if errors.Is(err, os.ErrNotExist) {
		return t, nil
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &t.entries); err != nil {
		return nil, fmt.Errorf("mono: table of fits %s: %w", t.path, err)
	}
	return t, nil
}

// fitsKey returns the key of the search of fitBy for tag, the glyph name,
// the ink and the hash start of the drawing before the knob (drawingHash).
func fitsKey(tag, name string, ink float64, start string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n%s\n%v\n%s\n", tag, name, ink, start)
	return hex.EncodeToString(h.Sum(nil)[:hashLen])
}

// hashLen is the number of bytes of the hashes of a table of fits.
const hashLen = 16

// drawingHash returns the hash of the drawing which draw makes of tb with
// the knob at the factor k.
func drawingHash(tb design.Params, knob knob, k float64, draw func(q design.Params) (outline.Path, error)) string {
	q := tb
	knob(&q, tb, k)
	path, err := draw(q)
	h := sha256.New()
	if err != nil {
		fmt.Fprintf(h, "error %s\n", err)
	}
	var buf [8]byte
	put := func(v float64) {
		binary.LittleEndian.PutUint64(buf[:], math.Float64bits(v))
		h.Write(buf[:])
	}
	for _, c := range path {
		h.Write([]byte{'c'})
		put(c.Start.X)
		put(c.Start.Y)
		for _, sg := range c.Segs {
			if sg.IsCurve {
				h.Write([]byte{'C'})
				put(sg.P1.X)
				put(sg.P1.Y)
				put(sg.P2.X)
				put(sg.P2.Y)
			} else {
				h.Write([]byte{'L'})
			}
			put(sg.P3.X)
			put(sg.P3.Y)
		}
	}
	return hex.EncodeToString(h.Sum(nil)[:hashLen])
}

// valid returns the stored factor of the key and true, if the glyph draws
// before the knob and at the factor as it did.
func (t *fitTable) valid(key string, tb design.Params, knob knob, draw func(q design.Params) (outline.Path, error)) (float64, bool) {
	t.mu.Lock()
	e, ok := t.entries[key]
	t.mu.Unlock()
	if !ok || !e.holds(tb, knob, draw) {
		return 0, false
	}
	return e.K, true
}

// holds says whether the glyph draws before the knob and at the factor of e
// as it did.
func (e fitEntry) holds(tb design.Params, knob knob, draw func(q design.Params) (outline.Path, error)) bool {
	return drawingHash(tb, knob, 1, draw) == e.Start && drawingHash(tb, knob, e.K, draw) == e.Final
}

// record enters the factor k which the search found for the key.
func (t *fitTable) record(key, tag, name string, k float64, tb design.Params, knob knob, draw func(q design.Params) (outline.Path, error)) {
	e := fitEntry{Name: name, Tag: tag, K: k, Start: drawingHash(tb, knob, 1, draw), Final: drawingHash(tb, knob, k, draw)}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.entries[key] = e
	t.added = true
	t.searched[name] = true
}

// save writes the table, if entries were added.
func (t *fitTable) save() error {
	if !t.added {
		return nil
	}
	data, err := json.Marshal(t.entries)
	if err != nil {
		return fmt.Errorf("mono: table of fits %s: %w", t.path, err)
	}
	return writeAtomic(t.path, data)
}

// writeAtomic writes data to the file path, which it replaces as a whole.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}
