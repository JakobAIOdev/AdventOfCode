package main

import "strings"

func part1(input []string) int {
	colors := "roygbv"
	pos, total := 0, 0

	for _, line := range input {
		for _, c := range line {
			target := strings.IndexRune(colors, c)
			if target < 0 {
				continue
			}
			total += (target-pos-1+6)%6 + 1
			pos = target
		}
	}
	return total
}

func part2(input []string) int {
	panic("TODO: implement part 2")
}