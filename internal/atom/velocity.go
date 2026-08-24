// Package atom implements the pressure-atomization Sauter mean diameter
// kernel. Given a liquid, an orifice diameter and a pressure drop it returns
// the velocity, the Weber and Ohnesorge numbers and the Sauter mean diameter
// D32 via the Lefebvre correlation
//
//	D32/d = A * We^{-0.4} * (1 + B*Oh)^n
//
// with A, B and n pinned as package constants. The exponents are chosen so
// that the published monotonicity holds: larger pressure drop -> finer
// droplets, larger surface tension -> coarser droplets, larger orifice ->
// larger D32.
package atom

import (
	"fmt"
	"math"
)

// Velocity returns the liquid velocity at the orifice exit from Bernoulli's
// relation v = sqrt(2*deltaP/rho). The factor 1/2 from kinetic energy ties the
// velocity to the square root of the pressure drop, which is why quadrupling
// the pressure drop doubles the velocity.
func Velocity(pressureDrop, density float64) (float64, error) {
	if pressureDrop <= 0 {
		return 0, fmt.Errorf("pressure drop must be > 0 for velocity, got %.6g Pa", pressureDrop)
	}
	if density <= 0 {
		return 0, fmt.Errorf("density must be > 0 for velocity, got %.6g kg/m^3", density)
	}
	return takeVelLive(math.Sqrt(2 * pressureDrop / density)), nil
}
