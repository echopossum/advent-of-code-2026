package main

import (
	"fmt"
	"strings"

	"advent-of-code-2026/aoc"
)

func makeGraph(fp string) map[string]map[string]bool {
	graph := make(map[string]map[string]bool)
	data := aoc.FileToArray(fp)
	for _, str := range data {
		id, connections, _ := strings.Cut(str, "-")
		if len(graph[id]) == 0 {
			graph[id] = make(map[string]bool)
		}
		con := strings.Split(connections, ",")
		for _, cID := range con {
			graph[id][string(cID)] = true
			if len(graph[cID]) == 0 {
				graph[cID] = make(map[string]bool)
			}
			graph[cID][id] = true
		}
	}
	return graph
}

func main() {
	part1()
	part2()
}

func part1() {
	graph := makeGraph("puzzle-input.txt")

	for len(graph) > 1 {
		temp := map[string]bool{}
		for k := range graph {
			if len(graph[k]) <= 3 {
				temp[k] = true
			}
		}
		for k := range temp {
			for x := range graph[k] {
				if x != k {
					delete(graph[x], k)
				}
			}
			delete(graph, k)
		}
	}
	fmt.Println(graph)
}

func part2() {
	graph := makeGraph("puzzleiinput.txt")
	fmt.Println(graph["1"])
}
