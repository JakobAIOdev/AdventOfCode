package main

import (
	"os"
	"testing"
)

var benchmarkResult int

func loadBenchmarkInput(b *testing.B) [][]rune {
	b.Helper()

	raw, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}

	input, err := parseInput(string(raw))
	if err != nil {
		b.Fatal(err)
	}

	return input
}

func BenchmarkPart1(b *testing.B) {
	input := loadBenchmarkInput(b)
	b.ReportAllocs()

	for b.Loop() {
		benchmarkResult = part1(input)
	}
}

// func BenchmarkPart2(b *testing.B) {
// 	input := loadBenchmarkInput(b)
// 	b.ReportAllocs()

// 	for b.Loop() {
// 		benchmarkResult = part2(input)
// 	}
// }
