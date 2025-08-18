// Package day02 contains solutions for Advent of Code 2024 Day 2.
//
// It provides two entry points:
//   - SolvePart1: Reads a puzzle input where each line is a space-separated
//     list of integers (a report). It counts how many reports are safe under
//     Part 1 rules: levels must be strictly monotonic (all increasing or all
//     decreasing), and each adjacent difference must be between 1 and 3
//     inclusive.
//   - SolvePart2: Counts how many reports are safe under the "Problem Dampener"
//     rule. A report is safe if it is already safe by Part 1 rules, or if
//     removing exactly one level makes it safe.
//
// Both functions use a shared.FileDispatcher to read input and return
// ErrInvalidReport for malformed reports and an error when the input file is
// empty.
package day02
