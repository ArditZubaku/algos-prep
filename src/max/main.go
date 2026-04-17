package max

import (
	"math"
)

func Main(nums []int) int {
	maximum := math.MinInt64

	for _, num := range nums {
		if num > maximum {
			maximum = num
		}
	}

	return maximum
}
