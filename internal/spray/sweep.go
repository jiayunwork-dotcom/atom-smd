package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

// Sweep folds a single parameter and returns the D32 series. It is used by the
// report to show monotonic behaviour without duplicating the kernel math.
type Sweep struct {
	Base  Input
	Key   SweepKey
	Steps []float64 // multipliers (or absolute via Mode)
	Mode  SweepMode
}

// SweepKey selects which parameter varies.
type SweepKey int

const (
	// SweepPressureDrop varies the pressure drop.
	SweepPressureDrop SweepKey = iota
	// SweepDiameter varies the orifice diameter.
	SweepDiameter
	// SweepSurfaceTension varies the surface tension.
	SweepSurfaceTension
)

// SweepMode selects whether Steps are multipliers or absolute values.
type SweepMode int

const (
	// SweepMultiplier means each step multiplies the base value.
	SweepMultiplier SweepMode = iota
	// SweepAbsolute means each step is the absolute value.
	SweepAbsolute
)

// Point is one element of a sweep series.
type Point struct {
	Value float64
	D32   float64
	We    float64
}

// Run evaluates the sweep. It returns an error if any member is invalid.
func (s Sweep) Run() ([]Point, error) {
	out := make([]Point, 0, len(s.Steps))
	for _, step := range s.Steps {
		in := s.Base
		switch s.Key {
		case SweepPressureDrop:
			if s.Mode == SweepAbsolute {
				in.PressureDrop = step
			} else {
				in.PressureDrop *= step
			}
		case SweepDiameter:
			if s.Mode == SweepAbsolute {
				in.Diameter = step
			} else {
				in.Diameter *= step
			}
		case SweepSurfaceTension:
			if s.Mode == SweepAbsolute {
				in.Liquid.SurfaceTension = step
			} else {
				in.Liquid.SurfaceTension *= step
			}
		}
		r, err := atom.Solve(in)
		if err != nil {
			return nil, fmt.Errorf("step %.6g: %w", step, err)
		}
		out = append(out, Point{Value: step, D32: r.D32, We: r.Weber})
	}
	return out, nil
}
