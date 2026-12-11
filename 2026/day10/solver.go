package day10

import (
	"container/heap"
	"strconv"
)

type Tile uint8

const (
	Path Tile = iota
	Crystal
	Shelter
)

type Position struct {
	Row, Col int
}

type Region struct {
	Grid     [][]Tile
	Robots   []Position
	Shelters []Position
}

type SearchTile struct {
	Moves    [4]int
	Distance int
}

type SearchState struct {
	Key      string
	Distance int
	Priority int
}

type PriorityQueue []SearchState

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].Priority == pq[j].Priority {
		return pq[i].Distance > pq[j].Distance
	}

	return pq[i].Priority < pq[j].Priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(SearchState))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = SearchState{}
	*pq = old[:n-1]

	return item
}

var directions = [...]Position{
	{-1, 0},
	{0, 1},
	{1, 0},
	{0, -1},
}

func solvePartOne(lines []string) string {
	result := 1

	for _, region := range parseRegions(lines) {
		regionDistance := 0

		for _, robot := range region.Robots {
			distances := bfs(region, robot)

			for _, shelter := range region.Shelters {
				if distance, ok := distances[shelter]; ok {
					regionDistance += distance
				}
			}
		}

		result *= regionDistance
	}

	return strconv.Itoa(result)
}

func solvePartTwo(lines []string) string {
	result := 1

	for _, region := range parseRegions(lines) {
		distance := aStarGroup(region)

		if distance == -1 {
			panic("No solution found")
		}

		result *= distance
	}

	return strconv.Itoa(result)
}

func parseRegions(lines []string) []Region {
	var regions []Region
	region := Region{}

	for _, line := range lines {
		if line == "" {
			if len(region.Grid) > 0 {
				regions = append(regions, region)
				region = Region{}
			}

			continue
		}

		row := len(region.Grid)
		tiles := make([]Tile, len(line))

		for col, el := range line {
			switch el {
			case '.':
				tiles[col] = Path
			case '#':
				tiles[col] = Crystal
			case '@':
				tiles[col] = Path
				region.Robots = append(region.Robots, Position{row, col})
			case 'S':
				tiles[col] = Shelter
				region.Shelters = append(region.Shelters, Position{row, col})
			default:
				panic("Unknown tile")
			}
		}

		region.Grid = append(region.Grid, tiles)
	}

	if len(region.Grid) > 0 {
		regions = append(regions, region)
	}

	return regions
}

func (r Region) InBounds(p Position) bool {
	return p.Row >= 0 &&
		p.Row < len(r.Grid) &&
		p.Col >= 0 &&
		p.Col < len(r.Grid[p.Row])
}

func (r Region) IsWalkable(p Position) bool {
	return r.InBounds(p) && r.Grid[p.Row][p.Col] != Crystal
}

func bfs(region Region, start Position) map[Position]int {
	distances := map[Position]int{start: 0}
	queue := []Position{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, dir := range directions {
			next := Position{
				current.Row + dir.Row,
				current.Col + dir.Col,
			}

			if !region.IsWalkable(next) {
				continue
			}

			if _, visited := distances[next]; visited {
				continue
			}

			distances[next] = distances[current] + 1
			queue = append(queue, next)
		}
	}

	return distances
}

func buildSearchTiles(region Region) ([]SearchTile, map[Position]int) {
	ids := make(map[Position]int)
	var positions []Position

	for row := range region.Grid {
		for col := range region.Grid[row] {
			p := Position{row, col}

			if region.IsWalkable(p) {
				ids[p] = len(positions)
				positions = append(positions, p)
			}
		}
	}

	tiles := make([]SearchTile, len(positions))

	for id, p := range positions {
		tiles[id].Distance = -1

		for i, dir := range directions {
			next := Position{
				p.Row + dir.Row,
				p.Col + dir.Col,
			}

			if nextID, ok := ids[next]; ok {
				tiles[id].Moves[i] = nextID
			} else {
				tiles[id].Moves[i] = id
			}
		}
	}

	for _, shelter := range region.Shelters {
		for p, distance := range bfs(region, shelter) {
			id := ids[p]

			if tiles[id].Distance == -1 ||
				distance < tiles[id].Distance {
				tiles[id].Distance = distance
			}
		}
	}

	return tiles, ids
}

func aStarGroup(region Region) int {
	tiles, ids := buildSearchTiles(region)

	if len(tiles) > 65536 {
		panic("Too many walkable tiles")
	}

	start := make([]byte, len(region.Robots)*2)
	heuristic := 0

	for i, robot := range region.Robots {
		id := ids[robot]

		if tiles[id].Distance < 0 {
			return -1
		}

		start[i*2] = byte(id)
		start[i*2+1] = byte(id >> 8)

		heuristic = max(heuristic, tiles[id].Distance)
	}

	startKey := string(start)
	visited := map[string]int{startKey: 0}

	pq := &PriorityQueue{
		{startKey, 0, heuristic},
	}

	heap.Init(pq)

	buffer := make([]byte, len(start))

	for pq.Len() > 0 {
		current := heap.Pop(pq).(SearchState)

		if current.Distance != visited[current.Key] {
			continue
		}

		if current.Priority == current.Distance {
			return current.Distance
		}

		for dir := range directions {
			heuristic := 0
			changed := false

			for i := 0; i < len(current.Key); i += 2 {
				id := int(current.Key[i]) |
					int(current.Key[i+1])<<8

				nextID := tiles[id].Moves[dir]

				buffer[i] = byte(nextID)
				buffer[i+1] = byte(nextID >> 8)

				if nextID != id {
					changed = true
				}

				heuristic = max(heuristic, tiles[nextID].Distance)
			}

			if !changed {
				continue
			}

			key := string(buffer)
			distance := current.Distance + 1

			if previous, ok := visited[key]; ok && previous <= distance {
				continue
			}

			visited[key] = distance

			heap.Push(pq, SearchState{
				Key:      key,
				Distance: distance,
				Priority: distance + heuristic,
			})
		}
	}

	return -1
}
