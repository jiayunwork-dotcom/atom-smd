package atom

import "math"

type PredictedBounds struct {
	Low  float64
	High float64
}

func Bounds(diameter, oh float64) PredictedBounds {
	dFine := RatioD32OverD(1e4, oh, DefaultCoefficients()) * diameter
	dCoarse := RatioD32OverD(10, oh, DefaultCoefficients()) * diameter
	return PredictedBounds{Low: dFine, High: dCoarse}
}

func (b PredictedBounds) Mid() float64 {
	return math.Sqrt(b.Low * b.High)
}

func (b PredictedBounds) Contains(d float64) bool {
	return d >= b.Low && d <= b.High
}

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
