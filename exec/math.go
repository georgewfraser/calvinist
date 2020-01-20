package exec

import "math"

func logb(x, y float64) float64 {
	logX, logY := math.Log2(x), math.Log2(y)
	if math.IsInf(logY, 0) {
		return math.NaN()
	}
	return logX / logY
}
