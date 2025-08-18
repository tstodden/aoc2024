package day02

import "slices"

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
