package main

import (
	"bufio"
	"strings"
)

// Adapt the input type to the puzzle as needed.
func parseInput(raw string) ([][]rune, error) {
	var grid [][]rune

	scanner := bufio.NewScanner(strings.NewReader(raw))

	for scanner.Scan() {
		grid = append(grid, []rune(scanner.Text()))
	}
	return grid, scanner.Err()
}

func part1(grid [][]rune) int {
	squares := 0

	for i, row := range grid {
		for j, cell := range row {
			if cell == '#' {
				squares += countSquares(grid, i, j)
			}
		}
	}

	return squares
}

func part2(input []string) int {
	panic("TODO: implement part 2")
}

func countSquares(grid [][]rune, x, y int) int {
	row := x + 1
	col := y + 1
	found := 0

	for row < len(grid) && col < len(grid[0]) {
		topRight := grid[x][col]
		bottomLeft := grid[row][y]
		bottomRight := grid[row][col]

		if topRight == '#' && bottomLeft == '#' && bottomRight == '#' {
			found++
		}

		row++
		col++
	}

	return found
}
