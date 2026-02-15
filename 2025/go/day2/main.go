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
	ranges, err := parseInput("./day2/input.txt")
	if err != nil {
		log.Fatal("Error Reading file")
	}

	fmt.Println("Part 1:", partOne(ranges))
	fmt.Println("Part 2:", partTwo(ranges))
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

	return ranges, scanner.Err()
}

func partOne(ranges []string) int {
	total := 0
	for _, r := range ranges {
		singleRange := strings.Split(r, "-")

		start, _ := strconv.Atoi(singleRange[0])
		end, _ := strconv.Atoi(singleRange[1])

		for i := start; i <= end; i++ {
			total += isValidID(i)
		}
	}
	return total
}

func partTwo(ranges []string) int {
	total := 0
	for _, r := range ranges {
		singleRange := strings.Split(r, "-")

		start, _ := strconv.Atoi(singleRange[0])
		end, _ := strconv.Atoi(singleRange[1])

		for i := start; i <= end; i++ {
			total += isValidIDPart2(i)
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

func isValidIDPart2(id int) int {
	if repeatedBlock(id) {
		return id
	}
	return 0
}

func repeatedBlock(id int) bool {
	numStr := strconv.Itoa(id)
	length := len(numStr)

	for blockSize := 1; blockSize <= length/2; blockSize++ {
		if length%blockSize == 0 {
			repeats := length / blockSize

			if repeats >= 2 {
				block := numStr[:blockSize]
				if strings.Repeat(block, repeats) == numStr {
					return true
				}
			}
		}
	}
	return false
}
