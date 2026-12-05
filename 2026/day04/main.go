package day04

import (
	"aoc2026/utils"
	"fmt"
)

func Run() error {
	input, err := utils.ReadLines("day04/input.txt")
	input2, err := utils.ReadLine("day04/input.txt")
	if err != nil {
		return err
	}

	fmt.Println(solvePartOne(input))
	fmt.Println(solvePartTwo(input2))

	return nil
}
