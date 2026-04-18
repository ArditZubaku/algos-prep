package treesum

import (
	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node *util.BinaryNode[int]

// Time: O(n)
// Space: O(n)
func Main(root Node) int {
	if root == nil {
		return 0
	}

	var sum int

	queue := []Node{root}
	needle := 0

	for needle < len(queue) {
		current := queue[needle]
		sum += current.Value

		if v := current.Left; v != nil {
			queue = append(queue, v)
		}

		if v := current.Right; v != nil {
			queue = append(queue, v)
		}

		needle++
	}

	return sum
}

// Time: O(n)
// Space: O(n)
func MainRecursive(root Node) int {
	if root == nil {
		return 0
	}

	return root.Value + MainRecursive(root.Left) + MainRecursive(root.Right)
}
