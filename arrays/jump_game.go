package arrays

func canJump(nums []int) bool {
	maxJump := 0
	for i, val := range nums {
		if i > maxJump {
			return false
		}
		maxJump = max(maxJump, i+val)
	}
	return true
}
