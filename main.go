package math_test

import (
	"testing"

	"github.com/Slop-Happens/Test/internal/math"
)

func TestMustDivide_BasicCases(t *testing.T) {
	tests := []struct {
		name     string
		dividend int
		divisor  int
		want     int
	}{
		{"positive dividend and divisor", 100, 4, 25},
		{"dividend smaller than divisor", 3, 10, 0},
		{"both equal", 7, 7, 1},
		{"dividend is zero", 0, 5, 0},
		{"negative dividend", -100, 4, -25},
		{"negative divisor", 100, -4, -25},
		{"both negative", -100, -4, 25},
		{"large values", 1_000_000, 1_000, 1_000},
		{"result is one", 99, 99, 1},
		{"divisor larger than dividend", 1, 1000, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := math.MustDivide(tt.dividend, tt.divisor)
			if got != tt.want {
				t.Errorf("MustDivide(%d, %d) = %d, want %d", tt.dividend, tt.divisor, got, tt.want)
			}
		})
	}
}

func TestMustDivide_PanicsOnZero(t *testing.T) {
	panickingCases := []struct {
		name     string
		dividend int
		divisor  int
	}{
		{"zero divisor with positive dividend", 100, 0},
		{"zero divisor with negative dividend", -50, 0},
		{"zero divisor with zero dividend", 0, 0},
		{"zero divisor with large dividend", 1_000_000, 0},
		{"zero divisor with min int", -1 << 62, 0},
	}

	for _, tt := range panickingCases {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("MustDivide(%d, %d) expected a panic but did not panic", tt.dividend, tt.divisor)
				}
			}()
			math.MustDivide(tt.dividend, tt.divisor)
		})
	}
}

func TestMustDivide_InputSlice(t *testing.T) {
	inputs := []int{4, 0, 2}
	dividend := 100
	wantResults := []int{25, -1, 50}
	wantPanic := []bool{false, true, false}

	for i, divisor := range inputs {
		i, divisor := i, divisor
		t.Run("slice input", func(t *testing.T) {
			if wantPanic[i] {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("MustDivide(%d, %d) expected panic", dividend, divisor)
					}
				}()
				math.MustDivide(dividend, divisor)
				return
			}
			got := math.MustDivide(dividend, divisor)
			if got != wantResults[i] {
				t.Errorf("MustDivide(%d, %d) = %d, want %d", dividend, divisor, got, wantResults[i])
			}
		})
	}
}

func TestMustDivide_TruncationBehavior(t *testing.T) {
	tests := []struct {
		name     string
		dividend int
		divisor  int
		want     int
	}{
		{"truncates toward zero positive", 7, 2, 3},
		{"truncates toward zero negative dividend", -7, 2, -3},
		{"truncates toward zero negative divisor", 7, -2, -3},
		{"truncates toward zero both negative", -7, -2, 3},
		{"no remainder", 8, 2, 4},
		{"large truncation", 999, 1000, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := math.MustDivide(tt.dividend, tt.divisor)
			if got != tt.want {
				t.Errorf("MustDivide(%d, %d) = %d, want %d", tt.dividend, tt.divisor, got, tt.want)
			}
		})
	}
}

func TestMustDivide_BoundaryValues(t *testing.T) {
	const maxInt = int(^uint(0) >> 1)
	const minInt = -maxInt - 1

	tests := []struct {
		name      string
		dividend  int
		divisor   int
		want      int
		wantPanic bool
	}{
		{"max int divided by 1", maxInt, 1, maxInt, false},
		{"max int divided by itself", maxInt, maxInt, 1, false},
		{"min int divided by -1 overflow risk", minInt, -1, minInt, false},
		{"1 divided by max int", 1, maxInt, 0, false},
		{"max int divided by 2", maxInt, 2, maxInt / 2, false},
		{"max int divided by zero", maxInt, 0, 0, true},
		{"min int divided by zero", minInt, 0, 0, true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("MustDivide(%d, %d) expected panic but did not", tt.dividend, tt.divisor)
					}
				}()
				math.MustDivide(tt.dividend, tt.divisor)
				return
			}
			got := math.MustDivide(tt.dividend, tt.divisor)
			if got != tt.want {
				t.Errorf("MustDivide(%d, %d) = %d, want %d", tt.dividend, tt.divisor, got, tt.want)
			}
		})
	}
}

func BenchmarkMustDivide(b *testing.B) {
	for i := 0; i < b.N; i++ {
		math.MustDivide(100, 3)
	}
}

func BenchmarkMustDivide_LargeValues(b *testing.B) {
	for i := 0; i < b.N; i++ {
		math.MustDivide(1_000_000_000, 7)
	}
}
