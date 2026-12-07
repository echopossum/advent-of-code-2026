// Package aoc provides shared helpers for Advent of Code puzzles,
// such as input parsing and math utilities.
package aoc

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func Mod(a, b int) int {
	return (a%b + b) % b
}

func StringToInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func FileToString(p string) string {
	data, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}

	trimmed := strings.TrimSpace(string(data))
	return trimmed
}

func FileToArray(p string) []string {
	var result []string
	file, err := os.Open(p)
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result = append(result, scanner.Text())
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return result
}

func FileToSingleString(p string) string {
	content, err := os.ReadFile(p)
	if err != nil {
		log.Fatal(err)
	}

	replacer := strings.NewReplacer("\r\n", "", "\n", "")
	oneLine := replacer.Replace(string(content))

	return oneLine
}
