package atom

import "math"

const (
	CoefficientA  float64 = 0.48
	CoefficientB  float64 = 0.80
	ExponentN     float64 = 1.00
	WeberExponent float64 = -0.4
)

type Coefficients struct {
	A float64
	B float64
	N float64
	W float64
}

func DefaultCoefficients() Coefficients {
	return Coefficients{
		A: CoefficientA,
		B: CoefficientB,
		N: ExponentN,
		W: WeberExponent,
	}
}

func RatioD32OverD(we, oh float64, c Coefficients) float64 {
	weberFactor := powSafe(we, c.W)
	viscousFactor := 1 + c.B*oh
	viscousFactor = math.Pow(viscousFactor, c.N)
	return c.A * weberFactor * viscousFactor
}

func powSafe(base, exp float64) float64 {
	if base <= 0 {
		return 0
	}
	return math.Pow(base, exp)
}
