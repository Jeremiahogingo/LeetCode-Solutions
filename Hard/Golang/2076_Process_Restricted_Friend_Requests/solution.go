package processrestrictedfriendrequests

type DSU struct {
	parent []int
	size   []int
}

// Create a new Disjoint Set Union structure.
func newDSU(n int) *DSU {
	parent := make([]int, n)
	size := make([]int, n)

	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}

	return &DSU{
		parent: parent,
		size:   size,
	}
}

// Find the representative of a component using path compression.
func (dsu *DSU) find(x int) int {
	if dsu.parent[x] != x {
		dsu.parent[x] = dsu.find(dsu.parent[x])
	}

	return dsu.parent[x]
}

// Merge two components using union by size.
func (dsu *DSU) union(a, b int) {
	rootA := dsu.find(a)
	rootB := dsu.find(b)

	if rootA == rootB {
		return
	}

	if dsu.size[rootA] < dsu.size[rootB] {
		rootA, rootB = rootB, rootA
	}

	dsu.parent[rootB] = rootA
	dsu.size[rootA] += dsu.size[rootB]
}

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	dsu := newDSU(n)
	result := make([]bool, len(requests))

	for i, request := range requests {
		u, v := request[0], request[1]

		// Find the current components of both people.
		rootU := dsu.find(u)
		rootV := dsu.find(v)

		// Already in the same component: request succeeds.
		if rootU == rootV {
			result[i] = true
			continue
		}

		allowed := true

		// Check whether merging these components
		// would violate any friendship restriction.
		for _, restriction := range restrictions {
			x := dsu.find(restriction[0])
			y := dsu.find(restriction[1])

			if (x == rootU && y == rootV) ||
				(x == rootV && y == rootU) {
				allowed = false
				break
			}
		}

		result[i] = allowed

		// Merge the components only when the request is valid.
		if allowed {
			dsu.union(rootU, rootV)
		}
	}

	return result
}
