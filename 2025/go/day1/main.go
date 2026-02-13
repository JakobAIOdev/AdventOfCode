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
	partOne()
	partTwo()
}

func partOne() {
	start := time.Now()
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

		if line[0] == 'L' {
			position = ((position-num)%100 + 100) % 100
		} else if line[0] == 'R' {
			position = (position + num) % 100
		}

		if position == 0 {
			pointsAtZero++
		}
	}

	fmt.Println("Part One Password: ", pointsAtZero)
	fmt.Println("Duration PartOne: ", time.Since(start))
}

func partTwo() {
	start := time.Now()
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

		if line[0] == 'L' {
			wasZero := position == 0
			position -= num

			landedOnZero := position%100 == 0
			if landedOnZero {
				pointsAtZero++
			}

			for position < 0 {
				position += 100
				pointsAtZero++
			}

			if wasZero {
				pointsAtZero--
			}
		} else if line[0] == 'R' {
			position += num
			pointsAtZero += position / 100
			position %= 100
		}

	}
	fmt.Println("Part Two Password: ", pointsAtZero)
	fmt.Println("Duration PartTwo: ", time.Since(start))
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
