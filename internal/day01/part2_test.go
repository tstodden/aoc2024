package day01_test

import (
	"testing"

	"github.com/tstodden/aoc2024/internal/day01"
)

func TestCalculateSimilarityScore(t *testing.T) {
	tests := []struct {
		name        string
		left        []int
		right       []int
		expectedGot int
	}{
		{
			name:        "MultipleMatches",
			left:        []int{3, 3, 3},
			right:       []int{3, 3, 3},
			expectedGot: 27,
		},
		{
			name:        "OneMatch",
			left:        []int{1, 2, 3},
			right:       []int{2, 2, 4},
			expectedGot: 4,
		},
		{
			name:        "NoMatches",
			left:        []int{1, 2, 3},
			right:       []int{4, 4, 4},
			expectedGot: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := day01.CalculateSimilarityScore(tt.left, tt.right)

			if got != tt.expectedGot {
				t.Errorf("CalculateSimilarityScore() = %v, want %v", got, tt.expectedGot)
			}
		})
	}
}
