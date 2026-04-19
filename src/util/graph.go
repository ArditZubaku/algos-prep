package util

import "fmt"

var TestGraph = map[string][]string{
	"a": {"b", "c"},
	"b": {"d"},
	"c": {"e"},
	"d": {"f"},
	"e": {},
	"f": {},
}

func GraphDepthFirstPrint[T comparable](graph map[T][]T, start T) {
	stack := []T{start}

	for len(stack) > 0 {
		top := len(stack) - 1
		current := stack[top] // read
		stack = stack[:top]   // pop

		fmt.Printf("%v ", current)

		for _, neighbour := range graph[current] {
			stack = append(stack, neighbour)
		}
	}

	fmt.Println()
}

func GraphDepthFirstRecursivePrint[T comparable](graph map[T][]T, start T) {
	fmt.Printf("%v ", start)

	for _, neighbour := range graph[start] {
		GraphDepthFirstRecursivePrint(graph, neighbour)
	}
}

func GraphBreadthFirstPrint[T comparable](graph map[T][]T, start T) {
	queue := []T{start}
	needle := 0

	for needle < len(queue) {
		current := queue[needle]

		fmt.Printf("%v ", current)

		for _, neighbour := range graph[current] {
			queue = append(queue, neighbour)
		}

		needle++
	}

	fmt.Println()
}
