package day01

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tstodden/aoc2024/internal/shared"
)

// SolvePart2 reads the puzzle input file via the provided FileDispatcher,
// parses two whitespace-separated integer columns, and returns the similarity
// score per the AoC 2024 Day 1 Part 2 rules.
func SolvePart2(filePath string, fd shared.FileDispatcher) (int, error) {
	lineList, err := fd.GetFileLines(filePath)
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

	return CalculateSimilarityScore(leftInts, rightInts), nil
}

// CalculateSimilarityScore computes the AoC Day 1 Part 2 similarity score.
// For each number in the left list, it adds a number * (count of that number in the right list).
func CalculateSimilarityScore(left []int, right []int) int {
	freq := make(map[int]int, len(right))
	for _, v := range right {
		freq[v] += 1
	}

	total := 0
	for _, i := range left {
		if count, ok := freq[i]; ok {
			total += i * count
		}
	}
	return total
}
