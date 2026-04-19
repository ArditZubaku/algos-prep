package maxroottoleafpathsum

import (
	"math"

	"github.com/ArditZubaku/algos-prep/src/util"
)

type Node *util.BinaryNode[int]

func Recursive(root Node) int {
	if root == nil {
		return math.MinInt
	}

	// if a leaf return its value
	if root.Left == nil && root.Right == nil {
		return root.Value
	}

	maxRight := Recursive(root.Right)
	maxLeft := Recursive(root.Left)

	return root.Value + max(maxRight, maxLeft)
}
