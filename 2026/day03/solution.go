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

func part2(grid [][]rune) int {
	squares := 0

	for i, row := range grid {
		for j, cell := range row {
			if cell == '#' {
				squares += countRotatedSquares(grid, i, j)
			}
		}
	}

	return squares / 4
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

func countRotatedSquares(grid [][]rune, x, y int) int {
	found := 0

	for i, row := range grid {
		for j, cell := range row {
			if i == x && j == y {
				continue
			}

			if cell == '#' {
				vx := i - x
				vy := j - y

				brRow, brCol := i+vy, j-vx
				blRow, blCol := brRow-vx, brCol-vy

				if isInBounds(grid, brRow, brCol) &&
					isInBounds(grid, blRow, blCol) &&
					grid[brRow][brCol] == '#' &&
					grid[blRow][blCol] == '#' {
					found++
				}
			}
		}
	}

	return found
}

func isInBounds(grid [][]rune, row, col int) bool {
	return row >= 0 && row < len(grid) &&
		col >= 0 && col < len(grid[row])
}
