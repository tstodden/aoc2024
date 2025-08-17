package day01

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/tstodden/aoc2024/internal/shared"
)

// ErrInvalidInput is returned when the input file contains malformed lines or values.
var ErrInvalidInput = errors.New("invalid input")

// SolvePart1 reads the puzzle input file via the provided FileDispatcher,
// parses two whitespace-separated integer columns, and returns the total
// distance per the AoC 2024 Day 1 Part 1 rules.
func SolvePart1(path string, fd shared.FileDispatcher) (int, error) {
	lineList, err := fd.GetFileLines(path)
	if err != nil {
		return 0, err
	}

	leftInts := make([]int, 0, len(lineList))
	rightInts := make([]int, 0, len(lineList))

	for _, line := range lineList {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			return 0, fmt.Errorf("%w: empty line", ErrInvalidInput)
		}
		if len(fields) != 2 {
			return 0, fmt.Errorf("%w: %q", ErrInvalidInput, line)
		}

		left, err := strconv.Atoi(fields[0])
		if err != nil {
			return 0, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		right, err := strconv.Atoi(fields[1])
		if err != nil {
			return 0, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		leftInts = append(leftInts, left)
		rightInts = append(rightInts, right)
	}

	if len(leftInts) == 0 {
		return 0, fmt.Errorf("%w: empty input", ErrInvalidInput)
	}

	if len(leftInts) != len(rightInts) {
		return 0, fmt.Errorf("%w: mismatched column lengths: %d vs %d", ErrInvalidInput, len(leftInts), len(rightInts))
	}

	return CalculateDistance(leftInts, rightInts), nil
}

// CalculateDistance computes the total distance between two lists.
func CalculateDistance(first []int, second []int) int {
	// Work on copies to avoid mutating the inputs
	a := append([]int{}, first...)
	b := append([]int{}, second...)

	slices.Sort(a)
	slices.Sort(b)

	total := 0
	for i := 0; i < len(a); i++ {
		diff := a[i] - b[i]
		if diff < 0 {
			diff = -diff
		}
		total += diff
	}
	return total
}
