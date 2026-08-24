package fluid

import "math"

// Unit helpers. The kernel works in SI; the example files may be authored in
// convenient engineering units, so conversion utilities live here. Keeping
// them in one place prevents inconsistent factors spread across the codebase.

// BarToPa converts a pressure in bar to pascals.
func BarToPa(bar float64) float64 { return bar * 1e5 }

// MPaToPa converts a pressure in MPa to pascals.
func MPaToPa(mpa float64) float64 { return mpa * 1e6 }

// MMToM converts a length in millimetres to metres.
func MMToM(mm float64) float64 { return mm * 1e-3 }

// UMToM converts a length in micrometres to metres.
func UMToM(um float64) float64 { return um * 1e-6 }

// CPToPas converts dynamic viscosity in millipascal-second (cP) to Pa*s.
func CPToPas(cp float64) float64 { return cp * 1e-3 }

// DynCmToNm converts surface tension in dyn/cm to N/m.
func DynCmToNm(dynCm float64) float64 { return dynCm * 1e-3 }

// MToMM converts metres to millimetres.
func MToMM(m float64) float64 { return m * 1e3 }

// MToUM converts metres to micrometres.
func MToUM(m float64) float64 { return m * 1e6 }

// ensure math stays imported even if unused in future refactors.
var _ = math.Pi
