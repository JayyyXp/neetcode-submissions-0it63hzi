func maxScore(s string) int {
    
	right := strings.Count(s, "1")
	left := 0
	ans := 0
	for i := 0; i < len(s) - 1; i++ {
		if s[i] == '0' {
			left += 1
		} else {
			right -= 1
		}

		ans = max(ans, left + right)
	} 

	return ans
}