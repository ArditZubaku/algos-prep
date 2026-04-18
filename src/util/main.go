package util

import "fmt"

type Node[T any] struct {
	Value T
	Next  *Node[T]
}

func newNode[T any](val T) *Node[T] {
	return &Node[T]{
		Value: val,
		Next:  nil,
	}
}

func CreateNodes[T any](values ...T) *Node[T] {
	if len(values) == 0 {
		return nil
	}

	head := newNode(values[0])
	current := head

	for i := 1; i < len(values); i++ {
		current.Next = newNode(values[i])
		current = current.Next
	}

	return head
}

func Traverse[T any](head *Node[T]) {
	current := head

	// Print first
	switch v := any(current.Value).(type) {
	case rune:
		fmt.Printf("%s", string(v))
	case int:
		fmt.Printf("%d", v)
	}

	// Move the needle
	current = current.Next

	// Continue with the rest
	for current != nil {
		// GoLang shyt because of the generics
		switch v := any(current.Value).(type) {
		case rune:
			fmt.Printf(" -> %s", string(v))
		case int:
			fmt.Printf(" -> %d", v)
		}
		current = current.Next
	}
	fmt.Println()
}
