# 2076. Process Restricted Friend Requests

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-red)
![Language](https://img.shields.io/badge/Language-Go-00ADD8)
![Topic](https://img.shields.io/badge/Topic-Union--Find%20%7C%20Graph-blue)

## Problem

**LeetCode:** [Process Restricted Friend Requests](https://leetcode.com/problems/process-restricted-friend-requests/)

You are given:

- An integer `n`, representing people numbered from `0` to `n - 1`.
- A 2D array `restrictions`, where `restrictions[i] = [x, y]` means people `x` and `y` cannot become friends, either directly or indirectly.
- A 2D array `requests`, where `requests[i] = [u, v]` represents a friendship request between people `u` and `v`.

Process the friendship requests in order.

A request is accepted only if adding the friendship does not cause any restricted pair of people to become connected through the friendship network.

Return a Boolean array indicating whether each request was accepted.

## Approach: Disjoint Set Union (Union-Find)

The problem involves dynamically merging groups of connected people while ensuring that certain pairs never belong to the same group.

Disjoint Set Union (DSU), also known as Union-Find, is suitable for tracking these connected components.

Each person initially belongs to their own component. When a friendship request is accepted, the components containing the two people are merged.

Before merging, we check every restriction to determine whether the proposed connection would violate any restriction.

### Algorithm

1. Initialize a DSU structure with `n` individual components.
2. Create a Boolean result array to store the outcome of each request.
3. Process friendship requests in their original order.
4. For each request `[u, v]`:
   - Find the component representatives of `u` and `v`.
   - If both representatives are equal, the people are already connected. Accept the request.
   - Otherwise, inspect every restriction `[x, y]`.
   - Find the current representatives of `x` and `y`.
   - If the two restriction representatives match the two components being considered for merging, reject the request.
   - Otherwise, accept the request and merge the components.
5. Store the result of each request.
6. Return the Boolean result array.

## Go Solution

```go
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
```

## Example Walkthrough

**Input:**

```go
n := 3

restrictions := [][]int{
    {0, 1},
}

requests := [][]int{
    {0, 2},
    {2, 1},
}
```

### Initial State

Every person belongs to an individual component.

```text
Group 1: {0}
Group 2: {1}
Group 3: {2}
```

### Request 1: [0, 2]

Find the component representatives:

```text
rootU = 0
rootV = 2
```

Check the restriction `[0, 1]`.

The restriction connects components `0` and `1`, while the proposed request connects components `0` and `2`.

There is no conflict, so the request is accepted.

The components are merged:

```text
Group 1: {0, 2}
Group 2: {1}
```

Result:

```go
true
```

### Request 2: [2, 1]

Find the current component representatives:

```text
rootU = 0
rootV = 1
```

The restriction `[0, 1]` now has representatives:

```text
x = 0
y = 1
```

These are exactly the two components we are attempting to merge.

Accepting the request would connect restricted people `0` and `1`.

Therefore, the request is rejected.

Result:

```go
false
```

### Final Output

```go
[]bool{true, false}
```

## Understanding the Restriction Check

The most important condition in the implementation is:

```go
if (x == rootU && y == rootV) ||
    (x == rootV && y == rootU) {
    allowed = false
    break
}
```

This checks whether the endpoints of a restriction currently belong to the two components being considered for merging.

Both orientations are necessary because friendship relationships are undirected.

For example, merging components `A` and `B` has the same effect as merging `B` and `A`.

Checking only the original people would be insufficient because restrictions apply to indirect connections as well.

## Why Use Disjoint Set Union?

DSU provides two essential operations.

### 1. Find

```go
root := dsu.find(person)
```

Determines the representative of the component containing a person.

The implementation uses **path compression**, which makes future lookups faster by connecting visited nodes directly to their component representative.

### 2. Union

```go
dsu.union(rootU, rootV)
```

Combines two separate components.

The implementation uses **union by size**, attaching the smaller component to the larger component to keep the DSU trees shallow.

Importantly, `union` is executed only after verifying that the friendship request does not violate any restriction.

## Complexity Analysis

Let:

- `n` = number of people.
- `r` = number of restrictions.
- `q` = number of friendship requests.
- `α(n)` = inverse Ackermann function, which grows extremely slowly.

| Complexity | Cost | Explanation |
|---|---|---|
| Time | O(q × (r + 1) × α(n)) | Every request may require checking all restrictions, with DSU operations for each check |
| Auxiliary Space | O(n) | DSU maintains parent and size arrays |

The result array requires an additional O(q) space, which is the required output storage.

With the problem constraints, the solution is efficient.

## Key Concepts

- **Disjoint Set Union:** Maintains dynamically connected components.
- **Union-Find:** Supports efficient component lookup and merging.
- **Path Compression:** Optimizes the `find` operation.
- **Union by Size:** Keeps component trees shallow.
- **Graph Connectivity:** Tracks direct and indirect friendship relationships.
- **Constraint Validation:** Checks whether a proposed operation violates existing restrictions.

## Important Takeaways

1. Use Union-Find when a problem involves dynamically merging connected groups.
2. Restrictions must be checked using current component representatives, not just the original people.
3. A rejected request must never modify the DSU structure.
4. An already-connected pair can be accepted immediately because the connection already exists.
5. Path compression and union by size make DSU operations nearly constant time.
6. Always process requests in their original order when previous accepted operations affect subsequent decisions.

## Related Problems

- [LeetCode 547 — Number of Provinces](https://leetcode.com/problems/number-of-provinces/)
- [LeetCode 684 — Redundant Connection](https://leetcode.com/problems/redundant-connection/)
- [LeetCode 990 — Satisfiability of Equality Equations](https://leetcode.com/problems/satisfiability-of-equality-equations/)
- [LeetCode 721 — Accounts Merge](https://leetcode.com/problems/accounts-merge/)

## Repository Structure

```text
LeetCode-Solutions/
└── Hard/
    └── Go/
        └── 2076_Process_Restricted_Friend_Requests.go
```

## References

- [LeetCode Problem 2076](https://leetcode.com/problems/process-restricted-friend-requests/)
- [Disjoint Set Union — CP-Algorithms](https://cp-algorithms.com/data_structures/disjoint_set_union.html)
- [Go Documentation](https://go.dev/doc/)

---

**Problem:** 2076 — Process Restricted Friend Requests  
**Difficulty:** Hard  
**Language:** Go  
**Topics:** Union-Find, Graph, Disjoint Set Union

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)