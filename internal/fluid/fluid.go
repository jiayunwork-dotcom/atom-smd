package fluid

import "fmt"

type Liquid struct {
	Name           string
	Density        float64
	Viscosity      float64
	SurfaceTension float64
}

func (l Liquid) Clone() Liquid {
	return Liquid{
		Name:           l.Name,
		Density:        l.Density,
		Viscosity:      l.Viscosity,
		SurfaceTension: l.SurfaceTension,
	}
}

func (l Liquid) String() string {
	return fmt.Sprintf("%s[rho=%.3g mu=%.3g sigma=%.3g]",
		l.Name, l.Density, l.Viscosity, l.SurfaceTension)
}

func (l Liquid) describe() string {
	return fmt.Sprintf("liquid %s: rho=%.4g kg/m^3, mu=%.4g Pa*s, sigma=%.4g N/m",
		l.Name, l.Density, l.Viscosity, l.SurfaceTension)
}
