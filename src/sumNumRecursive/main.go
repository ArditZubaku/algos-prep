package sumnumrecursive

func Main(nums ...int) int {
	if len(nums) == 0 {
		return 0
	}

	return nums[0] + Main(nums[1:]...)
}
