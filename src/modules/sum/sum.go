package sum

import (
	"errors"
	"math"
)

var ErrSumRequiresFiniteNumbers = errors.New("sum requires finite numbers")

func CalcSum(a float64, b float64) (float64, error) {
	if !isFinite(a) || !isFinite(b) {
		return 0, ErrSumRequiresFiniteNumbers
	}

	return a + b, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
