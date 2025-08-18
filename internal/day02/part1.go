package day02

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/tstodden/aoc2024/internal/shared"
)

// ErrInvalidReport is returned when a report is not formatted properly.
var ErrInvalidReport = errors.New("invalid report format")

const (
	dirUnknown int = iota
	dirIncreasing
	dirDecreasing
)

// SolvePart1 processes the input file to count lines that meet the safety criteria.
func SolvePart1(filePath string, fd shared.FileDispatcher) (int, error) {
	lineList, err := fd.GetFileLines(filePath)
	if err != nil {
		return 0, err
	}
	if len(lineList) == 0 {
		return 0, fmt.Errorf("%w: empty input", ErrInvalidReport)
	}

	count := 0
	for _, line := range lineList {
		isSafe, err := IsSafe(line)
		if err != nil {
			return 0, err
		}
		if isSafe {
			count += 1
		}
	}
	return count, nil
}

// IsSafe determines whether a report (a space-separated list of integers)
// is safe, according to AoC 2024 Day 2 Part 1 rules:
//   - Levels must be strictly monotonic: all increasing or all decreasing.
//   - Each adjacent difference must be between 1 and 3 inclusive.
//
// Parsing errors return false with ErrInvalidReport.
func IsSafe(report string) (bool, error) {
	levelList, err := parseReport(report)
	if err != nil {
		return false, err
	}
	if len(levelList) == 1 {
		return true, nil
	}

	dir := dirUnknown
	for i := 1; i < len(levelList); i++ {
		levelDiff := levelList[i] - levelList[i-1]
		if levelDiff < -3 || levelDiff == 0 || levelDiff > 3 {
			return false, nil
		}

		if dir == dirUnknown {
			if levelDiff > 0 {
				dir = dirIncreasing
			} else {
				dir = dirDecreasing
			}
		} else {
			// Must maintain the same direction.
			if dir == dirIncreasing && levelDiff < 0 {
				return false, nil
			}
			if dir == dirDecreasing && levelDiff > 0 {
				return false, nil
			}
		}
	}

	return true, nil
}

// parseReport converts a space-separated string of integers into a slice of ints.
// It returns ErrInvalidReport if any parsing error occurs or if the input is empty.
func parseReport(report string) ([]int, error) {
	fields := strings.Fields(report)
	if len(fields) == 0 {
		return nil, fmt.Errorf("%w: empty report", ErrInvalidReport)
	}

	levelList := make([]int, len(fields))
	for i, level := range fields {
		levelInt, err := strconv.Atoi(level)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidReport, err)
		}
		levelList[i] = levelInt
	}
	return levelList, nil
}
