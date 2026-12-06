# 2097. Valid Arrangement of Pairs

![Difficulty](https://img.shields.io/badge/Difficulty-Hard-red)
![Language](https://img.shields.io/badge/Language-Go-00ADD8)
![Topic](https://img.shields.io/badge/Topic-Graph%20%7C%20DFS-blue)
![Algorithm](https://img.shields.io/badge/Algorithm-Hierholzer's%20Algorithm-purple)

## Problem

**LeetCode:** [Valid Arrangement of Pairs](https://leetcode.com/problems/valid-arrangement-of-pairs/)

You are given a 2D integer array `pairs`, where each `pairs[i] = [starti, endi]` represents a directed pair.

Your task is to rearrange the pairs so that:

\[
pairs[i][1] = pairs[i+1][0]
\]

for every adjacent pair in the arrangement.

Return any valid arrangement that uses every original pair exactly once.

## Approach: Hierholzer's Algorithm (Eulerian Path)

The problem can be modeled as finding an **Eulerian path in a directed graph**.

Each pair `[u, v]` represents a directed edge from vertex `u` to vertex `v`.

An Eulerian path is a traversal that uses every edge exactly once.

Hierholzer's Algorithm constructs this path efficiently using graph traversal and backtracking.

### Algorithm

1. Build a directed adjacency list from the input pairs.
2. Calculate the in-degree and out-degree of every vertex.
3. Identify the starting vertex:
   - For an Eulerian path, the starting vertex has `outDegree - inDegree = 1`.
   - If an Eulerian circuit exists, all vertices have equal in-degree and out-degree. Any vertex with an outgoing edge can be selected.
4. Initialize a stack with the starting vertex.
5. Apply iterative Hierholzer's Algorithm:
   - If the current vertex has unused outgoing edges, consume one and push its destination onto the stack.
   - If no outgoing edges remain, append the current vertex to the path and remove it from the stack.
6. Reverse the resulting path because vertices were recorded in postorder.
7. Reconstruct the original pairs using consecutive vertices in the reversed path.

## Go Solution

```go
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
```

## Understanding the Algorithm

### 1. Model the Pairs as a Directed Graph

Each input pair represents a directed edge.

For example:

```text
pairs = [[5,1], [4,5], [11,9], [9,4]]
```

The graph contains the following edges:

```text
11 → 9
9  → 4
4  → 5
5  → 1
```

The goal is to find a traversal that uses all four edges exactly once.

One valid Eulerian path is:

```text
11 → 9 → 4 → 5 → 1
```

### 2. Calculate In-Degree and Out-Degree

For every vertex:

- **In-degree:** Number of edges entering the vertex.
- **Out-degree:** Number of edges leaving the vertex.

For a directed Eulerian path:

| Vertex | In-Degree | Out-Degree | Difference |
|---:|---:|---:|---:|
| 11 | 0 | 1 | +1 |
| 9 | 1 | 1 | 0 |
| 4 | 1 | 1 | 0 |
| 5 | 1 | 1 | 0 |
| 1 | 1 | 0 | -1 |

The starting vertex has one additional outgoing edge, while the ending vertex has one additional incoming edge.

Therefore:

```text
Start = 11
End   = 1
```

The starting vertex is identified using:

```go
for node, degree := range outDegree {
    if degree-inDegree[node] == 1 {
        start = node
        break
    }
}
```

### 3. Apply Hierholzer's Algorithm

Use a stack to traverse the graph.

The algorithm follows two rules:

**When outgoing edges are available:**

- Remove one unused edge.
- Move to its destination.
- Push the destination onto the stack.

```go
last := len(graph[node]) - 1
next := graph[node][last]

graph[node] = graph[node][:last]
stack = append(stack, next)
```

**When no outgoing edges remain:**

- Add the current vertex to the path.
- Remove it from the stack.

```go
path = append(path, node)
stack = stack[:len(stack)-1]
```

This backtracking process ensures that all edges are incorporated into the final Eulerian path.

### 4. Reverse the Traversal

Vertices are added to the path only after all their outgoing edges have been processed.

Consequently, the path is initially constructed in reverse order.

Reverse it using:

```go
for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
    path[left], path[right] = path[right], path[left]
}
```

### 5. Reconstruct the Original Pairs

Once the correct vertex sequence is obtained, consecutive vertices form the required pairs.

```go
result[i] = []int{path[i], path[i+1]}
```

For example:

```text
Vertex path:
11 → 9 → 4 → 5 → 1
```

Produces:

```text
[
    [11, 9],
    [9, 4],
    [4, 5],
    [5, 1]
]
```

## Example Walkthrough

**Input:**

```go
pairs := [][]int{
    {5, 1},
    {4, 5},
    {11, 9},
    {9, 4},
}
```

### Step 1: Build the adjacency list

```text
5  → [1]
4  → [5]
11 → [9]
9  → [4]
```

### Step 2: Determine the starting vertex

Vertex `11` has an out-degree of `1` and an in-degree of `0`.

Therefore, it is the starting vertex.

### Step 3: Traverse using a stack

The traversal follows:

```text
11 → 9 → 4 → 5 → 1
```

As each vertex is reached, its outgoing edge is consumed.

### Step 4: Reverse and construct the result

The final arrangement is:

```go
[][]int{
    {11, 9},
    {9, 4},
    {4, 5},
    {5, 1},
}
```

**Result:** A valid arrangement containing every original pair exactly once.

## Why Use an Iterative DFS?

Hierholzer's Algorithm can also be implemented recursively.

However, the problem allows up to \(10^5\) pairs. A recursive solution may require a very deep call stack.

The iterative implementation uses an explicit stack, avoiding reliance on recursive calls and making it a suitable choice for Go.

## Complexity Analysis

Let:

- `E` = number of pairs (directed edges).
- `V` = number of distinct vertices.

| Operation | Complexity | Explanation |
|---|---|---|
| Graph construction | O(E) | Every pair is processed once |
| Degree calculation | O(E) | Each edge updates two degree counts |
| Hierholzer traversal | O(E) | Every edge is consumed exactly once |
| Path reversal | O(V) | Every vertex in the path is processed once |
| Pair reconstruction | O(E) | Every output pair is constructed once |

**Overall complexity:**

| Complexity | Cost |
|---|---|
| Time | O(E + V), equivalent to O(E) |
| Auxiliary Space | O(E + V), equivalent to O(E) |

Since every edge contributes at most two distinct vertices, \(V \leq 2E\).

## Key Concepts

- **Directed Graph:** Represents each pair as a directed edge.
- **Eulerian Path:** A traversal that visits every edge exactly once.
- **Eulerian Circuit:** An Eulerian path that starts and ends at the same vertex.
- **In-Degree:** Number of incoming edges to a vertex.
- **Out-Degree:** Number of outgoing edges from a vertex.
- **Hierholzer's Algorithm:** Constructs an Eulerian path efficiently.
- **Iterative DFS:** Uses an explicit stack instead of recursive function calls.
- **Postorder Traversal:** Adds vertices to the path after exhausting their outgoing edges.

## Important Takeaways

1. When a problem requires arranging directed edges so that every edge is used exactly once, consider an Eulerian path.
2. In-degree and out-degree differences help identify the starting vertex.
3. Hierholzer's Algorithm constructs an Eulerian path in linear time.
4. Edges must be consumed exactly once during traversal.
5. Vertices are added to the path during backtracking, so the resulting sequence must be reversed.
6. An iterative stack avoids deep recursion when processing large graphs.
7. Multiple valid arrangements may exist; LeetCode accepts any arrangement satisfying the requirements.

## Related Problems

- [LeetCode 332 — Reconstruct Itinerary](https://leetcode.com/problems/reconstruct-itinerary/)
- [LeetCode 753 — Cracking the Safe](https://leetcode.com/problems/cracking-the-safe/)
- [LeetCode 2097 — Valid Arrangement of Pairs](https://leetcode.com/problems/valid-arrangement-of-pairs/)

## Repository Structure

```text
LeetCode-Solutions/
└── Hard/
    └── Go/
        ├── 2097_Valid_Arrangement_of_Pairs.go
        └── 2097_Valid_Arrangement_of_Pairs/
            └── README.md
```

## References

- [LeetCode Problem 2097 — Valid Arrangement of Pairs](https://leetcode.com/problems/valid-arrangement-of-pairs/)
- [Eulerian Path — Wikipedia](https://en.wikipedia.org/wiki/Eulerian_path)
- [Hierholzer's Algorithm](https://en.wikipedia.org/wiki/Eulerian_path#Hierholzer's_algorithm)
- [Go Documentation](https://go.dev/doc/)

---

**Problem:** 2097 — Valid Arrangement of Pairs  
**Difficulty:** Hard  
**Language:** Go  
**Topics:** Graph, Depth-First Search, Eulerian Path, Hierholzer's Algorithm

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)