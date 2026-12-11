package day11

import (
	"aoc2026/utils"
	"fmt"
)

func Run() error {
	input, err := utils.ReadLines("day11/input.txt")
	if err != nil {
		return err
	}

	fmt.Println(solvePartOne(input))
	fmt.Println(solvePartTwo(input))

	return nil
}
