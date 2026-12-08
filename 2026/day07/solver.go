package day07

import (
	"math"
	"strconv"
	"strings"
)

const (
	At int = iota
	From
	Between
)

type Instruction struct {
	Operation int
	X         *int
	Y         *int
	XLetter   *string
	YLetter   *string
	XSign     *bool
	YSign     *bool
}

func solvePartOne(lines []string) string {
	return solve(lines, "SHOVEL")
}

func solvePartTwo(lines []string) string {
	return solve(lines, "X")
}

func solve(lines []string, target string) string {
	m := parseInstructions(lines)
	x, y := resolveValue(m, target)

	return strconv.Itoa(x) + "," + strconv.Itoa(y)
}

func parseInstructions(lines []string) map[string][]Instruction {
	m := make(map[string][]Instruction)

	for _, line := range lines {
		parts := strings.Split(line, " is ")
		key := parts[0]

		if strings.Contains(parts[1], "at") {
			subParts := strings.Split(parts[1], ",")
			valueX := strings.TrimPrefix(subParts[0], "at ")
			valueY := subParts[1]

			xInt, e := strconv.Atoi(valueX)
			if e != nil {
				panic(e)
			}
			yInt, e := strconv.Atoi(valueY)
			if e != nil {
				panic(e)
			}

			m[key] = append(m[key], Instruction{
				Operation: At,
				X:         &xInt,
				Y:         &yInt,
			})
		} else if strings.Contains(parts[1], "from") {
			subParts := strings.Split(parts[1], " from ")
			xAndY := strings.Split(subParts[0], ",")
			xWithSign := xAndY[0]
			yWithSign := xAndY[1]

			xInt, e := strconv.Atoi(xWithSign[1:])
			if e != nil {
				panic(e)
			}
			yInt, e := strconv.Atoi(yWithSign[1:])
			if e != nil {
				panic(e)
			}

			xSign := xWithSign[0] == '+'
			ySign := yWithSign[0] == '+'

			m[key] = append(m[key], Instruction{
				Operation: From,
				X:         &xInt,
				Y:         &yInt,
				XLetter:   &subParts[1],
				YLetter:   &subParts[1],
				XSign:     &xSign,
				YSign:     &ySign,
			})
		} else if strings.Contains(parts[1], "between") {
			subParts := strings.Split(parts[1], " and ")
			letterOne := strings.TrimPrefix(subParts[0], "between ")
			letterTwo := subParts[1]

			m[key] = append(m[key], Instruction{
				Operation: Between,
				XLetter:   &letterOne,
				YLetter:   &letterTwo,
			})
		}
	}

	return m
}

func resolveValue(
	m map[string][]Instruction,
	target string,
) (int, int) {
	indices := make(map[string]int)

	addIndex := func(key string) {
		if _, ok := indices[key]; !ok {
			indices[key] = len(indices)
		}
	}

	for key, instructions := range m {
		addIndex(key)

		for _, v := range instructions {
			if v.XLetter != nil {
				addIndex(*v.XLetter)
			}

			if v.YLetter != nil {
				addIndex(*v.YLetter)
			}
		}
	}

	n := len(indices)
	matrix := make([][]float64, 0)

	for key, instructions := range m {
		for _, v := range instructions {
			row := make([]float64, n+2)
			i := indices[key]

			switch v.Operation {
			case At:
				row[i] = 1
				row[n] = float64(*v.X)
				row[n+1] = float64(*v.Y)

			case From:
				row[i] += 1
				row[indices[*v.XLetter]] -= 1

				row[n] = float64(*v.X)
				row[n+1] = float64(*v.Y)

				if !*v.XSign {
					row[n] *= -1
				}

				if !*v.YSign {
					row[n+1] *= -1
				}

			case Between:
				row[i] += 2
				row[indices[*v.XLetter]] -= 1
				row[indices[*v.YLetter]] -= 1
			}

			matrix = append(matrix, row)
		}
	}

	eliminate(matrix, n)

	targetIndex, ok := indices[target]
	if !ok {
		panic("target not found")
	}

	const eps = 1e-9

	for _, row := range matrix {
		if math.Abs(row[targetIndex]) < eps {
			continue
		}

		isolated := true

		for j := range n {
			if j != targetIndex && math.Abs(row[j]) > eps {
				isolated = false
				break
			}
		}

		if isolated {
			return int(math.Round(row[n] / row[targetIndex])),
				int(math.Round(row[n+1] / row[targetIndex]))
		}
	}

	panic("target cannot be uniquely resolved")
}

func eliminate(matrix [][]float64, n int) {
	const eps = 1e-9

	pivotRow := 0

	for col := 0; col < n && pivotRow < len(matrix); col++ {
		best := pivotRow

		for r := pivotRow + 1; r < len(matrix); r++ {
			if math.Abs(matrix[r][col]) >
				math.Abs(matrix[best][col]) {
				best = r
			}
		}

		if math.Abs(matrix[best][col]) < eps {
			continue
		}

		matrix[pivotRow], matrix[best] =
			matrix[best], matrix[pivotRow]

		pivot := matrix[pivotRow][col]

		for j := col; j < n+2; j++ {
			matrix[pivotRow][j] /= pivot
		}

		for r := range matrix {
			if r == pivotRow {
				continue
			}

			factor := matrix[r][col]

			if math.Abs(factor) < eps {
				continue
			}

			for j := col; j < n+2; j++ {
				matrix[r][j] -= factor * matrix[pivotRow][j]
			}
		}

		pivotRow++
	}
}
