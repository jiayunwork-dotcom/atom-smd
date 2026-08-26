package atom

import (
	"fmt"
	"math"
)

type GridSpec struct {
	Base          Input
	PressureMin   float64
	PressureMax   float64
	PressureSteps int
	DiameterMin   float64
	DiameterMax   float64
	DiameterSteps int
}

type GridPoint struct {
	PressureDrop float64
	Diameter     float64
	Result       Result
}

type Grid struct {
	Points []GridPoint
}

func (g GridSpec) Validate() error {
	if g.PressureSteps < 1 || g.DiameterSteps < 1 {
		return fmt.Errorf("grid: step counts must be positive")
	}
	if g.PressureMin <= 0 || g.PressureMax <= 0 || g.PressureMin > g.PressureMax {
		return fmt.Errorf("grid: invalid pressure range")
	}
	if g.DiameterMin <= 0 || g.DiameterMax <= 0 || g.DiameterMin > g.DiameterMax {
		return fmt.Errorf("grid: invalid diameter range")
	}
	if err := ValidateInput(g.Base); err != nil {
		return fmt.Errorf("grid: %w", err)
	}
	return nil
}

func linspace(min, max float64, n int) []float64 {
	if n == 1 {
		return []float64{min}
	}
	out := make([]float64, n)
	step := (max - min) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = min + float64(i)*step
	}
	return out
}

func (g GridSpec) Build() (Grid, error) {
	if err := g.Validate(); err != nil {
		return Grid{}, err
	}
	pressures := linspace(g.PressureMin, g.PressureMax, g.PressureSteps)
	diameters := linspace(g.DiameterMin, g.DiameterMax, g.DiameterSteps)
	points := make([]GridPoint, 0, len(pressures)*len(diameters))
	for _, dp := range pressures {
		for _, d := range diameters {
			in := g.Base
			in.PressureDrop = dp
			in.Diameter = d
			res, err := Solve(in)
			if err != nil {
				return Grid{}, fmt.Errorf("grid at dp=%g d=%g: %w", dp, d, err)
			}
			points = append(points, GridPoint{
				PressureDrop: dp,
				Diameter:     d,
				Result:       res,
			})
		}
	}
	return Grid{Points: points}, nil
}

func (gr Grid) MinMaxD32() (min, max float64) {
	if len(gr.Points) == 0 {
		return 0, 0
	}
	min = gr.Points[0].Result.D32
	max = min
	for _, p := range gr.Points[1:] {
		d := p.Result.D32
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}
	}
	return min, max
}

func (gr Grid) FinenessRatio() float64 {
	lo, hi := gr.MinMaxD32()
	if lo <= 0 {
		return 0
	}
	return hi / lo
}

func (gr Grid) MonotonicInPressure(tol float64) error {
	if tol <= 0 {
		tol = 1e-9
	}
	byD := map[float64][]GridPoint{}
	for _, p := range gr.Points {
		byD[p.Diameter] = append(byD[p.Diameter], p)
	}
	for d, row := range byD {
		if len(row) < 2 {
			continue
		}
		for i := 1; i < len(row); i++ {
			prev := row[i-1]
			cur := row[i]
			if cur.PressureDrop <= prev.PressureDrop {
				continue
			}
			if cur.Result.D32 > prev.Result.D32*(1+tol) {
				return fmt.Errorf("grid: D32 not decreasing with pressure at d=%g", d)
			}
		}
	}
	return nil
}

func (gr Grid) LogMeanWeber() float64 {
	if len(gr.Points) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range gr.Points {
		sum += math.Log(p.Result.Weber)
	}
	return math.Exp(sum / float64(len(gr.Points)))
}
