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
	input, err := parseInput(string(raw))
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}

	fmt.Println("Part 1:", part1(input))
	//fmt.Println("Part 2:", part2(input))
	return nil
}
