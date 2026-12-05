package day04

import (
	"strconv"
	"strings"
)

func solvePartOne(lines []string) string {
	result := 0

	for _, line := range lines {
		result += calculate(line)
	}

	return strconv.Itoa(result)
}

func solvePartTwo(line string) string {
	line = strings.ReplaceAll(line, "\n", "")

	return strconv.Itoa(calculate(line))
}

func calculate(line string) int {
	result := 0

	for period := 1; period <= len(line); period++ {
		instructions := make([]byte, period)
		valid := true

		for i := range line {
			color := line[i]

			if color == '?' {
				continue
			}

			pos := i % period

			if instructions[pos] == 0 {
				instructions[pos] = color
			} else if instructions[pos] != color {
				valid = false
				break
			}
		}

		if valid {
			result += period
			break
		}
	}

	return result
}
