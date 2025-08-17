package day01_test

import (
	"errors"
	"os"
	"testing"

	"github.com/tstodden/aoc2024/internal/day01"
	"github.com/tstodden/aoc2024/internal/shared"
)

func TestSolvePart2(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedGot int
		expectedErr error
		fileName    string
	}{
		{
			name:        "MultipleMatches",
			input:       "3   3\n3   3\n3   3\n",
			expectedGot: 27,
			expectedErr: nil,
			fileName:    "input.txt",
		},
		{
			name:        "MultipleDigits",
			input:       "10   11\n10   12\n10   10\n",
			expectedGot: 30,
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

			got, err := day01.SolvePart2(tt.fileName, fd)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("unexpected error: got %v, want %v", err, tt.expectedErr)
			}
			if got != tt.expectedGot {
				t.Errorf("SolvePart2() = %v, want %v", got, tt.expectedGot)
			}
		})
	}
}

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
