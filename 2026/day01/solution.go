package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func parseInput(raw string) ([]int, error) {
	var numbers []int
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for line := 1; scanner.Scan(); line++ {
		number, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		numbers = append(numbers, number)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input: %w", err)
	}
	return numbers, nil
}

func part1(keys []int) int {
	return keys[0] * keys[1] * keys[2]
}

func part2(keys []int) int {
	n := len(keys)
	return keys[n-1] * keys[n-2] * keys[n-3]
}

func countOccurrences(numbers []int) map[int]int {
	counts := make(map[int]int)
	for _, number := range numbers {
		counts[number]++
	}
	return counts
}

func sortByFrequency(counts map[int]int) []int {
	return slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})
}
