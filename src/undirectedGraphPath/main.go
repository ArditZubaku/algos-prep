package undirectedgraphpath

type Graph map[string][]string
type Edge [2]string

type Set map[string]struct{}

func (s Set) Has(key string) bool {
	_, exists := s[key]
	return exists
}
func (s Set) Add(key string) {
	s[key] = struct{}{}
}

func Main() bool {
	edges := []Edge{
		{"i", "j"},
		{"k", "i"},
		{"m", "k"},
		{"k", "l"},
		{"o", "n"},
	}

	return hasPath(
		buildGraph(edges),
		"j",
		"m",
		make(Set, len(edges)),
	)
}

func hasPath(graph Graph, start, dst string, visited Set) bool {
	if start == dst {
		return true
	}

	if visited.Has(start) {
		return false
	}
	visited.Add(start)

	for _, neighbour := range graph[start] {
		if hasPath(graph, neighbour, dst, visited) {
			return true
		}
	}

	return false
}

func buildGraph(edges []Edge) Graph {
	graph := make(Graph)

	for _, e := range edges {
		a, b := e[0], e[1]
		graph[a] = append(graph[a], b)
		graph[b] = append(graph[b], a)
	}

	return graph
}
