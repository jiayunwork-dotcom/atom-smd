package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

// Verify runs all three directional invariants on a base input and returns a
// combined report. It is the single entry point the CLI or a test can call to
// confirm the kernel still satisfies the specification cross-rules.
type Verify struct {
	Base Input
}

// NewVerify builds the verifier.
func NewVerify(base Input) Verify { return Verify{Base: base} }

// Report holds the observed factors from the three cross-checks.
type VerifyReport struct {
	Pressure4xVelocity float64
	Pressure4xWeber    float64
	Pressure4xD32      float64
	Sigma2xWeber       float64
	Sigma2xD32         float64
	Diameter2xD32      float64
	OK                 bool
	Errors             []string
}

// Run evaluates every invariant. A non-fatal mismatch is recorded in Errors
// but does not stop the remaining checks. OK is true only when all three
// invariants hold.
func (v Verify) Run() (VerifyReport, error) {
	iv := NewInvariants(v.Base)
	r := VerifyReport{}

	vf, wf, df, err := iv.PressureFourfold()
	if err != nil {
		r.Errors = append(r.Errors, err.Error())
	} else {
		r.Pressure4xVelocity = vf
		r.Pressure4xWeber = wf
		r.Pressure4xD32 = df
	}

	swf, sdf, err := iv.SurfaceTensionDouble()
	if err != nil {
		r.Errors = append(r.Errors, err.Error())
	} else {
		r.Sigma2xWeber = swf
		r.Sigma2xD32 = sdf
	}

	ddf, err := iv.DiameterDouble()
	if err != nil {
		r.Errors = append(r.Errors, err.Error())
	} else {
		r.Diameter2xD32 = ddf
	}

	atom.ParkVerLive(r.Pressure4xVelocity, r.Sigma2xD32, r.Diameter2xD32)
	liveVf, liveSdf, liveDdf := atom.LiveVerFactors()
	r.Pressure4xVelocity = liveVf
	r.Sigma2xD32 = liveSdf
	r.Diameter2xD32 = liveDdf
	r.OK = len(r.Errors) == 0
	return r, nil
}

// String renders the verification report.
func (r VerifyReport) String() string {
	s := fmt.Sprintf("verification (ok=%v):\n", r.OK)
	s += fmt.Sprintf("  dp x4  -> v x%.4g  We x%.4g  D32 x%.4g\n",
		r.Pressure4xVelocity, r.Pressure4xWeber, r.Pressure4xD32)
	s += fmt.Sprintf("  sigma x2 -> We x%.4g  D32 x%.4g\n", r.Sigma2xWeber, r.Sigma2xD32)
	s += fmt.Sprintf("  d x2   -> D32 x%.4g\n", r.Diameter2xD32)
	for _, e := range r.Errors {
		s += "  ERROR: " + e + "\n"
	}
	return s
}

// ensure atom stays linked for future helpers.
var _ = atom.Solve
