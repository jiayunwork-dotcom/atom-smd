// Package fluid models the liquid properties that drive the atomization
// kernel. A Liquid needs only three fields: density, dynamic viscosity and
// surface tension, all in SI. The package also provides unit conversions and a
// small catalog of named liquids used by the example inputs.
//
// Why only three fields
//
// The Sauter mean diameter correlation depends on rho, mu and sigma through the
// Weber and Ohnesorge numbers; it does not need thermal or rheological state
// beyond a single Newtonian viscosity. Keeping the model narrow makes the
// boundary checks (density, viscosity, surface tension all strictly positive)
// the only admissibility conditions.
package fluid
