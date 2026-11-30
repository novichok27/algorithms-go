package arrays

func maxProfit(prices []int) int {
	profit := 0
	min_v := prices[0]
	for _, val := range prices {
		min_v = min(val, min_v)
		profit = max(profit, val-min_v)
	}
	return profit
}
