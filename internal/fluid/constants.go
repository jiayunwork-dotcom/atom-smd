package fluid

// Physical constants and reference conditions used by the property model.
// They are grouped here so unit-related magic numbers live in one place.
const (
	// ReferenceCelsius is the temperature at which the catalog values apply.
	ReferenceCelsius float64 = 20.0
	// SIUnit millimeter per second per kelvin placeholder for expansion notes.
	ReferenceKelvin float64 = 293.15
	// WaterDensitySI is water density at 20 C in kg/m^3.
	WaterDensitySI float64 = 998.2
	// WaterViscositySI is water dynamic viscosity at 20 C in Pa*s.
	WaterViscositySI float64 = 1.002e-3
	// WaterSurfaceTensionSI is water surface tension at 20 C in N/m.
	WaterSurfaceTensionSI float64 = 0.0728
)

// ReferenceWater returns a Liquid for water at the reference condition.
func ReferenceWater() Liquid {
	return Liquid{
		Name:           "water-20C",
		Density:        WaterDensitySI,
		Viscosity:      WaterViscositySI,
		SurfaceTension: WaterSurfaceTensionSI,
	}
}

// IsWaterLike reports whether a liquid is within 2% of water on all three
// properties. It is used to pick sane default coefficients in reports.
func (l Liquid) IsWaterLike() bool {
	return relWithin(l.Density, WaterDensitySI, 0.02) &&
		relWithin(l.Viscosity, WaterViscositySI, 0.02) &&
		relWithin(l.SurfaceTension, WaterSurfaceTensionSI, 0.02)
}

func relWithin(a, b, tol float64) bool {
	if b == 0 {
		return a == 0
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d/b <= tol
}
