package atom

import "atom-smd/internal/fluid"

// ExampleInputs returns a handful of representative operating points used by
// the documentation and the examples. Each is already in SI and valid.
func ExampleInputs() []Input {
	water := fluid.ReferenceWater()
	return []Input{
		{
			// small water orifice, 2 bar
			Liquid:       water,
			PressureDrop: fluid.BarToPa(2),
			Diameter:     fluid.MMToM(0.5),
		},
		{
			// larger water orifice, 4 bar
			Liquid:       water,
			PressureDrop: fluid.BarToPa(4),
			Diameter:     fluid.MMToM(1.0),
		},
		{
			// ethanol, 1.5 bar
			Liquid:       fluid.Liquid{Name: "ethanol", Density: 789, Viscosity: 1.2e-3, SurfaceTension: 0.0223},
			PressureDrop: fluid.BarToPa(1.5),
			Diameter:     fluid.MMToM(0.4),
		},
	}
}

// WaterNominal returns the nominal water operating point matching the shipped
// example/water-orifice.json (0.5 mm orifice, 2 bar).
func WaterNominal() Input {
	return Input{
		Liquid:       fluid.ReferenceWater(),
		PressureDrop: fluid.BarToPa(2),
		Diameter:     fluid.MMToM(0.5),
	}
}
