package fluid

// Catalog returns a small set of named liquids keyed by lower-case identifier.
// These are constants at 20 C and are intended as convenient presets for the
// example files. Production users normally pass their own measured values.
func Catalog() map[string]Liquid {
	return map[string]Liquid{
		"water": {
			Name:           "water",
			Density:        998.0,
			Viscosity:      1.002e-3,
			SurfaceTension: 0.0728,
		},
		"ethanol": {
			Name:           "ethanol",
			Density:        789.0,
			Viscosity:      1.20e-3,
			SurfaceTension: 0.0223,
		},
		"gasoline": {
			Name:           "gasoline",
			Density:        737.0,
			Viscosity:      0.55e-3,
			SurfaceTension: 0.0220,
		},
		"diesel": {
			Name:           "diesel",
			Density:        832.0,
			Viscosity:      2.30e-3,
			SurfaceTension: 0.0300,
		},
		"oil-heavy": {
			Name:           "oil-heavy",
			Density:        900.0,
			Viscosity:      50.0e-3,
			SurfaceTension: 0.0280,
		},
	}
}

// Lookup resolves a named liquid from the catalog. When the name is unknown
// the second return value is false and a zero Liquid is returned.
func Lookup(name string) (Liquid, bool) {
	c := Catalog()
	l, ok := c[name]
	if !ok {
		return Liquid{}, false
	}
	return l, true
}

// PropertyKey enumerates the three transport fields of a Liquid so that
// generic helpers (e.g. sensitivity sweeps) can refer to them by name.
type PropertyKey int

const (
	// KeyDensity selects the density field.
	KeyDensity PropertyKey = iota
	// KeyViscosity selects the dynamic viscosity field.
	KeyViscosity
	// KeySurfaceTension selects the surface tension field.
	KeySurfaceTension
)

// field returns a pointer to the selected field so callers can scale it.
func (l *Liquid) field(k PropertyKey) *float64 {
	switch k {
	case KeyDensity:
		return &l.Density
	case KeyViscosity:
		return &l.Viscosity
	case KeySurfaceTension:
		return &l.SurfaceTension
	default:
		return nil
	}
}

// Scale multiplies the selected property by factor and returns the new value.
// It is used to build the cross-check families (e.g. sigma x2) without
// mutating caller state.
func (l *Liquid) Scale(k PropertyKey, factor float64) float64 {
	p := l.field(k)
	if p == nil {
		return 0
	}
	*p *= factor
	return *p
}
