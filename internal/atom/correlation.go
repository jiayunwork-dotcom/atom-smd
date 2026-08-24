package atom

import "math"

// Correlation coefficients for the Lefebvre Sauter mean diameter relation.
// These are pinned constants; changing them changes the calibrated droplet
// size. They are exported so the report and the README stay consistent, and
// so tests can assert the exact numerical behaviour.
const (
	// CoefficientA multiplies the Weber term.
	CoefficientA float64 = 0.48
	// CoefficientB multiplies the Ohnesorge term inside (1 + B*Oh).
	CoefficientB float64 = 0.80
	// ExponentN is the power on the (1 + B*Oh) group.
	ExponentN float64 = 1.00
	// WeberExponent is the power on We in the Lefebvre relation (-0.4).
	WeberExponent float64 = -0.4
)

// Coefficients bundles the four pinned constants for reporting and for
// callers that want to record the exact calibration used.
type Coefficients struct {
	A float64
	B float64
	N float64
	W float64
}

// DefaultCoefficients returns the pinned calibration.
func DefaultCoefficients() Coefficients {
	return Coefficients{
		A: CoefficientA,
		B: CoefficientB,
		N: ExponentN,
		W: WeberExponent,
	}
}

// RatioD32OverD evaluates the dimensionless left-hand side D32/d of the
// Lefebvre correlation for a given Weber and Ohnesorge number. It does not
// validate inputs; We and Oh are expected non-negative.
func RatioD32OverD(we, oh float64, c Coefficients) float64 {
	weberFactor := powSafe(we, c.W)
	viscousFactor := 1 + c.B*oh
	viscousFactor = math.Pow(viscousFactor, c.N)
	return c.A * weberFactor * viscousFactor
}

// powSafe computes base^exp but guards against base <= 0 for the negative
// Weber exponent, returning 0 so the caller can surface a validation error
// upstream rather than producing NaN.
func powSafe(base, exp float64) float64 {
	if base <= 0 {
		return 0
	}
	return math.Pow(base, exp)
}
