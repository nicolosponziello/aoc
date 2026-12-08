package main

import (
	"aoc26/internal/input"
	su "aoc26/internal/stringUtils"
	"fmt"
	"strings"
)

func findMinRepeatingSequenceLength(barcode string) int {
	for l := range len(barcode) {
		if l == 0 {
			continue
		}
		// we consider chunks of lenght l. They should be compatible
		chunks := su.Chunk(barcode, l)
		found := true
		for _, chunkA := range chunks {
			for _, chunkB := range chunks {
				if chunkA == chunkB {
					continue
				}

				found = found && areChunksCompatible(chunkA, chunkB)
			}
		}
		if found {
			return l
		}
	}

	return len(barcode)
}

func areChunksCompatible(chunk1 string, chunk2 string) bool {
	length := min(len(chunk1), len(chunk2))

	rune1 := []rune(chunk1)
	rune2 := []rune(chunk2)
	for i := 0; i < length; i++ {
		if areCharsCompatible(rune1[i], rune2[i]) == false {
			return false
		}
	}
	return true
}

func areCharsCompatible(a rune, b rune) bool {
	if a == '?' || b == '?' {
		return true
	}

	return a == b
}

func exampleOne() {
	data := input.ReadAllLines("example.txt", true)
	sum := 0
	for _, barcode := range data {
		sum += findMinRepeatingSequenceLength(barcode)
	}

	fmt.Println("Example one:", sum)
}

func exampleTwo() {

}

func partOne(data []string) {
	sum := 0
	for _, barcode := range data {
		sum += findMinRepeatingSequenceLength(barcode)
	}

	fmt.Println("Part one:", sum)
}

func partTwo(data []string) {
	joined := strings.Join(data, "")
	sum := findMinRepeatingSequenceLength(joined)

	fmt.Println("Part two:", sum)
}

func main() {
	fmt.Println("--- Day 4: Perilous Pier ---")

	data := input.ReadAllLines("input.txt", true)
	exampleOne()
	partOne(data)

	exampleTwo()
	partTwo(data)
}
