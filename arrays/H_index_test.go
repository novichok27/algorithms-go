package arrays

import (
	"testing"
)

func TestHIndex(t *testing.T) {
	tests := []struct {
		name      string
		citations []int
		hIndex    int
	}{
		{"test1", []int{3, 0, 6, 1, 5}, 3},
		{"test2", []int{1, 3, 1}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hIndex(tt.citations)
			if got != tt.hIndex {
				t.Fatalf("expected = %d but got = %d", tt.hIndex, got)
			}
		})
	}
}
