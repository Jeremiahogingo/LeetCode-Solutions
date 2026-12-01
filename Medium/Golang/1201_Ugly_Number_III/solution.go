package main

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
