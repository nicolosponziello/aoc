package main

import (
	"aoc26/input"
	"fmt"
)

var maxX int = 0
var maxY int = 0

func parseInput(file string) []string {
	return input.ReadAllLines(file, true)
}

func isInBoard(maxX, maxY, x, y int) bool {
	return x >= 0 && x < maxX && y >= 0 && y < maxY
}

func findSquareFrom(data []string, startX, startY int) int {
	count := 0
	for rightCorner := startX + 1; rightCorner < maxX; rightCorner++ {
		if data[startY][rightCorner] == '#' {
			sideLength := rightCorner - startX

			//is it a square?
			bottomLeftY := startY + sideLength
			bottomLeftX := startX

			bottomRightY := startY + sideLength
			bottomRightX := rightCorner

			if isInBoard(maxX, maxY, bottomLeftX, bottomLeftY) && isInBoard(maxX, maxY, bottomRightX, bottomRightY) &&
				data[bottomLeftY][bottomLeftX] == '#' && data[bottomRightY][bottomRightX] == '#' {
				count++
			}
		}
	}
	return count
}

func test() {
	count := 0

	data := parseInput("./test.txt")

	maxY = len(data)
	maxX = len(data[0])

	for y := range len(data) {
		for x := range len(data[y]) {
			if data[y][x] == '#' {
				// this is potentially the top left corner of the square
				count += findSquareFrom(data, x, y)
			}
		}
	}

	fmt.Printf("Test: %d (5)\n", count)
}

func partOne(data []string) {
	count := 0
	maxY = len(data)
	maxX = len(data[0])

	for y := range len(data) {
		for x := range len(data[y]) {
			if data[y][x] == '#' {
				// this is potentially the top left corner of the square
				count += findSquareFrom(data, x, y)
			}
		}
	}

	fmt.Println("Part one:", count)
}

func main() {
	fmt.Println("--- Day 3: Foggy Forest ---")
	data := parseInput("./input.txt")

	maxY = len(data)
	maxX = len(data[0])

	partOne(data)
	//test()
}
