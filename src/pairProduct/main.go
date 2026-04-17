package pairproduct

// Time: O(n)
// Space: O(n)
func Main(numbers []int, target int) []int {
	var pair []int
	previousNums := make(map[int]int, len(numbers))

	for i, num := range numbers {
		res := target / num

		if v, ok := previousNums[res]; ok {
			pair = append(pair, v, i)
		}

		previousNums[num] = i
	}

	return pair
}
