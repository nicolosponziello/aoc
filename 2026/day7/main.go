package main

import (
	"aoc26/internal/grid"
	"aoc26/internal/input"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var atRegEx = regexp.MustCompile(`([A-Z]+) is at ([0-9]+),([0-9]+)`)
var fromRegEx = regexp.MustCompile(`([A-Z]+) is ([+-]?\d+),([+-]?\d+) from (\w+)$`)
var betweenRegEx = regexp.MustCompile(`([A-Z]+) is between (\w+) and (\w+)$`)

func partOne(file string) {
	// Solved by recursively solve each dependency until the target coordinates are found
	input := input.ReadAllLines(file, true)
	coordinates := make(map[string]grid.Pos)

	// find showel
	var shovelLine string
	for _, line := range input {
		if strings.Contains(line, "SHOVEL") {
			shovelLine = line
			break
		}
	}

	shovelPos := resolve(shovelLine, coordinates, input)
	fmt.Println("Part 1:", shovelPos)
}

func resolve(targetLine string, coordinates map[string]grid.Pos, lines []string) grid.Pos {
	if strings.TrimSpace(targetLine) == "" {
		panic("Empty targetLine")
	}
	fmt.Println("Resolving", targetLine)
	// if we already have the coordinates, return them
	target := strings.Split(targetLine, " ")[0]
	if hasCoordinates(coordinates, target) {
		return coordinates[target]
	}

	// parse the line
	if atRegEx.Match([]byte(targetLine)) {
		parsed := atRegEx.FindStringSubmatch(targetLine)
		node := parsed[1]
		x, _ := strconv.Atoi(parsed[2])
		y, _ := strconv.Atoi(parsed[3])
		coordinates[node] = grid.Pos{X: x, Y: y}
		return coordinates[node]
	}
	if fromRegEx.Match([]byte(targetLine)) {
		parsed := fromRegEx.FindStringSubmatch(targetLine)
		node := parsed[1]
		dx, _ := strconv.Atoi(parsed[2])
		dy, _ := strconv.Atoi(parsed[3])
		fromNode := parsed[4]
		if hasCoordinates(coordinates, fromNode) {
			coordinates[node] = grid.Pos{X: coordinates[fromNode].X + dx, Y: coordinates[fromNode].Y + dy}
			return coordinates[node]
		} else {
			line := findLineWithPrefix(fromNode, lines)
			fromNodeCoord := resolve(line, coordinates, lines)
			coordinates[node] = grid.Pos{X: fromNodeCoord.X + dx, Y: fromNodeCoord.Y + dy}
			return coordinates[node]
		}
	}
	if betweenRegEx.Match([]byte(targetLine)) {
		parsed := betweenRegEx.FindStringSubmatch(targetLine)
		node := parsed[1]
		b1 := parsed[2]
		b2 := parsed[3]
		var b1Coord grid.Pos
		var b2Coord grid.Pos
		if hasCoordinates(coordinates, b1) {
			b1Coord = coordinates[b1]
		} else {
			line := findLineWithPrefix(b1, lines)
			b1Coord = resolve(line, coordinates, lines)
		}

		if hasCoordinates(coordinates, b2) {
			b2Coord = coordinates[b2]
		} else {
			line := findLineWithPrefix(b2, lines)
			b2Coord = resolve(line, coordinates, lines)
		}

		coordinates[node] = grid.Pos{X: (b1Coord.X + b2Coord.X) / 2, Y: (b1Coord.Y + b2Coord.Y) / 2}
		return coordinates[node]
	}

	panic("No solution for " + targetLine)
}

func findLineWithPrefix(prefix string, lines []string) string {
	for _, line := range lines {
		if strings.Fields(line)[0] == prefix {
			return line
		}
	}

	panic("No line found: " + prefix)
}

func hasCoordinates(coord map[string]grid.Pos, target string) bool {
	_, exists := coord[target]
	return exists
}

func partTwo(file string) {
	// Dependency resolution does not work here, since there might be loops and some nodes do not have a definition
	// but they appear only as part of a definition of another node

	// must be solved as a constraint resolution problem
	input := input.ReadAllLines(file, true)
	coordinates := make(map[string]grid.Pos)

	// find X
	var xLine string
	for _, line := range input {
		if strings.Fields(line)[0] == "X" {
			xLine = line
			break
		}
	}

	xPos := resolve(xLine, coordinates, input)
	fmt.Println("Part 2:", xPos)
}

func main() {
	fmt.Println("--- Day 7: Lava Flows ---")

	partOne("./input.txt")
	partTwo("./example.txt")
}
