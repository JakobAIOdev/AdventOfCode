package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	numbers := readInput("input.txt")
	counts := countOccurrences(numbers)
	keys := sortByFrequency(counts)

	result := keys[0] * keys[1] * keys[2]

	fmt.Println(result)
}

func readInput(path string) []int {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return numbers
}

func countOccurrences(arr []int) map[int]int {
	occurrences := make(map[int]int)
	for _, num := range arr {
		occurrences[num]++
	}

	return occurrences
}

func sortByFrequency(freq map[int]int) []int {
	return slices.SortedFunc(maps.Keys(freq), func(a, b int) int {
		return cmp.Compare(freq[b], freq[a])
	})
}
