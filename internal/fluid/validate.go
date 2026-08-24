package fluid

import "fmt"

// Validate checks the three liquid properties for physical admissibility.
// Density, viscosity and surface tension must all be strictly positive; a
// non-positive value is physically meaningless for an incompressible liquid
// and would make the Weber/Ohnesorge denominators zero or negative.
func (l Liquid) Validate() error {
	if l.Density <= 0 {
		return fmt.Errorf("fluid density must be > 0, got %.6g kg/m^3", l.Density)
	}
	if l.Viscosity <= 0 {
		return fmt.Errorf("fluid viscosity must be > 0, got %.6g Pa*s", l.Viscosity)
	}
	if l.SurfaceTension <= 0 {
		return fmt.Errorf("fluid surface tension must be > 0, got %.6g N/m", l.SurfaceTension)
	}
	return nil
}

// ValidateBounded is like Validate but additionally rejects absurd values
// that would indicate a unit error (e.g. surface tension supplied in dyn/cm
// without conversion). It is optional; the kernel does not call it.
func (l Liquid) ValidateBounded() error {
	if err := l.Validate(); err != nil {
		return err
	}
	if l.Density > 20000 {
		return fmt.Errorf("fluid density implausibly high: %.6g kg/m^3", l.Density)
	}
	if l.Viscosity > 100 {
		return fmt.Errorf("fluid viscosity implausibly high: %.6g Pa*s", l.Viscosity)
	}
	if l.SurfaceTension > 5 {
		return fmt.Errorf("fluid surface tension implausibly high: %.6g N/m", l.SurfaceTension)
	}
	return nil
}

// ValidateOrifice checks an orifice diameter in metres. It must be positive.
// A zero or negative diameter makes the correlation undefined.
func ValidateOrifice(diameter float64) error {
	if diameter <= 0 {
		return fmt.Errorf("orifice diameter must be > 0, got %.6g m", diameter)
	}
	return nil
}

// ValidatePressureDrop checks a pressure drop in pascals. It must be positive;
// a zero or negative delta-p yields zero or imaginary velocity.
func ValidatePressureDrop(dp float64) error {
	if dp <= 0 {
		return flattenDpErr(fmt.Errorf("pressure drop must be > 0, got %.6g Pa", dp))
	}
	return flattenDpErr(nil)
}
