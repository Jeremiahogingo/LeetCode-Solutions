# 81. Search in Rotated Sorted Array II

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-orange)
![Language](https://img.shields.io/badge/Language-Go-00ADD8)
![Topic](https://img.shields.io/badge/Topic-Binary%20Search%20%7C%20Array-blue)

## Problem

**LeetCode:** [Search in Rotated Sorted Array II](https://leetcode.com/problems/search-in-rotated-sorted-array-ii/)

Given an integer array `nums` sorted in non-decreasing order, possibly containing duplicates, determine whether a given `target` exists in the array.

The array may have been rotated at an unknown pivot.

Return `true` if the target exists; otherwise, return `false`.

**Example:**

```text
Input: nums = [2,5,6,0,0,1,2], target = 0
Output: true
```

## Approach: Modified Binary Search

Use binary search to eliminate portions of the search space.

Unlike the original Search in Rotated Sorted Array problem, this version allows duplicate values. Duplicates can make it difficult to determine which half of the array is sorted.

To handle this ambiguity, compare the values at the left, middle, and right boundaries.

### Algorithm

1. Initialize two pointers:
   - `left = 0`
   - `right = len(nums) - 1`
2. Calculate the middle index.
3. If `nums[mid] == target`, return `true`.
4. If `nums[left] == nums[mid] == nums[right]`, the sorted half cannot be identified reliably. Increment `left` and decrement `right`.
5. Otherwise, determine which half is sorted:
   - If the left half is sorted, check whether the target falls within its range.
   - Otherwise, the right half is sorted. Check whether the target falls within that range.
6. Adjust the search boundaries accordingly.
7. If the search space becomes empty, return `false`.

## Go Solution

```go
func search(nums []int, target int) bool {
    left, right := 0, len(nums)-1

    for left <= right {
        mid := left + (right-left)/2

        // Target found.
        if nums[mid] == target {
            return true
        }

        // Duplicates make it impossible to identify
        // which half is sorted.
        if nums[left] == nums[mid] && nums[mid] == nums[right] {
            left++
            right--
            continue
        }

        // Left half is sorted.
        if nums[left] <= nums[mid] {
            if nums[left] <= target && target < nums[mid] {
                right = mid - 1
            } else {
                left = mid + 1
            }
        } else {
            // Right half is sorted.
            if nums[mid] < target && target <= nums[right] {
                left = mid + 1
            } else {
                right = mid - 1
            }
        }
    }

    return false
}
```

## Example Walkthrough

### Example 1

**Input:**

```text
nums = [2, 5, 6, 0, 0, 1, 2]
target = 0
```

Initial boundaries:

```text
left = 0
right = 6
mid = 3
nums[mid] = 0
```

Since the middle element equals the target, the algorithm immediately returns:

```text
true
```

### Example 2: Handling Duplicates

**Input:**

```text
nums = [1, 0, 1, 1, 1]
target = 0
```

When the left, middle, and right elements are equal, the algorithm cannot reliably determine which half is sorted.

It handles this ambiguity by shrinking the search space:

```go
left++
right--
```

This safely removes duplicate boundary elements while preserving the possibility of finding the target.

The algorithm continues until it finds the target or exhausts the search space.

**Output:**

```text
true
```

## Understanding the Two Sorted-Half Cases

### 1. Left Half Is Sorted

The condition is:

```go
nums[left] <= nums[mid]
```

The target belongs to the left half if:

\[
nums[left] \le target < nums[mid]
\]

If the condition is satisfied, move the right pointer to `mid - 1`. Otherwise, search the right half.

### 2. Right Half Is Sorted

If the left half is not sorted, the right half must be sorted.

The target belongs to the right half if:

\[
nums[mid] < target \le nums[right]
\]

If the condition is satisfied, move the left pointer to `mid + 1`. Otherwise, search the left half.

## Complexity Analysis

Let `n` represent the length of the input array.

| Complexity | Cost | Explanation |
|---|---|---|
| Average Time | O(log n) | Binary search eliminates approximately half the search space |
| Worst-case Time | O(n) | Duplicate values may force the algorithm to remove one boundary element at a time |
| Auxiliary Space | O(1) | Iterative binary search uses constant extra space |

### Why Can the Worst Case Be O(n)?

Consider an array containing identical elements:

```text
[1, 1, 1, 1, 1, 1, 1]
```

When the left, middle, and right values are equal, the algorithm cannot identify a sorted half.

It must shrink both boundaries, potentially examining every element.

This is the main difference between this problem and LeetCode 33.

## Key Concepts

- **Binary Search:** Efficiently eliminate portions of a sorted search space.
- **Rotated Sorted Arrays:** Search in arrays whose original sorted order has been shifted.
- **Duplicate Handling:** Resolve ambiguity when multiple boundary values are equal.
- **Two Pointers:** Maintain and adjust the search boundaries.
- **Conditional Search Space Reduction:** Choose the next search region based on sorted-half identification.

## Important Takeaways

1. A rotated sorted array generally contains at least one sorted half.
2. Duplicates can make it impossible to identify the sorted half using boundary comparisons alone.
3. When the left, middle, and right values are equal, safely shrink both boundaries.
4. Binary search with duplicates can degrade from O(log n) to O(n) in the worst case.
5. Always use `mid := left + (right-left)/2` to avoid potential integer overflow in midpoint calculation.

## Related Problems

- [LeetCode 33 — Search in Rotated Sorted Array](https://leetcode.com/problems/search-in-rotated-sorted-array/)
- [LeetCode 153 — Find Minimum in Rotated Sorted Array](https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/)
- [LeetCode 154 — Find Minimum in Rotated Sorted Array II](https://leetcode.com/problems/find-minimum-in-rotated-sorted-array-ii/)

## Repository Structure

```text
LeetCode-Solutions/
└── Medium/
    └── Go/
        └── 81_Search_in_Rotated_Sorted_Array_II.go
```

## References

- [LeetCode Problem 81](https://leetcode.com/problems/search-in-rotated-sorted-array-ii/)
- [Go Documentation](https://go.dev/doc/)
- [Binary Search — Wikipedia](https://en.wikipedia.org/wiki/Binary_search_algorithm)

---

**Problem:** 81 — Search in Rotated Sorted Array II  
**Difficulty:** Medium  
**Language:** Go  
**Topics:** Array, Binary Search

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)