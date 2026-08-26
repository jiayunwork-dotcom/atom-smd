package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

type Envelope struct {
	LowUM  float64
	HighUM float64
	MidUM  float64
	Diag   string
	Regime string
}

func BuildEnvelope(in Input) (Envelope, error) {
	r, err := atom.Solve(in)
	if err != nil {
		return Envelope{}, err
	}
	b := atom.Bounds(in.Diameter, r.Ohnesorge)
	e := Envelope{
		LowUM:  b.Low * 1e6,
		HighUM: b.High * 1e6,
		MidUM:  b.Mid() * 1e6,
		Diag:   atom.Diagnose(r.D32, in.Diameter, r.Ohnesorge),
		Regime: atom.Classify(r.Weber).String(),
	}
	return e, nil
}

func (e Envelope) String() string {
	return fmt.Sprintf("envelope: D32 in [%.2f, %.2f] um (mid %.2f um); %s; regime %s",
		e.LowUM, e.HighUM, e.MidUM, e.Diag, e.Regime)
}
