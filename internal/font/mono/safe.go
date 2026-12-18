package mono

import (
	"fmt"
	"runtime"
)

// A refusal is the panic by which a construction of the glyph code refuses
// parameters it cannot draw: the glyph does not fit at these weights, as
// when a construction returns an error or a structural check fails.  A
// runtime error is a bug and no refusal (safely).
type refusal struct {
	what string
	v    any
}

func (e *refusal) Error() string { return fmt.Sprintf("%s: the construction fails: %v", e.what, e.v) }

// safely runs f.  A panic of the construction comes back as a refusal; a
// runtime error, which is a bug and not a refusal, panics on.
func safely(what string, f func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			if re, ok := v.(runtime.Error); ok {
				panic(re)
			}
			err = &refusal{what: what, v: v}
		}
	}()
	return f()
}
