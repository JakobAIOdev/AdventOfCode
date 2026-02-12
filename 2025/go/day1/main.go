package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	start := time.Now()
	partOne()
	fmt.Println("Duration: ", time.Since(start))
}

func partOne() {

	const LEFT = 'L'
	const RIGHT = 'R'

	pointsAtZero := 0
	position := 50

	lines := readInput("./day1/input.txt")

	for _, line := range lines {
		numStr := line[1:]
		num, err := strconv.Atoi(numStr)
		if err != nil {
			log.Fatalf("Failed to parse number: %s", err)
			return
		}

		if line[0] == LEFT {
			position = ((position-num)%100 + 100) % 100
		} else if line[0] == RIGHT {
			position = (position + num) % 100
		}

		if position == 0 {
			pointsAtZero++
		}
	}

	fmt.Println("Password: ", pointsAtZero)

}

func readInput(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines

}
