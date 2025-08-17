package day01_test

import (
	"errors"
	"os"
	"testing"

	"github.com/tstodden/aoc2024/internal/day01"
	"github.com/tstodden/aoc2024/internal/shared"
)

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedGot int
		expectedErr error
		fileName    string
	}{
		{
			name:        "SingleDigits",
			input:       "1   4\n2   5\n3   6\n",
			expectedGot: 9,
			expectedErr: nil,
			fileName:    "input.txt",
		},
		{
			name:        "MultipleDigits",
			input:       "11   14\n12   15\n23   26\n",
			expectedGot: 9,
			expectedErr: nil,
			fileName:    "input.txt",
		},
		{
			name:        "MixedDigits",
			input:       "1   14\n2   15\n3   16\n",
			expectedGot: 39,
			expectedErr: nil,
			fileName:    "input.txt",
		},
		{
			name:        "FileNotExists",
			input:       "",
			expectedGot: 0,
			expectedErr: os.ErrNotExist,
			fileName:    "not-exist.txt",
		},
		{
			name:        "TextValue",
			input:       "test   2\n",
			expectedGot: 0,
			expectedErr: day01.ErrInvalidInput,
			fileName:    "input.txt",
		},
		{
			name:        "TooManyValuesOnLine",
			input:       "1   2   3\n",
			expectedGot: 0,
			expectedErr: day01.ErrInvalidInput,
			fileName:    "input.txt",
		},
		{
			name:        "EmptyInput",
			input:       "\n",
			expectedGot: 0,
			expectedErr: day01.ErrInvalidInput,
			fileName:    "input.txt",
		},
		{
			name:        "MismatchedSizes",
			input:       "1   2\n3\n",
			expectedGot: 0,
			expectedErr: day01.ErrInvalidInput,
			fileName:    "input.txt",
		},
		{
			name:        "EmptyLine",
			input:       "1   3\n\n4   6",
			expectedGot: 0,
			expectedErr: day01.ErrInvalidInput,
			fileName:    "input.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fd := shared.FakeFileDispatcher{FileContents: map[string]string{"input.txt": tt.input}}

			result, err := day01.SolvePart1(tt.fileName, fd)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("unexpected error: got %v, want %v", err, tt.expectedErr)
			}
			if result != tt.expectedGot {
				t.Errorf("SolvePart1() = %v, want %v", result, tt.expectedGot)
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
