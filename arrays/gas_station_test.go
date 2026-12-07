package arrays

import (
	"testing"
)

func TestCanCompleteCircuit(t *testing.T) {
	tests := []struct {
		name string
		gas  []int
		cost []int
		want int
	}{
		{"test1", []int{1, 2, 3, 4, 5}, []int{3, 4, 5, 1, 2}, 3},
		{"test2", []int{2, 3, 4}, []int{3, 4, 3}, -1},
		{"test3", []int{2, 2, 3}, []int{2, 3, 1}, 2},
		{"test4", []int{5}, []int{4}, 0},
		{"test5", []int{1}, []int{2}, -1},
		{"test6", []int{3, 1, 1}, []int{1, 2, 2}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canCompleteCircuit(tt.gas, tt.cost)
			if got != tt.want {
				t.Fatalf("Expected = %d but got = %d", tt.want, got)
			}
		})
	}
}
