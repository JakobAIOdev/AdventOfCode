package main

import (
	"os"
	"testing"
)

var benchmarkResult int

func loadBenchmarkInput(b *testing.B) []int {
	b.Helper()
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}
	numbers, err := parseInput(string(raw))
	if err != nil {
		b.Fatal(err)
	}
	return numbers
}

func BenchmarkPart1(b *testing.B) {
	numbers := loadBenchmarkInput(b)
	b.ReportAllocs()
	for b.Loop() {
		// Counting and sorting are part of solving; file reading and parsing
		// happen once before the measurement.
		keys := sortByFrequency(countOccurrences(numbers))
		benchmarkResult = part1(keys)
	}
}

func BenchmarkPart2(b *testing.B) {
	numbers := loadBenchmarkInput(b)
	b.ReportAllocs()
	for b.Loop() {
		keys := sortByFrequency(countOccurrences(numbers))
		benchmarkResult = part2(keys)
	}
}
