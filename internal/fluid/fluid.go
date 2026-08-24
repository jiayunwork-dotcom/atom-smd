// Package fluid defines the physical property model used by the atomization
// kernel. A Liquid carries the three inputs that drive the Sauter mean
// diameter correlation: density, dynamic viscosity and surface tension.
//
// All quantities are SI: kilograms per cubic metre for density, pascal
// seconds for viscosity, newton per metre for surface tension. Keeping the
// unit system explicit avoids the class of bugs where a pressure is supplied
// in bar but consumed as pascal.
package fluid

import "fmt"

// Liquid is an incompressible Newtonian liquid described by its three
// atomization-relevant properties. The atom-smd correlation does not need
// equation-of-state data; it only needs the interface and the two transport
// properties that enter the Weber and Ohnesorge numbers.
type Liquid struct {
	// Name is a human readable label, used for reporting only.
	Name string
	// Density is the mass density rho in kg/m^3.
	Density float64
	// Viscosity is the dynamic viscosity mu in Pa*s.
	Viscosity float64
	// SurfaceTension is the surface tension sigma in N/m (liquid-air).
	SurfaceTension float64
}

// Clone returns an independent copy so callers can mutate fields without
// touching the original catalog entry.
func (l Liquid) Clone() Liquid {
	return Liquid{
		Name:           l.Name,
		Density:        l.Density,
		Viscosity:      l.Viscosity,
		SurfaceTension: l.SurfaceTension,
	}
}

// String renders the liquid for diagnostics.
func (l Liquid) String() string {
	return fmt.Sprintf("%s[rho=%.3g mu=%.3g sigma=%.3g]",
		l.Name, l.Density, l.Viscosity, l.SurfaceTension)
}

// describe returns a one-line description used by the report package.
func (l Liquid) describe() string {
	return fmt.Sprintf("liquid %s: rho=%.4g kg/m^3, mu=%.4g Pa*s, sigma=%.4g N/m",
		l.Name, l.Density, l.Viscosity, l.SurfaceTension)
}
