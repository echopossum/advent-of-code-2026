package main

import (
	"fmt"

	"advent-of-code-2026/aoc"
)

func main() {
	barcodes := aoc.FileToArray("puzzle-input.txt")
	longCode := aoc.FileToSingleString("puzzle-input.txt")
	fmt.Println(longCode)

	results := []int{}
	resultsTwo := 0

	for _, barcode := range barcodes {
		instruction := 1
		for {
			if checkBarcodeByPatternLength(barcode, instruction) {
				results = append(results, instruction)
				break
			}
			instruction++
		}

	}
	fmt.Println(results)
	counter := 0
	for _, result := range results {
		counter += result
	}

	instruction := 1
	for {
		if checkBarcodeByPatternLength(longCode, instruction) {
			resultsTwo = instruction
			break
		}
		instruction++
	}

	fmt.Println("Part 1: ", counter)
	fmt.Println("Part 2: ", resultsTwo)
}

func checkBarcodeByPatternLength(c string, l int) bool {
	slotMap := make(map[int]rune)

	for pos, code := range c {
		slot := pos % l
		if code != '?' {
			if slotMap[slot] == 0 {
				slotMap[slot] = code
			}
			if slotMap[slot] != code {
				return false
			}
		}
	}
	return true
}
