func plusOne(digits []int) []int {
    
	N := len(digits)
	carry := 1
	for i := N-1; i >= 0; i-- {
		digits[i] += carry
		if digits[i] > 9 {
			carry = 1
			digits[i] = 0
		} else {
			return digits
		}
	}
	ret := make([]int, N+1)
	ret[0] = 1
	return ret
}
