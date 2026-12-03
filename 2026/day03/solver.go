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

			for k, other := range lines {
				for l, c := range other {
					if c != '#' || (i == k && j == l) {
						continue
					}

					x3 := k + (l - j)
					y3 := l - (k - i)

					x4 := i + (l - j)
					y4 := j - (k - i)

					if x3 < 0 || x3 >= len(lines) ||
						x4 < 0 || x4 >= len(lines) ||
						y3 < 0 || y3 >= len(line) ||
						y4 < 0 || y4 >= len(line) {
						continue
					}

					if lines[x3][y3] == '#' && lines[x4][y4] == '#' {
						result += 1
					}
				}
			}
		}
	}

	return strconv.Itoa(result / 4)
}
