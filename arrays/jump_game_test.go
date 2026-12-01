package arrays

import (
	"testing"
)

func TestCanJump(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		{"test1", []int{2, 3, 1, 1, 4}, true},
		{"test2", []int{3, 2, 1, 0, 4}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if canJump(tt.nums) != tt.want {
				t.Fatalf("expected %t but got %t", tt.want, !tt.want)
			}
		})
	}
}
