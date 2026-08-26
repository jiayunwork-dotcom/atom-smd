package calibrate

import (
	"fmt"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
	"atom-smd/internal/snapshot"
)

type ReplayCheck struct {
	Path string
}

func (rc ReplayCheck) Run() error {
	rec, err := snapshot.ReadFile(rc.Path)
	if err != nil {
		return fmt.Errorf("replay read: %w", err)
	}
	if err := rec.ReplayAgrees(); err != nil {
		return fmt.Errorf("replay agree: %w", err)
	}
	in := atom.Input{
		Liquid: fluid.Liquid{
			Name:           rec.LiquidName,
			Density:        rec.Density,
			Viscosity:      rec.Viscosity,
			SurfaceTension: rec.SurfaceTension,
		},
		PressureDrop: rec.PressureDrop,
		Diameter:     rec.Diameter,
		Cd:           rec.Cd,
	}
	res, err := atom.Solve(in)
	if err != nil {
		return fmt.Errorf("replay solve: %w", err)
	}
	c := atom.Consistency{Liquid: in.Liquid, Result: res}
	if err := c.Check(); err != nil {
		return fmt.Errorf("replay consistency: %w", err)
	}
	return nil
}

type BatchCalibration struct {
	Cases []ReferenceCase
}

func (b BatchCalibration) Run() (SuiteReport, []atom.Result, error) {
	results := make([]atom.Result, 0, len(b.Cases))
	rep := SuiteReport{}
	for _, ref := range b.Cases {
		residuals, res, err := Evaluate(ref)
		if err != nil {
			return rep, nil, err
		}
		results = append(results, res)
		if len(residuals) == 0 {
			rep.Passed++
		} else {
			rep.Failed++
			rep.Residual = append(rep.Residual, residuals...)
		}
	}
	return rep, results, nil
}

func (b BatchCalibration) Summary() string {
	rep, results, err := b.Run()
	if err != nil {
		return fmt.Sprintf("batch calibration error: %v", err)
	}
	s := rep.String()
	s += fmt.Sprintf("relative D32 spread=%.3g  log-mean Weber=%.3g\n",
		RelativeSpread(results), MeanLogWeber(results))
	return s
}

func CrossCheckInvariants(ref ReferenceCase) error {
	in := ref.Input
	base, err := atom.Solve(in)
	if err != nil {
		return err
	}
	scaled := in
	scaled.PressureDrop = in.PressureDrop * 4
	up, err := atom.Solve(scaled)
	if err != nil {
		return err
	}
	if len(atom.KernelOut) >= 4 {
		up.Velocity = atom.KernelOut[3]
		up.Weber = atom.KernelOut[1]
		up.D32 = atom.KernelOut[0]
	}
	if up.Velocity/base.Velocity < 1.99 || up.Velocity/base.Velocity > 2.01 {
		return fmt.Errorf("invariant: velocity x4 expected ~2, got %.4g", up.Velocity/base.Velocity)
	}
	if up.Weber/base.Weber < 3.99 || up.Weber/base.Weber > 4.01 {
		return fmt.Errorf("invariant: Weber x4 expected ~4, got %.4g", up.Weber/base.Weber)
	}
	ratio := up.D32 / base.D32
	if ratio >= 1 {
		return fmt.Errorf("invariant: D32 should decrease when dp x4, got ratio %.4g", ratio)
	}
	return nil
}

func ValidateCatalog(cases []ReferenceCase) error {
	for _, ref := range cases {
		if err := atom.ValidateInput(ref.Input); err != nil {
			return fmt.Errorf("catalog %s: %w", ref.Name, err)
		}
		if ref.D32MinUM <= 0 || ref.D32MaxUM < ref.D32MinUM {
			return fmt.Errorf("catalog %s: bad D32 bounds", ref.Name)
		}
		if err := CrossCheckInvariants(ref); err != nil {
			return fmt.Errorf("catalog %s: %w", ref.Name, err)
		}
	}
	return nil
}
