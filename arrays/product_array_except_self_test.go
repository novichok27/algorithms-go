package arrays

import (
	"slices"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{"test1", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"test2", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{"test3", []int{0}, []int{1}},
		{"test4", []int{1, 0}, []int{0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := productExceptSelf(tt.nums)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("expected = %v but got = %v", tt.want, got)
			}
		})
	}
}
