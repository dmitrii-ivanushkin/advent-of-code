package day06

import (
	"strconv"
	"strings"
)

func solvePartOne(lines []string) string {
	result := ""
	m := make(map[int][]int)

	for _, line := range lines {
		leftAndRight := strings.Split(line, "-")
		left, e := strconv.Atoi(leftAndRight[0])
		if e != nil {
			panic(e)
		}
		rights := strings.SplitSeq(leftAndRight[1], ",")
		for right := range rights {
			rightInt, e := strconv.Atoi(right)
			if e != nil {
				panic(e)
			}
			m[left] = append(m[left], rightInt)
			m[rightInt] = append(m[rightInt], left)
		}
	}

	distances := make(map[int]map[int]int)

	for node, connections := range m {
		if len(connections) == 2 {
			distances[node] = bfs(m, node)
		}
	}

	for node := range m {
		distance := -1
		isCenter := true

		for _, nodes := range distances {
			d := nodes[node]

			if distance == -1 {
				distance = d
			} else if distance != d {
				isCenter = false
				break
			}
		}

		if isCenter {
			return strconv.Itoa(node)
		}
	}

	return result
}

func solvePartTwo(lines []string) string {
	m := make(map[int][]int)

	for _, line := range lines {
		leftAndRight := strings.Split(line, "-")
		left, e := strconv.Atoi(leftAndRight[0])
		if e != nil {
			panic(e)
		}
		rights := strings.SplitSeq(leftAndRight[1], ",")
		for right := range rights {
			rightInt, e := strconv.Atoi(right)
			if e != nil {
				panic(e)
			}
			m[left] = append(m[left], rightInt)
			m[rightInt] = append(m[rightInt], left)
		}
	}

	corners := []int{}
	for node, connections := range m {
		if len(connections) == 2 {
			corners = append(corners, node)
		}
	}

	a := corners[0]
	distA := bfs(m, a)

	b := corners[1]
	for _, corner := range corners[1:] {
		if distA[corner] < distA[b] {
			b = corner
		}
	}

	distB := bfs(m, b)
	width := distA[b]

	type Point struct {
		x, y int
	}

	positions := make(map[int]Point)

	for node := range m {
		x := (distA[node] - distB[node] + width) / 2
		y := distA[node] - x

		positions[node] = Point{x, y}
	}

	for _, swap := range []bool{false, true} {
		for _, sx := range []int{-1, 1} {
			for _, sy := range []int{-1, 1} {
				orient := func(p Point) Point {
					if swap {
						p.x, p.y = p.y, p.x
					}

					return Point{p.x * sx, p.y * sy}
				}

				p1 := orient(positions[1])
				dx := 47 - p1.x
				dy := 30 - p1.y

				transform := func(p Point) Point {
					p = orient(p)
					return Point{p.x + dx, p.y + dy}
				}

				if transform(positions[2]) != (Point{29, 59}) {
					continue
				}

				if transform(positions[3]) != (Point{56, 35}) {
					continue
				}

				target := transform(positions[2026])

				return strconv.Itoa(target.x) + "," +
					strconv.Itoa(target.y)
			}
		}
	}

	return ""
}

func bfs(m map[int][]int, start int) map[int]int {
	distances := map[int]int{start: 0}
	queue := []int{start}

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, next := range m[current] {
			if _, visited := distances[next]; visited {
				continue
			}

			distances[next] = distances[current] + 1
			queue = append(queue, next)
		}
	}

	return distances
}
