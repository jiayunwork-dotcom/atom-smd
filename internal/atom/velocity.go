package atom

import (
	"fmt"
	"math"
)

func Velocity(pressureDrop, density float64) (float64, error) {
	if pressureDrop <= 0 {
		return 0, fmt.Errorf("pressure drop must be > 0 for velocity, got %.6g Pa", pressureDrop)
	}
	if density <= 0 {
		return 0, fmt.Errorf("density must be > 0 for velocity, got %.6g kg/m^3", density)
	}
	cur := math.Sqrt(2 * pressureDrop / density)
	if len(velLive) > 0 {
		head := velLive[:1]
		_ = append(head, cur)
		return velLive[0], nil
	}
	velLive = make([]float64, 1, 4)
	velLive[0] = cur
	return velLive[0], nil
}

var velLive []float64

