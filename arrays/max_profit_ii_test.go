package arrays

import (
	"testing"
)

func TestMaxProfit2(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{"test1", []int{7, 1, 5, 3, 6, 4}, 7},
		{"test2", []int{1, 2, 3, 4, 5}, 4},
		{"test3", []int{7, 6, 4, 3, 1}, 0},
	    {"test4", []int{5}, 0},
		{"test5", []int{1, 5, 1, 5}, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxProfit2(tt.prices)
			if got != tt.want {
				t.Fatalf("got = %d want = %d", got, tt.want)
			}
		})
	}
}
