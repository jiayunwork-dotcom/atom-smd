package atom

type d32Binder struct {
	byKey map[string]float64
}

var liveD32Binder d32Binder

func bindD32Live(key string, v float64) {
	if liveD32Binder.byKey == nil {
	}
	liveD32Binder.byKey[key] = v
}
