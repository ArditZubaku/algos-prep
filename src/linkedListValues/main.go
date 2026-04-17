package linkedlistvalues

import "fmt"

func Main() []string {
	var values []string

	a := newNode('A')
	b := newNode('B')
	c := newNode('C')
	d := newNode('D')

	a.next = b
	b.next = c
	c.next = d

	head := a
	current := head

	for current != nil {
		values = append(values, string(current.value))
		current = current.next
	}

	return values
}

type Node[T any] struct {
	value T
	next  *Node[T]
}

func newNode[T any](val T) *Node[T] {
	return &Node[T]{
		value: val,
		next:  nil,
	}
}

func traverse[T any](head *Node[T]) {
	current := head
	for current != nil {
		// GoLang shyt because of the generics
		switch v := any(current.value).(type) {
		case rune:
			fmt.Printf("%v -> ", string(v))
		}
		current = current.next
	}
}

func traverseRecursive[T ~rune](head *Node[T]) {
	if head == nil {
		return
	}
	fmt.Printf("%s -> ", string(head.value))
	traverseRecursive(head.next)
}

func test() {
	a := newNode('A')
	b := newNode('B')
	c := newNode('C')
	d := newNode('D')

	a.next = b
	b.next = c
	c.next = d

	// A->B->C->D->nil

	traverse(a)
	fmt.Println()
	traverseRecursive(a)
}
