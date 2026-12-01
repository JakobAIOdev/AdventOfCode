package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	lines := readInput("input.txt")
	dict := uniqueValue(lines)

	keys := make([]int, 0, len(dict))

	for k := range dict {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return dict[keys[i]] > dict[keys[j]]
	})

	output := keys[0] * keys[1] * keys[2]

	for _, k := range keys {
		fmt.Println(k, dict[k])
	}

	fmt.Println(output)
}

func readInput(path string) []int {
	file, err := os.Open(path)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []int
	for scanner.Scan() {
		parsedInt, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatalf("line is not an Int: %s", err)
		}

		lines = append(lines, parsedInt)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines

}

func uniqueValue(arr []int) map[int]int {
	dict := make(map[int]int)
	for _, num := range arr {
		dict[num] = dict[num] + 1
	}

	return dict
}
