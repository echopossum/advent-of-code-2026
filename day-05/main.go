package main

import (
	"fmt"
	"strconv"
	"strings"

	"advent-of-code-2026/aoc"
)

func makeButton(s string) func(string) string {
	if s == "bksp" {
		return func(currentScreen string) string {
			if currentScreen == "0" {
				return currentScreen
			}
			if len(currentScreen) > 1 {
				currentScreen = currentScreen[:len(currentScreen)-1]
				return currentScreen
			} else {
				return "0"
			}
		}
	}
	if s == "oct" {
		return func(currentScreen string) string {
			num, err := strconv.Atoi(currentScreen)
			if err != nil {
				return currentScreen
			}
			oct := strconv.FormatInt(int64(num), 8)
			if len(oct) > 4 {
				return currentScreen
			}
			return oct
		}
	}
	if strings.Contains(s, "*") {
		operand, err := strconv.Atoi(s[1:])
		if err != nil {
			panic(err)
		}
		return func(currentScreen string) string {
			num, err := strconv.Atoi(currentScreen)
			if err != nil {
				return currentScreen
			}
			temp := strconv.Itoa(num * operand)
			if len(temp) > 4 {
				return currentScreen
			}
			return temp
		}
	}
	if strings.Contains(s, "/") {
		operand, err := strconv.Atoi(s[1:])
		if err != nil {
			panic(err)
		}
		return func(currentScreen string) string {
			num, err := strconv.Atoi(currentScreen)
			if err != nil {
				return currentScreen
			}
			return strconv.Itoa(num / operand)
		}
	}
	if strings.Contains(s, "->") {
		before := string(s[0])
		after := string(s[len(s)-1])
		return func(currentScreen string) string {
			return strings.ReplaceAll(currentScreen, before, after)
		}
	}

	return func(currentScreen string) string {
		if currentScreen == "0" {
			return s
		}
		temp := currentScreen + s
		if len(temp) > 4 {
			return currentScreen
		}
		return currentScreen + s
	}
}

func main() {
	buttonMap := make(map[string]func(string) string)
	buttonOperations := []string{}
	results := map[string]bool{
		"0": true,
	}

	input := aoc.FileToString("puzzle-input.txt")
	for btn := range strings.FieldsSeq(input) {
		trimmed := strings.Trim(btn, "[]")
		buttonOperations = append(buttonOperations, trimmed)
		buttonMap[trimmed] = makeButton(trimmed)
	}

	current := map[string]bool{
		"0": true,
	}
	for range 3 {
		next := make(map[string]bool)
		for k := range current {
			for _, btn := range buttonOperations {
				screen := k
				screen = buttonMap[btn](screen)
				next[screen] = true
				results[screen] = true
			}
		}
		current = next
	}

	counter := 0
	for result := range results {
		num, err := strconv.Atoi(result)
		if err != nil {
			panic(err)
		}
		counter += num
	}
	fmt.Println("Part 1:", counter)

	results = map[string]bool{
		"0": true,
	}

	current = map[string]bool{
		"0": true,
	}

	inserted := true
	for inserted {
		inserted = false
		next := make(map[string]bool)
		for k := range current {
			for _, btn := range buttonOperations {
				screen := k
				screen = buttonMap[btn](screen)
				if !results[screen] {
					results[screen] = true
					next[screen] = true
					inserted = true
				}
			}
		}
		current = next

	}

	counter = 0
	for result := range results {
		num, err := strconv.Atoi(result)
		if err != nil {
			panic(err)
		}
		counter += num
	}
	fmt.Println("Part 2:", counter)
}
