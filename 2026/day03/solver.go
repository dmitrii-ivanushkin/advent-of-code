package day03

import (
	"strconv"
)

func solvePartOne(lines []string) string {
	result := 0

	for i, line := range lines {
		for j, c := range line {

			if c != '#' {
				continue
			}

			for w := j + 1; w < len(line); w++ {
				if w-j+i < len(line) &&
					lines[i][w] == '#' &&
					lines[w-j+i][j] == '#' &&
					lines[w-j+i][w] == '#' {
					result += 1
				}
			}
		}
	}

	return strconv.Itoa(result)
}

func solvePartTwo(lines []string) string {
	result := 0

	for i, line := range lines {
		for j, c := range line {
			if c != '#' {
				continue
			}
		}
	}

	return strconv.Itoa(result / 4)
}
