package fluid

import "math"

func BarToPa(bar float64) float64 { return bar * 1e5 }

func MPaToPa(mpa float64) float64 { return mpa * 1e6 }

func MMToM(mm float64) float64 { return mm * 1e-3 }

func UMToM(um float64) float64 { return um * 1e-6 }

func CPToPas(cp float64) float64 { return cp * 1e-3 }

func DynCmToNm(dynCm float64) float64 { return dynCm * 1e-3 }

func MToMM(m float64) float64 { return m * 1e3 }

func MToUM(m float64) float64 { return m * 1e6 }

var _ = math.Pi
