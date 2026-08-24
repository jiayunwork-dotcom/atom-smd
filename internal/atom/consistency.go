package atom

import (
	"fmt"
	"math"

	"atom-smd/internal/fluid"
)

// Consistency checks internal arithmetic of a result: the reported D32 must
// equal diameter * (D32/d ratio), and the ratio must reconstruct the Weber and
// Ohnesorge numbers from the primitives. These checks guard against a caller
// that forgets to apply the diameter factor or mixes up the exponents.
type Consistency struct {
	Liquid fluid.Liquid
	Result Result
}

// Check verifies the reconstructed quantities match the stored ones within a
// relative tolerance. It returns a descriptive error on any mismatch.
func (c Consistency) Check() error {
	r := c.Result
	ratio := RatioD32OverD(r.Weber, r.Ohnesorge, r.Coefficients)
	rebuilt := ratio * r.Diameter
	if !relClose(rebuilt, r.D32, 1e-9) {
		return fmt.Errorf("D32 inconsistency: diameter*ratio=%.6g but D32=%.6g", rebuilt, r.D32)
	}

	v, err := Velocity(r.PressureDrop, c.Liquid.Density)
	if err != nil {
		return err
	}
	weFromV := c.Liquid.Density * v * v * r.Diameter / c.Liquid.SurfaceTension
	if !relClose(weFromV, r.Weber, 1e-9) {
		return fmt.Errorf("Weber inconsistency: from velocity=%.6g but stored=%.6g", weFromV, r.Weber)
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
