func maxDifference(s string) int {
	counts := make(map[rune]int)
	for _, r := range s {
		counts[r]++
	}
	minEven := math.MaxInt
	maxOdd := math.MinInt
	for _,v := range counts {
		if v % 2 == 0 {
			minEven = min(minEven, v)
		} else {
			maxOdd = max(maxOdd, v)
		}
	}

	return maxOdd - minEven
}
