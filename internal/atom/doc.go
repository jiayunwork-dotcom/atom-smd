// Package atom implements the pressure-atomization Sauter mean diameter
// kernel.
//
// Physics summary
//
// A pressure atomizer forces liquid through a small orifice against a pressure
// drop. The exit velocity follows from Bernoulli:
//
//	v = sqrt(2 * deltaP / rho)
//
// Two dimensionless numbers describe the break-up:
//
//	Weber     We = rho * v^2 * d / sigma
//	Ohnesorge Oh = mu / sqrt(rho * sigma * d)
//
// The Sauter mean diameter (the diameter of a sphere with the same volume to
// surface area ratio as the whole spray) is correlated by the Lefebvre form
//
//	D32 / d = A * We^{-0.4} * (1 + B*Oh)^n
//
// with the coefficients A, B and n pinned as package constants. The exponent
// -0.4 on We is the reason a larger pressure drop (hence larger We) yields a
// finer spray, while a larger surface tension (smaller We) yields a coarser
// spray. The orifice diameter appears both explicitly and through We and Oh,
// and the calibrated exponents make D32 grow with d.
//
// Validity envelope
//
// The correlation is an empirical fit for pressure atomizers operating with
// Newtonian liquids and a single circular orifice. It is not a sprayer shop,
// not a Stokes settling model (that is a different package) and not a cyclone
// cut-size model. Terminal velocity and cut-size diameters are intentionally
// out of scope.
package atom
