package getnodevalue

import "github.com/ArditZubaku/algos-prep/src/util"

func Main(head *util.Node[int], index int) int {
	currentIdx := 0
	currentNode := head

	for currentNode != nil {
		if currentIdx == index {
			return currentNode.Value
		}

		currentIdx++
		currentNode = currentNode.Next
	}

	return -1
}

func MainRecursive(head *util.Node[int], index int) int {
	if head == nil {
		return -1
	}

	if index == 0 {
		return head.Value
	}

	return MainRecursive(head.Next, index-1)
}
