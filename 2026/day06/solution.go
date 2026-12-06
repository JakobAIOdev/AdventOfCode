package main

import (
	"bufio"
	"math"
	"strconv"
	"strings"
)

type Graph map[int][]int

func (g Graph) AddEdge(a, b int) {
	g[a] = append(g[a], b)
	g[b] = append(g[b], a)
}

func (g Graph) BFS(start int) int {
	queue := []int{start}
	distances := map[int]int{start: 0}
	maxDist := 0

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, neighbor := range g[node] {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[node] + 1
			queue = append(queue, neighbor)

			maxDist = max(maxDist, distances[neighbor])
		}
	}

	return maxDist
}

func (g Graph) FindCenter() int {
	center := -1
	minDist := math.MaxInt

	for node := range g {
		dist := g.BFS(node)

		if dist < minDist {
			minDist = dist
			center = node
		}
	}

	return center
}

// Adapt the input type to the puzzle as needed.
func parseInput(raw string) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func part1(input []string) int {
	graph := Graph{}

	for _, line := range input {
		parts := strings.FieldsFunc(line, func(r rune) bool {
			return r == '-' || r == ','
		})

		node, _ := strconv.Atoi(parts[0])

		for _, part := range parts[1:] {
			neighbor, _ := strconv.Atoi(part)

			graph.AddEdge(node, neighbor)
		}

	}

	return graph.FindCenter()

}

func part2(input []string) int {
	panic("TODO: implement part 2")
}
