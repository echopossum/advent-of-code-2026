package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"

	"advent-of-code-2026/aoc"
)

type Thing struct {
	id    string
	count int
}

func main() {
	counts := make(map[string]int)
	results := []Thing{}

	file, err := os.Open("puzzle-input.txt")
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		counts[scanner.Text()]++
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	for k, v := range counts {
		results = append(results, Thing{id: k, count: v})
	}

	slices.SortFunc(results, func(a, b Thing) int {
		return cmp.Compare(b.count, a.count)
	})

	thing1 := aoc.StringToInt(results[0].id)
	thing2 := aoc.StringToInt(results[1].id)
	thing3 := aoc.StringToInt(results[2].id)

	n := len(results)

	thing4 := aoc.StringToInt(results[n-1].id)
	thing5 := aoc.StringToInt(results[n-2].id)
	thing6 := aoc.StringToInt(results[n-3].id)

	fmt.Println("Part 1:", thing1*thing2*thing3)
	fmt.Println("Part 2:", thing4*thing5*thing6)
}
