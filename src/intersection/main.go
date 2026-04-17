package intersection

func Main(arr1, arr2 []int) []int {
	var result []int

	set := arrToSet(arr1)

	for _, num := range arr2 {
		if _, ok := set[num]; ok {
			result = append(result, num)
		}
	}

	return result
}

func arrToSet(arr []int) map[int]struct{} {
	set := make(map[int]struct{}, len(arr))

	for _, v := range arr {
		set[v] = struct{}{}
	}

	return set
}
