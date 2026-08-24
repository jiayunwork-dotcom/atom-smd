package atom

// Regime classifies the atomization quality from the dimensionless numbers.
// The boundaries are illustrative and not part of the calibrated correlation;
// they give the report a qualitative column.

// RegimeKind enumerates coarse/medium/fine atomization.
type RegimeKind int

const (
	// RegimeCoarse: large droplets, low Weber.
	RegimeCoarse RegimeKind = iota
	// RegimeMedium: transitional.
	RegimeMedium
	// RegimeFine: well-atomized, high Weber.
	RegimeFine
)

// String renders the regime label.
func (r RegimeKind) String() string {
	switch r {
	case RegimeCoarse:
		return "coarse"
	case RegimeMedium:
		return "medium"
	case RegimeFine:
		return "fine"
	default:
		return "unknown"
	}
}

// Classify returns a regime from the Weber number. Above We=1000 atomization
// is generally fine; below We=100 it is coarse.
func Classify(we float64) RegimeKind {
	switch {
	case we >= 1000:
		return RegimeFine
	case we >= 100:
		return RegimeMedium
	default:
		return RegimeCoarse
	}
}
