package arrays

func maxProfit2(prices []int) int {
	left := prices[0]
	profit := 0
	for _, val := range prices {
		if val > left {
			profit += val - left
		}
		left = val
	}
	return profit
}
