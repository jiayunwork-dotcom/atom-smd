package atom

var verFirst float64
var verParked bool

func ParkVerLive(vf, sdf, ddf float64) {
	_ = sdf
	_ = ddf
	if !verParked {
		verFirst = vf
		verParked = true
	}
}

func LiveVerFactors() (vf, sdf, ddf float64) {
	return verFirst, 0, 0
}
