package fluid

import "testing"

func TestLiquidValidate(t *testing.T) {
	good := Liquid{Name: "w", Density: 998, Viscosity: 1e-3, SurfaceTension: 0.0728}
	if err := good.Validate(); err != nil {
		t.Errorf("expected valid liquid, got error %v", err)
	}

	bad := []Liquid{
		{Name: "rho0", Density: 0, Viscosity: 1e-3, SurfaceTension: 0.07},
		{Name: "mu0", Density: 998, Viscosity: 0, SurfaceTension: 0.07},
		{Name: "sig0", Density: 998, Viscosity: 1e-3, SurfaceTension: 0},
		{Name: "neg", Density: -5, Viscosity: 1e-3, SurfaceTension: 0.07},
	}
	for _, l := range bad {
		if err := l.Validate(); err == nil {
			t.Errorf("expected error for liquid %q, got nil", l.Name)
		}
	}
}

func TestValidatePressureDrop(t *testing.T) {
	if err := ValidatePressureDrop(0); err == nil {
		t.Errorf("expected error for zero pressure drop")
	}
	if err := ValidatePressureDrop(-1); err == nil {
		t.Errorf("expected error for negative pressure drop")
	}
	if err := ValidatePressureDrop(1000); err != nil {
		t.Errorf("expected no error for positive pressure drop, got %v", err)
	}
}

func TestValidateOrifice(t *testing.T) {
	if err := ValidateOrifice(0); err == nil {
		t.Errorf("expected error for zero diameter")
	}
	if err := ValidateOrifice(-0.001); err == nil {
		t.Errorf("expected error for negative diameter")
	}
	if err := ValidateOrifice(0.0005); err != nil {
		t.Errorf("expected no error for positive diameter, got %v", err)
	}
}

func TestUnitConversions(t *testing.T) {
	if got := BarToPa(1); got != 1e5 {
		t.Errorf("BarToPa(1) = %v, want 1e5", got)
	}
	if got := MMToM(0.5); got != 0.0005 {
		t.Errorf("MMToM(0.5) = %v, want 5e-4", got)
	}
	if got := UMToM(1); got != 1e-6 {
		t.Errorf("UMToM(1) = %v, want 1e-6", got)
	}
	if got := CPToPas(1); got != 1e-3 {
		t.Errorf("CPToPas(1) = %v, want 1e-3", got)
	}
}

func TestMixtureBlend(t *testing.T) {
	a := Liquid{Name: "a", Density: 1000, Viscosity: 1e-3, SurfaceTension: 0.07}
	b := Liquid{Name: "b", Density: 800, Viscosity: 2e-3, SurfaceTension: 0.03}
	m := NewMixture(a, b, 0.5)
	blend, err := m.Blend()
	if err != nil {
		t.Fatalf("blend failed: %v", err)
	}
	if blend.Density != 900 {
		t.Errorf("blended density = %v, want 900", blend.Density)
	}
	if blend.Viscosity != 1.5e-3 {
		t.Errorf("blended viscosity = %v, want 1.5e-3", blend.Viscosity)
	}
}

func TestReferenceWater(t *testing.T) {
	w := ReferenceWater()
	if !w.IsWaterLike() {
		t.Errorf("ReferenceWater should be water-like")
	}
	if err := w.Validate(); err != nil {
		t.Errorf("ReferenceWater should validate, got %v", err)
	}
}
