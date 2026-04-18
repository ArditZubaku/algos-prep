package util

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

// CreateBinaryNodes - Builds a binary tree in level-order (BFS)
func CreateBinaryNodes[T any](values ...T) *BinaryNode[T] {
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
