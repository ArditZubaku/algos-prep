package mostfreqchar

// Time: O(2n) -> O(n)
// Space: ~O(n)
func Main(s string) string {
	count := charCount(s)

	var best rune

	for _, ch := range s {
		if count[ch] > count[best] {
			best = ch
		}
	}

	return string(best)
}

func charCount(s string) map[rune]int {
	count := make(map[rune]int, len(s)-1)

	for _, ch := range s {
		count[ch]++
	}

	return count
}
