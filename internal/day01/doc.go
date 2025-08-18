// Package day01 contains solutions for Advent of Code 2024 Day 1.
//
// It provides two entry points:
//   - SolvePart1: Reads a puzzle input consisting of lines with two
//     whitespace-separated integers (two columns). It computes the total
//     distance by sorting each column independently and summing the absolute
//     differences of corresponding pairs.
//   - SolvePart2: Reads the same input format and computes the similarity
//     score. For each value in the left column, it adds value * (number of
//     times that value appears in the right column).
//
// Both functions use a shared.FileDispatcher to read input and return
// ErrInvalidInput when the file has empty lines, malformed rows, non-integer
// values, or mismatched column lengths.
package day01
