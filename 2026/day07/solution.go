package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Point struct {
	X        int
	Y        int
	Relative string
	Between  [2]string
}

// Adapt the input type to the puzzle as needed.
func parseInput(raw string) (map[string]Point, error) {
	points := make(map[string]Point)

	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())

		name := parts[0]
		var p Point
		var coords []string

		switch parts[2] {
		case "at":
			coords = strings.Split(parts[3], ",")

		case "between":
			p.Between = [2]string{parts[3], parts[5]}

		default:
			coords = strings.Split(parts[2], ",")
			p.Relative = parts[4]
		}

		if len(coords) == 2 {
			p.X, _ = strconv.Atoi(coords[0])
			p.Y, _ = strconv.Atoi(coords[1])
		}

		points[name] = p
	}
	return points, scanner.Err()
}

func resolvePoint(name string, points map[string]Point) Point {
	p := points[name]

	// Between
	if p.Between[0] != "" {
		a := resolvePoint(p.Between[0], points)
		b := resolvePoint(p.Between[1], points)

		return Point{
			X: (a.X + b.X) / 2,
			Y: (a.Y + b.Y) / 2,
		}
	}

	// Relative
	if p.Relative != "" {
		parent := resolvePoint(p.Relative, points)

		return Point{
			X: parent.X + p.X,
			Y: parent.Y + p.Y,
		}
	}

	// Absolute (base case)
	return p
}

func part1(points map[string]Point) string {
	shovel := resolvePoint("SHOVEL", points)

	return fmt.Sprintf("%d,%d", shovel.X, shovel.Y)
}

func part2(input map[string]Point) int {
	panic("TODO: implement part 2")
}
