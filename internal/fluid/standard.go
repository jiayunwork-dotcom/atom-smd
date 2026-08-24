package fluid

// Standard references at 20 C, expressed in SI, used by documentation and
// sanity bounds. Each entry is a fully validated Liquid so they can be fed
// straight into the kernel.
func standardReferences() []Liquid {
	return []Liquid{
		{Name: "water-20C", Density: 998.2, Viscosity: 1.002e-3, SurfaceTension: 0.0728},
		{Name: "ethanol-20C", Density: 789.3, Viscosity: 1.20e-3, SurfaceTension: 0.0223},
		{Name: "acetone-20C", Density: 790.0, Viscosity: 0.32e-3, SurfaceTension: 0.0237},
		{Name: "glycerol-20C", Density: 1261.0, Viscosity: 1.412, SurfaceTension: 0.0634},
	}
}

// ReferenceByName returns a standard reference liquid by exact name.
func ReferenceByName(name string) (Liquid, bool) {
	for _, l := range standardReferences() {
		if l.Name == name {
			return l, true
		}
	}
	return Liquid{}, false
}

// IsValid reports whether the liquid passes the admissibility check.
func (l Liquid) IsValid() bool {
	return l.Validate() == nil
}

// RatioTo returns the density ratio of this liquid to another, used by some
// relative spray comparisons.
func (l Liquid) RatioTo(other Liquid) float64 {
	if other.Density == 0 {
		return 0
	}
	return l.Density / other.Density
}
