package day02

import (
	"strconv"
	"strings"
)

// IsSafe determines whether a report (a space-separated list of integers)
// is safe, according to AoC 2024 Day 2 Part 1 rules:
//   - Levels must be strictly monotonic: all increasing or all decreasing.
//   - Each adjacent difference must be between 1 and 3 inclusive.
//
// Parsing errors result in an unsafe report (false).
func IsSafe(report string) bool {
	fields := strings.Fields(report)
	if len(fields) == 0 {
		return false
	}

	levels := make([]int, len(fields))
	for i, f := range fields {
		v, err := strconv.Atoi(f)
		if err != nil {
			return false
		}
		levels[i] = v
	}

	if len(levels) == 1 {
		// Single value is trivially monotonic and differences are vacuously within range.
		return true
	}

	// Determine a direction from the first non-zero diff and validate all diffs.
	// dir: +1 for increasing, -1 for decreasing, 0 unknown yet.
	dir := 0
	for i := 1; i < len(levels); i++ {
		diff := levels[i] - levels[i-1]
		if diff == 0 {
			return false
		}

		abs := diff
		if abs < 0 {
			abs = -abs
		}
		if abs < 1 || abs > 3 {
			return false
		}

		if dir == 0 {
			if diff > 0 {
				dir = 1
			} else {
				dir = -1
			}
		} else {
			// Must maintain the same direction.
			if dir == 1 && diff < 0 {
				return false
			}
			if dir == -1 && diff > 0 {
				return false
			}
		}
	}

	return true
}
