package day09

import "strconv"

const (
	Up = 1 << iota
	Right
	Down
	Left
)

const (
	Obstruction = 0
	Damage      = -1
)

var shapes = []int{
	Up | Down,
	Left | Right,
	Down | Right,
	Down | Left,
	Up | Right,
	Up | Left,
}

type Direction struct {
	dr, dc   int
	mask     int
	opposite int
}

var directions = []Direction{
	{-1, 0, Up, Down},
	{0, 1, Right, Left},
	{1, 0, Down, Up},
	{0, -1, Left, Right},
}

type Position struct {
	row, col int
}

func solvePartOne(lines []string) string {
	grid := parseGrid(lines)

	propagate(grid)

	return strconv.Itoa(calculateResult(grid))
}

func solvePartTwo(lines []string) string {
	grid := parseGrid(lines)

	if !solve(grid) {
		panic("No solution found")
	}

	return strconv.Itoa(calculateResult(grid))
}

func parseGrid(lines []string) [][]int {
	grid := make([][]int, len(lines))

	for row, line := range lines {
		grid[row] = make([]int, len(line))

		for col, el := range line {
			switch el {
			case '#':
				grid[row][col] = Obstruction
			case '.':
				grid[row][col] = Damage
			case '|':
				grid[row][col] = Up | Down
			case '-':
				grid[row][col] = Left | Right
			case 'F':
				grid[row][col] = Down | Right
			case '7':
				grid[row][col] = Down | Left
			case 'L':
				grid[row][col] = Up | Right
			case 'J':
				grid[row][col] = Up | Left
			}
		}
	}

	return grid
}

func getTile(grid [][]int, row, col int) int {
	if row < 0 || row >= len(grid) {
		return Obstruction
	}

	if col < 0 || col >= len(grid[row]) {
		return Obstruction
	}

	return grid[row][col]
}

func getCandidates(grid [][]int, row, col int) []int {
	required := 0
	forbidden := 0

	for _, dir := range directions {
		tile := getTile(
			grid,
			row+dir.dr,
			col+dir.dc,
		)

		if tile == Damage {
			continue
		}

		if tile&dir.opposite != 0 {
			required |= dir.mask
		} else {
			forbidden |= dir.mask
		}
	}

	candidates := make([]int, 0, 6)

	for _, shape := range shapes {
		if shape&required == required &&
			shape&forbidden == 0 {
			candidates = append(candidates, shape)
		}
	}

	return candidates
}

func propagate(grid [][]int) bool {
	for {
		changed := false

		for row := range grid {
			for col := range grid[row] {
				tile := grid[row][col]

				if tile == Obstruction {
					continue
				}

				if tile != Damage {
					if !isValidTile(grid, row, col) {
						return false
					}

					continue
				}

				candidates := getCandidates(grid, row, col)

				if len(candidates) == 0 {
					return false
				}

				if len(candidates) == 1 {
					grid[row][col] = candidates[0]
					changed = true
				}
			}
		}

		if !changed {
			return true
		}
	}
}

func isValidTile(grid [][]int, row, col int) bool {
	tile := grid[row][col]

	for _, dir := range directions {
		neighbor := getTile(
			grid,
			row+dir.dr,
			col+dir.dc,
		)

		if neighbor == Damage {
			continue
		}

		outgoing := tile&dir.mask != 0
		incoming := neighbor&dir.opposite != 0

		if outgoing != incoming {
			return false
		}
	}

	return true
}

func solve(grid [][]int) bool {
	if !propagate(grid) {
		return false
	}

	if hasPrematureLoop(grid) {
		return false
	}

	row, col, candidates := findBestCandidate(grid)

	if row == -1 {
		return isSingleLoop(grid)
	}

	for _, shape := range candidates {
		next := cloneGrid(grid)
		next[row][col] = shape

		if solve(next) {
			for i := range grid {
				copy(grid[i], next[i])
			}

			return true
		}
	}

	return false
}

func findBestCandidate(grid [][]int) (int, int, []int) {
	bestRow := -1
	bestCol := -1
	var bestCandidates []int

	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] != Damage {
				continue
			}

			candidates := getCandidates(grid, row, col)

			if bestRow == -1 ||
				len(candidates) < len(bestCandidates) {
				bestRow = row
				bestCol = col
				bestCandidates = candidates
			}

			if len(bestCandidates) <= 2 {
				return bestRow, bestCol, bestCandidates
			}
		}
	}

	return bestRow, bestCol, bestCandidates
}

func cloneGrid(grid [][]int) [][]int {
	cloned := make([][]int, len(grid))

	for row := range grid {
		cloned[row] = make([]int, len(grid[row]))
		copy(cloned[row], grid[row])
	}

	return cloned
}

func countTraces(grid [][]int) int {
	count := 0

	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] != Obstruction {
				count++
			}
		}
	}

	return count
}

func makeVisited(grid [][]int) [][]bool {
	visited := make([][]bool, len(grid))

	for row := range grid {
		visited[row] = make([]bool, len(grid[row]))
	}

	return visited
}

func traverse(
	grid [][]int,
	visited [][]bool,
	row, col int,
) (int, bool) {
	stack := []Position{{row, col}}
	visited[row][col] = true

	count := 0
	closed := true

	for len(stack) > 0 {
		pos := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		count++

		tile := grid[pos.row][pos.col]

		for _, dir := range directions {
			if tile&dir.mask == 0 {
				continue
			}

			nr := pos.row + dir.dr
			nc := pos.col + dir.dc

			neighbor := getTile(grid, nr, nc)

			if neighbor == Damage ||
				neighbor == Obstruction ||
				neighbor&dir.opposite == 0 {
				closed = false
				continue
			}

			if visited[nr][nc] {
				continue
			}

			visited[nr][nc] = true
			stack = append(stack, Position{nr, nc})
		}
	}

	return count, closed
}

func hasPrematureLoop(grid [][]int) bool {
	total := countTraces(grid)
	visited := makeVisited(grid)

	for row := range grid {
		for col := range grid[row] {
			tile := grid[row][col]

			if tile == Obstruction ||
				tile == Damage ||
				visited[row][col] {
				continue
			}

			count, closed := traverse(
				grid,
				visited,
				row,
				col,
			)

			if closed && count < total {
				return true
			}
		}
	}

	return false
}

func isSingleLoop(grid [][]int) bool {
	total := countTraces(grid)
	visited := makeVisited(grid)

	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] == Damage {
				return false
			}
		}
	}

	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] == Obstruction {
				continue
			}

			count, closed := traverse(
				grid,
				visited,
				row,
				col,
			)

			return closed && count == total
		}
	}

	return false
}

func calculateResult(grid [][]int) int {
	result := 0

	for row := range grid {
		for col := range grid[row] {
			positionFactor := 1 + row + 1000*col

			result += getBaseTime(grid[row][col]) *
				positionFactor
		}
	}

	return result
}

func getBaseTime(el int) int {
	switch el {
	case Up | Down:
		return 2
	case Left | Right:
		return 3
	case Down | Right:
		return 5
	case Down | Left:
		return 7
	case Up | Right:
		return 11
	case Up | Left:
		return 13
	default:
		return 0
	}
}
