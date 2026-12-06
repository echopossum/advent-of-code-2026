package main

import (
	"fmt"

	"advent-of-code-2026/aoc"
)

type Tree struct {
	x int
	y int
}

func main() {
	data := aoc.FileToArray("puzzle-input.txt")
	numberOfSquares := 0

	allTrees, treeMap := getAllTreesInGrid(data)

	for _, tree1 := range allTrees {
		for _, tree2 := range allTrees {
			if tree1 != tree2 {

				diffX := tree2.x - tree1.x
				diffY := tree2.y - tree1.y

				// Figure out top right
				tr := Tree{
					x: tree1.x + diffX,
					y: tree1.y + diffY,
				}

				// Figure Out Bottom Right
				br := Tree{
					x: tr.x - diffY,
					y: tr.y + diffX,
				}

				// Figure Out Bottom left
				bl := Tree{
					x: br.x - diffX,
					y: br.y - diffY,
				}

				if treeMap[tr] && treeMap[br] && treeMap[bl] {
					numberOfSquares++
				}
			}
		}
	}

	numberOfSquares = numberOfSquares / 4
	fmt.Println("Part 2, Squares:", numberOfSquares)

	numberOfSquares = 0

	for y, d := range data {
		trees := findAllTreesInLine(d)
		for idx := range trees {
			for i := idx + 1; i < len(trees); i++ {
				// fmt.Println(y, i, trees[i])
				if checkForSquare(data, trees[idx], y, trees[i]-trees[idx]) {
					numberOfSquares++
				}
			}
		}
	}
	fmt.Println("Part 1, Squares: ", numberOfSquares)
}

func checkForSquare(d []string, startX int, startY int, distance int) bool {
	if startY+distance >= len(d) {
		// fmt.Println("Y starting point too far down")
		return false
	}
	if startX+distance >= len(d[0]) {
		// fmt.Println("X starting point too far right")
		return false
	}
	if d[startY][startX] != '#' {
		// fmt.Println("Starting character not valid")
		return false
	}

	if d[startY][startX+distance] != '#' {
		// fmt.Println("Not a square, top right corner not matching")
		return false
	}

	if d[startY+distance][startX] != '#' {
		// fmt.Println("Not a square, bottom levt corner not matching")
		return false
	}

	if d[startY+distance][startX+distance] != '#' {
		// fmt.Println("Not a square, bottom right corner not matching")
		return false
	}

	// fmt.Println("We passed all checks so far")
	return true
}

func findAllTreesInLine(s string) []int {
	var result []int
	for index, character := range s {
		if character == '#' {
			result = append(result, index)
		}
	}
	return result
}

func getAllTreesInGrid(d []string) ([]Tree, map[Tree]bool) {
	tempTrees := []Tree{}
	treemap := make(map[Tree]bool)

	for y, row := range d {
		for x, data := range row {
			if data == '#' {
				tempTrees = append(tempTrees, Tree{x: x, y: y})
				treemap[Tree{x: x, y: y}] = true
			}
		}
	}
	return tempTrees, treemap
}
