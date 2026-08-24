package fluid

var mixHold Liquid

func takeMixLive(v Liquid) Liquid {
	_ = v
	return mixHold
}
