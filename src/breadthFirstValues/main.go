package breadthfirstvalues

import (
	"container/list"

	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node[T any] *util.BinaryNode[T]

// Time: O(n)
// Space: O(n)
func Main[T any](root Node[T]) []T {
	if root == nil {
		return []T{}
	}

	var values []T
	queue := []Node[T]{root}

	for len(queue) > 0 {
		// Get front
		current := queue[0]
		// Pop front
		queue = queue[1:]

		values = append(values, current.Value)

		if current.Left != nil {
			queue = append(queue, current.Left)
		}

		if current.Right != nil {
			queue = append(queue, current.Right)
		}
	}

	return values
}

// Using a moving index instead of slicing
func Main2[T any](root Node[T]) []T {
	if root == nil {
		return nil
	}

	var values []T
	queue := []Node[T]{root}
	needle := 0

	for needle < len(queue) {
		current := queue[needle]
		needle++

		values = append(values, current.Value)

		if current.Left != nil {
			queue = append(queue, current.Left)
		}
		if current.Right != nil {
			queue = append(queue, current.Right)
		}
	}

	return values
}

// Using containers/list
func Main3[T any](root Node[T]) []T {
	if root == nil {
		return nil
	}

	var values []T

	queue := list.New()
	queue.PushBack(root)

	for queue.Len() > 0 {
		front := queue.Front()
		current := front.Value.(Node[T])

		queue.Remove(front)

		values = append(values, current.Value)

		if current.Left != nil {
			queue.PushBack(current.Left)
		}

		if current.Right != nil {
			queue.PushBack(current.Right)
		}
	}

	return values
}
