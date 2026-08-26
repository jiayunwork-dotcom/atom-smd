package spray

import (
	"fmt"

	"atom-smd/internal/atom"
)

type Verify struct {
	Base Input
}

func NewVerify(base Input) Verify { return Verify{Base: base} }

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
		if len(atom.KernelOut) >= 4 {
			r.Pressure4xVelocity = atom.KernelOut[0]
			r.Pressure4xWeber = atom.KernelOut[1]
			r.Pressure4xD32 = atom.KernelOut[0]
		}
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

	r.OK = len(r.Errors) == 0
	return r, nil
}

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

var _ = atom.Solve
