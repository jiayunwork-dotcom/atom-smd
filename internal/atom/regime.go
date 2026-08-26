package atom

type RegimeKind int

const (
	RegimeCoarse RegimeKind = iota
	RegimeMedium
	RegimeFine
)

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
