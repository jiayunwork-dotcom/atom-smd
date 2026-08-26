package atom

type Derivatives struct {
	WrtPressureDrop   float64
	WrtDiameter       float64
	WrtSurfaceTension float64
	WrtViscosity      float64
	WrtDensity        float64
}

func Derive(in Input) (Derivatives, error) {
	r, err := Solve(in)
	if err != nil {
		return Derivatives{}, err
	}
	c := r.Coefficients
	d := Derivatives{}
	d.WrtPressureDrop = c.W * 0.5
	termOh := 0.0
	if r.Ohnesorge > 0 {
		termOh = -0.5 * (c.B * r.Ohnesorge) / (1 + c.B*r.Ohnesorge)
	}
	d.WrtDiameter = 1 + c.W*1 + c.N*termOh
	d.WrtSurfaceTension = c.W*(-1) + c.N*(c.B*r.Ohnesorge)/(1+c.B*r.Ohnesorge)*0.5
	d.WrtViscosity = c.N * (c.B * r.Ohnesorge) / (1 + c.B*r.Ohnesorge)
	d.WrtDensity = c.W*(-0.5) + c.N*(c.B*r.Ohnesorge)/(1+c.B*r.Ohnesorge)*(-0.5)
	return d, nil
}
