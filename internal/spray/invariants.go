package spray

import (
	"fmt"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

type Invariants struct {
	Base Input
}

func NewInvariants(base Input) Invariants { return Invariants{Base: base} }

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

func near(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

var _ = fluid.Liquid{}
