func buyChoco(prices []int, money int) int {
	sort.Ints(prices)

	choco := prices[0] + prices[1]
	fmt.Println(choco)
	if choco <= money {
		return money - choco
	}
	return money
}
