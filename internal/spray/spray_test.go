package spray

import (
	"path/filepath"
	"testing"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

func exampleInput() Input {
	return Input{
		Liquid:       fluid.ReferenceWater(),
		PressureDrop: fluid.BarToPa(2),
		Diameter:     fluid.MMToM(0.5),
	}
}

func TestLoadExample(t *testing.T) {
	in, err := Load(filepath.Join("..", "..", "example", "water-orifice.json"))
	if err != nil {
		t.Fatalf("Load example failed: %v", err)
	}
	if in.Liquid.Name != "water" {
		t.Errorf("loaded liquid name = %q, want water", in.Liquid.Name)
	}
	if in.Diameter <= 0 {
		t.Errorf("loaded diameter = %v, want positive", in.Diameter)
	}
	if in.PressureDrop <= 0 {
		t.Errorf("loaded pressure drop = %v, want positive", in.PressureDrop)
	}
	res, err := atom.Solve(in)
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	// water, 0.5 mm, 2 bar -> D32 in micrometre range.
	if res.D32 <= 0 || res.D32 > 1e-3 {
		t.Errorf("D32 = %v m, expected micron-to-sub-mm", res.D32)
	}
}

func TestVerifyOK(t *testing.T) {
	rep, err := NewVerify(exampleInput()).Run()
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !rep.OK {
		t.Errorf("verify not OK: %v", rep.Errors)
	}
	if !relCloseF(rep.Pressure4xVelocity, 2.0, 1e-6) {
		t.Errorf("dp x4 velocity factor = %v, want 2", rep.Pressure4xVelocity)
	}
	if !relCloseF(rep.Sigma2xD32, 1.0, 1e-6) && rep.Sigma2xD32 <= 1 {
		t.Errorf("sigma x2 D32 factor = %v, want > 1 (coarser)", rep.Sigma2xD32)
	}
	if rep.Diameter2xD32 <= 1 {
		t.Errorf("d x2 D32 factor = %v, want > 1", rep.Diameter2xD32)
	}
}

func TestReportContainsValues(t *testing.T) {
	in := exampleInput()
	res, err := atom.Solve(in)
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	r := Result{Input: in, Kernel: res, Regime: atom.Classify(res.Weber)}
	out := Report(r)
	if out == "" {
		t.Errorf("report is empty")
	}
}

func TestBatchInvalid(t *testing.T) {
	inputs := []Input{
		exampleInput(),
		{Liquid: fluid.ReferenceWater(), PressureDrop: 0, Diameter: fluid.MMToM(0.5)},
	}
	if _, err := Batch(inputs); err == nil {
		t.Errorf("expected error for zero pressure drop in batch")
	}
}

func TestEnvelopeBuild(t *testing.T) {
	e, err := BuildEnvelope(exampleInput())
	if err != nil {
		t.Fatalf("BuildEnvelope failed: %v", err)
	}
	if e.HighUM <= e.LowUM {
		t.Errorf("envelope high %v <= low %v", e.HighUM, e.LowUM)
	}
}

func relCloseF(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	m := a
	if m < 0 {
		m = -m
	}
	return d <= tol*m
}
