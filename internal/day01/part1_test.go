package day01_test

import (
	"testing"

	"github.com/tstodden/aoc2024/internal/day01"
)

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "example case",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := day01.SolvePart1(tt.input)
			if result != tt.expected {
				t.Errorf("SolvePart1() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCalculateDistance(t *testing.T) {
	tests := []struct {
		name        string
		first       []int
		second      []int
		expectedGot int
	}{
		{
			name:        "ConsistentInOrder",
			first:       []int{1, 2, 3},
			second:      []int{4, 5, 6},
			expectedGot: 9,
		},
		{
			name:        "VariableInOrder",
			first:       []int{1, 3, 4},
			second:      []int{2, 6, 8},
			expectedGot: 8,
		},
		{
			name:        "ConsistentOutOfOrder",
			first:       []int{2, 1, 3},
			second:      []int{5, 6, 4},
			expectedGot: 9,
		},
		{
			name:        "VariableOutOfOrder",
			first:       []int{4, 3, 1},
			second:      []int{2, 8, 6},
			expectedGot: 8,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := day01.CalculateDistance(tt.first, tt.second)

			if got != tt.expectedGot {
				t.Errorf("CalculateDistance() = %v, want %v", got, tt.expectedGot)
			}
		})
	}
}
