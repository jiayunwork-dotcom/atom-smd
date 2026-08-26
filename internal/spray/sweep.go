package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

type Sweep struct {
	Base  Input
	Key   SweepKey
	Steps []float64
	Mode  SweepMode
}

type SweepKey int

const (
	SweepPressureDrop SweepKey = iota
	SweepDiameter
	SweepSurfaceTension
)

type SweepMode int

const (
	SweepMultiplier SweepMode = iota
	SweepAbsolute
)

type Point struct {
	Value float64
	D32   float64
	We    float64
}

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
