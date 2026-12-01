package arrays

import (
	"testing"
)

func TestJump(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"test1", []int{2, 3, 1, 1, 4}, 2},
		{"test2", []int{2, 3, 0, 1, 4}, 2},
		{"test3", []int{1, 1, 1}, 2},
		{"test4", []int{2, 1}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := jump(tt.nums)
			if got != tt.want {
				t.Fatalf("expected = %d but got = %d", tt.want, got)
			}
		})
	}
}
