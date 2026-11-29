# 7. Reverse Integer

![Difficulty](https://img.shields.io/badge/Difficulty-Medium-orange)
![Language](https://img.shields.io/badge/Language-Go-00ADD8)
![Topic](https://img.shields.io/badge/Topic-Math%20%7C%20Integer%20Manipulation-blue)

## Problem

**LeetCode:** [Reverse Integer](https://leetcode.com/problems/reverse-integer/)

Given a signed 32-bit integer `x`, reverse its digits and return the resulting integer.

The sign of the integer must be preserved. If reversing the digits causes the result to fall outside the signed 32-bit integer range, return `0`.

The valid range is:

\[
-2^{31} \leq result \leq 2^{31}-1
\]

### Examples

**Example 1:**

```text
Input:  x = 123
Output: 321
```

**Example 2:**

```text
Input:  x = -123
Output: -321
```

**Example 3:**

```text
Input:  x = 120
Output: 21
```

**Example 4:**

```text
Input:  x = 1534236469
Output: 0
```

Explanation: Reversing the digits produces a number outside the signed 32-bit integer range.

## Approach: Mathematical Digit Extraction with Overflow Checking

The solution extracts the last digit of the input using the modulo operator and builds the reversed number one digit at a time.

Instead of converting the integer to a string, we use arithmetic operations to reverse its digits.

### Algorithm

1. Initialize `reversed` to `0`.
2. Extract the last digit of `x` using `x % 10`.
3. Remove the last digit using integer division: `x /= 10`.
4. Before appending the extracted digit, check whether multiplying `reversed` by `10` would cause 32-bit overflow or underflow.
5. If the operation would exceed the valid range, return `0`.
6. Otherwise, append the extracted digit:

   \[
   reversed = reversed \times 10 + digit
   \]

7. Repeat until `x` becomes `0`.
8. Return the reversed integer.

## Go Solution

```go
func reverse(x int) int {
    const (
        maxInt32 = 1<<31 - 1
        minInt32 = -1 << 31
    )

    reversed := 0

    for x != 0 {
        // Extract the last digit.
        digit := x % 10

        // Remove the last digit from x.
        x /= 10

        // Check positive overflow before multiplication.
        if reversed > maxInt32/10 ||
            (reversed == maxInt32/10 && digit > 7) {
            return 0
        }

        // Check negative overflow before multiplication.
        if reversed < minInt32/10 ||
            (reversed == minInt32/10 && digit < -8) {
            return 0
        }

        // Append the extracted digit.
        reversed = reversed*10 + digit
    }

    return reversed
}
```

## Example Walkthrough

Consider the input:

```text
x = 123
```

The algorithm extracts digits from right to left and constructs the reversed number.

| Iteration | Extracted Digit | Reversed Number | Remaining Input |
|---|---:|---:|---:|
| 1 | 3 | 3 | 12 |
| 2 | 2 | 32 | 1 |
| 3 | 1 | 321 | 0 |

**Final output:**

```text
321
```

## Understanding Integer Overflow

The reversed number is constructed using:

```go
reversed = reversed*10 + digit
```

However, multiplying by `10` can exceed the signed 32-bit integer range.

The maximum allowed value is:

```text
2147483647
```

The minimum allowed value is:

```text
-2147483648
```

To avoid overflow, the algorithm checks the value of `reversed` before performing multiplication.

### Positive Overflow Check

```go
if reversed > maxInt32/10 ||
    (reversed == maxInt32/10 && digit > 7) {
    return 0
}
```

The final digit of the maximum signed 32-bit integer is `7`. Therefore, when the current reversed number is `214748364`, appending a digit greater than `7` would exceed the permitted range.

### Negative Overflow Check

```go
if reversed < minInt32/10 ||
    (reversed == minInt32/10 && digit < -8) {
    return 0
}
```

The minimum signed 32-bit integer ends in `-8`. Appending a smaller digit would cause underflow.

These checks must happen **before** multiplication and addition.

### Important Go Detail

Go's integer division truncates toward zero, and the remainder of a negative integer is negative.

For example:

```go
-123 % 10 // -3
-123 / 10 // -12
```

This makes it possible to reverse both positive and negative integers using the same algorithm without separately extracting or restoring the sign.

## Complexity Analysis

Let `d` represent the number of digits in the input integer.

| Complexity | Cost | Explanation |
|---|---|---|
| Time | O(log₁₀ \|x\|) | Each iteration processes one digit |
| Auxiliary Space | O(1) | Only a fixed number of variables are maintained |

The algorithm processes at most 10 digits because the input is restricted to a signed 32-bit integer.

## Key Concepts

- **Mathematical Digit Extraction:** Use modulo and integer division to process individual digits.
- **Integer Manipulation:** Construct a new number through arithmetic operations.
- **Overflow Detection:** Check numeric boundaries before performing potentially unsafe arithmetic.
- **Signed Integer Representation:** Understand the different positive and negative limits.
- **Constant-Space Algorithms:** Solve the problem without converting the number into a string or allocating additional collections.

## Important Takeaways

1. The modulo operator (`%`) extracts the last digit of an integer.
2. Integer division (`/`) removes the last digit.
3. Negative integers can be processed using the same digit-extraction approach.
4. Overflow must be checked before multiplication and addition.
5. Positive and negative integer limits are not symmetrical: the minimum signed 32-bit integer has an absolute value one greater than the maximum.
6. Mathematical solutions can avoid unnecessary string conversions and additional memory allocation.

## Related Problems

- [LeetCode 8 — String to Integer (atoi)](https://leetcode.com/problems/string-to-integer-atoi/)
- [LeetCode 9 — Palindrome Number](https://leetcode.com/problems/palindrome-number/)
- [LeetCode 66 — Plus One](https://leetcode.com/problems/plus-one/)
- [LeetCode 190 — Reverse Bits](https://leetcode.com/problems/reverse-bits/)

## Repository Structure

```text
LeetCode-Solutions/
└── Medium/
    └── Go/
        └── 7_Reverse_Integer.go
```

## References

- [LeetCode Problem 7 — Reverse Integer](https://leetcode.com/problems/reverse-integer/)
- [Go Documentation](https://go.dev/doc/)
- [Go Language Specification — Integer Operators](https://go.dev/ref/spec#Integer_operators)

---

**Problem:** 7 — Reverse Integer  
**Difficulty:** Medium  
**Language:** Go  
**Topics:** Math, Integer Manipulation

**Author:** [Jeremiah Ogingo](https://github.com/Jeremiahogingo)