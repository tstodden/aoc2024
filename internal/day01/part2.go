package day01

import "github.com/tstodden/aoc2024/internal/shared"

// SolvePart2 is a placeholder for Advent of Code 2024 Day 1 Part 2.
// Provide the puzzle input as a string and return the computed answer.
// This function currently returns an empty string and should be implemented later.
func SolvePart2(filePath string, fd shared.FileDispatcher) (int, error) {
	// TODO: implement Day 1 Part 2 solution
	return 0, nil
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
