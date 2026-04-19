package connectedcomponentscount

import "github.com/ArditZubaku/algos-prep/src/util"

type Graph map[string][]string

func Main(graph Graph) int {
	visited := util.NewSet[string]()
	count := 0

	for node := range graph {
		if explore(graph, node, visited) {
			count += 1
		}
	}

	return count
}

func explore(graph Graph, current string, visited util.Set[string]) bool {
	if visited.Has(current) {
		return false
	}

	visited.Add(current)

	for _, neighbour := range graph[current] {
		explore(graph, neighbour, visited)
	}

	return true
}
