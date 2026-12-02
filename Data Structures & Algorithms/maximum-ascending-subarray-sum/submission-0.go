func maxAscendingSum(nums []int) int {
    
	prev := math.MaxInt
	acc := 0
	ans := 0
	for _, v := range nums {
		if v > prev {
			acc += v
		} else {
			ans = max(ans, acc)
			acc = v
		}
		prev = v
	}

	ans = max(ans, acc)

	return ans

}