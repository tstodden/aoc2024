package shared

import (
	"os"
	"strings"
)

type FileDispatcher interface {
	GetFileLines(path string) []string
}

type FakeFileDispatcher struct {
	FileContents map[string]string
}

func (fd FakeFileDispatcher) GetFileLines(path string) []string {
	content, ok := fd.FileContents[path]
	if !ok {
		return []string{}
	}
	// Split by a newline and remove a trailing empty element if the content ends with a newline.
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// ConcreteFileDispatcher reads files from the OS filesystem.
// It returns an empty slice if the file cannot be read.
type ConcreteFileDispatcher struct{}

func (ConcreteFileDispatcher) GetFileLines(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return []string{}
	}
	lines := strings.Split(string(b), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
