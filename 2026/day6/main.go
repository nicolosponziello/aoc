package main

import (
	"aoc26/internal/graph"
	"aoc26/internal/grid"
	"aoc26/internal/input"
	"aoc26/internal/mapUtils"
	"fmt"
	"strconv"
	"strings"
)

func partOne(data []string) {
	lights := parseLightConnections(data)
	graph := graph.NewGraphWithAdjMatrix(lights)
	graph.SetDoubleDirectionLinks()
	allEccentricies := graph.AllEccentricities()
	minKey, _ := mapUtils.MinKey(allEccentricies)

	fmt.Println("Part 1: ", minKey)
}

func partTwo(data []string) {
	lights := parseLightConnections(data)
	graph := graph.NewGraphWithAdjMatrix(lights)
	graph.SetDoubleDirectionLinks()

	// find corners
	corners := getCorners(graph)

	distances := graph.BFS(corners[0])

	coordinates := make(map[int]grid.Pos)
	coordinates[corners[0]] = grid.Pos{X: 0, Y: 0}

	neighbours := graph.Adj[corners[0]]
	coordinates[neighbours[0]] = grid.Pos{X: 0, Y: 1}
	coordinates[neighbours[1]] = grid.Pos{X: 1, Y: 0}

	maxDistance := 0
	for _, d := range distances {
		if d > maxDistance {
			maxDistance = d
		}
	}
}

func getCorners(g *graph.Graph[int]) []int {
	var corners []int
	for k, v := range g.Adj {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	return corners
}

func parseLightConnections(input []string) map[int][]int {
	lights := make(map[int][]int)
	for _, line := range input {
		parts := strings.Split(line, "-")
		id, _ := strconv.Atoi(parts[0])

		connected := strings.Split(parts[1], ",")
		var connectedIds []int
		for _, cId := range connected {
			converted, _ := strconv.Atoi(cId)
			connectedIds = append(connectedIds, converted)
		}
		lights[id] = connectedIds

	}

	return lights
}

func exampleOne() {
	data := input.ReadAllLines("./example.txt", true)
	lights := parseLightConnections(data)

	graph := graph.NewGraphWithAdjMatrix(lights)
	graph.SetDoubleDirectionLinks()
	allEccentricies := graph.AllEccentricities()
	minKey, _ := mapUtils.MinKey(allEccentricies)

	fmt.Println("Example 1: ", minKey)
}

func main() {
	fmt.Println("--- Day 6: Obscured Airfield ---")

	data := input.ReadAllLines("./input.txt", true)

	exampleOne()

	partOne(data)

	data = input.ReadAllLines("./example.txt", true)
	partTwo(data)
}
