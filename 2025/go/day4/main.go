package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	start := time.Now()
	partOne("./day4/input.txt")
	fmt.Println("Duration Part One:", time.Since(start))
}

func partOne(path string) {
	grid, err := parseInput(path)
	if err != nil {
		log.Panic(err)
	}
	//fmt.Println("Grid shape:", len(grid), "x", len(grid[0]))
	fmt.Println(evalGrid(grid))
}

func evalGrid(grid [][]string) int {
	var total int
	for row := range grid {
		for col := range grid[row] {
			if grid[row][col] == "@" && !checkAround(grid, row, col) {
				total++
			}
		}
	}
	return total
}

func checkAround(grid [][]string, row int, column int) bool {
	rows := len(grid)
	if rows == 0 {
		return false
	}
	cols := len(grid[0])

	var count int
	const paperRole = "@"

	check := func(r, c int) {
		if r >= 0 && r < rows && c >= 0 && c < cols && grid[r][c] == paperRole {
			count++
		}
	}

	check(row, column-1)   // left
	check(row, column+1)   // right
	check(row-1, column)   // up
	check(row+1, column)   // down
	check(row-1, column-1) // up-left
	check(row-1, column+1) // up-right
	check(row+1, column-1) // down-left
	check(row+1, column+1) // down-right

	return count >= 4
}

func parseInput(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Could not open file: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	var grid [][]string
	for scanner.Scan() {
		line := scanner.Text()
		var row []string
		for _, c := range line {
			row = append(row, string(c))
		}
		grid = append(grid, row)
	}
	if err := scanner.Err(); nil != err {
		return nil, fmt.Errorf("Scanner error: %w", err)
	}
	return grid, nil
}
