package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	partOneRanges, err := parseInput("./day2/input.txt")
	if err != nil {
		log.Fatal("Error Reading file")
	}

	fmt.Println(partOne(partOneRanges))
}

func parseInput(path string) ([]string, error) {
	content, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not read file", err)
	}

	defer content.Close()
	var ranges []string

	scanner := bufio.NewScanner(content)
	if scanner.Scan() {
		line := scanner.Text()
		ranges = strings.Split(line, ",")
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("could not read line", err)
	}

	return ranges, nil
}

func partOne(ranges []string) int {
	total := 0
	for _, r := range ranges {
		singleRange := strings.Split(r, "-")

		start, err := strconv.Atoi(singleRange[0])
		if err != nil {
			fmt.Println("Parse error:", err)
			continue
		}

		end, err := strconv.Atoi(singleRange[1])
		if err != nil {
			fmt.Println("Parse error:", err)
			continue
		}

		for i := start; i <= end; i++ {
			// fmt.Println(i)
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
