package tests

import (
	"LlamaTrader/logic"
	"testing"
)

func TestCalculateRSI_Basic(t *testing.T) {
	period := 5
	gains := []float64{2, 2, 2, 2, 2}
	losses := []float64{1, 1, 1, 1, 1}

	got := logic.CalculateRSI(gains, losses, period)
	want := 66.6666666667

	if !approx(got, want, 1e-6) {
		t.Errorf("CalculateRSI() = %f, want %f", got, want)
	}
}

func TestCalculateRSI_NoLosses(t *testing.T) {
	period := 5
	gains := []float64{1, 1, 1, 1, 1}
	losses := []float64{0, 0, 0, 0, 0}

	got := logic.CalculateRSI(gains, losses, period)
	if got != 100 {
		t.Errorf("CalculateRSI() with no losses = %f, want 100", got)
	}
}

func TestCalculateRSI_PeriodTooLong(t *testing.T) {
	gains := []float64{1, 2}
	losses := []float64{1, 1}

	got := logic.CalculateRSI(gains, losses, 5)
	if got != 0 {
		t.Errorf("CalculateRSI() with short slices = %f, want 0", got)
	}
}
