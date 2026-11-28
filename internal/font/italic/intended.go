// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

import "seehuhn.de/go/bedern/internal/fair"

// The intended findings of v and w, here rather than in v.go so that they
// exist before script_intended.go refers to them.
func init() {
	neck := "the inner edge of the free side of v and w turns from the stroke into the teardrop at its end"
	intendedFindings["v"] = []intended{{Kind: fair.Inflection, X: 365, Y: 377, Dir: -75.6, Reason: neck}}
	intendedFindings["w"] = []intended{{Kind: fair.Inflection, X: 609, Y: 377, Dir: -75.4, Reason: neck}}
}
