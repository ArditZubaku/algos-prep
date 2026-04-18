package reverselist

import (
	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node *util.Node[int]

// Time: O(n)
// Space: O(1)
func Main(head Node) Node {
	var prev Node = nil
	var next Node = nil
	var current = head

	for current != nil {
		next = current.Next
		current.Next = prev
		prev = current
		current = next
	}

	return prev
}

// Time: O(n)
// Space: O(n)
func MainRecursive(head Node, prev Node) Node {
	if head == nil {
		return prev
	}

	next := head.Next
	head.Next = prev

	return MainRecursive(next, head)
}
