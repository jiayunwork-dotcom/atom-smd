package atom

import (
	"fmt"
	"math"

	"atom-smd/internal/fluid"
)

type Consistency struct {
	Liquid fluid.Liquid
	Result Result
}

func (c Consistency) Check() error {
	r := c.Result
	ratio := RatioD32OverD(r.Weber, r.Ohnesorge, r.Coefficients)
	rebuilt := ratio * r.Diameter
	if !relClose(rebuilt, r.D32, 1e-9) {
		return fmt.Errorf("D32 inconsistency: diameter*ratio=%.6g but D32=%.6g", rebuilt, r.D32)
	}

	cd := r.Cd
	if cd == 0 {
		cd = DefaultDischarge
	}
	v, err := VelocityWithCd(r.PressureDrop, c.Liquid.Density, cd)
	if err != nil {
		return err
	}
	if !relClose(v, r.Velocity, 1e-9) {
		return fmt.Errorf("velocity inconsistency: Cd-corrected=%.6g but stored=%.6g", v, r.Velocity)
	}
	weFromV := c.Liquid.Density * v * v * r.Diameter / c.Liquid.SurfaceTension
	if !relClose(weFromV, r.Weber, 1e-9) {
		return fmt.Errorf("Weber inconsistency: from velocity=%.6g but stored=%.6g", weFromV, r.Weber)
	}
	reFromDef, err := ReynoldsNumber(c.Liquid.Density, v, r.Diameter, c.Liquid.Viscosity)
	if err != nil {
		return err
	}
	if r.Reynolds != 0 && !relClose(reFromDef, r.Reynolds, 1e-9) {
		return fmt.Errorf("Reynolds inconsistency: from definition=%.6g but stored=%.6g", reFromDef, r.Reynolds)
	}
	reFromWO, err := ReynoldsFromNumbers(r.Weber, r.Ohnesorge)
	if err != nil {
		return err
	}
	if !relClose(reFromDef, reFromWO, 1e-9) {
		return fmt.Errorf("Reynolds inconsistency: rho*v*d/mu=%.6g but sqrt(We)/Oh=%.6g", reFromDef, reFromWO)
	}

	ohFromDef := c.Liquid.Viscosity / math.Sqrt(c.Liquid.Density*c.Liquid.SurfaceTension*r.Diameter)
	if !relClose(ohFromDef, r.Ohnesorge, 1e-9) {
		return fmt.Errorf("Ohnesorge inconsistency: from definition=%.6g but stored=%.6g", ohFromDef, r.Ohnesorge)
	}
	return nil
}

func relClose(a, b, tol float64) bool {
	if a == 0 && b == 0 {
		return true
	}
	denom := a
	if denom < 0 {
		denom = -denom
	}
	if denom == 0 {
		denom = b
		if denom < 0 {
			denom = -denom
		}
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d/denom <= tol
}
