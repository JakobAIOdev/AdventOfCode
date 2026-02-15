package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	ranges, err := parseInput("./day2/input.txt")
	if err != nil {
		log.Fatal("Error Reading file")
	}

	start := time.Now()
	fmt.Println("Part 1:", partOne(ranges))
	fmt.Println("Duration Part One: ", time.Since(start))
}

func parseInput(path string) ([]string, error) {
	content, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not read file", err)
	}
	defer content.Close()

	var ranges []string
	scanner := bufio.NewScanner(content)

	for scanner.Scan() {
		line := scanner.Text()
		ranges = strings.Split(line, ",")
		break
	}

	return ranges, scanner.Err()
}

func partOne(ranges []string) int {
	return processRanges(ranges)
}

func processRanges(ranges []string) int {
	total := 0
	for _, r := range ranges {
		singleRange := strings.Split(r, "-")
		if len(singleRange) != 2 {
			continue
		}

		start, _ := strconv.Atoi(singleRange[0])
		end, _ := strconv.Atoi(singleRange[1])

		for i := start; i <= end; i++ {
			total += isValidID(i)
		}
	}
	return total
}

func isValidID(id int) int {
	numStr := strconv.Itoa(id)
	if len(numStr)%2 != 0 || len(numStr) <= 1 {
		return 0
	}

	mid := len(numStr) / 2
	first, _ := strconv.Atoi(numStr[:mid])
	second, _ := strconv.Atoi(numStr[mid:])

	if first == second {
		return id
	}
	return 0
}
