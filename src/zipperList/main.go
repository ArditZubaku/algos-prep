package zipperlist

import (
	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node *util.Node[rune]

// A -> B -> C
// Q -> R -> S
// A -> Q -> B -> R -> C -> S

// A -> B -> C -> D -> E -> F
// Q -> R
// A -> Q -> B -> R -> C -> D -> E -> F

// Time: O(min(n,m))
// Space: O(1)
func Main(head1 Node, head2 Node) Node {
	tail := head1

	current1 := head1.Next
	current2 := head2

	count := 0

	for current1 != nil && current2 != nil {
		if count%2 == 0 {
			tail.Next = current2
			current2 = current2.Next
		} else {
			tail.Next = current1
			current1 = current1.Next
		}

		tail = tail.Next
		count++
	}

	// If any of the lists is longer than the other
	// just attach the rest of it to the tail
	if current1 != nil {
		tail.Next = current1
	}
	if current2 != nil {
		tail.Next = current2
	}

	return head1
}

// Time: O(min(n,m))
// Space: O(n)
func MainRecursive(head1 Node, head2 Node) Node {
	if head1 == nil && head2 == nil {
		return nil
	}

	// If any of the lists is longer than the other
	// just attach the rest of it to the tail
	if head1 == nil {
		return head2
	}

	if head2 == nil {
		return head1
	}

	next1 := head1.Next
	next2 := head2.Next

	head1.Next = head2
	head2.Next = MainRecursive(next1, next2)

	return head1
}
