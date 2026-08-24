package atom

import "math"

// PredictedBounds returns a coarse lower/upper envelope for D32 by evaluating
// the correlation at the low and high ends of the plausible Weber range for
// the given orifice. It is a convenience for reporting "expected order of
// magnitude" without running a full sweep.
type PredictedBounds struct {
	Low  float64
	High float64
}

// Bounds evaluates the correlation at We=10 (coarse end, large D32) and
// We=1e4 (fine end, small D32) while keeping the orifice diameter and a
// representative Ohnesorge number. Because D32 scales as We^{-0.4}, the
// coarse-Weber end yields the larger diameter; Low is therefore the smaller
// diameter (from high Weber).
func Bounds(diameter, oh float64) PredictedBounds {
	dFine := RatioD32OverD(1e4, oh, DefaultCoefficients()) * diameter
	dCoarse := RatioD32OverD(10, oh, DefaultCoefficients()) * diameter
	return PredictedBounds{Low: dFine, High: dCoarse}
}

// Mid returns the geometric mean of the bounds, a single representative value.
func (b PredictedBounds) Mid() float64 {
	return math.Sqrt(b.Low * b.High)
}

// Contains reports whether d lies within [Low, High].
func (b PredictedBounds) Contains(d float64) bool {
	return d >= b.Low && d <= b.High
}

// Diagnose explains, in words, which regime a result falls into and whether it
// is consistent with the expected envelope. It returns one of three labels.
func Diagnose(d32, diameter, oh float64) string {
	b := Bounds(diameter, oh)
	switch {
	case d32 < b.Low:
		return "finer than the low-Weber envelope"
	case d32 > b.High:
		return "coarser than the high-Weber envelope"
	default:
		return "within the expected envelope"
	}
}
