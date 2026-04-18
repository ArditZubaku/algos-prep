package linkedlistfind

import "github.com/ArditZubaku/algos-prep/src/util"

func Main(head *util.Node[int], target int) bool {
	current := head

	for current != nil {
		if current.Value == target {
			return true
		}
		current = current.Next
	}

	return false
}

func MainRecursive(head *util.Node[int], target int) bool {
	if head == nil {
		return false
	}
	if head.Value == target {
		return true
	}

	return MainRecursive(head.Next, target)
}
