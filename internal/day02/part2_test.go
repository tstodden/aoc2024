package day02_test

import (
	"errors"
	"os"
	"testing"

	"github.com/tstodden/aoc2024/internal/day02"
	"github.com/tstodden/aoc2024/internal/shared"
)

func TestSolvePart2(t *testing.T) {
	tests := []struct {
		name        string
		fileContent string
		filePath    string
		expectedGot int
		expectedErr error
	}{
		{
			name:        "MultipleReports",
			fileContent: "7 6 4 2 1\n1 2 7 8 9\n9 7 6 2 1\n1 3 2 4 5\n8 6 4 4 1\n1 3 6 7 9\n",
			filePath:    "input.txt",
			expectedGot: 4,
			expectedErr: nil,
		},
		{
			name:        "ErrEmptyReport",
			fileContent: "\n",
			filePath:    "input.txt",
			expectedGot: 0,
			expectedErr: day02.ErrInvalidReport,
		},
		{
			name:        "ErrTextValue",
			fileContent: "1 two 3\n",
			filePath:    "input.txt",
			expectedGot: 0,
			expectedErr: day02.ErrInvalidReport,
		},
		{
			name:        "ErrFileNotExist",
			fileContent: "",
			filePath:    "not-exist.txt",
			expectedGot: 0,
			expectedErr: os.ErrNotExist,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fd := shared.FakeFileDispatcher{FileContents: map[string]string{"input.txt": tt.fileContent}}

			got, err := day02.SolvePart2(tt.filePath, fd)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("unexpected error: got %v, want %v", err, tt.expectedErr)
			}
			if got != tt.expectedGot {
				t.Errorf("TestSolvePart2() = %v, want %v", got, tt.expectedGot)
			}
		})
	}
}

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
