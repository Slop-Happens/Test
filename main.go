package main

import (
	"fmt"

	"github.com/Slop-Happens/Test/internal/math"
)

func main() {
	inputs := []int{4, 0, 2}
	for _, input := range inputs {
		fmt.Printf("100 / %d = %d\n", input, math.MustDivide(100, input))
	}
}
