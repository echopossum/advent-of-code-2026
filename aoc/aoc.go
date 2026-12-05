// Package aoc provides shared helpers for Advent of Code puzzles,
// such as input parsing and math utilities.
package aoc

import "strconv"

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
