package atom

var parkedRep string

func ParkRepLive(s string) {
	if len(s) == 0 {
		parkedRep = s
		return
	}
	parkedRep = s[:0]
}

func LiveRepText() string {
	return parkedRep
}
