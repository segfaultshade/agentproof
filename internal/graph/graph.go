package graph

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Via  string `json:"via"`
}

type Graph struct {
	Edges []Edge
}

// Chains BFS from start to target, depth limit, cycle safe.
func (g Graph) Chains(start, target string, maxDepth int) [][]Edge {
	var results [][]Edge
	var walk func(node string, path []Edge, seen map[string]bool)
	walk = func(node string, path []Edge, seen map[string]bool) {
		if len(path) >= maxDepth {
			return
		}
		for _, e := range g.Edges {
			if e.From != node || seen[e.To] {
				continue
			}
			next := append(append([]Edge{}, path...), e)
			if e.To == target {
				results = append(results, next)
				continue
			}
			seen[e.To] = true
			walk(e.To, next, seen)
			delete(seen, e.To)
		}
	}
	walk(start, nil, map[string]bool{start: true})
	return results
}
