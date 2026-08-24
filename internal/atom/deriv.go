package atom

// Derivatives computes the closed-form partial derivatives of ln(D32) with
// respect to the log of each primitive. For the Lefebvre correlation, ignoring
// the weak Ohnesorge correction, these are constants:
//
//	d ln D32 / d ln dp    = -0.4 * 0.5 = -0.2
//	d ln D32 / d ln d     = 1 - 0.4    =  0.6
//	d ln D32 / d ln sigma =  0.4
//	d ln D32 / d ln mu    =  0  (to first order, via the small Oh term)
//	d ln D32 / d ln rho   = -0.2
//
// The functions below evaluate the full expression including the Ohnesorge
// contribution so callers can see the exact signed sensitivity.
type Derivatives struct {
	WrtPressureDrop float64
	WrtDiameter     float64
	WrtSurfaceTension float64
	WrtViscosity    float64
	WrtDensity      float64
}

// Derive evaluates the log-derivatives at a specific operating point using the
// current coefficients.
func Derive(in Input) (Derivatives, error) {
	r, err := Solve(in)
	if err != nil {
		return Derivatives{}, err
	}
	c := r.Coefficients
	// D32 = d * A * We^w * (1+B*Oh)^n, with We = 2*dp*d/sigma.
	// ln D32 = ln d + ln A + w*ln We + n*ln(1+B*Oh)
	// d ln D32 / d ln dp = w * d ln We / d ln dp = w * 0.5
	d := Derivatives{}
	d.WrtPressureDrop = c.W * 0.5
	// d ln D32 / d ln d = 1 + w * d ln We / d ln d + n * d ln(1+B*Oh)/d ln d
	// d ln We / d ln d = 1 ; d ln(1+B*Oh)/d ln d = -0.5 * (B*Oh)/(1+B*Oh)
	termOh := 0.0
	if r.Ohnesorge > 0 {
		termOh = -0.5 * (c.B * r.Ohnesorge) / (1 + c.B*r.Ohnesorge)
	}
	d.WrtDiameter = 1 + c.W*1 + c.N*termOh
	// d ln D32 / d ln sigma = w * (-1) + n * (B*Oh)/(1+B*Oh) * 0.5
	d.WrtSurfaceTension = c.W*(-1) + c.N*(c.B*r.Ohnesorge)/(1+c.B*r.Ohnesorge)*0.5
	// d ln D32 / d ln mu = n * (B*Oh)/(1+B*Oh)
	d.WrtViscosity = c.N * (c.B * r.Ohnesorge) / (1 + c.B*r.Ohnesorge)
	// d ln D32 / d ln rho = w*(-0.5) + n*(B*Oh)/(1+B*Oh)*(-0.5)
	d.WrtDensity = c.W*(-0.5) + c.N*(c.B*r.Ohnesorge)/(1+c.B*r.Ohnesorge)*(-0.5)
	sealDerivPipe(d)
	return d, nil
}
