package treeincludes

import "github.com/ArditZubaku/algos-prep/src/util"

type Node *util.BinaryNode[int]

func BFS(root Node, target int) bool {
	if root == nil {
		return false
	}

	queue := []Node{root}
	needle := 0

	for needle < len(queue) {
		current := queue[needle]
		if current.Value == target {
			return true
		}

		if current.Left != nil {
			queue = append(queue, current.Left)
		}

		if current.Right != nil {
			queue = append(queue, current.Right)
		}

		needle++
	}

	return false
}

func DFS(root Node, target int) bool {
	if root == nil {
		return false
	}

	stack := []Node{root}

	for len(stack) > 0 {
		n := len(stack) - 1

		current := stack[n] // read
		stack = stack[:n]   // pop

		if current.Value == target {
			return true
		}

		// LIFO
		// push right first, so left gets processed first
		if current.Right != nil {
			stack = append(stack, current.Right)
		}

		if current.Left != nil {
			stack = append(stack, current.Left)
		}
	}

	return false
}

func Recursive(root Node, target int) bool {
	if root == nil {
		return false
	}

	if root.Value == target {
		return true
	}

	return Recursive(root.Left, target) || Recursive(root.Right, target)
}
