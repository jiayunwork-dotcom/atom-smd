package atom

import (
	"fmt"
	"math"

	"atom-smd/internal/fluid"
)

type Contrast struct {
	Left  Result
	Right Result
}

type ContrastReport struct {
	DeltaD32UM       float64
	RelativeD32      float64
	DeltaWeber       float64
	DeltaOhnesorge   float64
	DeltaVelocity    float64
	DeltaReynolds    float64
	RegimeLeft       string
	RegimeRight      string
	RegimeChanged    bool
	ConsistencyLeft  error
	ConsistencyRight error
}

func Compare(left, right Input) (ContrastReport, error) {
	lr, err := Solve(left)
	if err != nil {
		return ContrastReport{}, fmt.Errorf("contrast left: %w", err)
	}
	rr, err := Solve(right)
	if err != nil {
		return ContrastReport{}, fmt.Errorf("contrast right: %w", err)
	}
	return Contrast{Left: lr, Right: rr}.Report(left.Liquid, right.Liquid)
}

func (c Contrast) Report(leftLiq, rightLiq fluid.Liquid) (ContrastReport, error) {
	r := ContrastReport{
		DeltaD32UM:     (c.Right.D32 - c.Left.D32) * 1e6,
		DeltaWeber:     c.Right.Weber - c.Left.Weber,
		DeltaOhnesorge: c.Right.Ohnesorge - c.Left.Ohnesorge,
		DeltaVelocity:  c.Right.Velocity - c.Left.Velocity,
		DeltaReynolds:  c.Right.Reynolds - c.Left.Reynolds,
		RegimeLeft:     Classify(c.Left.Weber).String(),
		RegimeRight:    Classify(c.Right.Weber).String(),
	}
	if c.Left.D32 != 0 {
		r.RelativeD32 = c.Right.D32/c.Left.D32 - 1
	}
	r.RegimeChanged = r.RegimeLeft != r.RegimeRight
	r.ConsistencyLeft = Consistency{Liquid: leftLiq, Result: c.Left}.Check()
	r.ConsistencyRight = Consistency{Liquid: rightLiq, Result: c.Right}.Check()
	return r, nil
}

func (r ContrastReport) OK() bool {
	return r.ConsistencyLeft == nil && r.ConsistencyRight == nil
}

func (r ContrastReport) String() string {
	s := fmt.Sprintf("contrast D32 delta=%.3f um (rel=%.4g)\n", r.DeltaD32UM, r.RelativeD32)
	s += fmt.Sprintf("  We delta=%.4g  Oh delta=%.4g  v delta=%.4g m/s\n",
		r.DeltaWeber, r.DeltaOhnesorge, r.DeltaVelocity)
	s += fmt.Sprintf("  regime %s -> %s (changed=%v)\n", r.RegimeLeft, r.RegimeRight, r.RegimeChanged)
	if r.ConsistencyLeft != nil {
		s += fmt.Sprintf("  left consistency: %v\n", r.ConsistencyLeft)
	}
	if r.ConsistencyRight != nil {
		s += fmt.Sprintf("  right consistency: %v\n", r.ConsistencyRight)
	}
	return s
}

func (r ContrastReport) DominantDriver() string {
	absWe := math.Abs(r.DeltaWeber)
	absOh := math.Abs(r.DeltaOhnesorge)
	absV := math.Abs(r.DeltaVelocity)
	switch {
	case absWe >= absOh && absWe >= absV:
		return "weber"
	case absOh >= absV:
		return "ohnesorge"
	default:
		return "velocity"
	}
}
