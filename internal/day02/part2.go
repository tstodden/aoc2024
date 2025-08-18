package day02

import (
	"fmt"
	"slices"

	"github.com/tstodden/aoc2024/internal/shared"
)

// SolvePart2 processes the input file to count lines that meet the safety criteria.
func SolvePart2(filePath string, fd shared.FileDispatcher) (int, error) {
	lineList, err := fd.GetFileLines(filePath)
	if err != nil {
		return 0, err
	}
	if len(lineList) == 0 {
		return 0, fmt.Errorf("%w: empty input", ErrInvalidReport)
	}

	count := 0
	for _, line := range lineList {
		isSafe, err := IsSafeWithDampener(line)
		if err != nil {
			return 0, err
		}
		if isSafe {
			count += 1
		}
	}
	return count, nil
}

// IsSafeWithDampener determines whether a report is safe under Part 2 rules:
// it is safe if it is already safe by Part 1 rules, or if removing exactly one
// level makes it safe.
func IsSafeWithDampener(report string) (bool, error) {
	levels, err := parseReport(report)
	if err != nil {
		return false, err
	}

	if isSafeLevels(levels) {
		return true, nil
	}

	for i := 0; i < len(levels); i++ {
		reduced := slices.Delete(slices.Clone(levels), i, i+1)
		if isSafeLevels(reduced) {
			return true, nil
		}
	}
	return false, nil
}
