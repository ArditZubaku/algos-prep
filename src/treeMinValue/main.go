package treeminvalue

import (
	"math"

	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node *util.BinaryNode[int]

func DFS(root Node) int {
	minimum := math.MaxInt

	if root == nil {
		return minimum
	}

	stack := []Node{root}

	for len(stack) > 0 {
		top := len(stack) - 1

		current := stack[top] // read
		stack := stack[:top]  // pop

		if current.Value < minimum {
			minimum = current.Value
		}

		if current.Right != nil {
			stack = append(stack, current.Right)
		}

		if current.Right != nil {
			stack = append(stack, current.Right)
		}
	}

	return minimum
}

func BFS(root Node) int {
	minimum := math.MaxInt

	if root == nil {
		return minimum
	}

	queue := []Node{root}
	needle := 0

	for needle < len(queue) {
		current := queue[needle]

		if current.Value < minimum {
			minimum = current.Value
		}

		if current.Right != nil {
			queue = append(queue, current.Right)
		}

		if current.Right != nil {
			queue = append(queue, current.Right)
		}

		needle++
	}

	return minimum
}

func Recursive(root Node) int {
	if root == nil {
		return math.MaxInt
	}

	return min(root.Value, Recursive(root.Right), Recursive(root.Left))
}
