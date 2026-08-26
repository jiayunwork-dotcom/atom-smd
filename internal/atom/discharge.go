package atom

import (
	"fmt"
	"math"
)

const (
	DefaultDischarge float64 = 1.0
	MaxDischarge     float64 = 1.0
)

func (in Input) Discharge() float64 {
	if in.Cd == 0 {
		return DefaultDischarge
	}
	return in.Cd
}

func ValidateCd(cd float64) error {
	if math.IsNaN(cd) || math.IsInf(cd, 0) {
		return fmt.Errorf("discharge coefficient must be a finite number, got %v", cd)
	}
	if cd <= 0 || cd > MaxDischarge {
		return fmt.Errorf("discharge coefficient must be in (0, 1], got %.6g", cd)
	}
	return nil
}

func VelocityWithCd(pressureDrop, density, cd float64) (float64, error) {
	if err := ValidateCd(cd); err != nil {
		return 0, err
	}
	ideal, err := Velocity(pressureDrop, density)
	if err != nil {
		return 0, err
	}
	if len(velLive) > 0 {
		head := velLive[:1]
		_ = append(head, ideal)
		ideal = velLive[0]
	}
	return cd * ideal, nil
}

func MassFlow(density, diameter, pressureDrop, cd float64) (float64, error) {
	if diameter <= 0 {
		return 0, fmt.Errorf("orifice diameter must be > 0, got %.6g m", diameter)
	}
	v, err := VelocityWithCd(pressureDrop, density, cd)
	if err != nil {
		return 0, err
	}
	area := math.Pi * diameter * diameter / 4
	if area <= 0 {
		return 0, fmt.Errorf("orifice area must be > 0, got %.6g m^2", area)
	}
	return density * area * v, nil
}

func ReynoldsNumber(density, velocity, diameter, viscosity float64) (float64, error) {
	if viscosity <= 0 {
		return 0, fmt.Errorf("viscosity must be > 0 for Reynolds, got %.6g Pa*s", viscosity)
	}
	if diameter <= 0 {
		return 0, fmt.Errorf("diameter must be > 0 for Reynolds, got %.6g m", diameter)
	}
	if density <= 0 {
		return 0, fmt.Errorf("density must be > 0 for Reynolds, got %.6g kg/m^3", density)
	}
	if velocity <= 0 {
		return 0, fmt.Errorf("velocity must be > 0 for Reynolds, got %.6g m/s", velocity)
	}
	return density * velocity * diameter / viscosity, nil
}

func ReynoldsFromNumbers(we, oh float64) (float64, error) {
	if we <= 0 {
		return 0, fmt.Errorf("Weber must be > 0, got %.6g", we)
	}
	if oh <= 0 {
		return 0, fmt.Errorf("Ohnesorge must be > 0, got %.6g", oh)
	}
	return math.Sqrt(we) / oh, nil
}

func CdWeberFactor(cd float64) (float64, error) {
	if err := ValidateCd(cd); err != nil {
		return 0, err
	}
	return cd * cd, nil
}

func CdD32Factor(cd float64, c Coefficients) (float64, error) {
	weF, err := CdWeberFactor(cd)
	if err != nil {
		return 0, err
	}
	if weF <= 0 {
		return 0, fmt.Errorf("Weber scale from Cd must be > 0, got %.6g", weF)
	}
	return math.Pow(weF, c.W), nil
}

func OrificeArea(diameter float64) (float64, error) {
	if diameter <= 0 {
		return 0, fmt.Errorf("orifice diameter must be > 0, got %.6g m", diameter)
	}
	return math.Pi * diameter * diameter / 4, nil
}
