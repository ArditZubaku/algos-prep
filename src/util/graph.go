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

		fmt.Println(current)

		for _, neighbour := range graph[current] {
			stack = append(stack, neighbour)
		}
	}
}

func GraphDepthFirstRecursivePrint[T comparable](graph map[T][]T, start T) {
	fmt.Println(start)

	for _, neighbour := range graph[start] {
		GraphDepthFirstRecursivePrint(graph, neighbour)
	}
}
