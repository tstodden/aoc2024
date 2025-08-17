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
