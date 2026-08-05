package doublylinkedlist

type DoublyLinkedList[T any] interface {
	Length() int
	InsertAt(item T, index int)
	Remove(item T)
	RemoveAt(index int) T
	Append(item T)
	Prepend(item T)
	Get(index int) T
}

type Node[T any] struct {
	value T
	prev  *Node[T]
	next  *Node[T]
}

type List[T any] struct {
	length int
	head   *Node[T]
}

func NewList[T any]() DoublyLinkedList[T] {
	return &List[T]{
		length: 0,
		head:   nil,
	}
}

// Append implements [DoublyLinkedList].
func (d *List[T]) Append(item T) {
	panic("unimplemented")
}

// Get implements [DoublyLinkedList].
func (d *List[T]) Get(index int) T {
	panic("unimplemented")
}

// InsertAt implements [DoublyLinkedList].
func (d *List[T]) InsertAt(item T, index int) {
	panic("unimplemented")
}

// Length implements [DoublyLinkedList].
func (d *List[T]) Length() int {
	panic("unimplemented")
}

// Prepend implements [DoublyLinkedList].
func (d *List[T]) Prepend(item T) {
	// node := Node[T]{
	// 	value: item,
	// }

	panic("unimplemented")
}

// Remove implements [DoublyLinkedList].
func (d *List[T]) Remove(item T) {
	panic("unimplemented")
}

// RemoveAt implements [DoublyLinkedList].
func (d *List[T]) RemoveAt(index int) T {
	panic("unimplemented")
}
