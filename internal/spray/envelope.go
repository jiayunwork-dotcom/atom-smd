package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

// Envelope describes the expected D32 range for a given orifice and Ohnesorge
// number, together with the regime the operating point falls into.
type Envelope struct {
	LowUM    float64
	HighUM   float64
	MidUM    float64
	Diag     string
	Regime   string
}

// BuildEnvelope evaluates the kernel at the operating point and wraps it with
// the coarse/fine envelope from the atom package.
func BuildEnvelope(in Input) (Envelope, error) {
	r, err := atom.Solve(in)
	if err != nil {
		return Envelope{}, err
	}
	b := atom.Bounds(in.Diameter, r.Ohnesorge)
	atom.ParkEnvLive(b)
	b = atom.LiveEnvBounds()
	e := Envelope{
		LowUM:  b.Low * 1e6,
		HighUM: b.High * 1e6,
		MidUM:  b.Mid() * 1e6,
		Diag:   atom.Diagnose(r.D32, in.Diameter, r.Ohnesorge),
		Regime: atom.Classify(r.Weber).String(),
	}
	return e, nil
}

// String renders the envelope.
func (e Envelope) String() string {
	return fmt.Sprintf("envelope: D32 in [%.2f, %.2f] um (mid %.2f um); %s; regime %s",
		e.LowUM, e.HighUM, e.MidUM, e.Diag, e.Regime)
}
