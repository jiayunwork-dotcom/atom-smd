package fluid

const (
	ReferenceCelsius      float64 = 20.0
	ReferenceKelvin       float64 = 293.15
	WaterDensitySI        float64 = 998.2
	WaterViscositySI      float64 = 1.002e-3
	WaterSurfaceTensionSI float64 = 0.0728
)

func ReferenceWater() Liquid {
	return Liquid{
		Name:           "water-20C",
		Density:        WaterDensitySI,
		Viscosity:      WaterViscositySI,
		SurfaceTension: WaterSurfaceTensionSI,
	}
}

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
