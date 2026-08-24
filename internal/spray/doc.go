// Package spray connects the atomization kernel (package atom) with files and
// human-readable output. It owns the JSON input schema accepted by the CLI,
// the text report and the directional invariants required by the first-round
// specification:
//
//   - multiplying the pressure drop by 4 doubles the velocity and increases
//     the Weber number by 4, which shrinks D32 through the We^{-0.4} power;
//   - doubling the surface tension halves the Weber number and coarsens D32;
//   - doubling the orifice diameter increases D32.
//
// Each invariant recomputes the relevant family from the kernel and returns
// the observed factor, so a regression in the kernel math shows up as a
// numeric mismatch rather than a silent wrong answer.
package spray
