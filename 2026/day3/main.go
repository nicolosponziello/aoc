package main

import (
	"aoc26/input"
	"fmt"
)

func parseInput(file string) []string {
	return input.ReadAllLines(file, true)
}

func findSquareFrom(data []string, startX, startY int) int {
	count := 0
	for rightCorner := startX + 1; rightCorner < len(data[0]); rightCorner++ {
		if data[startY][rightCorner] == '#' {
			sideLength := rightCorner - startX

			//is it a square?
			bottomLeftY := startY + sideLength
			bottomLeftX := startX

			bottomRightY := startY + sideLength
			bottomRightX := rightCorner

			if contains(data, Pos{bottomLeftY, bottomLeftX}) && contains(data, Pos{bottomRightY, bottomRightX}) {
				count++
			}
		}
	}
	return count
}

func test() {
	count := 0

	data := parseInput("./test.txt")

	for y, row := range data {
		for x, cell := range row {
			if cell == '#' {
				// this is potentially the top left corner of the square
				count += findSquareFrom(data, x, y)
			}
		}
	}

	fmt.Printf("Test: %d (5)\n", count)
}

func partOne(data []string) {
	count := 0

	for y, row := range data {
		for x, cell := range row {
			if cell == '#' {
				// this is potentially the top left corner of the square
				count += findSquareFrom(data, x, y)
			}
		}
	}

	fmt.Println("Part one:", count)
}

type Pos struct {
	y, x int
}

func contains(data []string, p Pos) bool {
	return p.y >= 0 &&
		p.y < len(data) &&
		p.x >= 0 &&
		p.x < len(data[p.y]) &&
		data[p.y][p.x] == '#'
}

func partTwo(data []string) {
	count := 0
	var points []Pos
	for y, row := range data {
		for x, cell := range row {
			if cell == '#' {
				points = append(points, Pos{y, x})
			}
		}
	}

	for _, pointA := range points {
		for _, pointB := range points {
			if pointA == pointB {
				continue
			}

			// the distance of the two points must be specular
			// this calculates the 'angle' between 2 points
			dx := pointB.x - pointA.x
			dy := pointB.y - pointA.y

			// apply the angle between the two original points to calculate the specular other 2
			pointC := Pos{pointB.y + dx, pointB.x - dy}
			pointD := Pos{pointA.y + dx, pointA.x - dy}

			if contains(data, pointC) && contains(data, pointD) {
				count++
			}
		}
	}

	// each square is counted 4 times, each for vertice because we go over the array of points and we consider all directions
	// if we iterated over the grid top-to-bottom we would not have any duplicate count
	count /= 4

	fmt.Println("Part two: ", count)
}

func main() {
	fmt.Println("--- Day 3: Foggy Forest ---")
	data := parseInput("./input.txt")

	partOne(data)

	//test
	//data = parseInput("./input_2.txt")
	partTwo(data)
	//test()
}
