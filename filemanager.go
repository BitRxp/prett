package main

import (
	"os"
)

func readLinesFromFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeToFile(path string, text string) error {
	return os.WriteFile(path, []byte(text), 0644)
}