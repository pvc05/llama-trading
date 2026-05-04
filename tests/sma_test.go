package tests

import (
	"LlamaTrader/logic"
	"testing"
)

func TestCalculateSMA_Basic(t *testing.T) {
	prices := []float64{10, 11, 12, 13, 14, 15}
	got := logic.CalculateSMA(prices, 3)
	want := 14.0

	if !approx(got, want, 1e-9) {
		t.Errorf("CalculateSMA() = %f, want %f", got, want)
	}
}

func TestCalculateSMA_PeriodTooLong(t *testing.T) {
	prices := []float64{10, 11}
	got := logic.CalculateSMA(prices, 3)
	if got != 0 {
		t.Errorf("CalculateSMA() with short slice = %f, want 0", got)
	}
}
