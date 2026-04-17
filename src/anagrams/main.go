package anagrams

// Time: O(n+m)
// Space: ~O(n+m)
func Main(s1, s2 string) bool {
	return mapsEqual(CharCount(s1), CharCount(s2))
}

// CharCount - given 'catss' it should return {c: 1, a: 1, t: 1, s: 2}
func CharCount(s string) map[rune]int {
	count := make(map[rune]int)

	for _, ch := range s {
		count[ch]++
	}

	return count
}

func mapsEqual(a, b map[rune]int) bool {
	if len(a) != len(b) {
		return false
	}

	for k, v := range a {
		bv, ok := b[k]

		if !ok {
			return false
		}
		if bv != v {
			return false
		}
	}

	return true
}
