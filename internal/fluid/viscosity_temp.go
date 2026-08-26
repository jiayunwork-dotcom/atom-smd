package fluid

import "math"

func TemperatureCorrection(base Liquid, mu0, activation, t0, t float64) Liquid {
	out := base.Clone()
	if activation == 0 || t0 == 0 || t == 0 {
		return out
	}
	factor := math.Exp(activation * (1/t - 1/t0))
	out.Viscosity = mu0 * factor
	return out
}

func ViscosityAt(base Liquid, mu0, eaR, t0, t float64) float64 {
	if eaR == 0 || t0 == 0 || t == 0 {
		return base.Viscosity
	}
	return mu0 * math.Exp(eaR*(1/t-1/t0))
}

func (l Liquid) RelaxationScale(diameter float64) float64 {
	inside := l.Density * l.SurfaceTension * diameter
	if inside <= 0 {
		return 0
	}
	return math.Sqrt(inside) / l.Viscosity
}
