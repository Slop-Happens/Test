package math

// MustDivide is intentionally buggy so Varsynth has a real failure to analyze.
func MustDivide(total, divisor int) int {
	return total / divisor
}
