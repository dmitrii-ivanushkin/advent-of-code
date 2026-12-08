package day08

import (
	"strconv"
	"strings"
)

func solvePartOne(lines []string) string {
	return solve(lines, 0)
}

func solvePartTwo(lines []string) string {
	return solve(lines, 100_000_000_000_000)
}

func solve(lines []string, offset int64) string {
	seed := strings.TrimPrefix(lines[0], "Seed: ")

	start, e := strconv.ParseInt(
		strings.TrimPrefix(lines[1], "Password start: "),
		10, 64,
	)
	if e != nil {
		panic(e)
	}

	length, e := strconv.ParseInt(
		strings.TrimPrefix(lines[2], "Password length: "),
		10, 64,
	)
	if e != nil {
		panic(e)
	}

	return generate(start+offset, length, seed)
}

// Naive implementation which took too long for Part two, although was fine for Part one

// func generate(start int, length int, n *int, password string) string {
// 	if len(password) >= start+length {
// 		return password[start-1 : start+length-1]
// 	}
//
// 	password = password + reverse(password[*n-1:*n+(*n-1)])
// 	*n += 1
//
// 	return generate(start, length, n, password)
// }
//
// func reverse(str string) string {
// 	result := ""
//
// 	for _, v := range str {
// 		result = string(v) + result
// 	}
//
// 	return result
// }

func generate(start int64, length int64, seed string) string {
	result := make([]byte, length)

	for i := range length {
		result[i] = charAt(start-1+i, seed)
	}

	return string(result)
}

func charAt(index int64, seed string) byte {
	seedLen := int64(len(seed))

	for index >= seedLen {
		n := findIteration(index - seedLen)

		blockStart := seedLen + n*(n-1)/2
		offset := index - blockStart

		index = 2*n - 2 - offset
	}

	return seed[index]
}

func findIteration(index int64) int64 {
	lo, hi := int64(1), int64(1)

	for hi*(hi+1)/2 <= index {
		hi *= 2
	}

	for lo < hi {
		mid := lo + (hi-lo)/2

		if mid*(mid+1)/2 > index {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	return lo
}
