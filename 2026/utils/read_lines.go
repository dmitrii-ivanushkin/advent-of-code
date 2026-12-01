package utils

import (
	"os"
	"strings"
)

func ReadLines(filename string) ([]string, error) {
	input, err := ReadText(filename)
	if err != nil {
		return nil, err
	}

	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.TrimSuffix(input, "\n")
	if input == "" {
		return []string{}, nil
	}
	return strings.Split(input, "\n"), nil
}

func ReadText(filename string) (string, error) {
	data, err := os.ReadFile(filename)

	if err != nil {
		return "", err
	}

	return string(data), nil
}
