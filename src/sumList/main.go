package sumlist

func Main(head *node[int]) int {
	totalSum := 0
	current := head

	for current != nil {
		totalSum += current.value
		current = current.next
	}

	return totalSum
}

func MainRecursive(head *node[int]) int {
	if head == nil {
		return 0
	}

	return head.value + MainRecursive(head.next)
}

type node[T any] struct {
	value T
	next  *node[T]
}

func newNode[T any](val T) *node[T] {
	return &node[T]{
		value: val,
		next:  nil,
	}
}

func CreateNodes() *node[int] {
	a := newNode(1)
	b := newNode(2)
	c := newNode(3)
	d := newNode(4)

	a.next = b
	b.next = c
	c.next = d

	return a
}
