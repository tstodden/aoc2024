package main

import (
	"fmt"

	"github.com/tstodden/aoc2024/internal/day01"
	"github.com/tstodden/aoc2024/internal/shared"
)

func main() {
	result, err := day01.SolvePart2("inputs/day01.txt", shared.ConcreteFileDispatcher{})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Result: %d\n", result)
}
