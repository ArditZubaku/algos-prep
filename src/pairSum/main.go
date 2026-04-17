package pairsum

// Time: O(n)
// Space: O(n)
func Main(numbers []int, target int) []int {
	// value:index
	previousNums := make(map[int]int, len(numbers))

	for i, num := range numbers {
		sub := target - num
		if v, ok := previousNums[sub]; ok {
			return []int{v, i}
		}

		previousNums[num] = i
	}

	return nil
}
