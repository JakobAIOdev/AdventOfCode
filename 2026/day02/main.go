package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		return err
	}
	input := strings.Split(strings.TrimSpace(string(data)), "\n")

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
	return nil
}