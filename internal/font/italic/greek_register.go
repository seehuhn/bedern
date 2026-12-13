// Copyright 2026 Jochen Voss <voss@seehuhn.de>
// SPDX-License-Identifier: OFL-1.1

package italic

// The Greek lowercase of the maths italic: each letter is drawn by one of the
// constructions of greek_c*.go, which names the shapes of the two ends of the
// letter for the fit of its side spaces.  The letters are grouped by the
// strokes they are made of.

func init() {
	// Stems and arches.
	addGreek("tau", 'τ', greekC(tauC, tauShape.left, tauShape.right))
	addGreek("pi", 'π', greekC(piC, piShape.left, piShape.right))
	addGreek("kappa", 'κ', greekC(kappaC, kappaShape.left, kappaShape.right))
	addGreek("upsilon", 'υ', greekC(upsilonC, "round", "round"))
	addGreek("kappaVar", 'ϰ', greekC(kappaVarC, "round", "round"))

	// Diagonals.
	addGreek("lambda", 'λ', greekC(lambdaC, "open", "stemRight"))
	addGreek("nu", 'ν', greekCBand(nuC, nuShape.left, nuShape.right))
	addGreek("chi", 'χ', greekCBand(chiC, chiShape.left, chiShape.right))
	addGreek("psi", 'ψ', greekC(psiC, "round", "round"))

	// Rounds with necks, loops and waists.
	addGreek("delta", 'δ', greekC(deltaC, "round", "round"))
	addGreek("phiLoop", 'φ', greekC(phiC, "round", "round"))
	addGreek("omega", 'ω', greekC(omegaC, "round", "round"))
	addGreek("beta", 'β', greekC(betaC, "stem", "round"))
	addGreek("gamma", 'γ', greekCWhite(gammaC, gammaShape.white, gammaShape.whiteRight))

	// Open rounds, whose round runs on below the baseline into a hook.
	addGreek("epsilonLunate", 'ϵ', greekC(epsilonLunateC, "round", "open"))
	addGreek("sigmaFinal", 'ς', greekC(finalsigmaC, "round", "terminal"))
	addGreek("zeta", 'ζ', greekC(zetaC, "round", "terminal"))
	addGreek("xi", 'ξ', greekC(xiC, "round", "terminal"))
	addGreek("rhoVar", 'ϱ', greekC(rhoVarC, "round", "round"))
}
