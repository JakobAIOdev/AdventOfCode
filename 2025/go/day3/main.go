package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	partOne("./day3/input.txt")
	fmt.Println("Duration Part One:", time.Since(start))
}

func partOne(path string) {
	lines, err := parseInput(path)
	if err != nil {
		fmt.Errorf("Error parsing file", err)
	}

	var combinedJoltage int

	for _, l := range lines {
		combinedJoltage += calculateJoltage(l)
	}

	fmt.Println(combinedJoltage)
}

func calculateJoltage(line string) int {
	var max, secMax, indxMax int

	for i, n := range line {
		charInt := int(n - '0')
		if charInt > max && i < len(line)-1 {
			max = charInt
			indxMax = i
		}
	}

	for _, r := range line[indxMax+1:] {
		charInt := int(r - '0')
		if charInt > secMax {
			secMax = charInt
		}
	}

	combinedStr := strings.Join([]string{strconv.Itoa(max), strconv.Itoa(secMax)}, "")
	result, _ := strconv.Atoi(combinedStr)
	return result

}

func parseInput(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Could not open file", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	return lines, nil
}
