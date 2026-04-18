package sumlist

import "github.com/ArditZubaku/algos-prep/src/util"

func Main(head *util.Node[int]) int {
	totalSum := 0
	current := head

	for current != nil {
		totalSum += current.Value
		current = current.Next
	}

	return totalSum
}

func MainRecursive(head *util.Node[int]) int {
	if head == nil {
		return 0
	}

	return head.Value + MainRecursive(head.Next)
}
