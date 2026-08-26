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

func TestCdUnityRecoversSolve(t *testing.T) {
	base := waterInput(2, 0.5)
	r0, err := Solve(base)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	withOne := base
	withOne.Cd = 1
	r1, err := Solve(withOne)
	if err != nil {
		t.Fatalf("Solve Cd=1 error: %v", err)
	}
	if !relClose(r0.D32, r1.D32, 1e-12) {
		t.Errorf("Cd=1 D32 %v != omitted Cd D32 %v", r1.D32, r0.D32)
	}
	if !relClose(r0.Weber, r1.Weber, 1e-12) {
		t.Errorf("Cd=1 Weber %v != omitted Cd Weber %v", r1.Weber, r0.Weber)
	}
	if !relClose(r0.Velocity, r1.Velocity, 1e-12) {
		t.Errorf("Cd=1 velocity %v != omitted Cd velocity %v", r1.Velocity, r0.Velocity)
	}
}

func TestCdScalesWeberAndD32(t *testing.T) {
	base := waterInput(2, 0.5)
	r1, err := Solve(base)
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	cd := 0.72
	hi := base
	hi.Cd = cd
	rCd, err := Solve(hi)
	if err != nil {
		t.Fatalf("Solve with Cd error: %v", err)
	}
	weF, err := CdWeberFactor(cd)
	if err != nil {
		t.Fatalf("CdWeberFactor: %v", err)
	}
	d32F, err := CdD32Factor(cd, r1.Coefficients)
	if err != nil {
		t.Fatalf("CdD32Factor: %v", err)
	}
	if !relClose(rCd.Weber/r1.Weber, weF, 1e-9) {
		t.Errorf("Weber factor = %v, want Cd^2 = %v", rCd.Weber/r1.Weber, weF)
	}
	if !relClose(rCd.D32/r1.D32, d32F, 1e-9) {
		t.Errorf("D32 factor = %v, want Cd^(2W) = %v", rCd.D32/r1.D32, d32F)
	}
	if !relClose(rCd.Ohnesorge, r1.Ohnesorge, 1e-12) {
		t.Errorf("Ohnesorge must be independent of Cd: %v vs %v", rCd.Ohnesorge, r1.Ohnesorge)
	}
	c := Consistency{Liquid: hi.Liquid, Result: rCd}
	if err := c.Check(); err != nil {
		t.Errorf("Cd-corrected result must stay internally consistent: %v", err)
	}
}

func TestCdRejectedOutsideUnitInterval(t *testing.T) {
	base := waterInput(2, 0.5)
	for _, cd := range []float64{-0.1, 0, 1.01, 2} {
		if cd == 0 {
			continue
		}
		in := base
		in.Cd = cd
		if _, err := Solve(in); err == nil {
			t.Errorf("expected error for Cd=%v", cd)
		}
	}
	if err := ValidateCd(0); err == nil {
		t.Errorf("expected error for Cd=0")
	}
	if err := ValidateCd(1); err != nil {
		t.Errorf("Cd=1 must be accepted, got %v", err)
	}
}

func TestReynoldsAgreesWithWeberOh(t *testing.T) {
	r, err := Solve(waterInput(2, 0.5))
	if err != nil {
		t.Fatalf("Solve error: %v", err)
	}
	fromWO, err := ReynoldsFromNumbers(r.Weber, r.Ohnesorge)
	if err != nil {
		t.Fatalf("ReynoldsFromNumbers: %v", err)
	}
	if !relClose(r.Reynolds, fromWO, 1e-9) {
		t.Errorf("Reynolds from rho*v*d/mu = %v, from sqrt(We)/Oh = %v", r.Reynolds, fromWO)
	}
}

func relCloseTest(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol*math.Max(math.Abs(a), math.Abs(b))
}

var _ = relCloseTest
