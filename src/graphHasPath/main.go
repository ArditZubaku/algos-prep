package graphhaspath

type G comparable
type Graph[T G] map[T][]T

func BFS[T G](graph Graph[T], start T, dst T) bool {
	queue := []T{start}
	needle := 0

	for needle < len(queue) {
		current := queue[needle]

		if current == dst {
			return true
		}

		for _, neighbour := range graph[current] {
			queue = append(queue, neighbour)
		}

		needle++
	}

	return false
}

func Recursive[T G](graph Graph[T], start T, dst T) bool {
	if start == dst {
		return true
	}

	for _, neighbour := range graph[start] {
		if Recursive(graph, neighbour, dst) {
			return true
		}
	}

	return false
}
