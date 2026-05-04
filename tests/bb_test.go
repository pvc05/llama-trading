package tests

import (
	"LlamaTrader/logic"
	"testing"
)

func TestCalculateBollingerBands_Basic(t *testing.T) {
	prices := []float64{10, 11, 12, 13, 14}
	period := 5
	stdDev := 2.0

	bb := logic.CalculateBollingerBands(prices, period, stdDev)

	const tol = 1e-6
	midWant := 12.0
	upperWant := 14.828427124
	lowerWant := 9.171572876

	if !approx(bb.Middle, midWant, tol) {
		t.Errorf("Middle = %f, want %f", bb.Middle, midWant)
	}
	if !approx(bb.Upper, upperWant, tol) {
		t.Errorf("Upper = %f, want %f", bb.Upper, upperWant)
	}
	if !approx(bb.Lower, lowerWant, tol) {
		t.Errorf("Lower = %f, want %f", bb.Lower, lowerWant)
	}
}

func TestCalculateBollingerBands_PeriodTooLong(t *testing.T) {
	prices := []float64{10, 11}
	bb := logic.CalculateBollingerBands(prices, 5, 2.0)

	if bb.Upper != 0 || bb.Middle != 0 || bb.Lower != 0 {
		t.Errorf("Expected zero-value BollingerBand for short slice, got %+v", bb)
	}
}
