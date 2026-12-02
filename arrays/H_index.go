package arrays

func hIndex(citations []int) int {
	n := len(citations)
	cnt_sort := make([]int, n+1)
	for _, val := range citations {
		cnt_sort[min(val, n)]++
	}

	total := 0
	for i := len(cnt_sort) - 1; i >= 0; i-- {
		total += cnt_sort[i]
		if total >= i {
			return i
		}
	}
	return 0
}
