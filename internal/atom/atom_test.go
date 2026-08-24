package atom

import (
	"math"
	"testing"

	"atom-smd/internal/fluid"
)

func waterInput(dpBar, dMM float64) Input {
	return Input{
		Liquid:       fluid.ReferenceWater(),
		PressureDrop: fluid.BarToPa(dpBar),
		Diameter:     fluid.MMToM(dMM),
	}
}

func TestVelocitySqrt(t *testing.T) {
	// v = sqrt(2*dp/rho); quadrupling dp must double v and keep sqrt relation.
	v1, err := Velocity(fluid.BarToPa(1), 1000)
	if err != nil {
		t.Fatalf("Velocity error: %v", err)
	}
	v4, err := Velocity(fluid.BarToPa(4), 1000)
	if err != nil {
		t.Fatalf("Velocity error: %v", err)
	}
	if !relClose(v4/v1, 2.0, 1e-9) {
		t.Errorf("velocity factor for dp x4 = %v, want 2", v4/v1)
	}
	// v must scale as sqrt(dp), not linearly.
	if relClose(v4/v1, 4.0, 1e-9) {
		t.Errorf("velocity scaled linearly with dp, but should scale as sqrt")
	}
}

func TestWeberFromInputs(t *testing.T) {
	we, err := WeberFromInputs(1000, fluid.BarToPa(2), fluid.MMToM(1), 0.0728)
	if err != nil {
		t.Fatalf("Weber error: %v", err)
	}
	v, _ := Velocity(fluid.BarToPa(2), 1000)
	want := 1000 * v * v * fluid.MMToM(1) / 0.0728
	if !relClose(we, want, 1e-9) {
		t.Errorf("Weber = %v, want %v", we, want)
	}
	// doubling sigma must halve We.
	we2, err := WeberFromInputs(1000, fluid.BarToPa(2), fluid.MMToM(1), 0.1456)
	if err != nil {
		t.Fatalf("Weber error: %v", err)
	}
	if !relClose(we2/we, 0.5, 1e-9) {
		t.Errorf("Weber sigma x2 factor = %v, want 0.5", we2/we)
	}
}

func TestD32WaterNominal(t *testing.T) {
	d32, err := D32(998, 1.002e-3, 0.0728, fluid.BarToPa(2), fluid.MMToM(0.5))
	if err != nil {
		t.Fatalf("D32 error: %v", err)
	}
	// expect tens of micrometres, not centimetres.
	if d32 <= 0 || d32 > 1e-3 {
		t.Errorf("D32 = %v m, expected micron-to-sub-mm range", d32)
	}
	c := DefaultCoefficients()
	v, _ := Velocity(fluid.BarToPa(2), 998)
	we, _ := WeberNumber(998, v, fluid.MMToM(0.5), 0.0728)
	oh, _ := OhnesorgeNumber(1.002e-3, 998, 0.0728, fluid.MMToM(0.5))
	want := RatioD32OverD(we, oh, c) * fluid.MMToM(0.5)
	if !relClose(d32, want, 1e-9) {
		t.Errorf("D32 = %v, want %v", d32, want)
	}
}

func TestD32PressureFourfold(t *testing.T) {
	base := waterInput(1, 0.5)
	r1, err := Solve(base)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	hi := base
	hi.PressureDrop *= 4
	r4, err := Solve(hi)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	if !relClose(r4.Velocity/r1.Velocity, 2.0, 1e-9) {
		t.Errorf("velocity factor = %v, want 2", r4.Velocity/r1.Velocity)
	}
	if !relClose(r4.Weber/r1.Weber, 4.0, 1e-9) {
		t.Errorf("Weber factor = %v, want 4", r4.Weber/r1.Weber)
	}
	if r4.D32 >= r1.D32 {
		t.Errorf("D32 did not decrease: base=%v fourfold=%v", r1.D32, r4.D32)
	}
}

func TestD32SurfaceTensionDouble(t *testing.T) {
	base := waterInput(2, 0.5)
	r1, err := Solve(base)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	hi := base
	hi.Liquid.SurfaceTension *= 2
	r2, err := Solve(hi)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	if !relClose(r2.Weber/r1.Weber, 0.5, 1e-9) {
		t.Errorf("Weber factor = %v, want 0.5", r2.Weber/r1.Weber)
	}
	if r2.D32 <= r1.D32 {
		t.Errorf("D32 did not coarsen: base=%v doubled=%v", r1.D32, r2.D32)
	}
}

func TestD32DiameterDouble(t *testing.T) {
	base := waterInput(2, 0.5)
	r1, err := Solve(base)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	hi := base
	hi.Diameter *= 2
	r2, err := Solve(hi)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	if r2.D32 <= r1.D32 {
		t.Errorf("D32 did not increase with diameter: base=%v doubled=%v", r1.D32, r2.D32)
	}
}

func TestD32ZeroPressureDrop(t *testing.T) {
	_, err := D32(998, 1.002e-3, 0.0728, 0, fluid.MMToM(0.5))
	if err == nil {
		t.Errorf("expected error for zero pressure drop")
	}
}

func TestDeriveSigns(t *testing.T) {
	d, err := Derive(waterInput(2, 0.5))
	if err != nil {
		t.Fatalf("Derive error: %v", err)
	}
	if d.WrtPressureDrop >= 0 {
		t.Errorf("d ln D32 / d ln dp should be negative, got %v", d.WrtPressureDrop)
	}
	if d.WrtSurfaceTension <= 0 {
		t.Errorf("d ln D32 / d ln sigma should be positive, got %v", d.WrtSurfaceTension)
	}
	if d.WrtDiameter <= 0 {
		t.Errorf("d ln D32 / d ln d should be positive, got %v", d.WrtDiameter)
	}
}

func TestConsistencyCheck(t *testing.T) {
	r, err := Solve(waterInput(2, 0.5))
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	c := Consistency{Liquid: fluid.ReferenceWater(), Result: r}
	if err := c.Check(); err != nil {
		t.Errorf("consistency check failed: %v", err)
	}
}

func TestBoundsEnvelope(t *testing.T) {
	b := Bounds(fluid.MMToM(0.5), 0.005)
	if b.Low >= b.High {
		t.Errorf("bounds low %v >= high %v", b.Low, b.High)
	}
	if !b.Contains(b.Mid()) {
		t.Errorf("mid %v not contained in bounds", b.Mid())
	}
}

func relCloseTest(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol*math.Max(math.Abs(a), math.Abs(b))
}

var _ = relCloseTest
