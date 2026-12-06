package main

import (
	"aoc26/ds"
	"aoc26/input"
	"fmt"
	"strconv"
	"strings"
)

func partOne(data []string) {
	lights := parseLightConnections(data)
	graph := ds.NewGraphWithAdjMatrix(lights)
	graph.SetDoubleDirectionLinks()
	allEccentricies := graph.AllEccentricities()
	minKey, _ := ds.MinKey(allEccentricies)

	fmt.Println("Part 1: ", minKey)
}

func partTwo(data []string) {
	lights := parseLightConnections(data)
	graph := ds.NewGraphWithAdjMatrix(lights)
	graph.SetDoubleDirectionLinks()

	corners := getCorners(graph)
	fmt.Println(corners)
}

func getCorners(g *ds.Graph[int]) []int {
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

	graph := ds.NewGraphWithAdjMatrix(lights)
	graph.SetDoubleDirectionLinks()
	allEccentricies := graph.AllEccentricities()
	minKey, _ := ds.MinKey(allEccentricies)

	fmt.Println("Example 1: ", minKey)
}

func main() {
	fmt.Println("--- Day 6: Obscured Airfield ---")

	data := input.ReadAllLines("./input.txt", true)

	exampleOne()

	partOne(data)
}
