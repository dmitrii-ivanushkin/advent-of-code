package main

import (
	"aoc2026/day01"
	"aoc2026/day02"
	"aoc2026/day03"
	"aoc2026/day04"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run . <day>")
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "01":
		err = day01.Run()
	case "02":
		err = day02.Run()
	case "03":
		err = day03.Run()
	case "04":
		err = day04.Run()
	default:
		err = fmt.Errorf("unknown day: %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
