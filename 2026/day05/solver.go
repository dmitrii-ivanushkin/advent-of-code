package day05

import (
	"strconv"
	"strings"
)

const (
	Append int = iota
	Multiply
	Divide
	Replace
	Octal
	Backspace
)

type Instruction struct {
	Operation   int
	Value       *int
	SecondValue *int
}

func solvePartOne(line string) string {
	instructions := parseInstructions(line)

	visited := map[int]struct{}{0: {}}
	frontier := []int{0}
	result := 0

	for range 3 {
		var nextFrontier []int

		for _, current := range frontier {
			for _, inst := range instructions {
				next := current
				pressButtons(inst, &next)

				if _, exists := visited[next]; exists {
					continue
				}

				visited[next] = struct{}{}
				nextFrontier = append(nextFrontier, next)
				result += next
			}
		}

		frontier = nextFrontier
	}

	return strconv.Itoa(result)
}

func solvePartTwo(line string) string {
	instructions := parseInstructions(line)

	visited := [10000]bool{}
	visited[0] = true

	queue := []int{0}
	result := 0

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, inst := range instructions {
			next := current

			pressButtons(inst, &next)

			if next < 0 || next > 9999 {
				continue
			}

			if visited[next] {
				continue
			}

			visited[next] = true
			queue = append(queue, next)
			result += next
		}
	}

	return strconv.Itoa(result)
}

func parseInstructions(line string) []Instruction {
	var instructions []Instruction

	for inst := range strings.SplitSeq(line, " ") {
		if inst[1] == '*' {
			v, e := strconv.Atoi(inst[2 : len(inst)-1])
			if e != nil {
				panic(e)
			}

			i := Instruction{
				Operation: Multiply,
				Value:     &v,
			}
			instructions = append(instructions, i)
		} else if inst[1] == '/' {
			v, e := strconv.Atoi(inst[2 : len(inst)-1])
			if e != nil {
				panic(e)
			}

			i := Instruction{
				Operation: Divide,
				Value:     &v,
			}
			instructions = append(instructions, i)
		} else if strings.Contains(inst, "->") {
			first, e := strconv.Atoi(inst[1:strings.Index(inst, "-")])
			if e != nil {
				panic(e)
			}

			second, e := strconv.Atoi(inst[strings.Index(inst, ">")+1 : len(inst)-1])
			if e != nil {
				panic(e)
			}

			i := Instruction{
				Operation:   Replace,
				Value:       &first,
				SecondValue: &second,
			}
			instructions = append(instructions, i)
		} else if inst[1:len(inst)-1] == "oct" {
			i := Instruction{
				Operation: Octal,
			}
			instructions = append(instructions, i)
		} else if inst[1:len(inst)-1] == "bksp" {
			i := Instruction{
				Operation: Backspace,
			}
			instructions = append(instructions, i)
		} else {
			v, e := strconv.Atoi(inst[1 : len(inst)-1])
			if e != nil {
				panic(e)
			}

			i := Instruction{
				Operation: Append,
				Value:     &v,
			}
			instructions = append(instructions, i)
		}
	}

	return instructions
}

func pressButtons(instruction Instruction, current *int) {
	switch instruction.Operation {
	case Append:
		currentString := strconv.Itoa(*current)
		valueString := strconv.Itoa(*instruction.Value)

		v, e := strconv.Atoi(currentString + valueString)
		if e != nil {
			panic(e)
		}

		*current = v
	case Multiply:
		*current *= *instruction.Value
	case Divide:
		*current /= *instruction.Value
	case Replace:
		currentString := strconv.Itoa(*current)
		currentString = strings.ReplaceAll(
			currentString,
			strconv.Itoa(*instruction.Value),
			strconv.Itoa(*instruction.SecondValue),
		)
		currentInt, e := strconv.Atoi(currentString)
		if e != nil {
			panic(e)
		}

		*current = currentInt
	case Octal:
		octal := strconv.FormatInt(int64(*current), 8)
		currentInt, e := strconv.Atoi(octal)
		if e != nil {
			panic(e)
		}

		*current = currentInt
	case Backspace:
		*current /= 10
	}
}
