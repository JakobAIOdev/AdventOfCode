package main

import (
	"bufio"
	"strings"
)

// Adapt the input type to the puzzle as needed.
func parseInput(raw string) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func part1(input []string) int {
	panic("TODO: implement part 1")
}

func part2(input []string) int {
	panic("TODO: implement part 2")
}
