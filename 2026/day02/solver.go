package day02

import (
	"strconv"
	"strings"
)

func solvePartOne(line string) string {
	result := 0

	program := strings.Split(line, "")
	waypoints := "roygbv"

	for i := range program {
		distance, waypointsReordered := findDistance(program[i], waypoints)
		waypoints = waypointsReordered
		result += distance
	}

	return strconv.Itoa(result)
}

func solvePartTwo(line string) string {
	result := 0

	program := strings.Split(line, "")
	waypoints := "roygbv"

	for i := range program {
		program = maximizeAndSwap(program, i, waypoints)
		distance, waypointsReordered := findDistance(program[i], waypoints)
		waypoints = waypointsReordered
		result += distance
	}

	return strconv.Itoa(result)
}

func maximizeAndSwap(program []string, current int, waypoints string) []string {
	max := -1

	for i := current; i < len(program); i++ {
		distance, _ := findDistance(program[i], waypoints)

		if distance > max {
			max = distance
			temp := program[current]
			program[current] = program[i]
			program[i] = temp
		}
	}

	return program
}

func findDistance(color string, waypoints string) (int, string) {
	index := strings.Index(waypoints, color)
	waypoints = waypoints[index:] + waypoints[:index]

	if index == 0 {
		index += 6
	}

	return index, waypoints
}

// Implementation of part one before I've seen part two

// func solvePartOne(line string) string {
// 	result := 0
//
// 	program := strings.Split(line, "")
// 	waypoints := "roygbv"
//
// 	for i := range program {
// 		index := strings.Index(waypoints, program[i])
// 		if index == 0 && i == 0 {
// 			index += len(program)
// 		}
// 		diff := index
// 		if i > 0 {
// 			diff++
// 		}
//
// 		if index != -1 {
// 			result += diff
// 		}
//
// 		waypoints = waypoints[index+1:]
// 		if len(waypoints)-result < len(waypoints) {
// 			waypoints += "roygbv"
// 		}
// 	}
//
// 	return strconv.Itoa(result)
// }
