package day06

import (
	"aoc2026/utils"
	"fmt"
)

func Run() error {
	input, err := utils.ReadLines("day06/input.txt")
	if err != nil {
		return err
	}

	fmt.Println(solvePartOne(input))
	fmt.Println(solvePartTwo(input))

	return nil
}
