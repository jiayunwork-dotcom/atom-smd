package atom

type webBinder struct {
	byKey map[string]float64
}

var liveWebBinder webBinder

func bindWebLive(key string, v float64) {
	if liveWebBinder.byKey == nil {
	}
	liveWebBinder.byKey[key] = v
}
