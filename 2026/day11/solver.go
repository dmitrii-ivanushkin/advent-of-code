package day11

import (
	"sort"
	"strconv"
	"strings"
)

const (
	Plus int = iota
	Minus
)

const (
	LT int = iota
	GT
)

type Interval struct {
	lo, hi int
	count  int
}

func solvePartOne(lines []string) string {
	result := 2026

	for _, line := range lines {
		x, xOperation, y, yOperation, hasCondition :=
			parseLine(line)

		if hasCondition &&
			(yOperation == LT && result >= y ||
				yOperation == GT && result <= y) {
			continue
		}

		if xOperation == Plus {
			result += x
		} else {
			result = x - result
		}
	}

	return strconv.Itoa(result)
}

func solvePartTwo(lines []string) string {
	bound := 2026

	for _, line := range lines {
		x, _, _, _, _ := parseLine(line)

		if x < 0 {
			x = -x
		}

		bound += x
	}

	intervals := []Interval{
		{-bound, bound, 1},
	}

	for _, line := range lines {
		x, xOperation, y, yOperation, hasCondition :=
			parseLine(line)

		events := make(map[int]int)

		add := func(lo, hi, count int, apply bool) {
			if lo > hi {
				return
			}

			if apply {
				if xOperation == Plus {
					lo, hi = lo+x, hi+x
				} else {
					lo, hi = x-hi, x-lo
				}
			}

			events[lo] += count
			events[hi+1] -= count
		}

		for _, iv := range intervals {
			lo, hi, count := iv.lo, iv.hi, iv.count

			if !hasCondition {
				add(lo, hi, count, true)
			} else if yOperation == LT {
				add(lo, min(hi, y-1), count, true)
				add(max(lo, y), hi, count, false)
			} else {
				add(max(lo, y+1), hi, count, true)
				add(lo, min(hi, y), count, false)
			}
		}

		points := make([]int, 0, len(events))

		for p, delta := range events {
			if delta != 0 {
				points = append(points, p)
			}
		}

		sort.Ints(points)

		intervals = nil

		count := 0
		previous := 0

		for _, p := range points {
			if count > 0 {
				intervals = append(intervals, Interval{
					lo:    previous,
					hi:    p - 1,
					count: count,
				})
			}

			count += events[p]
			previous = p
		}
	}

	for _, iv := range intervals {
		if iv.lo <= 2026 && 2026 <= iv.hi {
			return strconv.Itoa(iv.count)
		}
	}

	return "0"
}

func parseLine(line string) (
	x int,
	xOperation int,
	y int,
	yOperation int,
	hasCondition bool,
) {
	rightPart := strings.TrimPrefix(line, "acc = ")
	expression, condition, _ := strings.Cut(rightPart, " if ")

	if strings.Contains(expression, "+") {
		xStr := strings.TrimPrefix(expression, "acc + ")
		xInt, e := strconv.Atoi(xStr)
		if e != nil {
			panic("NaN")
		}

		x = xInt
		xOperation = Plus
	} else if strings.Contains(expression, "-") {
		xStr := strings.TrimSuffix(expression, " - acc")
		xInt, e := strconv.Atoi(xStr)
		if e != nil {
			panic("NaN")
		}

		x = xInt
		xOperation = Minus
	}

	if condition != "" {
		if strings.Contains(condition, "<") {
			yStr := strings.TrimPrefix(condition, "acc < ")
			yInt, e := strconv.Atoi(yStr)
			if e != nil {
				panic("NaN")
			}

			y = yInt
			yOperation = LT
		} else if strings.Contains(condition, ">") {
			yStr := strings.TrimPrefix(condition, "acc > ")
			yInt, e := strconv.Atoi(yStr)
			if e != nil {
				panic("NaN")
			}

			y = yInt
			yOperation = GT
		}
	}

	return x, xOperation, y, yOperation, condition != ""
}
