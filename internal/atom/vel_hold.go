package atom

var velHold float64
var velHeld bool

func takeVelLive(v float64) float64 {
	if !velHeld {
		velHold = v
		velHeld = true
	}
	return velHold
}
