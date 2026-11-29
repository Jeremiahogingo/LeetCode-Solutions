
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
