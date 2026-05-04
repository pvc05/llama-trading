package tests

import "math"

func approx(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}
