package day01

import (
	"sort"
	"strconv"
)

type KeyValue struct {
	Key   string
	Value int
}

func solvePartOne(lines []string) string {
	result := 1
	kv := constructAndSortKeyValueStore(lines)

	for _, kv := range kv[:3] {
		i, err := strconv.Atoi(kv.Key)

		if err != nil {
			panic(err)
		}

		result *= i
	}

	return strconv.Itoa(result)
}

func solvePartTwo(lines []string) string {
	result := 1
	kv := constructAndSortKeyValueStore(lines)

	for _, kv := range kv[len(kv)-3:] {
		i, err := strconv.Atoi(kv.Key)

		if err != nil {
			panic(err)
		}

		result *= i
	}

	return strconv.Itoa(result)
}

func constructAndSortKeyValueStore(lines []string) []KeyValue {
	m := make(map[string]int)

	for i := range len(lines) {
		k := lines[i]
		m[k] += 1
	}

	var kv []KeyValue
	for k, v := range m {
		kv = append(kv, KeyValue{k, v})
	}

	sort.Slice(kv, func(i, j int) bool {
		return kv[i].Value > kv[j].Value
	})

	return kv
}
