func plusOne(digits []int) []int {
    
	N := len(digits)
	carry := 1
	for i := N-1; i >= 0; i-- {
		digits[i] += carry
		if digits[i] > 9 {
			carry = 1
			digits[i] = 0
		} else {
			carry = 0
		}
	}
	if carry == 1 {
		digits = append([]int{1}, digits...)
	}
	

	return digits
}
