package shared_test

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/tstodden/aoc2024/internal/shared"
)

func TestFakeFileDispatcher_GetFileLines(t *testing.T) {
	tests := []struct {
		name         string
		inputContent string
		fileName     string
		expectedGot  []string
		expectedErr  error
	}{
		{
			name:         "SingleLine",
			inputContent: "hello\n",
			fileName:     "input.txt",
			expectedGot:  []string{"hello"},
			expectedErr:  nil,
		},
		{
			name:         "MultipleLines",
			inputContent: "hello\nworld",
			fileName:     "input.txt",
			expectedGot:  []string{"hello", "world"},
			expectedErr:  nil,
		},
		{
			name:         "MultipleLinesEndNewline",
			inputContent: "hello\nworld\n",
			fileName:     "input.txt",
			expectedGot:  []string{"hello", "world"},
			expectedErr:  nil,
		},
		{
			name:         "Whitespace",
			inputContent: "hello test\nworld",
			fileName:     "input.txt",
			expectedGot:  []string{"hello test", "world"},
			expectedErr:  nil,
		},
		{
			name:         "FileNotExist",
			inputContent: "",
			fileName:     "not-found.txt",
			expectedGot:  []string{},
			expectedErr:  os.ErrNotExist,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fd := shared.FakeFileDispatcher{
				FileContents: map[string]string{"input.txt": tt.inputContent},
			}

			got, err := fd.GetFileLines(tt.fileName)

			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tt.expectedGot) {
				t.Errorf("GetFileLines() = %q, want %q", got, tt.expectedGot)
			}
		})
	}
}
