package util

import (
	"fmt"
	"math"
	"strings"
)

type BinaryNode[T any] struct {
	Value T
	Left  *BinaryNode[T]
	Right *BinaryNode[T]
}

func newBinaryNode[T any](val T) *BinaryNode[T] {
	return &BinaryNode[T]{
		Value: val,
		Left:  nil,
		Right: nil,
	}
}

// CreateBinaryTree - Builds a binary tree in level-order (BFS)
func CreateBinaryTree[T any](values ...T) *BinaryNode[T] {
	if len(values) == 0 {
		return nil
	}

	root := newBinaryNode(values[0])
	queue := []*BinaryNode[T]{root}
	i := 1

	for i < len(values) {
		current := queue[0]
		queue = queue[1:]

		// Left child
		if i < len(values) {
			current.Left = newBinaryNode(values[i])
			queue = append(queue, current.Left)
			i++
		}

		// Right child
		if i < len(values) {
			current.Right = newBinaryNode(values[i])
			queue = append(queue, current.Right)
			i++
		}
	}

	return root
}

func PrintTree[T any](root *BinaryNode[T]) {
	h := height(root)
	if h == 0 {
		return
	}

	queue := []*BinaryNode[T]{root}

	for level := range h {
		levelSize := len(queue)

		// spacing calculation
		spacesBetween := int(math.Pow(2, float64(h-level))) - 1
		spacesFront := spacesBetween / 2

		// print node values
		var line strings.Builder
		line.WriteString(strings.Repeat(" ", spacesFront))
		nextQueue := []*BinaryNode[T]{}

		for i := range levelSize {
			node := queue[i]
			if node != nil {
				var format string
				switch any(node.Value).(type) {
				case rune:
					format = "%c"
				default:
					format = "%v"
				}
				fmt.Fprintf(&line, format, node.Value)
				nextQueue = append(nextQueue, node.Left, node.Right)
			} else {
				line.WriteString(" ")
				nextQueue = append(nextQueue, nil, nil)
			}

			if i < levelSize-1 {
				line.WriteString(strings.Repeat(" ", spacesBetween))
			}
		}

		fmt.Println(line.String())

		// print branches (/ \)
		if level < h-1 {
			var sb strings.Builder

			for i := range levelSize {
				sb.WriteString(strings.Repeat(" ", spacesFront-1))

				if queue[i] != nil {
					if queue[i].Left != nil {
						sb.WriteByte('/')
					} else {
						sb.WriteByte(' ')
					}

					sb.WriteByte(' ')

					if queue[i].Right != nil {
						sb.WriteByte('\\')
					} else {
						sb.WriteByte(' ')
					}
				} else {
					sb.WriteString("   ")
				}

				sb.WriteString(strings.Repeat(" ", spacesBetween))
			}

			fmt.Println(sb.String())
		}

		queue = nextQueue
	}
}

func height[T any](node *BinaryNode[T]) int {
	if node == nil {
		return 0
	}
	left := height(node.Left)
	right := height(node.Right)
	if left > right {
		return left + 1
	}
	return right + 1
}
