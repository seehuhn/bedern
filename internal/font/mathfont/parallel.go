// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package mathfont

import "sync"

// sideBySide calls the functions, each in its own goroutine, and returns when
// all have returned, with the value of each one which panicked, by its index,
// so that the caller can raise them in its own order.
func sideBySide(fs ...func()) []any {
	panics := make([]any, len(fs))
	var wg sync.WaitGroup
	for i, f := range fs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					panics[i] = r
				}
			}()
			f()
		}()
	}
	wg.Wait()
	return panics
}
