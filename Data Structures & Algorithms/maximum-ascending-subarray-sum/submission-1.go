func maxAscendingSum(nums []int) int {
    
	prev := math.MaxInt
	acc := 0
	ans := 0
	for _, v := range nums {
		if v > prev {
			acc += v
		} else {
			acc = v
		}
		ans = max(ans, acc)
		prev = v
	}

	return ans

}