package day02_test

import (
	"errors"
	"testing"

	"github.com/tstodden/aoc2024/internal/day02"
)

func TestIsSafe(t *testing.T) {
	tests := []struct {
		name     string
		report   string
		expected bool
	}{
		{
			name:     "SafeDecreasing",
			report:   "7 6 4 2 1",
			expected: true,
		},
		{
			name:     "UnsafeIncreaseTooHigh",
			report:   "1 2 7 8 9",
			expected: false,
		},
		{
			name:     "UnsafeDecreasing",
			report:   "9 7 6 2 1",
			expected: false,
		},
		{
			name:     "UnsafeChangeDirection",
			report:   "1 3 2 4 5",
			expected: false,
		},
		{
			name:     "UnsafeLevel",
			report:   "8 6 4 4 1",
			expected: false,
		},
		{
			name:     "SafeIncreasing",
			report:   "1 3 6 7 9",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := day02.IsSafe(tt.report)

			if !errors.Is(err, nil) {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.expected {
				t.Errorf("IsSafe() = %v, want %v", got, tt.expected)
			}
		})
	}
}
