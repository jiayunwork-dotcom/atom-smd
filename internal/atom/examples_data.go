package atom

import "atom-smd/internal/fluid"

func ExampleInputs() []Input {
	water := fluid.ReferenceWater()
	return []Input{
		{
			Liquid:       water,
			PressureDrop: fluid.BarToPa(2),
			Diameter:     fluid.MMToM(0.5),
		},
		{
			Liquid:       water,
			PressureDrop: fluid.BarToPa(4),
			Diameter:     fluid.MMToM(1.0),
		},
		{
			Liquid:       fluid.Liquid{Name: "ethanol", Density: 789, Viscosity: 1.2e-3, SurfaceTension: 0.0223},
			PressureDrop: fluid.BarToPa(1.5),
			Diameter:     fluid.MMToM(0.4),
		},
	}
}

func WaterNominal() Input {
	return Input{
		Liquid:       fluid.ReferenceWater(),
		PressureDrop: fluid.BarToPa(2),
		Diameter:     fluid.MMToM(0.5),
	}
}
