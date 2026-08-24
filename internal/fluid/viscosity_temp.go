package fluid

import "math"

// TemperatureCorrection estimates a liquid viscosity at a different temperature
// using an Arrhenius-style exponential law
//
//	mu(T) = mu0 * exp( Ea/R * (1/T - 1/T0) )
//
// with Ea/R supplied as a single activation constant. It is an approximation
// suitable only for demonstrating how a warmer liquid (lower viscosity) moves
// the Ohnesorge number and therefore the spray; it is not a substitute for
// measured data.
func TemperatureCorrection(base Liquid, mu0, activation, t0, t float64) Liquid {
	out := base.Clone()
	if activation == 0 || t0 == 0 || t == 0 {
		return out
	}
	factor := math.Exp(activation * (1/t - 1/t0))
	out.Viscosity = mu0 * factor
	return out
}

// ViscosityAt returns the viscosity of base at temperature t (kelvin) assuming
// the given reference viscosity mu0 at reference temperature t0 and an
// activation constant EaR.
func ViscosityAt(base Liquid, mu0, eaR, t0, t float64) float64 {
	if eaR == 0 || t0 == 0 || t == 0 {
		return base.Viscosity
	}
	return mu0 * math.Exp(eaR*(1/t-1/t0))
}

// RelaxationTime estimates the characteristic capillary/Ohnesorge relaxation
// scale sqrt(rho*sigma*d)/mu, the inverse of Ohnesorge. Larger values mean the
// liquid breaks up more readily.
func (l Liquid) RelaxationScale(diameter float64) float64 {
	inside := l.Density * l.SurfaceTension * diameter
	if inside <= 0 {
		return 0
	}
	return math.Sqrt(inside) / l.Viscosity
}
