# 1201. Ugly Number III

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-orange)
![Language](https://img.shields.io/badge/Language-Go-00ADD8)
![Topic](https://img.shields.io/badge/Topic-Binary%20Search%20%7C%20Math-blue)

## Problem

**LeetCode:** [Ugly Number III](https://leetcode.com/problems/ugly-number-iii/)

Given four integers `n`, `a`, `b`, and `c`, find the `n`th positive integer that is divisible by at least one of `a`, `b`, or `c`.

An integer is considered an ugly number in this problem if:

\[
x \bmod a = 0
\quad \text{or} \quad
x \bmod b = 0
\quad \text{or} \quad
x \bmod c = 0
\]

Return the `n`th ugly number.

## Approach: Binary Search + Inclusion-Exclusion Principle

The solution combines two mathematical techniques:

1. **Inclusion-Exclusion Principle:** Counts how many ugly numbers exist up to a given value.
2. **Binary Search on the Answer:** Finds the smallest number for which the count is at least `n`.

Instead of generating ugly numbers individually, we calculate how many qualifying numbers exist within a range.

### Algorithm

1. Calculate the pairwise LCM values:
   - `LCM(a, b)`
   - `LCM(a, c)`
   - `LCM(b, c)`
2. Calculate the LCM of all three values.
3. Define a counting function that uses inclusion-exclusion to count ugly numbers less than or equal to a given value `x`.
4. Binary search between `1` and `2,000,000,000`.
5. For each midpoint:
   - If the count is at least `n`, search the lower half.
   - Otherwise, search the upper half.
6. Return the smallest value whose count is at least `n`.

## Go Solution

```go
// Greatest common divisor using Euclid's algorithm.
func gcd1201(a, b int64) int64 {
    for b != 0 {
        a, b = b, a%b
    }
    return a
}

// Calculate LCM, capped at limit + 1 to prevent overflow.
// We only need exact LCM values up to the binary search limit.
func lcmCapped1201(a, b, limit int64) int64 {
    if a > limit || b > limit {
        return limit + 1
    }

    g := gcd1201(a, b)
    a /= g

    // Check before multiplication to avoid overflow.
    if a > limit/b {
        return limit + 1
    }

    return a * b
}

func nthUglyNumber(n int, a int, b int, c int) int {
    const limit int64 = 2_000_000_000

    // Convert to int64 for safe arithmetic.
    nn := int64(n)
    aa := int64(a)
    bb := int64(b)
    cc := int64(c)

    // Calculate pairwise LCMs.
    ab := lcmCapped1201(aa, bb, limit)
    ac := lcmCapped1201(aa, cc, limit)
    bc := lcmCapped1201(bb, cc, limit)

    // Calculate the LCM of all three numbers.
    abc := lcmCapped1201(ab, cc, limit)

    // Count ugly numbers <= x using inclusion-exclusion.
    countUgly := func(x int64) int64 {
        return x/aa + x/bb + x/cc -
            x/ab - x/ac - x/bc +
            x/abc
    }

    // Binary search for the nth ugly number.
    left, right := int64(1), limit

    for left < right {
        mid := left + (right-left)/2

        if countUgly(mid) >= nn {
            right = mid
        } else {
            left = mid + 1
        }
    }

    return int(left)
}
```

## Understanding the Algorithm

### 1. Inclusion-Exclusion Principle

The first challenge is counting how many positive integers up to `x` are divisible by at least one of `a`, `b`, or `c`.

We begin by counting the multiples of each divisor independently:

\[
\left\lfloor\frac{x}{a}\right\rfloor+
\left\lfloor\frac{x}{b}\right\rfloor+
\left\lfloor\frac{x}{c}\right\rfloor
\]

However, this counts some numbers more than once.

For example, a number divisible by both `a` and `b` is counted in both groups.

We use the Least Common Multiple (LCM) to identify overlapping multiples.

The complete inclusion-exclusion formula is:

\[
\begin{aligned}
count(x) ={}&
\left\lfloor\frac{x}{a}\right\rfloor+
\left\lfloor\frac{x}{b}\right\rfloor+
\left\lfloor\frac{x}{c}\right\rfloor\\
&-\left\lfloor\frac{x}{LCM(a,b)}\right\rfloor\\
&-\left\lfloor\frac{x}{LCM(a,c)}\right\rfloor\\
&-\left\lfloor\frac{x}{LCM(b,c)}\right\rfloor\\
&+\left\lfloor\frac{x}{LCM(a,b,c)}\right\rfloor
\end{aligned}
\]

We subtract pairwise intersections and add back the triple intersection to correct double-counting.

### 2. Example of Inclusion-Exclusion

Consider:

```text
a = 2
b = 3
c = 5
x = 10
```

Multiples of each divisor:

| Divisor | Multiples up to 10 | Count |
|---|---|---:|
| 2 | 2, 4, 6, 8, 10 | 5 |
| 3 | 3, 6, 9 | 3 |
| 5 | 5, 10 | 2 |

Adding these counts gives:

\[
5+3+2=10
\]

But `6` and `10` have each been counted twice.

The pairwise LCMs are:

| Divisors | LCM |
|---|---:|
| LCM(2, 3) | 6 |
| LCM(2, 5) | 10 |
| LCM(3, 5) | 15 |
| LCM(2, 3, 5) | 30 |

Applying inclusion-exclusion:

\[
5+3+2-1-1-0+0=8
\]

The eight ugly numbers are:

```text
2, 3, 4, 5, 6, 8, 9, 10
```

### 3. Binary Search on the Answer

Once we can count ugly numbers up to any value `x`, we can use binary search to find the required number.

Define:

\[
count(x)=
\text{Number of ugly numbers less than or equal to }x
\]

This function is monotonic:

- Increasing `x` cannot decrease the number of ugly numbers.
- Once `count(x) >= n`, every larger value also satisfies the condition.

Therefore, we search for the smallest value satisfying:

\[
count(x)\geq n
\]

The binary search uses:

```go
left, right := int64(1), int64(2_000_000_000)

for left < right {
    mid := left + (right-left)/2

    if countUgly(mid) >= nn {
        right = mid
    } else {
        left = mid + 1
    }
}
```

When `left == right`, the required `n`th ugly number has been found.

## Example Walkthrough

### Example 1

**Input:**

```text
n = 3
a = 2
b = 3
c = 5
```

The ugly numbers in ascending order are:

```text
2, 3, 4, 5, 6, 8, 9, 10, ...
```

| Position | Ugly Number |
|---:|---:|
| 1 | 2 |
| 2 | 3 |
| 3 | 4 |
| 4 | 5 |
| 5 | 6 |

The third ugly number is `4`.

**Output:**

```text
4
```

### Example 2

**Input:**

```text
n = 4
a = 2
b = 3
c = 4
```

The ugly numbers are:

```text
2, 3, 4, 6, 8, 9, 10, ...
```

The fourth ugly number is `6`.

**Output:**

```text
6
```

### Example 3

**Input:**

```text
n = 5
a = 2
b = 11
c = 13
```

The first five ugly numbers are:

```text
2, 4, 6, 8, 10
```

**Output:**

```text
10
```

## Important Go Implementation Detail: LCM Overflow

The problem allows `a`, `b`, and `c` to be as large as \(10^9\).

Calculating the LCM of multiple large numbers can produce a value much larger than the binary search limit.

To prevent overflow, the solution uses a capped LCM function:

```go
func lcmCapped1201(a, b, limit int64) int64 {
    if a > limit || b > limit {
        return limit + 1
    }

    g := gcd1201(a, b)
    a /= g

    if a > limit/b {
        return limit + 1
    }

    return a * b
}
```

### Why Cap the LCM?

The binary search never examines a value greater than:

\[
2\times10^9
\]

If an LCM exceeds this limit, its contribution to the counting formula is always zero:

\[
\left\lfloor\frac{x}{LCM}\right\rfloor=0
\]

for every searched value `x`.

Therefore, we can safely replace any LCM exceeding the limit with `limit + 1`.

This avoids unnecessary large calculations and prevents integer overflow before multiplication.

### Why Use int64?

Go's `int` size depends on the target architecture. Using `int64` explicitly ensures that intermediate arithmetic uses a consistent 64-bit integer type.

This is particularly important for:

- LCM calculations.
- Inclusion-exclusion counts.
- Binary search boundaries.
- Multiplication operations.

## Complexity Analysis

Let:

- \(U=2\times10^9\) be the binary search upper bound.
- \(M=\max(a,b,c)\).

| Complexity | Cost | Explanation |
|---|---|---|
| Time | \(O(\log U+\log M)\) | Binary search plus a constant number of GCD calculations |
| Auxiliary Space | \(O(1)\) | A fixed number of variables and arithmetic operations |

Binary search takes approximately 31 iterations for the specified upper bound.

The inclusion-exclusion calculation performs a constant number of divisions per iteration.

## Key Concepts

- **Binary Search on the Answer:** Finds the smallest value satisfying a monotonic condition.
- **Inclusion-Exclusion Principle:** Counts elements belonging to at least one of several overlapping sets.
- **Greatest Common Divisor:** Finds the largest integer dividing two numbers.
- **Least Common Multiple:** Finds the smallest positive integer divisible by two numbers.
- **Euclid's Algorithm:** Efficiently calculates GCD.
- **Integer Overflow Prevention:** Checks multiplication boundaries before performing arithmetic.
- **Monotonic Functions:** Enable binary search over a range of possible answers.

## Important Takeaways

1. Binary search can be applied to answers, not only sorted arrays.
2. A monotonic counting function can help identify the smallest valid answer.
3. Inclusion-exclusion prevents double-counting when multiple divisibility conditions overlap.
4. LCM is essential when counting numbers divisible by multiple divisors.
5. Euclid's algorithm provides an efficient way to calculate GCD.
6. Use `int64` for large intermediate calculations in Go.
7. Check multiplication boundaries before performing potentially overflowing operations.
8. Capping unnecessary large LCM values is a useful optimization when the search range is already bounded.

## Related Problems

- [LeetCode 878 — Nth Magical Number](https://leetcode.com/problems/nth-magical-number/)
- [LeetCode 204 — Count Primes](https://leetcode.com/problems/count-primes/)
- [LeetCode 1011 — Capacity To Ship Packages Within D Days](https://leetcode.com/problems/capacity-to-ship-packages-within-d-days/)
- [LeetCode 1283 — Find the Smallest Divisor Given a Threshold](https://leetcode.com/problems/find-the-smallest-divisor-given-a-threshold/)

## Repository Structure

```text
LeetCode-Solutions/
└── Medium/
    └── Go/
        ├── 1201_Ugly_Number_III.go
        └── 1201_Ugly_Number_III/
            └── README.md
```

## References

- [LeetCode Problem 1201 — Ugly Number III](https://leetcode.com/problems/ugly-number-iii/)
- [Inclusion-Exclusion Principle](https://en.wikipedia.org/wiki/Inclusion%E2%80%93exclusion_principle)
- [Greatest Common Divisor](https://en.wikipedia.org/wiki/Greatest_common_divisor)
- [Least Common Multiple](https://en.wikipedia.org/wiki/Least_common_multiple)
- [Go Documentation](https://go.dev/doc/)

---

**Problem:** 1201 — Ugly Number III  
**Difficulty:** Medium  
**Language:** Go  
**Topics:** Binary Search, Math, Number Theory, Inclusion-Exclusion Principle

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)