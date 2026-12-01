package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	inputPath := flag.String("input", "input.txt", "path to the puzzle input")
	flag.Parse()

	raw, err := os.ReadFile(*inputPath)
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}

	numbers, err := parseInput(string(raw))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}

	counts := countOccurrences(numbers)
	keys := sortByFrequency(counts)

	fmt.Println("PartOne result:", part1(keys))
	fmt.Println("PartTwo result:", part2(keys))
	return nil
}
