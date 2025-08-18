package day02_test

import (
	"errors"
	"testing"

	"github.com/tstodden/aoc2024/internal/day02"
)

func TestIsSafeWithDampener(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedGot bool
		expectedErr error
	}{
		{
			name:        "SafeDecreasing",
			input:       "7 6 4 2 1",
			expectedGot: true,
			expectedErr: nil,
		},
		{
			name:        "UnsafeIncreaseTooHigh",
			input:       "1 2 7 8 9",
			expectedGot: false,
			expectedErr: nil,
		},
		{
			name:        "UnsafeDecreasing",
			input:       "9 7 6 2 1",
			expectedGot: false,
			expectedErr: nil,
		},
		{
			name:        "SafeChangeDirection",
			input:       "1 3 2 4 5",
			expectedGot: true,
			expectedErr: nil,
		},
		{
			name:        "SafeLevel",
			input:       "8 6 4 4 1",
			expectedGot: true,
			expectedErr: nil,
		},
		{
			name:        "SafeIncreasing",
			input:       "1 3 6 7 9",
			expectedGot: true,
			expectedErr: nil,
		},
		{
			name:        "ErrEmptyReport",
			input:       "",
			expectedGot: false,
			expectedErr: day02.ErrInvalidReport,
		},
		{
			name:        "ErrTextValue",
			input:       "1 two 3",
			expectedGot: false,
			expectedErr: day02.ErrInvalidReport,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := day02.IsSafeWithDampener(tt.input)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("unexpected error: got %v, want %v", err, tt.expectedErr)
			}
			if got != tt.expectedGot {
				t.Errorf("IsSafeWithDampener() = %v, want %v", got, tt.expectedGot)
			}
		})
	}
}
