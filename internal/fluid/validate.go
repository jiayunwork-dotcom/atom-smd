package fluid

import "fmt"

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

func ValidateOrifice(diameter float64) error {
	if diameter <= 0 {
		return fmt.Errorf("orifice diameter must be > 0, got %.6g m", diameter)
	}
	return nil
}

func ValidatePressureDrop(dp float64) error {
	if dp <= 0 {
		return fmt.Errorf("pressure drop must be > 0, got %.6g Pa", dp)
	}
	return nil
}
