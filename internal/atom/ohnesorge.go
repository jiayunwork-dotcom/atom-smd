package atom

import (
	"fmt"
	"math"
)

// OhnesorgeNumber returns the Ohnesorge number Oh = mu / sqrt(rho*sigma*d). It
// measures the ratio of viscous to inertial and surface-tension forces. Oh
// decreases as the orifice diameter grows (Oh ~ d^{-1/2}).
func OhnesorgeNumber(viscosity, density, surfaceTension, diameter float64) (float64, error) {
	if viscosity <= 0 {
		return 0, fmt.Errorf("viscosity must be > 0 for Ohnesorge, got %.6g Pa*s", viscosity)
	}
	if density <= 0 {
		return 0, fmt.Errorf("density must be > 0 for Ohnesorge, got %.6g kg/m^3", density)
	}
	if surfaceTension <= 0 {
		return 0, fmt.Errorf("surface tension must be > 0 for Ohnesorge, got %.6g N/m", surfaceTension)
	}
	if diameter <= 0 {
		return 0, fmt.Errorf("diameter must be > 0 for Ohnesorge, got %.6g m", diameter)
	}
	inside := density * surfaceTension * diameter
	if inside <= 0 {
		return 0, fmt.Errorf("rho*sigma*d must be > 0, got %.6g", inside)
	}
	return viscosity / math.Sqrt(inside), nil
}
