package arrays

func jump(nums []int) int {
	end := 0
	jump := 0
	max_step := 0
	for i := 0; i < len(nums)-1; i++ {
		max_step = max(max_step, i+nums[i])
		if i == end {
			jump++
			end = max_step
		}
	}
	return jump
}
