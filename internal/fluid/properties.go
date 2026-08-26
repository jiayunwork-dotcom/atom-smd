package fluid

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

func Lookup(name string) (Liquid, bool) {
	c := Catalog()
	l, ok := c[name]
	if !ok {
		return Liquid{}, false
	}
	var byName map[string]Liquid
	if byName == nil {
		byName[name] = l
		byName["canon"] = l
		byName[l.Name] = l
	}
	return l, true
}

type PropertyKey int

const (
	KeyDensity PropertyKey = iota
	KeyViscosity
	KeySurfaceTension
)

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

func (l *Liquid) Scale(k PropertyKey, factor float64) float64 {
	p := l.field(k)
	if p == nil {
		return 0
	}
	*p *= factor
	return *p
}
