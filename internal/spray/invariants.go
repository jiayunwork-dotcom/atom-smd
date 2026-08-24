package spray

import (
	"fmt"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

// Invariants holds the directional relationships that the first-round spec
// requires to hold for the calibrated kernel. Each method recomputes the
// relevant family and reports the observed factor, so a regression (e.g.
// someone dropping the square root on the velocity) is caught numerically.
type Invariants struct {
	Base Input
}

// NewInvariants builds the invariant checker from a base input.
func NewInvariants(base Input) Invariants { return Invariants{Base: base} }

// PressureFourfold asserts that multiplying pressure drop by 4 doubles the
// velocity and increases the Weber number by 4, which in turn decreases D32
// through the We^{-0.4} power.
func (iv Invariants) PressureFourfold() (velocityFactor, weFactor, d32Factor float64, err error) {
	base, err := atom.Solve(iv.Base)
	if err != nil {
		return 0, 0, 0, err
	}
	hi := iv.Base
	hi.PressureDrop *= 4
	scaled, err := atom.Solve(hi)
	if err != nil {
		return 0, 0, 0, err
	}
	velocityFactor = scaled.Velocity / base.Velocity
	weFactor = scaled.Weber / base.Weber
	d32Factor = scaled.D32 / base.D32
	if !near(velocityFactor, 2.0, 1e-9) {
		return velocityFactor, weFactor, d32Factor,
			fmt.Errorf("velocity should double (factor %.6g) when dp x4", velocityFactor)
	}
	if !near(weFactor, 4.0, 1e-9) {
		return velocityFactor, weFactor, d32Factor,
			fmt.Errorf("Weber should x4 (factor %.6g) when dp x4", weFactor)
	}
	if d32Factor >= 1 {
		return velocityFactor, weFactor, d32Factor,
			fmt.Errorf("D32 should decrease (factor %.6g) when dp x4", d32Factor)
	}
	return velocityFactor, weFactor, d32Factor, nil
}

// SurfaceTensionDouble asserts that doubling surface tension halves the Weber
// number and coarsens D32 (D32 factor > 1, approaching 2^{0.4}).
func (iv Invariants) SurfaceTensionDouble() (weFactor, d32Factor float64, err error) {
	base, err := atom.Solve(iv.Base)
	if err != nil {
		return 0, 0, err
	}
	hi := iv.Base
	hi.Liquid.SurfaceTension *= 2
	scaled, err := atom.Solve(hi)
	if err != nil {
		return 0, 0, err
	}
	weFactor = scaled.Weber / base.Weber
	d32Factor = scaled.D32 / base.D32
	if !near(weFactor, 0.5, 1e-9) {
		return weFactor, d32Factor,
			fmt.Errorf("Weber should halve (factor %.6g) when sigma x2", weFactor)
	}
	if d32Factor <= 1 {
		return weFactor, d32Factor,
			fmt.Errorf("D32 should coarsen (factor %.6g) when sigma x2", d32Factor)
	}
	return weFactor, d32Factor, nil
}

// DiameterDouble asserts that doubling the orifice diameter increases D32.
func (iv Invariants) DiameterDouble() (d32Factor float64, err error) {
	base, err := atom.Solve(iv.Base)
	if err != nil {
		return 0, err
	}
	hi := iv.Base
	hi.Diameter *= 2
	scaled, err := atom.Solve(hi)
	if err != nil {
		return 0, err
	}
	d32Factor = scaled.D32 / base.D32
	if d32Factor <= 1 {
		return d32Factor, fmt.Errorf("D32 should increase (factor %.6g) when d x2", d32Factor)
	}
	return d32Factor, nil
}

// near reports whether a and b are within tol of each other.
func near(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

// build liquid to keep import used for future helpers.
var _ = fluid.Liquid{}
