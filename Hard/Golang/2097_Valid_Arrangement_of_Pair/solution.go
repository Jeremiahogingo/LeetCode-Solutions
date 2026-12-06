
func validArrangement(pairs [][]int) [][]int {
	// Build the directed graph and track vertex degrees.
	graph := make(map[int][]int)
	inDegree := make(map[int]int)
	outDegree := make(map[int]int)

	for _, pair := range pairs {
		u, v := pair[0], pair[1]

		graph[u] = append(graph[u], v)
		outDegree[u]++
		inDegree[v]++
	}

	// Find the Eulerian path's starting vertex.
	// For an Eulerian circuit, any vertex with an outgoing
	// edge can be used.
	start := pairs[0][0]

	for node, degree := range outDegree {
		if degree-inDegree[node] == 1 {
			start = node
			break
		}
	}

	// Hierholzer's algorithm using an explicit stack.
	stack := []int{start}
	path := make([]int, 0, len(pairs)+1)

	for len(stack) > 0 {
		node := stack[len(stack)-1]

		if len(graph[node]) > 0 {
			// Consume one outgoing edge.
			last := len(graph[node]) - 1
			next := graph[node][last]

			graph[node] = graph[node][:last]
			stack = append(stack, next)
		} else {
			// No outgoing edges remain: add node to the path.
			path = append(path, node)
			stack = stack[:len(stack)-1]
		}
	}

	// Reverse the path because nodes were recorded in postorder.
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}

	// Reconstruct the original directed pairs.
	result := make([][]int, len(pairs))

	for i := 0; i < len(pairs); i++ {
		result[i] = []int{path[i], path[i+1]}
	}

	return result
}
