package depthfirstvalues

import (
	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node[T any] *util.BinaryNode[T]

func Main[T any](root Node[T]) []T {
	if root == nil {
		// I could return nil as well
		return []T{}
	}

	var values []T
	stack := []Node[T]{root}

	for len(stack) > 0 {
		n := len(stack) - 1

		// read
		current := stack[n]
		// pop
		stack = stack[:n]

		// fmt.Printf("%c\n", current.Value)
		values = append(values, current.Value)

		if current.Right != nil {
			stack = append(stack, current.Right)
		}
		if current.Left != nil {
			stack = append(stack, current.Left)
		}
	}

	return values
}
