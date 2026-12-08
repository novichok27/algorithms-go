package arrays

import (
	"testing"
)

func TestCandy(t *testing.T) {
	tests := []struct {
		name    string
		ratings []int
		want    int
	}{
		{"test1", []int{1, 0, 2}, 5},
		{"test2", []int{1, 2, 2}, 4},
		{"test3", []int{1, 0, 3, 2}, 6},
		{"test4", []int{1, 2, 87, 87, 87, 2, 1}, 13},
		{"test5", []int{3, 2, 1}, 6},
		{"test6", []int{2, 1}, 3},
		{"test7", []int{1, 2}, 3},
		{"test8", []int{5}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := candy(tt.ratings)
			if got != tt.want {
				t.Fatalf("Expected = %d but got = %d", tt.want, got)
			}
		})
	}
}
