package calibrate

import (
	"fmt"
	"math"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

type ReferenceCase struct {
	Name           string
	Input          atom.Input
	D32MinUM       float64
	D32MaxUM       float64
	WeberMin       float64
	WeberMax       float64
	VelocityMin    float64
	VelocityMax    float64
	ExpectedRegime string
}

func DefaultCatalog() []ReferenceCase {
	water := fluid.ReferenceWater()
	return []ReferenceCase{
		{
			Name: "water-2bar-0p5mm",
			Input: atom.Input{
				Liquid:       water,
				PressureDrop: fluid.BarToPa(2),
				Diameter:     fluid.MMToM(0.5),
			},
			D32MinUM:       5,
			D32MaxUM:       80,
			WeberMin:       500,
			WeberMax:       8000,
			VelocityMin:    10,
			VelocityMax:    35,
			ExpectedRegime: "fine",
		},
		{
			Name: "water-1bar-1mm",
			Input: atom.Input{
				Liquid:       water,
				PressureDrop: fluid.BarToPa(1),
				Diameter:     fluid.MMToM(1.0),
			},
			D32MinUM:       20,
			D32MaxUM:       200,
			WeberMin:       100,
			WeberMax:       3000,
			VelocityMin:    5,
			VelocityMax:    25,
			ExpectedRegime: "fine",
		},
		{
			Name: "ethanol-1p5bar-0p4mm",
			Input: atom.Input{
				Liquid: fluid.Liquid{
					Name:           "ethanol",
					Density:        789,
					Viscosity:      1.2e-3,
					SurfaceTension: 0.0223,
				},
				PressureDrop: fluid.BarToPa(1.5),
				Diameter:     fluid.MMToM(0.4),
			},
			D32MinUM:       5,
			D32MaxUM:       120,
			WeberMin:       200,
			WeberMax:       6000,
			VelocityMin:    8,
			VelocityMax:    30,
			ExpectedRegime: "fine",
		},
	}
}

type Residual struct {
	CaseName string
	Field    string
	Got      float64
	WantMin  float64
	WantMax  float64
}

func (r Residual) Within() bool {
	return r.Got >= r.WantMin && r.Got <= r.WantMax
}

func (r Residual) Error() string {
	return fmt.Sprintf("%s %s=%.4g outside [%.4g, %.4g]", r.CaseName, r.Field, r.Got, r.WantMin, r.WantMax)
}

func Evaluate(ref ReferenceCase) ([]Residual, atom.Result, error) {
	res, err := atom.Solve(ref.Input)
	if err != nil {
		return nil, atom.Result{}, fmt.Errorf("calibrate %s: %w", ref.Name, err)
	}
	d32um := res.D32 * 1e6
	checks := []struct {
		field string
		got   float64
		min   float64
		max   float64
	}{
		{"D32_um", d32um, ref.D32MinUM, ref.D32MaxUM},
		{"Weber", res.Weber, ref.WeberMin, ref.WeberMax},
		{"velocity", res.Velocity, ref.VelocityMin, ref.VelocityMax},
	}
	var out []Residual
	for _, c := range checks {
		r := Residual{
			CaseName: ref.Name,
			Field:    c.field,
			Got:      c.got,
			WantMin:  c.min,
			WantMax:  c.max,
		}
		if !r.Within() {
			out = append(out, r)
		}
	}
	regime := atom.Classify(res.Weber).String()
	if ref.ExpectedRegime != "" && regime != ref.ExpectedRegime {
		out = append(out, Residual{
			CaseName: ref.Name,
			Field:    "regime=" + regime,
			Got:      1,
			WantMin:  0,
			WantMax:  0,
		})
	}
	return out, res, nil
}

type SuiteReport struct {
	Passed   int
	Failed   int
	Residual []Residual
}

func RunSuite(cases []ReferenceCase) (SuiteReport, error) {
	rep := SuiteReport{}
	for _, ref := range cases {
		residuals, _, err := Evaluate(ref)
		if err != nil {
			return rep, err
		}
		if len(residuals) == 0 {
			rep.Passed++
		} else {
			rep.Failed++
			rep.Residual = append(rep.Residual, residuals...)
		}
	}
	return rep, nil
}

func (s SuiteReport) OK() bool {
	return s.Failed == 0
}

func (s SuiteReport) String() string {
	msg := fmt.Sprintf("calibration suite: %d passed, %d failed\n", s.Passed, s.Failed)
	for _, r := range s.Residual {
		msg += "  " + r.Error() + "\n"
	}
	return msg
}

func RelativeSpread(results []atom.Result) float64 {
	if len(results) == 0 {
		return 0
	}
	minD := results[0].D32
	maxD := minD
	for _, r := range results[1:] {
		if r.D32 < minD {
			minD = r.D32
		}
		if r.D32 > maxD {
			maxD = r.D32
		}
	}
	if minD <= 0 {
		return 0
	}
	return maxD / minD
}

func MeanLogWeber(results []atom.Result) float64 {
	if len(results) == 0 {
		return 0
	}
	sum := 0.0
	for _, r := range results {
		sum += math.Log(r.Weber)
	}
	return math.Exp(sum / float64(len(results)))
}
