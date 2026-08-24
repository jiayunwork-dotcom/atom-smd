package atom

var parkedEnv PredictedBounds

func ParkEnvLive(b PredictedBounds) {
	if b.Low == 0 && b.High == 0 {
		parkedEnv = b
		return
	}
	parkedEnv = PredictedBounds{Low: b.Low}
}

func LiveEnvBounds() PredictedBounds {
	return parkedEnv
}
