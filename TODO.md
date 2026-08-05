- [x] LRU Cache
- [x] Valid Parentheses
- [x] Two/Pair Sum
- [ ] Rate Limiter
- [ ] GoLang DB SQL

# Coding Interview Practice (Go)

This README contains 10 practical interview-style problems with detailed explanations and full Go solutions.

---

## 1. LRU Cache

### Problem

Design an LRU cache with O(1) get and put.

### Solution

Uses hashmap + doubly linked list.

```go
package main

import "container/list"

type LRUCache struct {
	capacity int
	cache    map[int]*list.Element
	list     *list.List
}

type entry struct {
	key, value int
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*list.Element),
		list:     list.New(),
	}
}

func (c *LRUCache) Get(key int) int {
	if node, ok := c.cache[key]; ok {
		c.list.MoveToFront(node)
		return node.Value.(entry).value
	}
	return -1
}

func (c *LRUCache) Put(key int, value int) {
	if node, ok := c.cache[key]; ok {
		c.list.MoveToFront(node)
		node.Value = entry{key, value}
		return
	}

	if c.list.Len() == c.capacity {
		back := c.list.Back()
		if back != nil {
			delete(c.cache, back.Value.(entry).key)
			c.list.Remove(back)
		}
	}

	node := c.list.PushFront(entry{key, value})
	c.cache[key] = node
}
```

---

## 2. Two Sum

### Problem

Find indices of two numbers that sum to target.

### Solution

```go
func twoSum(nums []int, target int) []int {
	m := make(map[int]int)
	for i, v := range nums {
		if j, ok := m[target-v]; ok {
			return []int{j, i}
		}
		m[v] = i
	}
	return nil
}
```

---

## 3. Valid Parentheses

```go
func isValid(s string) bool {
	stack := []rune{}
	m := map[rune]rune{')': '(', ']': '[', '}': '{'}

	for _, c := range s {
		if c == '(' || c == '[' || c == '{' {
			stack = append(stack, c)
		} else {
			if len(stack) == 0 || stack[len(stack)-1] != m[c] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}
```

---

## 4. Merge Intervals

```go
import "sort"

func merge(intervals [][]int) [][]int {
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	res := [][]int{intervals[0]}
	for _, cur := range intervals[1:] {
		last := res[len(res)-1]
		if cur[0] <= last[1] {
			last[1] = max(last[1], cur[1])
		} else {
			res = append(res, cur)
		}
	}
	return res
}
```

---

## 5. Binary Tree Level Order Traversal

```go
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func levelOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}

	res := [][]int{}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		size := len(queue)
		level := []int{}

		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]
			level = append(level, node.Val)

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		res = append(res, level)
	}
	return res
}
```

---

## 6. Top K Frequent Elements

```go
import "container/heap"

type pair struct {
	val, freq int
}

type minHeap []pair

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x interface{}) {
	*h = append(*h, x.(pair))
}
func (h *minHeap) Pop() interface{} {
	old := *h
	n := len(old)
	val := old[n-1]
	*h = old[:n-1]
	return val
}

func topKFrequent(nums []int, k int) []int {
	freq := map[int]int{}
	for _, n := range nums {
		freq[n]++
	}

	h := &minHeap{}
	heap.Init(h)

	for n, f := range freq {
		heap.Push(h, pair{n, f})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	res := []int{}
	for h.Len() > 0 {
		res = append(res, heap.Pop(h).(pair).val)
	}
	return res
}
```

---

## 7. Detect Cycle (Linked List)

```go
type ListNode struct {
	Val  int
	Next *ListNode
}

func hasCycle(head *ListNode) bool {
	slow, fast := head, head

	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}
```

---

## 8. Rate Limiter (Simple Sliding Window)

```go
import "time"

type RateLimiter struct {
	requests []time.Time
	limit    int
	window   time.Duration
}

func (r *RateLimiter) Allow() bool {
	now := time.Now()
	cutoff := now.Add(-r.window)

	i := 0
	for ; i < len(r.requests); i++ {
		if r.requests[i].After(cutoff) {
			break
		}
	}
	r.requests = r.requests[i:]

	if len(r.requests) < r.limit {
		r.requests = append(r.requests, now)
		return true
	}
	return false
}
```

---

## 9. Task Scheduler (Delayed Execution)

```go
import (
	"time"
)

func Schedule(task func(), delay time.Duration) {
	go func() {
		time.Sleep(delay)
		task()
	}()
}
```

---

## 10. Concurrent Counter Fix

```go
import "sync"

type Counter struct {
	mu sync.Mutex
	v  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.v++
}
```

---

## Notes

Focus on:

- Explaining approach
- Tradeoffs
- Clean code
