package shared_test

import (
	"slices"
	"testing"

	"github.com/tstodden/aoc2024/internal/shared"
)

func TestFakeFileDispatcher_GetFileLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "SingleLine",
			input:    "hello\n",
			expected: []string{"hello"},
		},
		{
			name:     "MultipleLines",
			input:    "hello\nworld",
			expected: []string{"hello", "world"},
		},
		{
			name:     "MultipleLinesEndNewline",
			input:    "hello\nworld\n",
			expected: []string{"hello", "world"},
		},
		{
			name:     "Whitespace",
			input:    "hello test\nworld",
			expected: []string{"hello test", "world"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fd := shared.FakeFileDispatcher{
				FileContents: map[string]string{"input.txt": tt.input},
			}

			result := fd.GetFileLines("input.txt")

			if !slices.Equal(result, tt.expected) {
				t.Errorf("GetFileLines() = %q, want %q", result, tt.expected)
			}
		})
	}
}
