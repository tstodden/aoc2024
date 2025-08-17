package day01

import (
	"slices"

	"github.com/tstodden/aoc2024/internal/shared"
)

// SolvePart1 is a placeholder for Advent of Code 2024 Day 1 Part 1.
// Provide the puzzle input as a string and return the computed answer.
// This function currently returns an empty string and should be implemented later.
func SolvePart1(input string, fd shared.FileDispatcher) (int, error) {
	// TODO: implement Day 1 Part 1 solution
	return 0, nil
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
